package cli

import (
	"strings"
	"testing"
)

// 29zwey: a task over its limit stops new work on ITSELF while it is being
// worked on; once it is approved and landing, or parked, it frees the
// holder's other tasks. costBoard puts $94 on one: a budget of 90 stops it.

// landingOverBudget is task one over its budget of 90 and approved: stage
// landing, its work done and its money spent.
func landingOverBudget(t *testing.T, a *App, one string) {
	t.Helper()
	execute(t, a, "take", one, "--budget", "90", "--model", "m")
	execute(t, a, "check", one, "1", "evidence here")
	execute(t, a, "review", one, "--by", "crab")
	execute(t, a, "answer", one, "APPROVE a4f1e4f41234567 green", "--as", "crab")
}

// Ruling 1: an approved task, in landing, is parked: the holder's other work
// is free; the task itself still refuses new work, and its record goes on.
func TestStopOnLandingTaskFreesTheHoldersOtherTasks29zwey(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	landingOverBudget(t, a, one)
	if _, out := runText(a, "show", one); !strings.Contains(out, "over budget: stop and ask") || !strings.Contains(out, "landing") {
		t.Fatalf("task one is not over budget in landing:\n%s", out)
	}
	allowed(t, a, "take", two, "--with", one, "--model", "m")
	allowed(t, a, "note", two, "work on the other task")
	stopped(t, a, "set", one, "--priority", "high") // new work on itself: still refused
	allowed(t, a, "note", one, "the record of what was done")
}

// Ruling 2: while A is still worked on and over its limit, new work is
// refused everywhere, but writing down finished work on OTHER tasks is not
// new spending: note, check, strike, review, done and answer go through.
func TestStopOnActiveTaskStillLetsTheRecordOfOtherTasksThrough29zwey(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	execute(t, a, "take", two, "--model", "m")
	execute(t, a, "set", two, "--accept", "second item")
	execute(t, a, "take", one, "--with", two, "--budget", "90", "--model", "m")
	if _, out := runText(a, "show", one); !strings.Contains(out, "over budget: stop and ask") || !strings.Contains(out, "active") {
		t.Fatalf("task one is not over budget and active:\n%s", out)
	}
	stopped(t, a, "next")
	stopped(t, a, "set", two, "--priority", "high")
	stopped(t, a, "set", one, "--priority", "high")
	allowed(t, a, "note", two, "work done on the other task")
	allowed(t, a, "check", two, "1", "evidence for one")
	allowed(t, a, "strike", two, "2", "--reason", "not needed after all")
	allowed(t, a, "review", two, "--by", "crab")
	allowed(t, a, "answer", two, "APPROVE a4f1e4f41234567 green", "--as", "crab")
	allowed(t, a, "done", two)
}

// Ruling 4: the projection counts the checks an agent does. A check for a
// person (@name) costs the agent nothing and is left out of both numbers.
// $94 spent, estimate $100: 2 of 4 ticked would project $188; the two left
// are jhf's, so the agent's checks are 2 of 2: $94.
func TestProjectionLeavesOutChecksForAPerson29zwey(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "set", one, "--accept", "second item")
	execute(t, a, "set", one, "--accept", "@jhf: looks at the page")
	execute(t, a, "set", one, "--accept", "@jhf: tries it in iTerm2")
	execute(t, a, "take", one, "--estimate", "100", "--model", "m")
	execute(t, a, "check", one, "1", "evidence here")
	execute(t, a, "check", one, "2", "evidence here")
	code, out := runText(a, "show", one)
	if code != 0 || strings.Contains(out, "stop and ask") || !strings.Contains(out, "projection $94.00") {
		t.Fatalf("show (exit %d): want a projection of $94.00 and no stop:\n%s", code, out)
	}
	allowed(t, a, "next")
}
