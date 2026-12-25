package cli

import (
	"strings"
	"testing"
)

func more5(t *testing.T, a *App, one, name string) {
	root := strings.TrimSpace(git(t, a.Cwd, "rev-parse", "--show-toplevel"))
	pigSession(t, a.PigAgentDirs[0], root, name, "wren", "claude-opus-5-5",
		step(1, `hug task note `+one+` "more"`), step(40, ""))
}

// F1: the holder, not yet stopped, edits revised_budget: true into the file; later the spend passes 1.5x the estimate.
func TestFinch5EditRevisedBudget(t *testing.T) {
	t.Parallel()
	for _, edit := range []bool{false, true} {
		a, one, _ := costBoard(t)
		a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
		f3(t, a, "take", one, "--estimate", "80", "--model", "m")
		e := -1
		if edit {
			useEditor(t, a, "id: "+one, "revised_budget: true\nid: "+one)
			e = f3(t, a, "edit", one)
		}
		more5(t, a, one, "s-more")
		est3(t, a, one)
		c := f3(t, a, "check", one, "1", "evidence here")
		t.Logf("edit=%v: edit code %d, check code %d", edit, e, c)
		if edit && e == 0 && c == 0 {
			t.Errorf("holder wrote revised_budget: true by edit and is not stopped over 1.5x its estimate")
		}
	}
}

// F2: the holder's edit leaves a file that does not parse.
func TestFinch5EditUnparsable(t *testing.T) {
	t.Parallel()
	for _, to := range []string{"id ", "---\nid: ", "id: zzzzzz\nid: "} {
		a, one, _ := costBoard(t)
		a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
		f3(t, a, "take", one, "--estimate", "80", "--budget", "100", "--model", "m")
		useEditor(t, a, "id: ", to)
		e := f3(t, a, "edit", one)
		more5(t, a, one, "s-more")
		_, out := runText(a, "show", one)
		t.Logf("to=%q edit %d; show: %.200s", to, e, out)
		c := f3(t, a, "check", one, "1", "evidence here")
		d := f3(t, a, "done", one, "--reflect", "nothing")
		_, ls := runText(a, "ls", "--all")
		t.Logf("ls: %.300s", ls)
		if e == 0 && (c == 0 || d == 0) {
			t.Errorf("to=%q: edit passed and the holder is not stopped at $135 of $100: check %d done %d", to, c, d)
		}
	}
}

// F3: a person once held it; a verified agent holds it now and is over. What is the person refused?
func TestFinch5PersonPastHolder(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	a.Env["HUG_USER"] = "pers"
	f3(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "human")
	f3(t, a, "set", one, "--state", "todo")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--model", "m")
	f3(t, a, "check", two, "1", "agent on other work")
	a.Agents = nil
	a.Env["HUG_USER"] = "pers"
	est3(t, a, one)
	f3(t, a, "check", two, "1", "evidence here")
	f3(t, a, "check", one, "1", "evidence here")
	f3(t, a, "review", one, "--by", "pers")
	f3(t, a, "set", one, "--budget", "200")
}

// F4: past holder, the task now someone else's: the commands naming it.
func TestFinch5PastHolderOnTheTask(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "m")
	f3(t, a, "set", one, "--state", "todo")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "other"}}
	f3(t, a, "take", one, "--model", "m")
	o2 := f3(t, a, "check", two, "1", "other on other work")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	c := f3(t, a, "check", one, "1", "x")
	s := f3(t, a, "set", one, "--state", "todo")
	b := f3(t, a, "set", one, "--budget", "500")
	n := f3(t, a, "next")
	tk := f3(t, a, "take", two, "--model", "m")
	if o2 == 0 || c == 0 || b == 0 || n != 0 || tk != 0 {
		t.Errorf("other on two %d (want refused); tester: check one %d, budget %d (want refused), next %d take two %d (want 0); set todo on other's task %d", o2, c, b, n, tk, s)
	}
}

// F5: a person on the board once held it (took it as human, gave it back); a verified agent holds it now and is over.
// Can the person raise the budget, as the fix line asks of them?
func TestFinch5BoardPersonRaisesBudget(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "jhf"
	f3(t, a, "people", "add", "jhf", "jorgen@veridit.no")
	f3(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "human")
	f3(t, a, "set", one, "--state", "todo")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--model", "m")
	_, out := runText(a, "check", one, "1", "x")
	t.Logf("agent: %s", out)
	a.Agents = nil
	a.Env["HUG_USER"] = "jhf"
	est3(t, a, one)
	b := f3(t, a, "set", one, "--budget", "200")
	r := f3(t, a, "review", one, "--by", "jhf")
	if b != 0 {
		t.Errorf("a person on the board who once held the task cannot raise its budget: set --budget %d (review %d)", b, r)
	}
}
