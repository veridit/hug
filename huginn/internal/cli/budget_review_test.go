package cli

import (
	"strings"
	"testing"
)

// finch's review of 56481f37 (z64afg). costBoard puts $94 on one.

func stopped(t *testing.T, a *App, args ...string) {
	t.Helper()
	if code, out := runText(a, args...); code == 0 || !strings.Contains(out, "stop and ask") {
		t.Errorf("%v: code %d, want the budget stop:\n%s", args, code, out)
	}
}

func allowed(t *testing.T, a *App, args ...string) {
	t.Helper()
	if code, out := runText(a, args...); code != 0 {
		t.Errorf("%v: code %d, want 0:\n%s", args, code, out)
	}
}

// M2: the holder cannot raise its own budget; another user can.
func TestBudgetHolderCannotRaiseItsOwn(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "set", one, "--accept", "second item")
	execute(t, a, "set", one, "--accept", "third item")
	execute(t, a, "set", one, "--accept", "fourth item")
	execute(t, a, "take", one, "--estimate", "100", "--budget", "100")
	code, out := runText(a, "set", one, "--budget", "100000")
	if code == 0 || !strings.Contains(out, "cannot change its own budget") || !strings.Contains(out, "fix: hug task ask "+one) {
		t.Fatalf("holder raised its own budget: %d\n%s", code, out)
	}
	if _, out := runText(a, "show", one); !strings.Contains(out, "budget $100.00") {
		t.Fatalf("budget changed:\n%s", out)
	}
	execute(t, a, "check", one, "1", "evidence here")
	execute(t, a, "check", one, "2", "evidence here")
	stopped(t, a, "next")
	// A verified PiG holder that claims another name is still the holder.
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	a.Env["HUG_USER"] = "other"
	if code, _ := runText(a, "set", one, "--budget", "500"); code == 0 {
		t.Fatal("verified holder set its own budget under HUG_USER=other")
	}
	// Someone else may raise it, and the projection is then measured
	// against the new limit.
	a.Agents = nil
	allowed(t, a, "set", one, "--budget", "200")
	a.Env["HUG_USER"] = "tester"
	allowed(t, a, "next")
}

// finch's call 2: what a stopped holder may still do.
func TestBudgetStoppedHolderMayHandOver(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	allowed(t, a, "show", two)
	allowed(t, a, "ls")
	allowed(t, a, "note", one, "handover: where it stands")
	stopped(t, a, "set", one, "--priority", "high")
	stopped(t, a, "next")
	allowed(t, a, "note", two, "elsewhere") // the record of finished work passes on any task (29zwey)
	stopped(t, a, "set", one, "--priority", "low")
	stopped(t, a, "set", one, "--state", "todo", "--priority", "low")
	stopped(t, a, "set", one, "--state", "done")
	allowed(t, a, "set", one, "--state", "todo")
	allowed(t, a, "next")
}

// finch's call 3: a stopped task parked with wait (or a question) no
// longer blocks the holder; Z11: the printed fix line itself runs.
func TestBudgetParkedTaskDoesNotBlock(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	stopped(t, a, "next")
	allowed(t, a, "ask", one, "--to", "jhf", "Spending alert. Should I stop or continue with a revised budget?")
	allowed(t, a, "next")
	allowed(t, a, "note", two, "other work while the answer is due")
}

func TestBudgetWaitUnblocks(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	allowed(t, a, "wait", one, "the answer on the budget")
	allowed(t, a, "note", two, "other work while it waits")
}

// Z8: a person's own take is never stopped.
func TestBudgetPersonNeverStopped(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Env["HUG_MODEL"] = "" // a person has no harness model (33320s)
	execute(t, a, "take", one, "--model", "human", "--estimate", "80", "--budget", "90")
	allowed(t, a, "next")
}

// Z9: a struck check is not progress and not work left.
func TestBudgetProjectionSkipsStruckChecks(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "set", one, "--accept", "second item")
	execute(t, a, "take", one, "--estimate", "100")
	execute(t, a, "strike", one, "2", "--reason", "not needed after all")
	execute(t, a, "check", one, "1", "evidence here")
	allowed(t, a, "next")
	if _, out := runText(a, "show", one); !strings.Contains(out, "projection $94.00") {
		t.Fatalf("projection counts the struck check:\n%s", out)
	}
}

// Z10: a revised budget still stops a projection over it.
func TestBudgetRevisedStillStopsOverIt(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "set", one, "--accept", "second item")
	execute(t, a, "set", one, "--accept", "third item")
	execute(t, a, "set", one, "--accept", "fourth item")
	execute(t, a, "take", one, "--estimate", "100")
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "set", one, "--budget", "150")
	a.Env["HUG_USER"] = "tester"
	execute(t, a, "check", one, "1", "evidence here")
	execute(t, a, "check", one, "2", "evidence here")
	stopped(t, a, "next") // projection $188 over the revised $150
}

// Z12: a task no longer doing stops nobody.
func TestBudgetDoneTaskStopsNobody(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	execute(t, a, "take", one, "--budget", "200")
	execute(t, a, "check", one, "1", "evidence here")
	execute(t, a, "done", one, "--reflect", "fine")
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "set", one, "--budget", "10")
	a.Env["HUG_USER"] = "tester"
	// A budgeted doing task under its limit, so the guard looks at all.
	execute(t, a, "take", two, "--budget", "1000")
	allowed(t, a, "note", two, "work goes on")
}

// Z13: the line is 1.5x the estimate, not more.
func TestBudgetProjectionLineIsOneAndAHalf(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		estimate string
		stop     bool
	}{{"120", true}, {"126", false}} { // projection $188: over $180, under $189
		a, one, _ := costBoard(t)
		execute(t, a, "set", one, "--accept", "second item")
		execute(t, a, "set", one, "--accept", "third item")
		execute(t, a, "set", one, "--accept", "fourth item")
		execute(t, a, "take", one, "--estimate", c.estimate)
		execute(t, a, "check", one, "1", "evidence here")
		execute(t, a, "check", one, "2", "evidence here")
		if c.stop {
			stopped(t, a, "next")
		} else {
			allowed(t, a, "next")
		}
	}
}

// Z14: a budget set before the take is the plan, not a revision.
func TestBudgetSetBeforeTakeIsNoRevision(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "set", one, "--accept", "second item")
	execute(t, a, "set", one, "--accept", "third item")
	execute(t, a, "set", one, "--accept", "fourth item")
	execute(t, a, "set", one, "--budget", "1000")
	execute(t, a, "take", one, "--estimate", "100")
	execute(t, a, "check", one, "1", "evidence here")
	execute(t, a, "check", one, "2", "evidence here")
	stopped(t, a, "next") // $188 over 1.5x $100, though under $1000
}

// Z15: the estimate is fixed at the first take.
func TestBudgetEstimateOnlyAtFirstTake(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one)
	if code, out := runText(a, "take", one, "--estimate", "5"); code == 0 || !strings.Contains(out, "estimate is fixed at first take") {
		t.Fatalf("a later take added an estimate: %d\n%s", code, out)
	}
}
