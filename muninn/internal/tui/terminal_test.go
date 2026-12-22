package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/internal/cpuidle"
	"github.com/veridit/hug/internal/tmuxtest"
)

// TestTerminalGoldens drives the real binary, not Model.View or a mock terminal.
// Plain capture-pane output is stable across colour profiles. Both colour modes
// are exercised separately so NO_COLOR cannot accidentally change the layout.
func TestTerminalGoldens(t *testing.T) {
	if testing.Short() {
		t.Skip("real terminal golden workflow requires a binary build")
	}
	for _, tool := range []string{"tmux", "python3", "nice"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " unavailable")
		}
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "muninn")
	// A tmux server left by a run that died ends here (wacc33).
	if reaped, err := tmuxtest.Reap(); err != nil {
		t.Logf("tmux orphan sweep: %v", err)
	} else if len(reaped) > 0 {
		t.Logf("tmux orphan sweep: SIGTERM to %v", reaped)
	}
	// Wait for a free CPU before the nested build, at most 3 minutes, then
	// run anyway: this is the only real-terminal check, so it never skips
	// (r141ny).
	cpuidle.Wait(3*time.Minute, cpuidle.Read, time.Sleep, t.Logf)
	build := exec.Command("nice", "-n", "19", "go", "build", "-o", binary, "./cmd/muninn")
	build.Dir = root
	build.Env = append(os.Environ(), "GOMAXPROCS=2", "GOFLAGS=-p=2")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	run := exec.Command("nice", "-n", "19", "python3", filepath.Join(root, "scripts", "tui-pty.py"), binary)
	run.Dir = root
	run.Env = append(os.Environ(), "GOMAXPROCS=2", "GOFLAGS=-p=2")
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("real-terminal golden workflow: %v\n%s", err, out)
	}
	t.Log(string(out))
}
