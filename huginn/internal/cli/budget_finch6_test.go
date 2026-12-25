package cli

import (
	"strings"
	"testing"
)

func f6(t *testing.T, a *App, args ...string) int {
	t.Helper()
	code, out := runText(a, args...)
	if len(out) > 400 {
		out = out[:400]
	}
	t.Logf("%v code %d: %s", args, code, out)
	return code
}

// A stopped agent is told "ask --to NAME"; can it list the people?
func TestFinch6StoppedListsPeople(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	f6(t, a, "people", "add", "jhf", "jhf@example.org")
	f6(t, a, "people", "add", "ann", "ann@example.org")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f6(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "m")
	f6(t, a, "check", one, "1", "evidence here")
	if c := f6(t, a, "people"); c != 0 {
		t.Errorf("stopped holder: hug task people (a read) code %d", c)
	}
	// parked: given back, another holds it; tester is free on other work
	f6(t, a, "set", one, "--state", "todo")
	a.Agents = nil
	a.Env["HUG_USER"] = "other"
	f6(t, a, "take", one, "--model", "m")
	a.Env["HUG_USER"] = "tester"
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	if c := f6(t, a, "take", two, "--model", "m"); c != 0 {
		t.Errorf("past holder take other code %d", c)
	}
	if c := f6(t, a, "people"); c != 0 {
		t.Errorf("past holder, task held by another: hug task people code %d", c)
	}
}

// A verified agent whose name is on the board is stopped all the same.
func TestFinch6VerifiedAgentOnBoardStopped(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	f6(t, a, "people", "add", "tester", "tester@example.org")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f6(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "m")
	if c := f6(t, a, "check", one, "1", "evidence here"); c == 0 {
		t.Errorf("verified agent on the board ticked an over-budget task")
	}
	if c := f6(t, a, "set", one, "--budget", "500"); c == 0 {
		t.Errorf("verified agent on the board raised its budget")
	}
}

// S2: the fix line must not tell a stopped agent to ask itself.
func TestFinch6AskFixSkipsActor(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	f6(t, a, "people", "add", "tester", "tester@example.org")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f6(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "m")
	code, out := runText(a, "check", one, "1", "evidence here")
	if code == 0 || !strings.Contains(out, "--to NAME") || strings.Contains(out, "--to tester") {
		t.Errorf("code %d, want a refusal whose fix says --to NAME, not --to tester:\n%s", code, out)
	}
	a.Agents = nil
	f6(t, a, "people", "add", "jhf", "jhf@example.org")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	_, out = runText(a, "check", one, "1", "evidence here")
	if !strings.Contains(out, "--to jhf") {
		t.Errorf("with jhf the only person besides the actor, fix should say --to jhf:\n%s", out)
	}
}

// N3: a person on the board is never stopped, also on a task given back
// (todo) that they held with a model that is not human.
func TestBudgetBoardPersonNotStoppedWhenTodo(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	f6(t, a, "people", "add", "jhf", "jhf@example.org")
	a.Env["HUG_USER"] = "jhf"
	f6(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "m")
	if c := f6(t, a, "check", one, "1", "evidence here"); c != 0 {
		t.Errorf("board person doing: check code %d", c)
	}
	f6(t, a, "set", one, "--state", "todo")
	if c := f6(t, a, "take", one, "--model", "m"); c != 0 {
		t.Errorf("board person, task given back (todo): take code %d, want 0", c)
	}
}
