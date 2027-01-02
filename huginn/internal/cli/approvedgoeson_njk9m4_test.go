package cli

import (
	"time"

	"github.com/veridit/hug/huginn/internal/task"
	"strings"
	"testing"
)

// njk9m4: walrus's case. The coordinator approved with a SHA that is not on
// main; the member's work is the coordinator's to land (p6t4r8), so it is not
// the member's active work: take and next go on.
func TestApprovedMemberTakesNextTask(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	execute(t, f.a, "coordinator", "crab")
	x, _ := f.task("Approved", "x.txt", "x\n")
	w := "w" + x
	y := newTicket(t, f.a, "Next one")
	// no --with, no wait, no park: the approved task is not the member's active one.
	if code, out := runText(f.a, "take", y, "--model", "test-model", "--as", w); code != 0 {
		t.Fatalf("take of another task after the approval: exit %d, want 0\n%s", code, out)
	}
}

// hug task next (what the approval's answer sends the member to) and
// hug task next --mine both leave the approved task out.
func TestApprovedMemberNextOffersNewTask(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	execute(t, f.a, "coordinator", "crab")
	x, _ := f.task("Approved", "x.txt", "x\n")
	w := "w" + x
	y := newTicket(t, f.a, "Next one")
	if got := execute(t, f.a, "next", "--as", w)["task"].(Reply)["id"]; got != y {
		t.Fatalf("next offers %v, want the new task %s", got, y)
	}
	// --mine: the approved task is not the member's work, so it is not offered.
	code, out := runText(f.a, "next", "--mine", "--as", w)
	if strings.Contains(out, x) {
		t.Fatalf("next --mine offers the approved task %s (exit %d):\n%s", x, code, out)
	}
	// Once the member has taken the new one, --mine offers that.
	execute(t, f.a, "take", y, "--model", "test-model", "--as", w)
	if got := execute(t, f.a, "next", "--mine", "--as", w)["task"].(Reply)["id"]; got != y {
		t.Fatalf("next --mine after taking %s offers %v", y, got)
	}
}

// An AMEND after the approval makes the task the member's active work again.
// The member has taken another since, so it holds two: the older (the amended
// one) comes first in next --mine and in the refusal of a third; neither is
// refused its own.
func TestAmendBringsApprovedTaskBackAndNamesItFirst(t *testing.T) {
	at := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	old := task.Now
	task.Now = func() time.Time { return at }
	t.Cleanup(func() { task.Now = old })

	f := newLandFix(t, "")
	execute(t, f.a, "coordinator", "crab")
	x, _ := f.task("Approved", "x.txt", "x\n")
	w := "w" + x
	y := newTicket(t, f.a, "Next one")
	z := newTicket(t, f.a, "Third")
	// y ranks before x, so the board's order says y; only its age says x.
	execute(t, f.a, "move", y, "--before", x)
	at = at.Add(10 * time.Minute)
	if code, out := runText(f.a, "take", y, "--model", "test-model", "--as", w); code != 0 {
		t.Fatalf("take %s after the approval: exit %d\n%s", y, code, out)
	}
	// While approved, the member's active work is y alone.
	if code, out := runText(f.a, "take", z, "--model", "test-model", "--as", w); code == 0 || !strings.Contains(out, w+" is on "+y+" ") {
		t.Fatalf("take %s with only %s active: exit %d, want a refusal naming %s\n%s", z, y, code, y, out)
	}
	// The AMEND: the newest answer is no approval, so x is active again.
	// (a review of it is asked again, which the AMEND then answers).
	execute(t, f.a, "review", x, "--by", "crab", "--as", w)
	f.answer(x, "AMEND: one more case")
	code, out := runText(f.a, "take", z, "--model", "test-model", "--as", w)
	// d2vn0m: the refusal names both in hand, the older (amended) x in the
	// first row, its command the first fix: line.
	rx, ry := strings.Index(out, "\n"+x+" ("), strings.Index(out, "\n"+y+" (")
	if fixes := fixLines(out); code == 0 || rx < 0 || ry < 0 || rx > ry || len(fixes) != 2 || !strings.Contains(fixes[0], " "+x) || !strings.Contains(fixes[1], " "+y) {
		t.Fatalf("take %s with %s (older) and %s active: exit %d, want a refusal naming both, %s first\n%s", z, x, y, code, x, out)
	}
	// The member reads the AMEND first (an unread answer comes before all).
	execute(t, f.a, "note", x, "read the AMEND", "--as", w)
	if got := execute(t, f.a, "next", "--mine", "--as", w)["task"].(Reply)["id"]; got != x {
		t.Fatalf("next --mine names %v first, want the older %s", got, x)
	}
}

// The cost: git is asked about the taker's own approved task, never about
// the board's. Two members hold approved tasks; one takes another task and
// git is asked once (merge-base for its own), not twice.
func TestApprovedMemberTakeAsksGitForItsOwnTaskOnly(t *testing.T) {
	f := newLandFix(t, "")
	execute(t, f.a, "coordinator", "crab")
	x, _ := f.task("Mine approved", "x.txt", "x\n")
	f.task("Another member's approved", "x2.txt", "x2\n")
	y := newTicket(t, f.a, "Next one")
	execute(t, f.a, "ls") // the cache has caught up with the last write
	count := gitCounter(t)
	var out string
	var code int
	calls := count(func() { code, out = runText(f.a, "take", y, "--model", "test-model", "--as", "w"+x) })
	if code != 0 {
		t.Fatalf("take: exit %d\n%s", code, out)
	}
	n := 0
	for _, c := range calls {
		c = strings.TrimSpace(c)
		if strings.HasPrefix(c, "merge-base --is-ancestor ") && strings.HasSuffix(c, " refs/remotes/origin/main") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("take asked git is-ancestor on origin/main %d times, want 1 (the taker's own approved task only):\n  %s", n, strings.Join(calls, "\n  "))
	}
}
