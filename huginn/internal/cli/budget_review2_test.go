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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Env["HUG_MODEL"] = "" // a person has no harness model (33320s)
	execute(t, a, "take", one, "--model", "human", "--budget", "90")
	allowed(t, a, "set", one, "--budget", "200")
}

// F2, F11 and the rest of call 2, one command at a time.
func TestBudgetStoppedMay(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	execute(t, a, "take", one, "--estimate", "200", "--budget", "95", "--model", "m") // $94: under
	useEditor(t, a, `budget: "95.00"`, `budget: "100000.00"`)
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
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "50") // $94 spent, nothing ticked
	stopped(t, a, "check", one, "1", "evidence here")
}

// Round 4 survivors E1 E3 E4 E5 (finch's re-review of 8b476285).
func TestBudgetRound4Survivors(t *testing.T) {
	t.Parallel()
	// E3, E4, E5: on a task tester held and gave back, an edit that drops
	// tester from held_by, alone or with a new budget, or changes only the
	// estimate, is refused and the file stays.
	for _, c := range []struct{ name, from, to string }{
		{"E3 held_by and budget", "budget: \"95.00\"\nheld_by: [\"tester\"]", "budget: \"100000.00\"\nheld_by: []"},
		{"E4 held_by only", "held_by: [\"tester\"]", "held_by: []"},
		{"E5 estimate only", "estimate: \"200.00\"", "estimate: \"900.00\""},
	} {
		a, one, _ := costBoard(t)
		execute(t, a, "take", one, "--estimate", "200", "--budget", "95") // $94: under
		execute(t, a, "set", one, "--state", "todo")
		useEditor(t, a, c.from, c.to)
		if code, out := runText(a, "edit", one); code == 0 || !strings.Contains(out, "nothing committed") {
			t.Fatalf("%s: a past holder's edit went through: %d\n%s", c.name, code, out)
		}
		r := execute(t, a, "show", one, "--json")["task"].(Reply)
		if fmt.Sprint(r["held_by"]) != "[tester]" || r["budget"] != "95.00" || r["estimate"] != "200.00" {
			t.Fatalf("%s: the file did not go back: held_by %v budget %v estimate %v", c.name, r["held_by"], r["budget"], r["estimate"])
		}
	}
	// E1: a person's own take exempts that person, not a past holder: tester
	// held the task, gave it back, pat took it as a person; tester (not
	// verified, not in [people]) may not set its budget.
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "200", "--budget", "95")
	execute(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "pat"
	execute(t, a, "take", one, "--model", "human")
	a.Env["HUG_USER"] = "tester"
	if code, out := runText(a, "set", one, "--budget", "100000"); code == 0 {
		t.Fatalf("E1: a past holder set the budget of a person's take:\n%s", out)
	}
}

// Round 4, S3: a person is never stopped on a task it gave back, but an
// agent that held the same task is (the model line says human because the
// person held it last).
func TestBudgetPersonModelDoesNotFreeAgent(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90") // $94: over
	execute(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "pat"
	a.Env["HUG_MODEL"] = "" // a person has no harness model (33320s)
	execute(t, a, "take", one, "--model", "human")
	a.Env["HUG_MODEL"] = "test-model"
	execute(t, a, "set", one, "--state", "todo")
	allowed(t, a, "check", one, "1", "a person is never stopped")
	a.Env["HUG_USER"] = "tester"
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	stopped(t, a, "check", one, "1", "evidence here")
}

// Round 5, C1 and C2: a person's take exempts that person only. x (a
// verified agent) and y (unverified) each held the task and gave it back;
// pat took it as a person and it is over: x and y are stopped on it.
func TestBudgetPersonTakeExemptsOnlyThePerson(t *testing.T) {
	t.Parallel()
	for _, verified := range []bool{true, false} {
		a, one, _ := costBoard(t)
		execute(t, a, "take", one, "--estimate", "80", "--budget", "90") // $94: over
		execute(t, a, "set", one, "--state", "todo")
		a.Env["HUG_USER"] = "pat"
		a.Env["HUG_MODEL"] = "" // a person has no harness model (33320s)
		execute(t, a, "take", one, "--model", "human")
		a.Env["HUG_MODEL"] = "test-model"
		a.Env["HUG_USER"] = "tester"
		if verified {
			a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
		}
		stopped(t, a, "check", one, "1", "evidence here")
	}
}

// Round 5, S1: a person on the board who once held the task is never
// stopped, so it can raise the budget the stopped agent asks about.
func TestBudgetBoardPersonRaisesBudget(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "people", "add", "jhf", "jhf@example.org")
	a.Env["HUG_USER"] = "jhf"
	execute(t, a, "take", one, "--model", "human", "--estimate", "80", "--budget", "90")
	execute(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "tester"
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	execute(t, a, "take", one, "--model", "m")
	stopped(t, a, "check", one, "1", "evidence here")
	a.Agents = nil
	a.Env["HUG_USER"] = "jhf"
	allowed(t, a, "set", one, "--budget", "200")
}

// Round 5, S3: a stopped past holder may not give back a task someone
// else holds now.
func TestBudgetPastHolderCannotGiveBackOthersTask(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90") // $94: over
	execute(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "other"
	execute(t, a, "take", one, "--model", "m")
	a.Env["HUG_USER"] = "tester"
	stopped(t, a, "set", one, "--state", "todo")
}
