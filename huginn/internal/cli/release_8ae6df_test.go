package cli

import (
	"os"
	"path/filepath"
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
	if strings.Contains(what, "--after-release") {
		t.Errorf("the task is shipped: the plain ask is the command:\n%s", what)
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
	hugModule(t, a, "github.com/veridit/hug")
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

// hugModule writes the go.mod of the project the board belongs to.
func hugModule(t *testing.T, a *App, module string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(a.Cwd, "go.mod"), []byte("module "+module+"\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// 8ae6df, crab's review 1: the gate counts only where the released project is
// hug itself. Another project's v9999 tag is asked at once, whatever hug is
// installed.
func TestOtherProjectsAreAskedAtTheirTag(t *testing.T) {
	t.Parallel()
	a, person, _ := releaseBoard(t)
	execute(t, a, "note", person, "question for check 3: "+preparedSteps, "--as", "crab")
	hugModule(t, a, "example.com/seid")
	a.Version = "v0.0.1" // older than the tag v0.1.1 of the other project
	deduced(t, a)
	if tk := stateOf(t, a, person); tk.Stage != "asked" || tk.Fields["asked_for"] != "jhf" {
		t.Fatalf("a board of another module waited for hug's version: stage %q\n%s", tk.Stage, taskFile(t, a, person))
	}
}

// 8ae6df, crab's review 2: hug task ask ID --to NAME --check N
// --after-release "TEXT" writes the question for the release, goes through
// ask's checks, moves no stage, and a second one replaces the first.
func TestAskAfterReleaseWritesTheQuestionForTheRelease(t *testing.T) {
	t.Parallel()
	a, person, _ := releaseBoard(t)
	tk0 := stateOf(t, a, person)
	code, out := runText(a, "ask", person, "--to", "jhf", "--check", "3", "--after-release", "Old question?\n  1. one", "--as", "crab")
	if code != 0 || !strings.Contains(out, "asked after the release that ships it") {
		t.Fatalf("first: exit %d\n%s", code, out)
	}
	code, out = runText(a, "ask", person, "--to", "jhf", "--check", "3", "--after-release", preparedSteps, "--as", "crab")
	if code != 0 {
		t.Fatalf("second: exit %d\n%s", code, out)
	}
	if tk := stateOf(t, a, person); tk.Stage != tk0.Stage || tk.State != tk0.State {
		t.Fatalf("a stage moved: %s/%s -> %s/%s", tk0.State, tk0.Stage, tk.State, tk.Stage)
	}
	if n := strings.Count(notesOf(t, a, person), "question for check 3 to jhf:"); n != 1 {
		t.Fatalf("%d written questions for check 3, want the second alone:\n%s", n, notesOf(t, a, person))
	}
	deduced(t, a)
	what := stateOf(t, a, person).Fields["asked_what"]
	if !strings.Contains(what, "Close hug tui and open it again") || strings.Contains(what, "Old question") {
		t.Fatalf("the release asked %q", what)
	}
}

func TestAskAfterReleaseIsCheckedLikeAsk(t *testing.T) {
	t.Parallel()
	a, person, _ := releaseBoard(t)
	for name, c := range map[string]struct {
		args []string
		say  string
	}{
		"two questions": {say: "2 questions in one ask", args: []string{"ask", person, "--to", "jhf", "--check", "3", "--after-release", "Decide these\n\n1. Shall I ship it?\n2. Shall I wait?", "--as", "crab"}},
		"no check":      {say: "--check", args: []string{"ask", person, "--to", "jhf", "--after-release", "Does it work?", "--as", "crab"}},
		"no one":        {say: "--to", args: []string{"ask", person, "--check", "3", "--after-release", "Does it work?", "--as", "crab"}},
	} {
		if code, out := runText(a, c.args...); code == 0 || !strings.Contains(out, "fix:") || !strings.Contains(out, c.say) {
			t.Errorf("%s: exit %d, want a refusal with a fix:\n%s", name, code, out)
		}
	}
	if n := strings.Count(notesOf(t, a, person), "question for check"); n != 0 {
		t.Fatalf("a refused ask wrote %d questions", n)
	}
}

func TestAskAfterReleaseIsInHelp(t *testing.T) {
	t.Parallel()
	if h := commandHelp("ask"); !strings.Contains(h, "--after-release") {
		t.Errorf("hug task ask help does not name --after-release")
	}
}
