package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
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

func heldByFile(t *testing.T, a *App, id string) string {
	t.Helper()
	var out string
	filepath.Walk(a.Cwd, func(p string, i os.FileInfo, e error) error {
		if e == nil && !i.IsDir() && strings.HasSuffix(p, ".md") {
			b, _ := os.ReadFile(p)
			if strings.Contains(string(b), "id: "+id) {
				out = string(b)
			}
		}
		return nil
	})
	return out
}

func pastHolderCannotRaise(t *testing.T, a *App, one string) {
	t.Helper()
	allowed(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "third"
	allowed(t, a, "set", one, "--budget", "90")
	a.Env["HUG_USER"] = "tester"
	code, out := runText(a, "set", one, "--budget", "500")
	t.Logf("held_by lines: %q", heldByLines(heldByFile(t, a, one), "held_by"))
	if code == 0 {
		t.Fatalf("past holder raised the budget: code %d\n%s", code, out)
	}
}

func heldByLines(s, sub string) (o []string) {
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, sub) {
			o = append(o, l)
		}
	}
	return
}

// holder by set --assignee + set --state doing, never by take.
func TestBudgetHolderViaSetAssigneeAndState(t *testing.T) {
	a, one, _ := costBoard(t)
	allowed(t, a, "set", one, "--assignee", "tester")
	allowed(t, a, "set", one, "--state", "doing")
	_, out := runText(a, "show", one)
	t.Logf("show:\n%s", out)
	pastHolderCannotRaise(t, a, one)
}

// other takes, assignee is then set to tester (hand to).
func TestBudgetHolderViaReassign(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "take", one)
	allowed(t, a, "set", one, "--assignee", "tester")
	a.Env["HUG_USER"] = "tester"
	pastHolderCannotRaise(t, a, one)
}

// store.HandOver to tester.
func TestBudgetHolderViaHandOver(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "take", one)
	a.Env["HUG_USER"] = "tester"
	s, e := a.open(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.c.Close()
	if _, e := s.s.HandOver(task.Handover{ID: one, To: "tester", From: "other"}); e != nil {
		t.Fatal(e)
	}
	pastHolderCannotRaise(t, a, one)
}

// take --with.
func TestBudgetHolderViaTakeWith(t *testing.T) {
	a, one, two := costBoard(t)
	allowed(t, a, "take", two)
	allowed(t, a, "take", one, "--with", two)
	pastHolderCannotRaise(t, a, one)
}

// zknz8h: every holder is recorded, not only the first (kills "only when
// held_by is empty").
func TestBudgetSecondHolderRecorded(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "take", one)
	allowed(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "tester"
	allowed(t, a, "take", one)
	pastHolderCannotRaise(t, a, one)
}

// zknz8h: a take of a task that is in review is recorded too.
func TestBudgetHolderTakenInReview(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "take", one)
	allowed(t, a, "review", one, "--by", "jhf")
	allowed(t, a, "set", one, "--state", "todo")
	a.Env["HUG_USER"] = "tester"
	allowed(t, a, "take", one)
	if _, out := runText(a, "show", one); !strings.Contains(out, "stage: in review by tester") {
		t.Fatalf("no review stage:\n%s", out)
	}
	pastHolderCannotRaise(t, a, one)
}

// refusedAfter: `who` set a budget of 500 after a third name set 90; refused.
func refusedAfter(t *testing.T, a *App, one, who string) {
	t.Helper()
	a.Env["HUG_USER"] = "third"
	allowed(t, a, "set", one, "--budget", "90")
	a.Env["HUG_USER"] = who
	code, out := runText(a, "set", one, "--budget", "500")
	if code == 0 {
		t.Fatalf("%s raised the budget: code %d\n%s", who, code, out)
	}
}

// A holder who leaves by finishing the task, never by giving it back, is
// recorded too: taken, or made assignee and doing by hand.
func TestBudgetHolderTakenThenDone(t *testing.T) {
	a, one, _ := costBoard(t)
	allowed(t, a, "take", one)
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}

func TestBudgetHolderByHandThenDone(t *testing.T) {
	a, one, _ := costBoard(t)
	allowed(t, a, "set", one, "--assignee", "tester")
	allowed(t, a, "set", one, "--state", "doing")
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}

// A name handed to while doing is recorded though the task ends done.
func TestBudgetHolderReassignedThenDone(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "take", one)
	allowed(t, a, "set", one, "--assignee", "tester")
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}

// The one who leaves is recorded when the assignee changes under it, though
// it never takes again: set --assignee, and the HandOver of a gone session.
func TestBudgetLeaverViaSetAssignee(t *testing.T) {
	a, one, _ := costBoard(t)
	allowed(t, a, "set", one, "--assignee", "leaver")
	allowed(t, a, "set", one, "--state", "doing")
	allowed(t, a, "set", one, "--assignee", "tester")
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "leaver")
}

func TestBudgetLeaverViaHandOver(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "leaver"
	allowed(t, a, "take", one)
	s, e := a.open(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.c.Close()
	if _, e := s.s.HandOver(task.Handover{ID: one, To: "tester", From: "leaver"}); e != nil {
		t.Fatal(e)
	}
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "leaver")
}

// The name handed to by HandOver is recorded though the task ends done.
func TestBudgetHandedToViaHandOverThenDone(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "leaver"
	allowed(t, a, "take", one)
	s, e := a.open(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.c.Close()
	if _, e := s.s.HandOver(task.Handover{ID: one, To: "tester", From: "leaver"}); e != nil {
		t.Fatal(e)
	}
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}
