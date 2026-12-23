package cli

import (
	"strings"
	"testing"
)

func dupTask(t *testing.T) (*App, string) {
	t.Helper()
	a := app(t)
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	id := execute(t, a, "new", "Rows", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one", "--accept", "two")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "nautilus", "--model", "m")
	return a, id
}

// fk62dv check 1: hug task ask ID --check N while question K on N is open
// exits 2 with "question K already asks check N" and a fix: line that runs;
// the file is untouched.
func TestAskSecondOpenQuestionOnCheckRefused(t *testing.T) {
	t.Parallel()
	a, id := dupTask(t)
	execute(t, a, "ask", id, "--to", "jhf", "--check", "1", "Is one right?", "--as", "nautilus")
	before := taskFile(t, a, id)
	code, out := runText(a, "ask", id, "--to", "jhf", "--check", "1", "Is one really right?", "--as", "crab")
	if code != 2 || !strings.Contains(out, "question 1 already asks check 1 (to jhf, since ") {
		t.Fatalf("exit %d, want 2 and question 1 already asks check 1:\n%s", code, out)
	}
	if want := "fix: hug task ask " + id + " --withdraw 1\n"; !strings.HasSuffix(out, want) {
		t.Fatalf("want it to end %q:\n%s", want, out)
	}
	if after := taskFile(t, a, id); after != before {
		t.Fatalf("a refused ask wrote the task:\n%s", after)
	}
	// The fix works, and the check can be asked again.
	if code, out = runText(a, "ask", id, "--withdraw", "1", "--as", "crab"); code != 0 {
		t.Fatalf("the fix failed: exit %d\n%s", code, out)
	}
	if code, out = runText(a, "ask", id, "--to", "jhf", "--check", "1", "Is one really right?", "--as", "crab"); code != 0 {
		t.Fatalf("ask again after the withdraw: exit %d\n%s", code, out)
	}
}

// fk62dv check 2: the asker withdraws its open question; the person's
// ASKED no longer lists it, show marks it withdrawn with who and why, and a
// stranger is refused.
func TestAskWithdrawLeavesPersonsList(t *testing.T) {
	t.Parallel()
	a, id := dupTask(t)
	execute(t, a, "ask", id, "--to", "jhf", "--check", "1", "Is one right?", "--as", "nautilus")
	if _, out := runText(a, "ls", "--asked", "--to", "jhf"); !strings.Contains(out, id) {
		t.Fatalf("the open question is not in jhf's ASKED, so the test shows nothing:\n%s", out)
	}
	before := taskFile(t, a, id)
	code, out := runText(a, "ask", id, "--withdraw", "1", "--as", "piglet")
	if want := "fix: hug msg send nautilus \"withdraw question 1 on " + id + "\"\n"; !strings.HasSuffix(out, want) || strings.Contains(out, "--as") {
		t.Fatalf("want the fix to end %q and carry no --as:\n%s", want, out)
	}
	if code != 2 || !strings.Contains(out, "was asked by nautilus") || taskFile(t, a, id) != before {
		t.Fatalf("a stranger: exit %d, task changed %v\n%s", code, taskFile(t, a, id) != before, out)
	}
	if code, out = runText(a, "ask", id, "--withdraw", "1", "--reason", "wrong check", "--as", "nautilus"); code != 0 {
		t.Fatalf("withdraw: exit %d\n%s", code, out)
	}
	if _, out = runText(a, "ls", "--asked", "--to", "jhf"); strings.Contains(out, id) {
		t.Fatalf("a withdrawn question is still in jhf's ASKED:\n%s", out)
	}
	if _, out = runText(a, "show", id); !strings.Contains(out, "withdrawn by nautilus: wrong check") || !strings.Contains(out, "doing/active") && !strings.Contains(out, "stage: active") {
		t.Fatalf("show lacks who and why, or the stage is not active:\n%s", out)
	}
	if code, out = runText(a, "ask", id, "--withdraw", "1", "--as", "nautilus"); code != 2 || !strings.Contains(out, "already withdrawn") {
		t.Fatalf("withdraw twice: exit %d\n%s", code, out)
	}
	if code, out = runText(a, "ask", id, "--withdraw", "x", "--as", "nautilus"); code != 2 || !strings.Contains(out, "fix: ") {
		t.Fatalf("withdraw x: exit %d\n%s", code, out)
	}
}

// fk62dv: deduce's after-release ask meets the same rule and says nothing:
// no error, no second question on check 3, and the hand-made question stays.
func TestDeduceAfterReleaseMeetsOpenQuestionSilently(t *testing.T) {
	t.Parallel()
	a, person, _ := releaseBoard(t)
	// The coordinator asked check 3 by hand before deduce saw the release.
	execute(t, a, "ask", person, "--to", "jhf", "--check", "3", "Does the colour read well on your board?", "--as", "crab")
	got := deduced(t, a)
	if strings.Contains(strings.Join(got, "\n"), "error") {
		t.Fatalf("deduce said something about the open question: %q", got)
	}
	tk := stateOf(t, a, person)
	open := 0
	for _, q := range tk.Questions {
		if q.Open() {
			open++
		}
	}
	if open != 1 || len(tk.Questions) != 1 {
		t.Fatalf("want 1 question, 1 open, got %d, %d open\n%s", len(tk.Questions), open, taskFile(t, a, person))
	}
}
