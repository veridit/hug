package cli

import (
	"strings"
	"testing"
)

// yyz3es check 1: a batch whose second branch is missing names that branch and
// its task, not the first branch of the batch.
func TestLandBatchMissingSecondBranchNamesItAndItsTask(t *testing.T) {
	f := newLandFix(t, "")
	x, _ := f.task("First", "x.txt", "x\n")
	y, _ := f.task("Second", "y.txt", "y\n")
	lgit(t, f.a.Cwd, "push", "-q", "origin", "--delete", f.prefix+y)
	before := f.mainSHA()
	code, out := f.land(x, y)
	if code == 0 || !strings.Contains(out, y+" not landed") || !strings.Contains(out, f.prefix+y) {
		t.Fatalf("the missing branch %s of %s was not named: exit %d\n%s", f.prefix+y, y, code, out)
	}
	if strings.Contains(out, "no branch "+f.prefix+x) {
		t.Fatalf("the refusal names %s, which is on origin:\n%s", f.prefix+x, out)
	}
	if f.mainSHA() != before {
		t.Fatalf("main moved on a refused batch")
	}
}

// sharedBranchTask makes a second approved task whose work is on the branch
// of task of: no branch of its own, the recorded branch is main (a take run
// from the project folder), the APPROVE names that branch's tip.
func (f *landFix) sharedBranchTask(title, onBranchOf, tip string) string {
	id := newTicket(f.t, f.a, title)
	w := "w" + id
	execute(f.t, f.a, "take", id, "--model", "test-model", "--as", w, "--branch", "main")
	execute(f.t, f.a, "check", id, "1", "--as", w)
	execute(f.t, f.a, "review", id, "--by", "crab", "--as", w)
	f.answer(id, "APPROVE "+tip[:10]+" (CI 1 3/3)")
	return id
}

// yyz3es check 2: two tasks approved at the same commit of one branch land
// together; the shared commit is replayed once and both are recorded as landed.
func TestLandBatchTasksSharingOneBranchLandTogether(t *testing.T) {
	f := newLandFix(t, "")
	x, tip := f.task("Owner of the branch", "x.txt", "x\n")
	y := f.sharedBranchTask("Rides on it", x, tip)
	before := f.mainSHA()
	code, out := f.land(x, y)
	if code != 0 {
		t.Fatalf("land %s %s (one branch): exit %d\n%s", x, y, code, out)
	}
	after := f.mainSHA()
	if after == before {
		t.Fatalf("main did not move")
	}
	for _, id := range []string{x, y} {
		if n := notesOf(t, f.a, id); !strings.Contains(n, "on main ") {
			t.Fatalf("notes of %s do not say it landed:\n%s", id, n)
		}
	}
	if n := strings.Count(lgit(t, f.origin, "log", "--first-parent", "--format=%s", before+".."+after), "\n") + 1; n > 2 {
		t.Fatalf("%d first-parent commits for one shared commit, want at most one per task", n)
	}
}

// yyz3es check 3: a refused batch sends its sender one message, not one per task.
func TestLandRefusedBatchSendsOneMessage(t *testing.T) {
	f := newLandFix(t, "")
	x, _ := f.task("First", "x.txt", "x\n")
	y, _ := f.task("Second", "y.txt", "y\n")
	z, _ := f.task("Third", "z.txt", "z\n")
	lgit(t, f.a.Cwd, "push", "-q", "origin", "--delete", f.prefix+y)
	if code, out := f.land(x, y, z); code == 0 {
		t.Fatalf("a batch with a missing branch landed:\n%s", out)
	}
	if len(f.msgs) != 1 {
		t.Fatalf("%d messages for one refused batch, want 1: %q", len(f.msgs), f.msgs)
	}
	for _, id := range []string{x, y, z} {
		if !strings.Contains(f.msgs[0], id) {
			t.Fatalf("the one message does not name %s: %q", id, f.msgs[0])
		}
	}
}
