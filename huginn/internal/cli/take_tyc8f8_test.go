package cli

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// tyc8f8 check 1: a take refused by a condition names the command that ends
// the wait, and the command works.
func TestTakeHeldByAConditionNamesTheDepRemoveLine(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := execute(t, a, "new", "Held", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "dep", id, "--add", "when ci run 50608783763 finished")
	code, out := runText(a, "take", id, "--model", "m")
	want := "fix: hug task dep " + id + " --remove 'when ci run 50608783763 finished'"
	if code == 0 || !strings.Contains(out, want) {
		t.Fatalf("take (exit %d) lacks %q:\n%s", code, want, out)
	}
	execute(t, a, "dep", id, "--remove", "when ci run 50608783763 finished")
	if code, out := runText(a, "take", id, "--model", "m"); code != 0 {
		t.Fatalf("take after the line (exit %d):\n%s", code, out)
	}
}

// crab's AMEND: the remove line comes first only for a lone condition hug
// cannot read; a condition it read and found not met keeps 'hug task show'.
func TestTakeHeldByAReadConditionKeepsShowAsItsFix(t *testing.T) {
	t.Cleanup(func() { task.SetWorld(nil) }) // the seam the guard counts (v7yz67)
	// Not parallel until v7yz67 is fixed: the state waits are read against is
	// one variable for the process, and another parallel test sets it to its own
	// folder (CI run 53095006772, ubuntu).
	for _, c := range []struct{ name, dep string }{
		{"a date in the future", "when date 2099-01-01"},
		{"a load above the bar", "when load below 0.00001"},
		{"an open branch", "when branch tyc8f8-open merged"},
	} {
		a := boardApp(t)
		if strings.Contains(c.dep, "branch") {
			// a branch that exists and is not merged: read, not met
			lgit(t, a.Cwd, "checkout", "-q", "-b", "tyc8f8-open")
			lgit(t, a.Cwd, "-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "work")
			lgit(t, a.Cwd, "checkout", "-q", "-")
		}
		id := execute(t, a, "new", "Held", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
		execute(t, a, "dep", id, "--add", c.dep)
		code, out := runText(a, "take", id, "--model", "m")
		if code == 0 || !strings.Contains(out, "fix: hug task show "+id+"\n") || strings.Contains(out, "--remove") {
			t.Errorf("%s (exit %d): want 'fix: hug task show' and no --remove line:\n%s", c.name, code, out)
		}
	}
}

func TestTakeHeldByADatePlusAnUnknownRunGivesShow(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := execute(t, a, "new", "Held", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "dep", id, "--add", "when date 2099-01-01")
	execute(t, a, "dep", id, "--add", "when ci run 50608783763 finished")
	code, out := runText(a, "take", id, "--model", "m")
	if code == 0 || !strings.Contains(out, "fix: hug task show "+id+"\n") || strings.Contains(out, "--remove") {
		t.Fatalf("take (exit %d): want show only:\n%s", code, out)
	}
}

func TestTakeHeldByAnUnknownRunSaysWhatToLookAtFirst(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := execute(t, a, "new", "Held", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "dep", id, "--add", "when ci run 50608783763 finished")
	_, out := runText(a, "take", id, "--model", "m")
	if !strings.Contains(out, "if CI run 50608783763 has finished (gh run view 50608783763)") {
		t.Fatalf("the problem does not say to look at the run first:\n%s", out)
	}
}

// An open branch the clone has is READ, on every OS: show says it is not
// merged (never "unknown: no branch ... in this clone", as on Windows, run
// 51931017819).
func TestAnOpenBranchTheCloneHasIsReadNotUnknown(t *testing.T) {
	t.Cleanup(func() { task.SetWorld(nil) }) // the seam the guard counts (v7yz67)
	// Not parallel until v7yz67 is fixed: the state waits are read against is
	// one variable for the process, and another parallel test sets it to its own
	// folder (CI run 53095006772, ubuntu).
	a := boardApp(t)
	lgit(t, a.Cwd, "checkout", "-q", "-b", "tyc8f8-open")
	lgit(t, a.Cwd, "-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "work")
	lgit(t, a.Cwd, "checkout", "-q", "-")
	id := execute(t, a, "new", "Held", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "dep", id, "--add", "when branch tyc8f8-open merged")
	_, out := runText(a, "take", id, "--model", "m") // the take reads it as show does (Windows run 51931017819 saw it unknown)
	if !strings.Contains(out, "branch tyc8f8-open is not merged into") {
		t.Fatalf("the open branch was not read:\n%s\ngit branch -a: %s\nrev-parse: %s\ncwd %s", out,
			lgit(t, a.Cwd, "branch", "-a", "-vv"), lgit(t, a.Cwd, "rev-parse", "--verify", "--quiet", "refs/heads/tyc8f8-open^{commit}"), a.Cwd)
	}
}
