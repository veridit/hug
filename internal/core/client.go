package core

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/veridit/hug/internal/flock"
)

// JoinOptions describes this client and how it may start a serve.
type JoinOptions struct {
	DataDir    string
	Version    string
	PID        int
	Harness    string
	Session    string
	Folder     string
	ClientRoot string
	// Spawn starts a serve detached and returns once its launcher exited.
	// nil: this client never starts one.
	Spawn func() error
	// Retry is the pause between attempts after one failed (default 30 s);
	// a connection that was held and dropped is retried at once.
	Retry time.Duration
	Log   func(format string, args ...any)
}

const dialWait = 300 * time.Millisecond

func dial(dataDir string) (*net.UnixConn, error) {
	p := SocketPath(dataDir)
	if p == "" {
		return nil, errors.New("no socket on this system")
	}
	c, err := net.DialTimeout("unix", p, dialWait)
	if err != nil {
		return nil, err
	}
	return c.(*net.UnixConn), nil
}

// Join keeps this client connected to the serve until ctx ends: it says hello,
// holds the connection, and when it drops (a restart, an upgrade, a kill)
// connects again at once, then every Retry; it starts a serve when none answers.
// Every failure is only logged: nothing here may stop the caller's work.
func Join(ctx context.Context, o JoinOptions) {
	if SocketPath(o.DataDir) == "" {
		return
	}
	if o.Retry <= 0 {
		o.Retry = 30 * time.Second
	}
	if o.Log == nil {
		o.Log = func(string, ...any) {}
	}
	for {
		held, err := joinOnce(ctx, o)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			o.Log("hug core: %v", err)
		}
		wait := o.Retry
		if held {
			wait = 0 // it was connected: connect again at once
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// joinOnce connects (starting a serve if none answers), says hello and holds
// the connection; held says the hello was answered.
func joinOnce(ctx context.Context, o JoinOptions) (held bool, err error) {
	c, err := dial(o.DataDir)
	if err != nil {
		if o.Spawn == nil {
			return false, err
		}
		if c, err = ensureServe(o); err != nil {
			return false, err
		}
	}
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	b, _ := json.Marshal(Hello{Op: "hello", PID: o.PID, Harness: o.Harness, Session: o.Session, Folder: o.Folder, ClientRoot: o.ClientRoot, Version: o.Version})
	if _, err := c.Write(append(b, '\n')); err != nil {
		return false, err
	}
	r := bufio.NewReader(c)
	line, err := r.ReadBytes('\n')
	if err != nil {
		return false, err
	}
	var rep Reply
	if json.Unmarshal(line, &rep) != nil || !rep.OK {
		return false, fmt.Errorf("the serve refused hello: %s", line)
	}
	if rep.Mismatch {
		o.Log("hug core: this hug is %s, the serve %s", o.Version, rep.ServeVersion)
	}
	// Hold until the serve closes the connection or ctx ends.
	r.ReadBytes('\n')
	return true, nil
}

// ensureServe starts a serve under the start lock (so racing clients start
// one), unless one answers by then, and returns a connection to it.
func ensureServe(o JoinOptions) (*net.UnixConn, error) {
	release, err := flock.Acquire(LockPath(o.DataDir))
	if err != nil {
		return nil, err
	}
	defer release()
	if c, err := dial(o.DataDir); err == nil { // another client started it meanwhile
		return c, nil
	}
	if err := o.Spawn(); err != nil {
		return nil, fmt.Errorf("starting a serve: %w", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if c, err := dial(o.DataDir); err == nil {
			return c, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil, errors.New("started a serve but it did not answer within 3 s")
}

// Status asks the serve in dataDir who is connected. The error says no serve
// answers.
func Status(dataDir string) (Reply, error) {
	c, err := dial(dataDir)
	if err != nil {
		return Reply{}, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.Write([]byte(`{"op":"status"}` + "\n")); err != nil {
		return Reply{}, err
	}
	line, err := bufio.NewReader(c).ReadBytes('\n')
	if err != nil {
		return Reply{}, err
	}
	var rep Reply
	if err := json.Unmarshal(line, &rep); err != nil {
		return Reply{}, err
	}
	if !rep.OK {
		return rep, errors.New(rep.Error)
	}
	return rep, nil
}
