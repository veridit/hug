package cli

import (
	"strings"
	"testing"
)

// zknz8h: every take records the taker in held_by, budgeted or not, so a
// budget set later while the task is todo cannot be raised by a past holder.
func TestBudgetUnbudgetedTakeRecordsHolder(t *testing.T) {
	a, one, _ := costBoard(t)
	execute(t, a, "take", one)
	allowed(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "set", one, "--budget", "90")
	a.Env["HUG_USER"] = "tester"
	code, out := runText(a, "set", one, "--budget", "500")
	if code == 0 || !strings.Contains(out, "fix: hug task ask "+one) {
		t.Fatalf("a past holder of an unbudgeted take raised the budget set while todo: code %d\n%s", code, out)
	}
	if _, out := runText(a, "show", one); !strings.Contains(out, "budget $90.00") {
		t.Fatalf("budget changed:\n%s", out)
	}
}

// zknz8h: held_by is not 'is budgeted': a task with held_by and no budget or
// estimate stops nobody.
func TestBudgetHeldByWithoutBudgetNeverStops(t *testing.T) {
	a, one, two := costBoard(t)
	execute(t, a, "take", one)
	if _, out := runText(a, "show", one); strings.Contains(out, "budget") {
		t.Fatalf("take without a budget shows one:\n%s", out)
	}
	allowed(t, a, "set", one, "--state", "todo")
	allowed(t, a, "next")
	allowed(t, a, "take", two)
	allowed(t, a, "note", one, "x")
}
