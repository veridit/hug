package cli

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeDaemonEnv makes a copy of this test binary a jcode daemon in its own
// process (1n8qd7): it listens on $JCODE_RUNTIME_DIR/jcode.sock, as jcode's
// runtime_dir() puts it, and answers every notify_session with done
// ("live") or "not currently live" ("refuse"), writing what it took to
// $JCODE_RUNTIME_DIR/got.jsonl.
const fakeDaemonEnv = "HUG_TEST_FAKE_JCODE"

// serveFakeDaemon is the child's whole life; it never returns.
func serveFakeDaemon(mode string) {
	dir := os.Getenv("JCODE_RUNTIME_DIR")
	l, err := net.Listen("unix", filepath.Join(dir, "jcode.sock"))
	if err != nil {
		os.Exit(3)
	}
	for {
		c, err := l.Accept()
		if err != nil {
			os.Exit(0)
		}
		go func(c net.Conn) {
			defer c.Close()
			sc := bufio.NewScanner(c)
			sc.Buffer(make([]byte, 0, 64<<10), 16<<20)
			for sc.Scan() {
				var raw map[string]any
				json.Unmarshal(sc.Bytes(), &raw)
				id, _ := raw["id"].(float64)
				reply := func(v map[string]any) { b, _ := json.Marshal(v); c.Write(append(b, '\n')) }
				reply(map[string]any{"type": "ack", "id": id})
				if raw["type"] != "notify_session" {
					continue
				}
				sid, _ := raw["session_id"].(string)
				if mode != "live" {
					reply(map[string]any{"type": "error", "id": id, "message": "Session '" + sid + "' is not currently live"})
					continue
				}
				b, _ := json.Marshal(raw)
				f, _ := os.OpenFile(filepath.Join(dir, "got.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
				f.Write(append(b, '\n'))
				f.Close()
				reply(map[string]any{"type": "done", "id": id})
			}
		}(c)
	}
}

// ownDaemon is a fake jcode daemon in another process: its pid and socket.
type ownDaemon struct {
	pid  int
	dir  string
	sock string
}

// startOwnDaemon starts the child daemon for test name in mode. The socket
// is found only through the child's own environment, as 95335's TMPDIR
// socket was on Jørgen's machine: the parent's environment names none.
func startOwnDaemon(t *testing.T, test, mode string) ownDaemon {
	t.Helper()
	dir, err := os.MkdirTemp("", "jd")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	cmd := exec.Command(os.Args[0], "-test.run=^"+test+"$")
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if k != "JCODE_SOCKET" && k != "JCODE_RUNTIME_DIR" && k != "XDG_RUNTIME_DIR" && k != fakeDaemonEnv {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, fakeDaemonEnv+"="+mode, "JCODE_RUNTIME_DIR="+dir, "GOMAXPROCS=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	sock := filepath.Join(dir, "jcode.sock")
	for deadline := time.Now().Add(30 * time.Second); ; {
		if fi, err := os.Stat(sock); err == nil && fi.Mode()&os.ModeSocket != 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the child daemon made no socket at %s", sock)
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ownDaemon{pid: cmd.Process.Pid, dir: dir, sock: sock}
}

func (d ownDaemon) got(t *testing.T) []string {
	t.Helper()
	b, _ := os.ReadFile(filepath.Join(d.dir, "got.jsonl"))
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var raw map[string]any
		if json.Unmarshal([]byte(l), &raw) == nil {
			sid, _ := raw["session_id"].(string)
			out = append(out, sid)
		}
	}
	return out
}

// own marks pid as the daemon that owns sid in home, as jcode does
// (jcode-storage active_pids.rs register_active_pid).
func own(t *testing.T, home, sid string, pid int) {
	t.Helper()
	os.MkdirAll(filepath.Join(home, "active_pids"), 0o700)
	if err := os.WriteFile(filepath.Join(home, "active_pids", sid), []byte(strconv.Itoa(pid)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// noRuntimeEnv keeps the test process's own socket variables out of a.
func noRuntimeEnv(a *App) {
	for _, k := range []string{"JCODE_SOCKET", "JCODE_RUNTIME_DIR", "XDG_RUNTIME_DIR", "TMPDIR"} {
		a.Env[k] = ""
	}
}

func ownerTestOS(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("the owning daemon's socket is found on macOS and Linux only")
	}
}

// 1n8qd7 check 1: two daemons answer done for crab, the home runtime
// daemon (54786 on Jørgen's machine, tried first until now) and the one
// whose pid jcode recorded as the session's owner (95335). Only the owner
// counts: it gets the message, the other is not asked, and the receipt
// names the owner's pid and socket.
func TestOwnDaemonTakesDelivery(t *testing.T) {
	if mode := os.Getenv(fakeDaemonEnv); mode != "" {
		serveFakeDaemon(mode)
	}
	ownerTestOS(t)
	t.Parallel()
	owner := startOwnDaemon(t, "TestOwnDaemonTakesDelivery", "live")
	jc := newFakeJcode(t) // answers done for every live session
	crab := jc.session(t, "crab", 2000, true)
	own(t, jc.home, crab, owner.pid)
	a := app(t)
	noRuntimeEnv(a)
	a.JcodeHomes = []string{jc.at(t, a)}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	id := execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	r := execute(t, a, "request", id, "make it per board", "--as", "jhf")
	via := "jcode daemon " + strconv.Itoa(owner.pid) + " at " + owner.sock
	if want := "pending, delivered to crab (" + crab + ") through " + via; r["receipt"] != want {
		t.Fatalf("receipt:\n got %v\nwant %s", r["receipt"], want)
	}
	if got := owner.got(t); len(got) != 1 || got[0] != crab {
		t.Fatalf("the owning daemon took %q", got)
	}
	if msgs := jc.messages(); len(msgs) != 0 {
		t.Fatalf("a daemon that does not own crab's session was asked: %q", msgs)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " request 1 delivered to crab ("+crab+"): "+via+"\n") {
		t.Fatalf("History does not name the daemon:\n%s", f)
	}
	if _, out := runText(a, "requests", id); !strings.Contains(out, "  receipt: pending, delivered to crab\n") {
		t.Fatalf("requests:\n%s", out)
	}
}

// 1n8qd7 check 4: when the session's own daemon does not have it live, a
// done from another daemon is no delivery: the board says not delivered,
// with the reason naming the owner, and nothing waits in the inbox. An
// owner that is no longer running says so too.
func TestOwnDaemonRefusesNotDelivered(t *testing.T) {
	if mode := os.Getenv(fakeDaemonEnv); mode != "" {
		serveFakeDaemon(mode)
	}
	ownerTestOS(t)
	t.Parallel()
	owner := startOwnDaemon(t, "TestOwnDaemonRefusesNotDelivered", "refuse")
	jc := newFakeJcode(t)
	crab := jc.session(t, "crab", 2000, true)
	own(t, jc.home, crab, owner.pid)
	a := app(t)
	noRuntimeEnv(a)
	a.JcodeHomes = []string{jc.at(t, a)}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	id := execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	r := execute(t, a, "request", id, "make it per board", "--as", "jhf")
	reason := "crab's jcode session " + crab + " is not live in its jcode daemon " + strconv.Itoa(owner.pid) + " at " + owner.sock
	if r["receipt"] != "pending, not delivered: "+reason {
		t.Fatalf("receipt:\n got %v\nwant pending, not delivered: %s", r["receipt"], reason)
	}
	if msgs := jc.messages(); len(msgs) != 0 {
		t.Fatalf("a daemon that does not own crab's session was asked: %q", msgs)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " request 1 not delivered to crab: "+reason+"\n") {
		t.Fatalf("History:\n%s", f)
	}
	if _, out := runText(a, "requests", id); !strings.Contains(out, "  receipt: pending, not delivered: "+reason+"\n") {
		t.Fatalf("requests:\n%s", out)
	}
	if ents, _ := os.ReadDir(filepath.Join(jc.home, "hug-inbox", crab)); len(ents) != 0 {
		t.Fatalf("inbox of %s keeps %d items", crab, len(ents))
	}
	// The owner is gone: its pid is not running.
	dead := exec.Command(os.Args[0], "-test.run=^$")
	if err := dead.Run(); err != nil {
		t.Fatal(err)
	}
	own(t, jc.home, crab, dead.Process.Pid)
	r = execute(t, a, "request", id, "second", "--as", "jhf")
	reason = "crab's jcode session " + crab + " is owned by jcode daemon " + strconv.Itoa(dead.Process.Pid) + ", which is not running"
	if r["receipt"] != "pending, not delivered: "+reason {
		t.Fatalf("dead owner, receipt:\n got %v\nwant pending, not delivered: %s", r["receipt"], reason)
	}
	if msgs := jc.messages(); len(msgs) != 0 {
		t.Fatalf("a daemon that does not own crab's session was asked: %q", msgs)
	}
}

// 1n8qd7 check 1, last_pid: with no active_pids marker, the session
// file's last_pid names the owner (crab's: 95335).
func TestOwnDaemonFromLastPID(t *testing.T) {
	if mode := os.Getenv(fakeDaemonEnv); mode != "" {
		serveFakeDaemon(mode)
	}
	ownerTestOS(t)
	t.Parallel()
	owner := startOwnDaemon(t, "TestOwnDaemonFromLastPID", "live")
	jc := newFakeJcode(t)
	crab := jc.session(t, "crab", 2000, true)
	body := `{"id":"` + crab + `","messages":[],"short_name":"crab","status":"Active","last_pid":` + strconv.Itoa(owner.pid) + `}`
	if err := os.WriteFile(filepath.Join(jc.home, "sessions", crab+".json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	a := app(t)
	noRuntimeEnv(a)
	a.JcodeHomes = []string{jc.at(t, a)}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	id := execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	r := execute(t, a, "request", id, "make it per board", "--as", "jhf")
	if want := "pending, delivered to crab (" + crab + ") through jcode daemon " + strconv.Itoa(owner.pid) + " at " + owner.sock; r["receipt"] != want {
		t.Fatalf("receipt:\n got %v\nwant %s", r["receipt"], want)
	}
	if got, msgs := owner.got(t), jc.messages(); len(got) != 1 || len(msgs) != 0 {
		t.Fatalf("owner took %q, the other daemon %q", got, msgs)
	}
}
