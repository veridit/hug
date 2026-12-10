//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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
	sh.Env = append(os.Environ(), "HUG="+bin, "PIDFILE="+pidFile, "HOME="+home, "HUG_HOME="+filepath.Join(dir, "store"), "JCODE_HOME=", "HUG_NO_EMBED=1", "HUG_SYNC=off")
	sh.Dir = dir
	start := time.Now()
	if out, err := sh.CombinedOutput(); err != nil {
		t.Fatalf("the app: %v %s", err, out)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("precondition: the app should end at once, took %v", d)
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
	deadline := time.Now().Add(30 * time.Second)
	for alive() && time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	if alive() {
		ppid, _ := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(pid)).Output()
		t.Fatalf("hug mcp %d still runs 30 s after its app ended (its parent now %s)", pid, strings.TrimSpace(string(ppid)))
	}
}

// zombie reports a process that has exited but is not reaped yet.
func zombie(pid int) bool {
	st, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(st)), "Z")
}
