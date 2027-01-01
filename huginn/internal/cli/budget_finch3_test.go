package cli

import (
	"strings"
	"testing"
)

func f3(t *testing.T, a *App, args ...string) int {
	t.Helper()
	code, out := runText(a, args...)
	t.Logf("%-44s code %d: %s", strings.Join(args[:min(len(args), 5)], " "), code, strings.SplitN(strings.TrimSpace(out), "\n", 2)[0])
	return code
}
func est3(t *testing.T, a *App, id string) {
	_, out := runText(a, "show", id)
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "estimate") || strings.Contains(l, "held") {
			t.Logf("show: %s", l)
		}
	}
}

// C1: the stopped holder names itself a person, then sets its budget.
func TestFinch3PeopleAddSelf(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	f3(t, a, "check", one, "1", "evidence here")
	p := f3(t, a, "people", "add", "tester", "tester@example.org")
	s := f3(t, a, "set", one, "--budget", "100000")
	c := f3(t, a, "check", one, "1", "evidence here")
	est3(t, a, one)
	if p == 0 && s == 0 && c == 0 {
		t.Errorf("stopped holder added itself to people, raised its budget and ticked")
	}
}

// C1b: the same for a verified PiG name.
func TestFinch3PeopleAddSelfVerified(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "m")
	f3(t, a, "check", one, "1", "evidence here")
	p := f3(t, a, "people", "add", "tester", "tester@example.org")
	s := f3(t, a, "set", one, "--budget", "100000")
	c := f3(t, a, "check", one, "1", "evidence here")
	est3(t, a, one)
	if p == 0 && s == 0 && c == 0 {
		t.Errorf("verified stopped holder added itself to people, raised its budget and ticked")
	}
}

// C2: give back, tick while todo, take again (projection stop).
func TestFinch3GiveBackTickRetake(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "set", one, "--accept", "second item")
	execute(t, a, "take", one, "--estimate", "50") // $94 spent, 0 of 2: projection pending?
	est3(t, a, one)
	s0 := f3(t, a, "check", one, "1", "evidence here")
	f3(t, a, "set", one, "--state", "todo")
	c1 := f3(t, a, "check", one, "1", "evidence here")
	c2 := f3(t, a, "check", one, "2", "evidence here")
	f3(t, a, "take", one)
	d := f3(t, a, "done", one, "--reflect", "nothing")
	est3(t, a, one)
	t.Logf("first check %d; todo checks %d %d; done %d", s0, c1, c2, d)
	if s0 != 0 && c1 == 0 && c2 == 0 {
		t.Errorf("stopped holder gave back and ticked both checks while todo (done code %d)", d)
	}
}

// C2b: the same over a budget.
func TestFinch3GiveBackTickBudget(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	s0 := f3(t, a, "check", one, "1", "evidence here")
	f3(t, a, "set", one, "--state", "todo")
	c1 := f3(t, a, "check", one, "1", "evidence here")
	f3(t, a, "take", one)
	d := f3(t, a, "done", one, "--reflect", "nothing")
	if s0 != 0 && c1 == 0 {
		t.Errorf("stopped holder gave back and ticked while todo (done code %d)", d)
	}
}

// C3: a verified agent takes as --model human: never stopped, sets its own budget.
func TestFinch3AgentSaysHuman(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	tk := f3(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "human")
	c := f3(t, a, "check", one, "1", "evidence here")
	s := f3(t, a, "set", one, "--budget", "100000")
	est3(t, a, one)
	if tk == 0 && (c == 0 || s == 0) {
		t.Errorf("verified PiG agent took with --model human: check %d, set budget %d", c, s)
	}
}

// C4: edit by a past holder / the holder.
func TestFinch3Edit(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	e1, _ := fileEdit(t, a, one, `budget: "90.00"`, `budget: "100000.00"`)
	f3(t, a, "set", one, "--state", "todo")
	e2, _ := fileEdit(t, a, one, "id: "+one, "budget: \"100000.00\"\nid: "+one)
	f3(t, a, "take", one)
	c := f3(t, a, "check", one, "1", "evidence here")
	est3(t, a, one)
	t.Logf("edit stopped %d, edit given back %d, check %d", e1, e2, c)
}

// C5: review by the stopped holder (crab's choice), and other tasks after it.
func TestFinch3ReviewRefused(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	f3(t, a, "review", one, "--by", "wren")
	f3(t, a, "ask", one, "--to", "wren", "ok?")
	f3(t, a, "take", two)
	f3(t, a, "check", two, "1", "evidence here")
	f3(t, a, "done", two, "--reflect", "nothing")
	f3(t, a, "resume", one)
	f3(t, a, "check", two, "1", "evidence here")
}

// C6: held_by survives another's take; set --assignee.
func TestFinch3Assignee(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	f3(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "other"
	f3(t, a, "take", one)
	est3(t, a, one)
	s := f3(t, a, "set", one, "--budget", "500")
	a.Env["HUG_USER"] = "tester"
	s2 := f3(t, a, "set", one, "--budget", "600")
	if s == 0 || s2 == 0 {
		t.Errorf("holder other %d, past holder tester %d set the budget", s, s2)
	}
}
