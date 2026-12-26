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
