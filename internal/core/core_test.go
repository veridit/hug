package core

import (
	"bufio"
	"context"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func skipWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no socket on Windows in step 1: clients work direct")
	}
}

// guard is a hang guard, not a speed bar: a wait that never ends fails here.
const guard = 30 * time.Second

type rig struct {
	t     *testing.T
	dir   string
	hello chan string // one entry per hello the serve logged
	done  chan error
}

// serveIn starts a serve on dir and returns once it listens.
func serveIn(t *testing.T, dir, version string, idle time.Duration) (*rig, context.CancelFunc) {
	t.Helper()
	skipWindows(t)
	r := &rig{t: t, dir: dir, hello: make(chan string, 100), done: make(chan error, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	go func() {
		r.done <- Serve(ctx, ServeOptions{DataDir: dir, Version: version, IdleExit: idle, WatchEvery: 10 * time.Millisecond, Ready: func() { close(ready) },
			Log: func(f string, a ...any) {
				if strings.Contains(f, "says hello") {
					r.hello <- "hello"
				}
			}})
	}()
	select {
	case <-ready:
	case err := <-r.done:
		t.Fatalf("serve ended before it listened: %v", err)
	case <-time.After(guard):
		t.Fatal("serve never listened")
	}
	t.Cleanup(cancel)
	return r, cancel
}

func (r *rig) awaitHellos(n int) {
	r.t.Helper()
	for i := 0; i < n; i++ {
		select {
		case <-r.hello:
		case <-time.After(guard):
			r.t.Fatalf("hello %d of %d never came", i+1, n)
		}
	}
}

func join(t *testing.T, dir, version string, pid int, root string) context.CancelFunc {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	go Join(ctx, JoinOptions{DataDir: dir, Version: version, PID: pid, Harness: "pig", Session: "s-" + root, Folder: "/work/" + root, ClientRoot: root, Retry: 20 * time.Millisecond})
	t.Cleanup(cancel)
	return cancel
}

func TestHelloIsListedAndPidIsVerified(t *testing.T) {
	r, _ := serveIn(t, t.TempDir(), "v1.0.0", 0)
	join(t, r.dir, "v1.0.0", 999999, "rootA") // claims a pid that is not its own
	r.awaitHellos(1)
	st, err := Status(r.dir)
	if err != nil || len(st.Clients) != 1 {
		t.Fatalf("status: %+v %v", st, err)
	}
	c := st.Clients[0]
	if c.Harness != "pig" || c.Folder != "/work/rootA" || c.ClientRoot != "rootA" || c.Version != "v1.0.0" || c.Left != nil || c.Connected.IsZero() {
		t.Fatalf("client: %+v", c)
	}
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		if !c.Verified || c.PID != os.Getpid() || c.ClaimedPID != 999999 {
			t.Fatalf("the pid comes from the socket, not the message: %+v (this process is %d)", c, os.Getpid())
		}
	}
	if st.ServePID != os.Getpid() || st.ServeVersion != "v1.0.0" {
		t.Fatalf("serve: %+v", st)
	}
}

// check 2: a client that goes away is shown with when it left.
func TestLeftClientShowsWhenItWentAway(t *testing.T) {
	r, _ := serveIn(t, t.TempDir(), "v1.0.0", 0)
	leave := join(t, r.dir, "v1.0.0", os.Getpid(), "rootA")
	r.awaitHellos(1)
	before := time.Now()
	leave()
	deadline := time.Now().Add(guard)
	for {
		st, _ := Status(r.dir)
		if len(st.Clients) == 1 && st.Clients[0].Left != nil {
			if st.Clients[0].Left.Before(before) {
				t.Fatalf("left %v is before it left (%v)", st.Clients[0].Left, before)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the client never showed as gone: %+v", st)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Finch (3): a data folder whose socket path is too long for a socket still works.
func TestLongDataDirStillGetsASocket(t *testing.T) {
	skipWindows(t)
	dir := filepath.Join(t.TempDir(), strings.Repeat("a-long-folder-name-", 8), "data")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := SocketPath(dir)
	if len(p) > sunMax || !strings.HasPrefix(p, "/tmp/hug-") {
		t.Fatalf("socket path %q (%d bytes): want a short one under /tmp/hug-UID", p, len(p))
	}
	if SocketPath(filepath.Join(dir, "other")) == p {
		t.Fatal("two data folders share one socket")
	}
	short, err := os.MkdirTemp("/tmp", "hc")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(short)
	if got := SocketPath(short); len(got) <= sunMax && got != filepath.Join(short, "serve.sock") {
		t.Fatalf("a short data folder keeps serve.sock beside the store: %q", got)
	}
	r, _ := serveIn(t, dir, "v1.0.0", 0)
	join(t, dir, "v1.0.0", os.Getpid(), "rootA")
	r.awaitHellos(1)
	if st, err := Status(dir); err != nil || len(st.Clients) != 1 {
		t.Fatalf("status through the short path: %+v %v", st, err)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("socket %s: %v %v, want mode 0600", p, fi, err)
	}
}

// Finch (2): a socket left by a serve that was killed is replaced; one that answers is respected.
func TestStaleSocketIsReplacedLiveOneIsNot(t *testing.T) {
	skipWindows(t)
	dir := t.TempDir()
	ln, err := net.Listen("unix", SocketPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false) // as after kill -9: the file stays
	ln.Close()
	if _, err := os.Stat(SocketPath(dir)); err != nil {
		t.Fatalf("no stale socket to test with: %v", err)
	}
	r, _ := serveIn(t, dir, "v1.0.0", 0)
	if _, err := Status(dir); err != nil {
		t.Fatalf("the stale socket was not replaced: %v", err)
	}
	if err := Serve(context.Background(), ServeOptions{DataDir: dir, Version: "v1.0.0"}); err != ErrAlreadyRunning {
		t.Fatalf("a second serve: %v, want ErrAlreadyRunning", err)
	}
	_ = r
}

// Finch (4): a hello from a newer hug is answered, then the serve exits and takes its socket away.
func TestNewerHelloMakesTheServeExit(t *testing.T) {
	r, _ := serveIn(t, t.TempDir(), "v1.0.0", 0)
	join(t, r.dir, "v1.0.1", os.Getpid(), "rootA")
	select {
	case err := <-r.done:
		if err != nil {
			t.Fatalf("serve: %v", err)
		}
	case <-time.After(guard):
		t.Fatal("the serve did not exit for a newer client")
	}
	if _, err := os.Stat(SocketPath(r.dir)); !os.IsNotExist(err) {
		t.Fatalf("the socket stayed: %v", err)
	}
	// An older or equal hug does not make it exit.
	r2, _ := serveIn(t, t.TempDir(), "v1.0.1", 0)
	join(t, r2.dir, "v1.0.0", os.Getpid(), "rootA")
	r2.awaitHellos(1)
	if st, err := Status(r2.dir); err != nil || len(st.Clients) != 1 {
		t.Fatalf("an older client ended the serve: %+v %v", st, err)
	}
}

// Finch (1): a client reconnects when its serve is replaced.
func TestClientReconnectsToANewServe(t *testing.T) {
	dir := t.TempDir()
	a, stopA := serveIn(t, dir, "v1.0.0", 0)
	join(t, dir, "v1.0.0", os.Getpid(), "rootA")
	a.awaitHellos(1)
	stopA()
	select {
	case <-a.done:
	case <-time.After(guard):
		t.Fatal("serve A did not stop")
	}
	b, _ := serveIn(t, dir, "v1.0.0", 0)
	b.awaitHellos(1)
	st, err := Status(dir)
	if err != nil || len(st.Clients) != 1 || st.Clients[0].Left != nil {
		t.Fatalf("the new serve does not list the client: %+v %v", st, err)
	}
}

// check 3, at the unit: a client whose serve died reconnects at once (not after
// its Retry, here an hour), starting a new serve itself when none answers.
func TestClientStartsANewServeAtOnce(t *testing.T) {
	skipWindows(t)
	dir := t.TempDir()
	a, stopA := serveIn(t, dir, "v1.0.0", 0)
	bUp := make(chan *rig, 1)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go Join(ctx, JoinOptions{DataDir: dir, Version: "v1.0.0", PID: os.Getpid(), Harness: "pig", Folder: "/work", Retry: time.Hour,
		Spawn: func() error { // what the launcher does: a new serve, listening when it returns
			b, _ := serveIn(t, dir, "v1.0.0", 0)
			bUp <- b
			return nil
		}})
	a.awaitHellos(1)
	stopA()
	select {
	case b := <-bUp:
		b.awaitHellos(1)
		if st, err := Status(dir); err != nil || len(st.Clients) != 1 || st.Clients[0].Left != nil {
			t.Fatalf("the new serve does not list the client: %+v %v", st, err)
		}
	case <-time.After(guard):
		t.Fatal("the client did not start a new serve at once")
	}
}

// A serve started on demand leaves when no client has been there for IdleExit.
func TestIdleServeExits(t *testing.T) {
	r, _ := serveIn(t, t.TempDir(), "v1.0.0", 200*time.Millisecond)
	select {
	case err := <-r.done:
		if err != nil {
			t.Fatalf("serve: %v", err)
		}
	case <-time.After(guard):
		t.Fatal("an idle serve did not exit")
	}
}

// A client keeps it: with one connected the idle time starts over at every look;
// with none it runs out after d. Judged on a given clock, never the wall clock.
func TestIdleStepOnAGivenClock(t *testing.T) {
	t0 := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	d := 10 * time.Minute
	since, exit := idleStep(t0, t0.Add(9*time.Minute), 0, d)
	if exit || !since.Equal(t0) {
		t.Fatalf("9 min with no client: exit %v since %v", exit, since)
	}
	if _, exit := idleStep(t0, t0.Add(10*time.Minute), 0, d); !exit {
		t.Fatal("10 min with no client did not exit")
	}
	since, exit = idleStep(t0, t0.Add(30*time.Minute), 1, d)
	if exit || !since.Equal(t0.Add(30*time.Minute)) {
		t.Fatalf("a client connected: exit %v since %v, want the clock restarted", exit, since)
	}
}

// Isolation: the serve answers hello and status only, and the status holds
// what each client said of itself (its folder and root) and nothing of any client's data.
func TestServeAnswersNothingButHelloAndStatus(t *testing.T) {
	r, _ := serveIn(t, t.TempDir(), "v1.0.0", 0)
	join(t, r.dir, "v1.0.0", os.Getpid(), "rootA")
	join(t, r.dir, "v1.0.0", os.Getpid(), "rootB")
	r.awaitHellos(2)
	st, _ := Status(r.dir)
	roots := map[string]string{}
	for _, c := range st.Clients {
		roots[c.ClientRoot] = c.Folder
	}
	if roots["rootA"] != "/work/rootA" || roots["rootB"] != "/work/rootB" || len(roots) != 2 {
		t.Fatalf("each client with its own root: %+v", st.Clients)
	}
	for _, op := range []string{"memory_search", "read", "recall", ""} {
		c, err := net.Dial("unix", SocketPath(r.dir))
		if err != nil {
			t.Fatal(err)
		}
		c.Write([]byte(`{"op":"` + op + `","query":"secret","folder":"/work/rootA"}` + "\n"))
		line, _ := bufio.NewReader(c).ReadString('\n')
		c.Close()
		if !strings.Contains(line, `"ok":false`) && strings.Contains(line, `"ok":true`) || !strings.Contains(line, "hello and status only") {
			t.Errorf("op %q answered: %s", op, line)
		}
	}
}

// A serve whose socket file was removed (its data folder is gone) exits instead of waiting for nobody.
func TestServeExitsWhenItsSocketIsGone(t *testing.T) {
	skipWindows(t)
	r, _ := serveIn(t, t.TempDir(), "v1.0.0", 0)
	if err := os.Remove(SocketPath(r.dir)); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-r.done:
		if err != nil {
			t.Fatalf("serve: %v", err)
		}
	case <-time.After(guard):
		t.Fatal("the serve outlived its socket")
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"v0.7.146", "v0.7.145", true}, {"v0.7.145", "v0.7.146", false}, {"v0.7.145", "v0.7.145", false},
		{"v0.8.0", "v0.7.999", true}, {"v1.0.0", "v0.9.9", true}, {"dev", "v0.7.1", false}, {"v0.7.2", "dev", false}, {"0.7.2", "v0.7.1", true},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
