package land

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// 6rb08b rule 4: the assertion is caffeinate -i -w PID on macOS only, and
// it is gone when the land returns.
func TestAwakeCommandIsCaffeinateOnDarwinOnly(t *testing.T) {
	cmd := awakeCommand("darwin", 4242)
	if cmd == nil || strings.Join(cmd.Args, " ") != "caffeinate -i -w 4242" {
		t.Fatalf("darwin: %v, want caffeinate -i -w 4242", cmd)
	}
	for _, goos := range []string{"linux", "windows", "freebsd"} {
		if awakeCommand(goos, 4242) != nil {
			t.Errorf("%s holds an assertion", goos)
		}
	}
}

func TestHoldAwakeReleaseEndsTheProcess(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("no sleep binary")
	}
	var started *exec.Cmd
	was := awakeCommand
	defer func() { awakeCommand = was }()
	awakeCommand = func(goos string, pid int) *exec.Cmd {
		started = exec.Command("sleep", "3600")
		return started
	}
	var lines []string
	e := Env{OS: "darwin", Pid: 7, Out: func(l string) { lines = append(lines, l) }}
	release := e.holdAwake()
	if started == nil || started.Process == nil {
		t.Fatal("no process started")
	}
	pid := started.Process.Pid
	if err := syscall.Kill(pid, 0); err != nil {
		t.Fatalf("the process is not alive while the land runs: %v", err)
	}
	release()
	if err := syscall.Kill(pid, 0); err == nil {
		t.Fatalf("process %s still alive after release", strconv.Itoa(pid))
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "holding the machine awake") {
		t.Fatalf("lines %q", lines)
	}
}
