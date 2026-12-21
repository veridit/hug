package cli

import (
	"strings"
	"testing"
)

// p40av1: cat could not take hd74ct because 2xz3cp was still doing with only
// jhf's after-release check open. A dependency landed on main and open only
// on a person's check is met: take and next accept the waiter and show
// prints the dependency as met but open, never hidden.
func TestTakeDependencyWaitingOnlyOnPerson(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	dep := execute(t, a, "new", "Landed work", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "own check", "--accept", "@jhf: confirm after release")["task"].(Reply)["id"].(string)
	other := &App{Cwd: a.Cwd, In: a.In, Out: a.Out, Err: a.Err, Env: map[string]string{}, Sync: a.Sync}
	for k, v := range a.Env {
		other.Env[k] = v
	}
	other.Env["HUG_USER"] = "orangutan"
	execute(t, other, "take", dep, "--model", "test-model")
	execute(t, other, "check", dep, "1")
	id := execute(t, a, "new", "Follow-up", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C", "--dep", dep)["task"].(Reply)["id"].(string)

	// Not landed: still blocked.
	if code, out := runText(a, "take", id, "--model", "test-model"); code != 3 {
		t.Fatalf("not landed: exit %d, want 3:\n%s", code, out)
	}
	execute(t, other, "note", dep, "landed abc1234 on main 2026-12-01: the work")

	if code, out := runText(a, "next"); code != 0 || !strings.Contains(out, id) {
		t.Errorf("next: exit %d, want %s offered:\n%s", code, id, out)
	}
	code, out := runText(a, "show", id)
	if code != 0 || !strings.Contains(out, "[doing, waits on jhf]") {
		t.Errorf("show: exit %d, want [doing, waits on jhf]:\n%s", code, out)
	}
	if code, out := runText(a, "take", id, "--model", "test-model"); code != 0 {
		t.Errorf("take: exit %d, want 0:\n%s", code, out)
	}
}
