package cli

import (
	"strings"
	"testing"
)

// 9psaxv: closing finished work is never blocked by the rule that holds back
// new work. A todo task whose every check is ticked passes the stale gate of
// take (then done closes it); one with an open check, or with no check at
// all, is refused as before. Jørgen's ruling (done comes only from doing)
// stays: the way to close is take, then done.

// finishedTodo is a todo task on staleBoard with the checks ticked, the
// first of count ticked and the rest open when open is true.
func finishedTodo(t *testing.T, f staleFixture, title string, open bool) string {
	t.Helper()
	id := newStaleTask(t, f.a, title, "built", "tested")
	execute(t, f.a, "check", id, "1", "--as", "crab", "--model", "m")
	if !open {
		execute(t, f.a, "check", id, "2", "--as", "crab", "--model", "m")
	}
	return id
}

// Check 1: with stale doing tasks, a todo task with every check ticked is
// taken and closed with the commands the fix lines name.
func TestStaleGateLetsATodoTaskWithEveryCheckTickedBeClosed(t *testing.T) {
	f := staleBoard(t)
	id := finishedTodo(t, f, "Finished while todo", false)
	if code, out := runText(f.a, "take", id, "--with", f.done, "--as", "crab", "--model", "m"); code != 0 {
		t.Fatalf("take of a finished todo task with stale tasks held: exit %d, want 0:\n%s", code, out)
	}
	if tk := stateOf(t, f.a, id); tk.State != "doing" {
		t.Fatalf("after take the task is %s, want doing", tk.State)
	}
	if code, out := runText(f.a, "done", id, "--as", "crab", "--model", "m"); code != 0 {
		t.Fatalf("done after that take: exit %d, want 0:\n%s", code, out)
	}
	if tk := stateOf(t, f.a, id); tk.State != "done" {
		t.Fatalf("after done the task is %s", tk.State)
	}
	// hug moved none of the stale ones.
	for _, s := range []string{f.done, f.answered, f.person, f.plain} {
		if tk := stateOf(t, f.a, s); tk.State != "doing" {
			t.Errorf("%s moved to %s", s, tk.State)
		}
	}
}

// Check 2: an open check is refused as today, exit 3.
func TestStaleGateStillRefusesATodoTaskWithAnOpenCheck(t *testing.T) {
	f := staleBoard(t)
	half := finishedTodo(t, f, "One of two ticked", true)
	for what, id := range map[string]string{"one check open": half, "none ticked": f.todo} {
		code, out := runText(f.a, "take", id, "--with", f.done, "--as", "crab", "--model", "m")
		if code != 3 || !strings.Contains(out, "untouched for 24 hours") {
			t.Errorf("%s: take got exit %d, want 3 with the stale list:\n%s", what, code, out)
		}
		if tk := stateOf(t, f.a, id); tk.State != "todo" {
			t.Errorf("%s: refused take moved the task to %s", what, tk.State)
		}
	}
}

// The tick on a todo task says it is written, not refused.
func TestTickOnATodoTaskSaysTheTickIsWritten(t *testing.T) {
	f := staleBoard(t)
	id := newStaleTask(t, f.a, "Ticked while todo", "built")
	code, out := runText(f.a, "check", id, "1", "--as", "crab", "--model", "m")
	if code != 0 {
		t.Fatalf("check on a todo task: exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "the tick is written") {
		t.Fatalf("the reply does not say the tick is written:\n%s", out)
	}
}

// runFixLine runs a fix: line as it stands: its commands joined by &&, each a hug
// task command with its arguments split on spaces (no quoting in these).
func runFixLine(t *testing.T, f staleFixture, fix string) {
	t.Helper()
	for _, c := range strings.Split(fix, " && ") {
		w := strings.Fields(c)
		if len(w) < 3 || w[0] != "hug" || w[1] != "task" {
			t.Fatalf("fix %q: %q is not a hug task command", fix, c)
		}
		if code, out := runText(f.a, w[2:]...); code != 0 {
			t.Fatalf("fix %q: %q exit %d:\n%s", fix, c, code, out)
		}
	}
}

// 9psaxv review: done on a todo task names the take that works now, then done;
// run as it stands it closes the task. The test does not write the commands.
func TestDoneOnAFinishedTodoTaskGivesAFixThatCloses(t *testing.T) {
	f := staleBoard(t)
	id := finishedTodo(t, f, "Finished while todo", false)
	code, out := runText(f.a, "done", id, "--as", "crab", "--model", "m")
	if code != 2 {
		t.Fatalf("done on a todo task: exit %d, want 2:\n%s", code, out)
	}
	m := staleFixLine.FindStringSubmatch(out)
	if m == nil || !strings.Contains(m[1], "--with "+f.done) || !strings.HasSuffix(m[1], " && hug task done "+id) {
		t.Fatalf("fix: %v; want take --with the active task, then done:\n%s", m, out)
	}
	runFixLine(t, f, m[1])
	if tk := stateOf(t, f.a, id); tk.State != "done" {
		t.Fatalf("after the fix the task is %s, want done", tk.State)
	}
}

// With nothing held, the fix is the plain take then done.
func TestDoneOnAFinishedTodoTaskWithNothingHeldGivesThePlainTake(t *testing.T) {
	f := staleBoard(t)
	id := finishedTodo(t, f, "Finished while todo", false)
	code, out := runText(f.a, "done", id, "--as", "puffin", "--model", "m")
	m := staleFixLine.FindStringSubmatch(out)
	if code != 2 || m == nil || strings.Contains(m[1], "--with") || !strings.HasPrefix(m[1], "hug task take "+id+" ") {
		t.Fatalf("exit %d, fix %v; want the plain take:\n%s", code, m, out)
	}
	runFixLine(t, f, m[1])
	if tk := stateOf(t, f.a, id); tk.State != "done" {
		t.Fatalf("after the fix the task is %s, want done", tk.State)
	}
}

// Amend: with a check still open, done's fix is the take alone: the done after
// it would be refused at once.
func TestDoneOnATodoTaskWithAnOpenCheckGivesTheTakeAlone(t *testing.T) {
	f := staleBoard(t)
	id := finishedTodo(t, f, "One of two ticked", true)
	code, out := runText(f.a, "done", id, "--as", "puffin", "--model", "m")
	m := staleFixLine.FindStringSubmatch(out)
	if code != 2 || m == nil || strings.Contains(m[1], "&&") || m[1] != "hug task take "+id+" --model m --as puffin" {
		t.Fatalf("exit %d, fix %v; want the take alone:\n%s", code, m, out)
	}
}
