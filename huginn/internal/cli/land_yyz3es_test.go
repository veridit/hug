package cli

import (
	"strings"
	"testing"
)

// yyz3es check 1: a batch whose second branch is missing names that branch and
// its task, not the first branch of the batch.
func TestLandBatchMissingSecondBranchNamesItAndItsTask(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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

// yyz3es amend 1: the one message says the reason and the fix once.
func TestLandRefusedBatchMessageSaysReasonAndFixOnce(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, _ := f.task("First", "x.txt", "x\n")
	y, _ := f.task("Second", "y.txt", "y\n")
	z, _ := f.task("Third", "z.txt", "z\n")
	lgit(t, f.a.Cwd, "push", "-q", "origin", "--delete", f.prefix+y)
	f.land(x, y, z)
	if len(f.msgs) != 1 {
		t.Fatalf("%d messages, want 1: %q", len(f.msgs), f.msgs)
	}
	m := f.msgs[0]
	if n := strings.Count(m, "no branch "+f.prefix+y); n != 1 {
		t.Fatalf("the reason appears %d times, want once:\n%s", n, m)
	}
	if n := strings.Count(m, "fix: "); n != 1 {
		t.Fatalf("%d fix lines, want 1:\n%s", n, m)
	}
	if !strings.Contains(m, "hug land "+x+" "+y+" "+z+": not landed: ") {
		t.Fatalf("the message does not open with the batch:\n%s", m)
	}
}

// yyz3es amend 2: a batch with a shared tip that stopped while CI ran is
// resumed from its notes, not replayed and run again.
func TestLandBatchWithASharedTipResumes(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, tip := f.task("Owner of the branch", "x.txt", "x\n")
	y := f.sharedBranchTask("Rides on it", x, tip)
	f.clock()
	f.ghWrapper()
	f.failViews(100000, "error connecting to api.github.com")
	before := f.mainSHA()
	if code, out := f.land(x, y); code == 0 || !strings.Contains(out, "error connecting to api.github.com") {
		t.Fatalf("the first land should stop on gh not connecting: exit %d\n%s", code, out)
	}
	tested := lgit(t, f.origin, "rev-parse", "refs/heads/ci/"+x+"-"+y+"-land")
	f.write("viewfail", "0")
	code, out := f.land(x, y)
	if code != 0 || !strings.Contains(out, "resuming CI run 701") {
		t.Fatalf("the second land did not resume run 701: exit %d\n%s", code, out)
	}
	if f.mainSHA() != tested || f.mainSHA() == before {
		t.Fatalf("main is %s, want the tested commit %s", f.mainSHA(), tested)
	}
}

// yyz3es amend 3: after a land of two tasks on one branch the branch and its
// worktree are gone, and no task prints an error or a 'kept' line.
func TestLandSharedBranchCleanupRemovesItOnceAndQuietly(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, tip := f.task("Owner of the branch", "x.txt", "x\n")
	wt := f.worktree(x)
	y := f.sharedBranchTask("Rides on it", x, tip)
	code, out := f.land(x, y)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if exists(wt) || f.localHas(x) || f.remoteHas(x) || f.remoteHas("ci/"+x+"-"+y+"-land") {
		t.Fatalf("the branch %s, its worktree or the land ref is still there:\n%s", x, out)
	}
	for _, bad := range []string{"kept ", "could not", "error", "fatal"} {
		if strings.Contains(out, bad) {
			t.Fatalf("the output has %q:\n%s", bad, out)
		}
	}
	if n := strings.Count(out, "removed worktree"); n > 1 {
		t.Fatalf("the worktree was removed %d times:\n%s", n, out)
	}
}
