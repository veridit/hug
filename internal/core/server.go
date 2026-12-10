package core

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// DefaultIdleExit is how long a serve started on demand lingers with no
// client before it exits (finch's B1).
const DefaultIdleExit = 10 * time.Minute

// keepLeft is how many clients that went away the status still lists.
const keepLeft = 50

// ErrAlreadyRunning is Serve's answer when another serve already listens.
var ErrAlreadyRunning = errors.New("a hug serve is already listening")

// ServeOptions configures Serve.
type ServeOptions struct {
	DataDir  string
	Version  string
	IdleExit time.Duration // 0: never (a serve started by hand)
	Log      func(format string, args ...any)
	// WatchEvery is how often the serve looks that its socket file is still
	// there (default 5 s).
	WatchEvery time.Duration
	// Ready, if set, is called once the socket is listening.
	Ready func()
}

type server struct {
	opt     ServeOptions
	started time.Time
	mu      sync.Mutex
	live    map[*conn]Client
	all     map[net.Conn]struct{}
	left    []Client
	exit    chan struct{} // closed to stop (newer client, idle)
	once    sync.Once
}

type conn struct{ c *net.UnixConn }

// Serve listens on SocketPath(DataDir) until ctx ends, a client with a newer
// hug says hello (the serve answers it, then exits so the next client starts
// the new one), or, with IdleExit, no client has been connected for that long.
// A socket left by a serve that was killed is removed; a socket that answers
// is another serve: ErrAlreadyRunning.
func Serve(ctx context.Context, opt ServeOptions) error {
	path := SocketPath(opt.DataDir)
	if path == "" {
		return errors.New("no socket on this system")
	}
	if opt.Log == nil {
		opt.Log = func(string, ...any) {}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if c, err := net.DialTimeout("unix", path, time.Second); err == nil {
		c.Close()
		return ErrAlreadyRunning
	}
	os.Remove(path) // stale (connect refused) or absent
	ln, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	os.Chmod(path, 0o600)
	defer os.Remove(path)
	s := &server{opt: opt, started: time.Now(), live: map[*conn]Client{}, all: map[net.Conn]struct{}{}, exit: make(chan struct{})}
	if opt.Ready != nil {
		opt.Ready()
	}
	go func() {
		select {
		case <-ctx.Done():
		case <-s.exit:
		}
		ln.Close()
	}()
	if opt.IdleExit > 0 {
		go s.idle(opt.IdleExit)
	}
	go s.watchSocket(path)
	defer s.closeAll() // a serve that ends takes every connection with it, as a dying process would
	for {
		c, err := ln.Accept()
		if err != nil {
			return nil
		}
		s.mu.Lock()
		s.all[c] = struct{}{}
		s.mu.Unlock()
		go s.handle(c.(*net.UnixConn))
	}
}

func (s *server) closeAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.all {
		c.Close()
	}
}

// watchSocket stops the serve when its socket file is gone: the data folder was
// removed (a test's scratch home), or another serve replaced the file. A serve
// nobody can reach would only wait.
func (s *server) watchSocket(path string) {
	every := s.opt.WatchEvery
	if every <= 0 {
		every = 5 * time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-s.exit:
			return
		case <-t.C:
			if _, err := os.Stat(path); err != nil {
				s.opt.Log("socket %s is gone: exiting", path)
				s.stop()
				return
			}
		}
	}
}

func (s *server) stop() { s.once.Do(func() { close(s.exit) }) }

// idle stops the serve after d with no client connected.
func (s *server) idle(d time.Duration) {
	t := time.NewTicker(d / 10)
	defer t.Stop()
	since := time.Now()
	for {
		select {
		case <-s.exit:
			return
		case <-t.C:
			s.mu.Lock()
			n := len(s.live)
			s.mu.Unlock()
			var exit bool
			if since, exit = idleStep(since, time.Now(), n, d); exit {
				s.opt.Log("no client for %s: exiting", d)
				s.stop()
				return
			}
		}
	}
}

// idleStep is one look at the clock: with a client connected the idle time
// starts over; with none, the serve is due to exit once d has passed since.
func idleStep(since, now time.Time, clients int, d time.Duration) (time.Time, bool) {
	if clients > 0 {
		return now, false
	}
	return since, now.Sub(since) >= d
}

func (s *server) reply(c net.Conn, r Reply) {
	r.ServeVersion, r.ServePID, r.Started = s.opt.Version, os.Getpid(), s.started
	b, _ := json.Marshal(r)
	c.Write(append(b, '\n'))
}

// handle reads one client's lines. A hello registers it for as long as the
// connection stays open; a status answers and closes. Nothing else is
// answered: the serve gives out no data of any client's.
func (s *server) handle(c *net.UnixConn) {
	defer func() {
		c.Close()
		s.mu.Lock()
		delete(s.all, c)
		s.mu.Unlock()
	}()
	me := &conn{c}
	registered := false
	defer func() {
		if registered {
			s.mu.Lock()
			cl := s.live[me]
			delete(s.live, me)
			now := time.Now()
			cl.Left = &now
			s.left = append(s.left, cl)
			if len(s.left) > keepLeft {
				s.left = s.left[len(s.left)-keepLeft:]
			}
			s.mu.Unlock()
			s.opt.Log("client %d (%s %s) left", cl.PID, cl.Harness, cl.Folder)
		}
	}()
	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 0, 4096), 64<<10)
	for sc.Scan() {
		var op struct {
			Op string `json:"op"`
		}
		if json.Unmarshal(sc.Bytes(), &op) != nil {
			s.reply(c, Reply{Error: "not JSON; fix: hug core status"})
			return
		}
		switch op.Op {
		case "hello":
			var h Hello
			json.Unmarshal(sc.Bytes(), &h)
			cl := Client{PID: h.PID, Harness: h.Harness, Session: h.Session, Folder: h.Folder, ClientRoot: h.ClientRoot, Version: h.Version, Connected: time.Now()}
			if p := peerPID(c); p != 0 {
				cl.Verified = true
				if p != h.PID {
					cl.ClaimedPID, cl.PID = h.PID, p
				}
			}
			s.mu.Lock()
			s.live[me] = cl
			s.mu.Unlock()
			registered = true
			s.opt.Log("client %d (%s %s) says hello, hug %s", cl.PID, cl.Harness, cl.Folder, cl.Version)
			s.reply(c, Reply{OK: true, Mismatch: h.Version != s.opt.Version})
			if Newer(h.Version, s.opt.Version) {
				s.opt.Log("hello from hug %s, newer than this serve %s: exiting so the next client starts the new one", h.Version, s.opt.Version)
				s.stop()
				return
			}
		case "status":
			s.reply(c, Reply{OK: true, Clients: s.snapshot()})
			return
		default:
			s.reply(c, Reply{Error: "this serve answers hello and status only; fix: hug core status"})
			return
		}
	}
}

// snapshot is the live clients, then those that left, newest first.
func (s *server) snapshot() []Client {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Client
	for _, cl := range s.live {
		out = append(out, cl)
	}
	sortClients(out)
	left := append([]Client(nil), s.left...)
	for i, j := 0, len(left)-1; i < j; i, j = i+1, j-1 {
		left[i], left[j] = left[j], left[i]
	}
	return append(out, left...)
}

func sortClients(c []Client) {
	for i := 1; i < len(c); i++ {
		for j := i; j > 0 && c[j].Connected.Before(c[j-1].Connected); j-- {
			c[j], c[j-1] = c[j-1], c[j]
		}
	}
}
