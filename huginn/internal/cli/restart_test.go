package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/huginn/piginbox"
)

// snn616 review M1 (finch): hug itself leaves the restart marker, when
// hug task done succeeds, never an extension that reads a bash exit status
// (a done piped into tail exits 0 even when hug refused it).
func TestDoneLeavesTheRestartMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	marker := filepath.Join(t.TempDir(), "restart", "tester.json")
	a.Env[piginbox.RestartEnv] = marker
	execute(t, a, "init")
	id := newTicket(t, a, "Marked")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")

	// A done hug refuses (a check is open) leaves nothing.
	if _, e := a.Execute(context.Background(), []string{"done", id}); e == nil {
		t.Fatal("done went through with an open check")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a refused done left the restart marker")
	}
	// A done that succeeds leaves it, with the member and the task.
	execute(t, a, "check", id, "1")
	execute(t, a, "done", id)
	r, ok := piginbox.TakeRestart(marker)
	if !ok || r.Task != id || r.Member != "tester" {
		t.Fatalf("marker after a successful done: %+v %v, want member tester, task %s", r, ok, id)
	}
}

// Only under hug team run (HUG_TEAM_RESTART set) and only for a team member
// (HUG_USER): any other session's done leaves nothing.
func TestDoneWithoutRunLeavesNoMarker(t *testing.T) {
	t.Parallel()
	for name, env := range map[string]map[string]string{
		"no HUG_TEAM_RESTART": {},
		"no HUG_USER":         {"HUG_USER": "", "marker": "yes"},
	} {
		a := app(t)
		marker := filepath.Join(t.TempDir(), "m.json")
		if env["marker"] != "" {
			a.Env[piginbox.RestartEnv] = marker
			a.Env["HUG_USER"] = ""
		}
		execute(t, a, "init")
		id := newTicket(t, a, "Plain")
		execute(t, a, "take", id, "--as", "x", "--model", "m")
		execute(t, a, "check", id, "1")
		execute(t, a, "done", id)
		if _, err := os.Stat(marker); err == nil {
			t.Errorf("%s: a marker was left", name)
		}
	}
}

// A done of a task that is already done is not a task finished now.
func TestRepeatedDoneLeavesNoMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	marker := filepath.Join(t.TempDir(), "m.json")
	execute(t, a, "init")
	id := newTicket(t, a, "Twice")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "check", id, "1")
	execute(t, a, "done", id)
	a.Env[piginbox.RestartEnv] = marker
	execute(t, a, "done", id)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a repeated done left the marker")
	}
}
