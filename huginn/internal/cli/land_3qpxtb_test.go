package cli

import (
	"strings"
	"testing"
)

// 3qpxtb check 1: a reviewer who approved and then finds a fault answers
// AMEND on the landing task in one command; the task is active again.
func TestAmendAfterApprovalOnALandingTaskIsWritten3qpxtb(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	if st := stageOf(t, f.a, id); st != "landing" {
		t.Fatalf("stage %q before the answer, want landing", st)
	}
	code, out := runText(f.a, "answer", id, "AMEND the fix is wrong", "--as", "crab")
	if code != 0 {
		t.Fatalf("answer AMEND by the approver (exit %d):\n%s", code, out)
	}
	if st := stageOf(t, f.a, id); st != "active" {
		t.Fatalf("stage %q after AMEND, want active", st)
	}
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "APPROVE") {
		t.Fatalf("land after AMEND (exit %d) must stop for want of an APPROVE:\n%s", code, out)
	}
}

// Anyone else, or an answer that is no AMEND, is told the way: the refusal's
// fix line is the command that leads there.
func TestAnswerOnALandingTaskNamesTheWay3qpxtb(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	for _, c := range []struct{ by, text string }{
		{"sheep", "AMEND the fix is wrong"},
		{"crab", "looks fine after all"},
	} {
		code, out := runText(f.a, "answer", id, c.text, "--as", c.by)
		if code == 0 {
			t.Fatalf("%s %q was accepted:\n%s", c.by, c.text, out)
		}
		if want := "fix: hug task review " + id + " --by " + c.by; !strings.Contains(out, want) {
			t.Errorf("%s %q: the refusal lacks %q:\n%s", c.by, c.text, want, out)
		}
		if st := stageOf(t, f.a, id); st != "landing" {
			t.Errorf("stage %q after a refused answer, want landing", st)
		}
	}
}

// 3qpxtb check 2: an approval withdrawn while CI ran stops the land before it
// pushes to main.
func TestLandStopsWhenTheApprovalWasWithdrawnDuringCI3qpxtb(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA()
	f.onWait = func(n int) {
		if n == 1 {
			execute(t, f.a, "review", id, "--by", "crab", "--as", "w"+id)
			execute(t, f.a, "answer", id, "AMEND found a fault", "--as", "crab")
		}
	}
	f.pending(701, 1)
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "approval") {
		t.Fatalf("land (exit %d) went on after the approval was withdrawn:\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatalf("main moved after the approval was withdrawn")
	}
}
