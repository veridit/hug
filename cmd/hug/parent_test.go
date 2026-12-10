//go:build !windows

package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// a9tgz1: a hug mcp ends when the app that started it is gone, as at the end
// of its input, also when another process of that app still holds its stdin
// pipe open (no EOF comes then: before, such a hug mcp lived on under
// launchd until that process ended). Here the app is a shell that starts
// 'sleep 300 | hug mcp', runs 2 s and exits: sleep keeps the pipe open.
func TestMCPEndsWhenItsAppIsGone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the app is a POSIX shell pipeline")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "hug")
	buildHug(t, bin, "test")
	home := filepath.Join(dir, "home")
	os.MkdirAll(home, 0o700)
	pidFile := filepath.Join(dir, "pid")
	sh := exec.Command("sh", "-c", `sleep 300 </dev/null 2>/dev/null | "$HUG" mcp >/dev/null 2>&1 & echo $! > "$PIDFILE"; sleep 2; exit 0`)
	sh.Env = append(os.Environ(), "HUG="+bin, "PIDFILE="+pidFile, "HOME="+home, "HUG_HOME="+filepath.Join(dir, "store"), "JCODE_HOME=", "HUG_NO_EMBED=1", "HUG_SYNC=off", "HUG_MCP_TEST_PING_WAIT=2s")
	sh.Dir = dir
	if out, err := sh.CombinedOutput(); err != nil {
		t.Fatalf("the app: %v %s", err, out)
	}
	out, _ := os.ReadFile(pidFile)
	pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatalf("hug mcp pid: %q", out)
	}
	t.Cleanup(func() {
		syscall.Kill(pid, syscall.SIGKILL)
		exec.Command("pkill", "-f", "^sleep 300$").Run()
	})
	alive := func() bool { return syscall.Kill(pid, 0) == nil && !zombie(pid) }
	// Nobody answers the ping here: the watch (5 s), the ping's window (2 s
	// here, HUG_MCP_TEST_PING_WAIT), the drain and the close's bound.
	deadline := time.Now().Add(60 * time.Second)
	for alive() && time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	if alive() {
		ppid, _ := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(pid)).Output()
		t.Fatalf("hug mcp %d still runs 60 s after its app ended (its parent now %s)", pid, strings.TrimSpace(string(ppid)))
	}
}

// zombie reports a process that has exited but is not reaped yet.
func zombie(pid int) bool {
	st, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(st)), "Z")
}

// mcpBehindStarter starts hug mcp from a shell (the starter) that hands it
// this test's pipes and ends after 1 s: the test is then a client that
// holds hug mcp's pipes while the process that started it is gone.
func mcpBehindStarter(t *testing.T) (pid int, in io.WriteCloser, out *bufio.Reader) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "hug")
	buildHug(t, bin, "test")
	home := filepath.Join(dir, "home")
	os.MkdirAll(home, 0o700)
	pidFile := filepath.Join(dir, "pid")
	sh := exec.Command("sh", "-c", `exec 3<&0; "$HUG" mcp <&3 2>/dev/null & echo $! > "$PIDFILE"; sleep 1; exit 0`)
	sh.Env = append(os.Environ(), "HUG="+bin, "PIDFILE="+pidFile, "HOME="+home, "HUG_HOME="+filepath.Join(dir, "store"), "JCODE_HOME=", "HUG_NO_EMBED=1", "HUG_SYNC=off", "HUG_MCP_TEST_PING_WAIT=2s")
	sh.Dir = dir
	// Pipes this test owns (exec's StdinPipe and StdoutPipe close when the
	// starter is waited for): their other ends go to the starter and on to
	// hug mcp.
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	sh.Stdin, sh.Stdout = inR, outW
	if err := sh.Start(); err != nil {
		t.Fatal(err)
	}
	inR.Close()
	outW.Close()
	if err := sh.Wait(); err != nil { // the starter ends; the pipes stay with this test
		t.Fatalf("the starter: %v", err)
	}
	in = inW
	stdout := outR
	t.Cleanup(func() { outR.Close() })
	b, _ := os.ReadFile(pidFile)
	if pid, err = strconv.Atoi(strings.TrimSpace(string(b))); err != nil {
		t.Fatalf("hug mcp pid: %q", b)
	}
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL); in.Close() })
	return pid, in, bufio.NewReader(stdout)
}

func alivePID(pid int) bool { return syscall.Kill(pid, 0) == nil && !zombie(pid) }

// crab 10:49 (finch's e5): the process that started hug mcp ends, but the
// client holding its pipes is alive and answers hug mcp's ping: hug mcp
// serves on.
func TestMCPServesOnWhenItsClientAnswers(t *testing.T) {
	pid, in, out := mcpBehindStarter(t)
	var mu sync.Mutex
	got := map[string]bool{}
	go func() { // a client: answers pings, records the answers it gets
		for {
			line, err := out.ReadBytes('\n')
			if err != nil {
				return
			}
			var m struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			if json.Unmarshal(line, &m) != nil {
				continue
			}
			if m.Method == "ping" && len(m.ID) > 0 {
				mu.Lock()
				in.Write([]byte(`{"jsonrpc":"2.0","id":` + string(m.ID) + `,"result":{}}` + "\n"))
				mu.Unlock()
			} else if m.Method == "" {
				mu.Lock()
				got[string(m.ID)] = true
				mu.Unlock()
			}
		}
	}()
	send := func(s string) {
		mu.Lock()
		defer mu.Unlock()
		if _, err := in.Write([]byte(s + "\n")); err != nil {
			t.Fatalf("write to hug mcp: %v", err)
		}
	}
	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`)
	send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	time.Sleep(15 * time.Second) // past the watch's 5 s and its ping
	if !alivePID(pid) {
		t.Fatal("hug mcp ended though its client answers it")
	}
	send(`{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		ok := got["2"]
		mu.Unlock()
		if ok {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("hug mcp did not answer its live client after the starter ended")
}

// crab 10:49 (finch's e6): the app is gone, another process holds hug mcp's
// pipes and reads nothing, and the answers in flight do not fit the pipe:
// hug mcp still ends, through its close, within a short bound.
func TestMCPEndsWhenNobodyReadsItsAnswers(t *testing.T) {
	pid, in, _ := mcpBehindStarter(t)
	in.Write([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}` + "\n"))
	in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"))
	for i := 2; i < 12; i++ { // each answer tens of KB; nobody reads
		in.Write([]byte(`{"jsonrpc":"2.0","id":` + strconv.Itoa(i) + `,"method":"tools/list","params":{}}` + "\n"))
	}
	// The watch (5 s), the ping's window (2 s here), the drain (5 s) and
	// the close's bound (5 s).
	deadline := time.Now().Add(60 * time.Second)
	for alivePID(pid) && time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	if alivePID(pid) {
		t.Fatal("hug mcp still runs 60 s after its app ended, its answers unread")
	}
}
