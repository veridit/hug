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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
	a, one, _ := costBoard(t)
	allowed(t, a, "set", one, "--assignee", "tester")
	allowed(t, a, "set", one, "--state", "doing")
	_, out := runText(a, "show", one)
	t.Logf("show:\n%s", out)
	pastHolderCannotRaise(t, a, one)
}

// other takes, assignee is then set to tester (hand to).
func TestBudgetHolderViaReassign(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "other"
	allowed(t, a, "take", one)
	allowed(t, a, "set", one, "--assignee", "tester")
	a.Env["HUG_USER"] = "tester"
	pastHolderCannotRaise(t, a, one)
}

// store.HandOver to tester.
func TestBudgetHolderViaHandOver(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	a, one, two := costBoard(t)
	allowed(t, a, "take", two)
	allowed(t, a, "take", one, "--with", two)
	// Ends done, not by the give-back: the give-back records the assignee
	// itself, so only the take's own write is seen here (finch, MUST 1, J).
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}

// zknz8h: every holder is recorded, not only the first (kills "only when
// held_by is empty").
func TestBudgetSecondHolderRecorded(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	// Ends done, not by the give-back (finch, MUST 1, K).
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}

// refusedAfter: `who` set a budget of 500 after a third name set 90; refused.
func refusedAfter(t *testing.T, a *App, one, who string) {
	t.Helper()
	refusedAfterBy(t, a, one, "third", who)
}

// refusedAfterBy is refusedAfter with the name that sets the first budget.
func refusedAfterBy(t *testing.T, a *App, one, setter, who string) {
	t.Helper()
	a.Env["HUG_USER"] = setter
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
	t.Parallel()
	a, one, _ := costBoard(t)
	allowed(t, a, "take", one)
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}

func TestBudgetHolderByHandThenDone(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	allowed(t, a, "set", one, "--assignee", "tester")
	allowed(t, a, "set", one, "--state", "doing")
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}

// A name handed to while doing is recorded though the task ends done.
func TestBudgetHolderReassignedThenDone(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	a, one, _ := costBoard(t)
	allowed(t, a, "set", one, "--assignee", "leaver")
	allowed(t, a, "set", one, "--state", "doing")
	allowed(t, a, "set", one, "--assignee", "tester")
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "leaver")
}

func TestBudgetLeaverViaHandOver(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

// editAs runs hug task edit once per from/to pair, each replacing the first
// from in the task file (useEditor: a Go test binary, so Windows runs it too).
func editAs(t *testing.T, a *App, id string, pairs ...string) {
	t.Helper()
	for i := 0; i < len(pairs); i += 2 {
		useEditor(t, a, pairs[i], pairs[i+1])
		allowed(t, a, "edit", id)
	}
}

// rawEdit changes the task file with no hug command, as a file written by an
// older hug: a doing task with an assignee and no held_by.
func rawEdit(t *testing.T, a *App, id, from, to string) {
	t.Helper()
	filepath.Walk(a.Cwd, func(p string, i os.FileInfo, e error) error {
		if e == nil && !i.IsDir() && strings.HasSuffix(p, ".md") {
			b, _ := os.ReadFile(p)
			if strings.Contains(string(b), "id: "+id) {
				n := strings.Replace(string(b), from, to, 1)
				if n == string(b) {
					t.Fatalf("%q not in %s", from, p)
				}
				os.WriteFile(p, []byte(n), 0o644)
			}
		}
		return nil
	})
}

var (
	editDoingTester = []string{"state: todo", "state: doing", "assignee: []", `assignee: ["tester"]`}
	editTodoNobody  = []string{"state: doing", "state: todo", `assignee: ["tester"]`, "assignee: []"}
)

// zknz8h round 3 (finch E1): hug task edit makes a holder: state doing and an
// assignee by hand, then another edit takes both away.
func TestBudgetHolderViaEditThenEditAway(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	editAs(t, a, one, editDoingTester...)
	editAs(t, a, one, editTodoNobody...)
	if got := heldByLines(heldByFile(t, a, one), "held_by"); len(got) == 0 {
		t.Fatalf("no held_by after the edits:\n%s", heldByFile(t, a, one))
	}
	refusedAfter(t, a, one, "tester")
}

// E1c: made a holder by edit, the task ends done.
func TestBudgetHolderViaEditThenDone(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	editAs(t, a, one, editDoingTester...)
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfter(t, a, one, "tester")
}

// The assignee a doing task has before an edit is recorded too: a task file
// written with no held_by, edited back to todo, still has its holder.
func TestBudgetHolderLeavesByEdit(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	rawEdit(t, a, one, "state: todo", "state: doing")
	rawEdit(t, a, one, "assignee: []", "assignee: [\"tester\"]")
	editAs(t, a, one, editTodoNobody...)
	refusedAfter(t, a, one, "tester")
}

// finch SHOULD 1 kill C: the give-back records the assignee it clears, for a
// doing task written with no held_by.
func TestBudgetGiveBackRecordsAssignee(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	rawEdit(t, a, one, "state: todo", "state: doing")
	rawEdit(t, a, one, "assignee: []", "assignee: [\"tester\"]")
	allowed(t, a, "set", one, "--state", "todo")
	refusedAfter(t, a, one, "tester")
}

// kill B: HandOver records the name it takes the task from.
func TestBudgetHandOverRecordsFrom(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	rawEdit(t, a, one, "state: todo", "state: doing")
	rawEdit(t, a, one, "assignee: []", "assignee: [\"leaver\"]")
	s, e := a.open(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer s.c.Close()
	if _, e := s.s.HandOver(task.Handover{ID: one, To: "third", From: "leaver"}); e != nil {
		t.Fatal(e)
	}
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfterBy(t, a, one, "fourth", "leaver")
}

// kill F: set --assignee records the names it replaces.
func TestBudgetSetAssigneeRecordsOld(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	rawEdit(t, a, one, "state: todo", "state: doing")
	rawEdit(t, a, one, "assignee: []", "assignee: [\"leaver\"]")
	allowed(t, a, "set", one, "--assignee", "third")
	allowed(t, a, "check", one, "1", "TestX passes here")
	allowed(t, a, "done", one)
	refusedAfterBy(t, a, one, "fourth", "leaver")
}

// kill L: a name only assigned while the task is todo never held it, and may
// still set the budget.
func TestBudgetTodoAssigneeMaySetBudget(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	allowed(t, a, "set", one, "--assignee", "tester")
	a.Env["HUG_USER"] = "third"
	allowed(t, a, "set", one, "--budget", "90")
	a.Env["HUG_USER"] = "tester"
	allowed(t, a, "set", one, "--budget", "500")
}

// An edit records an assignee only on a doing task: a name assigned while
// the task is todo, then edited, never held it (kills "no state test").
func TestBudgetTodoAssigneeEditedMaySetBudget(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	allowed(t, a, "set", one, "--assignee", "tester")
	editAs(t, a, one, `title: "First"`, `title: "Edited"`)
	a.Env["HUG_USER"] = "third"
	allowed(t, a, "set", one, "--budget", "90")
	a.Env["HUG_USER"] = "tester"
	allowed(t, a, "set", one, "--budget", "500")
}

// finch's X1 (zknz8h round 3, kills N1): hug task edit records the holder in
// the edit's own commit: held_by is in HEAD's file and nothing is left over.
func TestBudgetEditHolderIsInTheEditsCommit(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	editAs(t, a, one, editDoingTester...)
	var p string
	filepath.Walk(a.Cwd, func(q string, i os.FileInfo, e error) error {
		if e == nil && !i.IsDir() && strings.HasSuffix(q, ".md") {
			if b, _ := os.ReadFile(q); strings.Contains(string(b), "id: "+one) {
				p = q
			}
		}
		return nil
	})
	dir := filepath.Dir(p)
	st := git(t, dir, "status", "--porcelain")
	head := git(t, dir, "show", "HEAD:./"+filepath.Base(p))
	if strings.TrimSpace(st) != "" || len(heldByLines(head, "held_by")) == 0 {
		t.Fatalf("held_by is not in the edit's commit: status %q, HEAD held_by %q", st, heldByLines(head, "held_by"))
	}
}
