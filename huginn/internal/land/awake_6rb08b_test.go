package land

import (
	"os/exec"
	"strings"
	"testing"
)

// 6rb08b rule 4: the assertion is caffeinate -i -s -w PID (xq5eyn: -s too) on macOS only, and
// it is gone when the land returns.
func TestAwakeCommandIsCaffeinateOnDarwinOnly(t *testing.T) {
	cmd := awakeCommand("darwin", 4242)
	if cmd == nil || strings.Join(cmd.Args, " ") != "caffeinate -i -s -w 4242" {
		t.Fatalf("darwin: %v, want caffeinate -i -s -w 4242", cmd)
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
	if started.ProcessState != nil {
		t.Fatal("the process had ended while the land runs")
	}
	release()
	// Wait has reaped it: it ended by the release, not by itself (it sleeps an hour).
	if started.ProcessState == nil || started.ProcessState.Success() {
		t.Fatalf("after release the process state is %v, want a killed process", started.ProcessState)
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "holding the machine awake") {
		t.Fatalf("lines %q", lines)
	}
}
