package cli

import (
	"strings"
	"testing"
)

const preparedSteps = "Does the lint view show your board?\n  1. Close hug tui and open it again\n  2. Press l\n  3. Tick the check if it reads well"

// 8ae6df check 1: a check with a question written before the release is
// asked of the person with that text, not with the check's raw words.
func TestReleaseAsksThePersonWithThePreparedQuestion(t *testing.T) {
	t.Parallel()
	a, person, _ := releaseBoard(t)
	execute(t, a, "note", person, "question for check 3: "+preparedSteps, "--as", "crab")
	got := deduced(t, a)
	if !strings.Contains(strings.Join(got, "\n"), "asked jhf about check 3") {
		t.Fatalf("deduce report: %q", got)
	}
	tk := stateOf(t, a, person)
	what := tk.Fields["asked_what"]
	if tk.Stage != "asked" || tk.Fields["asked_for"] != "jhf" || !strings.Contains(what, "1. Close hug tui and open it again") || strings.Contains(what, "confirms on his board after release") {
		t.Fatalf("stage %q asked_for %q asked_what %q", tk.Stage, tk.Fields["asked_for"], what)
	}
}

// 8ae6df check 1: with no written question the coordinator is asked to write
// it; the person is never asked the raw text.
func TestReleaseWithoutAQuestionGoesToTheCoordinator(t *testing.T) {
	t.Parallel()
	a, person, _ := releaseBoard(t)
	deduced(t, a)
	tk := stateOf(t, a, person)
	what := tk.Fields["asked_what"]
	if tk.Stage != "asked" || tk.Fields["asked_for"] != "crab" {
		t.Fatalf("stage %q asked_for %q, want asked of crab\n%s", tk.Stage, tk.Fields["asked_for"], taskFile(t, a, person))
	}
	for _, want := range []string{"check 3", "jhf", "hug task ask " + person + " --to jhf --check 3"} {
		if !strings.Contains(what, want) {
			t.Errorf("the coordinator's question misses %q:\n%s", want, what)
		}
	}
}

// 8ae6df check 2: nothing is asked while the installed hug is older than the
// release; the first pass of the release's version asks, once.
func TestNothingIsAskedBeforeTheReleaseIsInstalled(t *testing.T) {
	t.Parallel()
	a, person, _ := releaseBoard(t)
	execute(t, a, "note", person, "question for check 3: "+preparedSteps, "--as", "crab")
	a.Version = "v0.1.0"
	deduced(t, a)
	if tk := stateOf(t, a, person); tk.Stage == "asked" {
		t.Fatalf("asked with hug v0.1.0 installed and v0.1.1 released\n%s", taskFile(t, a, person))
	}
	a.Version = "v0.1.1"
	got := deduced(t, a)
	if tk := stateOf(t, a, person); tk.Stage != "asked" || tk.Fields["asked_for"] != "jhf" {
		t.Fatalf("not asked once v0.1.1 is installed: stage %q (deduce %q)\n%s", tk.Stage, got, taskFile(t, a, person))
	}
	// Withdrawn, it is not asked again by the next pass.
	execute(t, a, "resume", person)
	deduced(t, a)
	if tk := stateOf(t, a, person); tk.Stage == "asked" {
		t.Fatalf("asked again after it was withdrawn\n%s", taskFile(t, a, person))
	}
}

// 8ae6df: a check marked for an agent is that agent's own work, never a
// question to a person or to the agent.
func TestCheckMarkedForAnAgentIsNeverAsked(t *testing.T) {
	t.Parallel()
	a, _, _ := releaseBoard(t)
	id := execute(t, a, "new", "Race", "--goal", "g", "--purpose", "p", "--principle", "q",
		"--accept", "built", "--accept", "@crab: Go's race detector passes")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "wolf", "--model", "m")
	execute(t, a, "check", id, "1")
	git(t, a.Cwd, "commit", "--allow-empty", "-m", "More ("+id+")")
	git(t, a.Cwd, "tag", "v0.1.2")
	deduced(t, a)
	tk := stateOf(t, a, id)
	if tk.Stage == "asked" {
		t.Fatalf("asked a check marked for an agent\n%s", taskFile(t, a, id))
	}
}
