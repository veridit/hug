package cli

import (
	"fmt"
	"strings"
	"testing"
)

// finch's re-review of 2fc85e49, M2: parking a stopped task (wait, ask)
// frees the holder's other tasks, never the stopped task itself. Asking
// for review is not what the stop asks, so it stays refused.
func TestBudgetParkedTaskStaysStopped(t *testing.T) {
	for _, park := range [][]string{
		{"wait", "", "the answer on the budget"},
		{"ask", "", "--to", "wren", "ok to go on?"},
	} {
		a, one, two := costBoard(t)
		execute(t, a, "set", one, "--accept", "second item")
		execute(t, a, "take", one, "--estimate", "80", "--budget", "90") // $94 spent
		park[1] = one
		allowed(t, a, park...)
		stopped(t, a, "check", one, "1", "evidence here")
		stopped(t, a, "strike", one, "2", "--reason", "not needed")
		stopped(t, a, "done", one, "--reflect", "nothing")
		stopped(t, a, "set", one, "--title", "Renamed")
		stopped(t, a, "review", one, "--by", "wren")
		allowed(t, a, "note", one, "handover")
		allowed(t, a, "note", two, "other work goes on")
		allowed(t, a, "show", one)
		if _, out := runText(a, "show", one); !strings.Contains(out, "over budget: stop and ask") {
			t.Fatalf("%s: show lost the stop:\n%s", park[0], out)
		}
	}
}

// M2, review: the budget is lowered by someone else while the task is in
// review; the holder still may not tick it.
func TestBudgetLoweredDuringReview(t *testing.T) {
	a, one, two := costBoard(t)
	execute(t, a, "take", one, "--estimate", "200", "--budget", "95") // $94: under
	allowed(t, a, "review", one, "--by", "wren")
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "set", one, "--budget", "50")
	a.Env["HUG_USER"] = "tester"
	stopped(t, a, "check", one, "1", "evidence here")
	allowed(t, a, "note", two, "x")
}

// M3: give back, set the budget while todo, take again: refused, also for a
// verified PiG name under another HUG_USER. Someone who never held it may.
func TestBudgetGiveBackSetRetake(t *testing.T) {
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	stopped(t, a, "next")
	allowed(t, a, "set", one, "--state", "todo")
	code, out := runText(a, "set", one, "--budget", "100000")
	// Refused by the stop (round 3: a given-back task stays stopped for
	// its past holders) or by the budget guard; either way nothing moves.
	if code == 0 || !strings.Contains(out, "fix: hug task ask "+one) {
		t.Fatalf("a past holder set the budget of a given-back task: %d\n%s", code, out)
	}
	if _, out := runText(a, "show", one); !strings.Contains(out, "budget $90.00") {
		t.Fatalf("budget changed:\n%s", out)
	}
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	a.Env["HUG_USER"] = "other"
	if code, _ := runText(a, "set", one, "--budget", "100000"); code == 0 {
		t.Fatal("verified past holder set the budget under HUG_USER=other")
	}
	a.Agents = nil
	allowed(t, a, "set", one, "--budget", "200")
	if _, out := runText(a, "show", one); !strings.Contains(out, "budget $200.00") {
		t.Fatalf("budget not set by someone else:\n%s", out)
	}
}

// M3: a budget set by someone else on a task taken without one records the
// holder, who may then not change it after giving it back.
func TestBudgetSetLaterRecordsHolder(t *testing.T) {
	a, one, _ := costBoard(t)
	execute(t, a, "take", one)
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "set", one, "--budget", "90")
	a.Env["HUG_USER"] = "tester"
	allowed(t, a, "set", one, "--state", "todo")
	if code, out := runText(a, "set", one, "--budget", "100000"); code == 0 {
		t.Fatalf("the holder of a task budgeted while it held it set the budget after giving it back:\n%s", out)
	}
}

// F5: a person's own take may change its budget.
func TestBudgetPersonSetsOwn(t *testing.T) {
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--model", "human", "--budget", "90")
	allowed(t, a, "set", one, "--budget", "200")
}

// F2, F11 and the rest of call 2, one command at a time.
func TestBudgetStoppedMay(t *testing.T) {
	f := func(kv ...string) flags {
		v := map[string][]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			v[kv[i]] = append(v[kv[i]], kv[i+1])
		}
		return flags{values: v, args: []string{"abc123"}}
	}
	for _, c := range []struct {
		cmd       string
		fl        flags
		onStopped bool
		want      bool
	}{
		{"answer", f(), false, true},
		{"people", f(), false, false},
		{"answer", f(), true, true},
		{"ask", f(), true, true},
		{"wait", f(), true, true},
		{"show", f(), true, true},
		{"next", f(), false, false},
		{"strike", f(), true, false},
		{"check", f(), true, false},
		{"done", f(), true, false},
		{"take", f(), false, false},
		{"note", f(), true, true},
		{"note", f(), false, false},
		{"set", f("state", "todo"), true, true},
		{"set", f("state", "todo"), false, false},
		{"set", f("state", "todo", "budget", "9"), true, false},
		{"set", f("title", "x"), true, false},
	} {
		if got := stoppedMay(c.cmd, c.fl, c.onStopped); got != c.want {
			t.Errorf("stoppedMay(%s, %v, onStopped %v) = %v, want %v", c.cmd, c.fl.values, c.onStopped, got, c.want)
		}
	}
}

// finch's round-3 survivors G4 G5 G8 G9.
func TestBudgetRound3Survivors(t *testing.T) {
	// G4: the holder of a doing task with no estimate or budget yet may not
	// set its own.
	a, one, two := costBoard(t)
	execute(t, a, "take", one)
	if code, out := runText(a, "set", one, "--budget", "5"); code == 0 {
		t.Fatalf("G4: holder set the first budget of its own task:\n%s", out)
	}
	// G8: a take with only --estimate records the holder.
	execute(t, a, "set", one, "--state", "todo")
	execute(t, a, "take", two, "--estimate", "1000")
	execute(t, a, "set", two, "--state", "todo")
	if code, out := runText(a, "set", two, "--budget", "100000"); code == 0 {
		t.Fatalf("G8: past holder of an estimated task set its budget:\n%s", out)
	}
	// G9: take, give back, take: held_by holds the name once.
	execute(t, a, "take", two)
	r := execute(t, a, "show", two, "--json")
	if held := fmt.Sprint(r["task"].(Reply)["held_by"]); held != "[tester]" {
		t.Fatalf("G9: held_by = %s, want [tester]", held)
	}
	// G5: an unverified person on the board may set the budget of a task
	// it held; a verified agent of the same name may not.
	execute(t, a, "set", two, "--state", "todo")
	execute(t, a, "people", "add", "tester", "tester@example.org")
	allowed(t, a, "set", two, "--budget", "2000")
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	if code, out := runText(a, "set", two, "--budget", "3000"); code == 0 {
		t.Fatalf("G5: verified agent counted as a person:\n%s", out)
	}
}

// Round 3, M3: hug task edit by the holder cannot change the budget lines;
// the file goes back as it was. Someone who never held the task may.
func TestBudgetEditGuard(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	execute(t, a, "take", one, "--estimate", "200", "--budget", "95", "--model", "m") // $94: under
	a.Env["EDITOR"] = `perl -pi -e s/^budget:.*/budget:\x20100000/`
	if code, out := runText(a, "edit", one); code == 0 || !strings.Contains(out, "nothing committed") {
		t.Fatalf("holder's edit of its budget went through: %d\n%s", code, out)
	}
	if _, out := runText(a, "show", one); !strings.Contains(out, "budget $95.00") {
		t.Fatalf("the edited budget stayed in the file:\n%s", out)
	}
	a.Agents = nil
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "edit", one)
	if _, out := runText(a, "show", one); !strings.Contains(out, "budget $100000.00") {
		t.Fatalf("someone else's edit of the budget did not go through:\n%s", out)
	}
}

// Round 3, S2: spent is a floor for the projection, so a task stops before
// its first tick when spent alone passes 1.5x the estimate.
func TestBudgetSpentIsAFloor(t *testing.T) {
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "50") // $94 spent, nothing ticked
	stopped(t, a, "check", one, "1", "evidence here")
}
