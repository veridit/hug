package cli

import (
	"strings"
	"testing"
)

// njk9m4: walrus's case. The coordinator approved with a SHA that is not on
// main; the member's work is the coordinator's to land (p6t4r8), so it is not
// the member's active work: take and next go on.
func TestApprovedMemberTakesNextTask(t *testing.T) {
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
