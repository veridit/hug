package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 5mvq44: a task's ci/ID-failfirst branch holds the test commit as it was
// before the author rebased. Its SHA is never on main, its content is. The
// cleanup compares by content (git cherry), then by subject and author date,
// and keeps what main lacks, naming the commit.

// rebased moves main on, rebases the task's branch onto it, pushes it and
// approves the new tip: the landed commit is the old one in another form.
// amend, when set, changes the rebased commit's file (the patch differs);
// date, when set, gives it another author date.
func (f *landFix) rebased(id, amend, date string) {
	f.t.Helper()
	t := f.t
	f.moveMain("moved.txt", "moved\n")
	lgit(t, f.a.Cwd, "pull", "-q", "origin", "main")
	lgit(t, f.a.Cwd, "checkout", "-q", f.prefix+id)
	lgit(t, f.a.Cwd, "rebase", "-q", "main")
	if amend != "" {
		if err := os.WriteFile(filepath.Join(f.a.Cwd, "feature.txt"), []byte(amend), 0o644); err != nil {
			t.Fatal(err)
		}
		lgit(t, f.a.Cwd, "commit", "-q", "-a", "--amend", "--no-edit") // keeps the author date
	}
	if date != "" {
		lgit(t, f.a.Cwd, "commit", "-q", "--amend", "--no-edit", "--date="+date)
	}
	lgit(t, f.a.Cwd, "push", "-q", "-f", "origin", f.prefix+id)
	tip := lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	execute(t, f.a, "review", id, "--by", "crab", "--as", "w"+id) // a new review of the new tip
	f.answer(id, "APPROVE "+tip[:10]+" (CI 2 3/3)")
}

// Check 1: the fail-first commit was rebased before the land: same patch,
// another SHA. The branch goes and no line says it has newer commits.
func TestLandRemovesAFailFirstBranchThatWasRebased(t *testing.T) {
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	f.pushRef(old, "ci/"+id+"-failfirst")
	f.rebased(id, "", "2001-01-01T00:00:00") // same patch, another author date: only git cherry can match it
	if lgit(t, f.a.Cwd, "rev-parse", "origin/"+id) == old {
		t.Fatal("the step must change something: the branch must hold a rebased commit, not the old one")
	}
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if f.remoteHas("ci/" + id + "-failfirst") {
		t.Fatalf("origin still has ci/%s-failfirst, whose commit is on main in another form:\n%s\n%s", id, out, f.ciRefs())
	}
	if !strings.Contains(out, "removed origin/ci/"+id+"-failfirst") || strings.Contains(out, "newer commits") {
		t.Fatalf("the output must say removed origin/ci/%s-failfirst and not newer commits:\n%s", id, out)
	}
}

// The rebase changed the patch (a conflict resolved by hand); the subject and
// the author date still match a commit on main, and the branch holds nothing
// newer: it counts as landed.
func TestLandRemovesAFailFirstBranchWhosePatchChangedInTheRebase(t *testing.T) {
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	f.pushRef(old, "ci/"+id+"-failfirst")
	f.rebased(id, "feature, resolved\n", "") // another patch, the same author date: only the subject and the date match
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if f.remoteHas("ci/" + id + "-failfirst") {
		t.Fatalf("origin still has ci/%s-failfirst (same subject and author date on main):\n%s", id, out)
	}
}

// Check 2: a fail-first branch with a commit main lacks stays, and the line
// names that commit.
func TestLandKeepsAFailFirstBranchWithACommitMainLacks(t *testing.T) {
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	f.pushRef(old, "ci/"+id+"-failfirst")
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", "ff-extra", old)
	if err := os.WriteFile(filepath.Join(f.a.Cwd, "extra.txt"), []byte("extra\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", "a test main never got")
	extra := lgit(t, f.a.Cwd, "rev-parse", "--short", "HEAD")
	lgit(t, f.a.Cwd, "push", "-q", "-f", "origin", "HEAD:refs/heads/ci/"+id+"-failfirst")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	f.rebased(id, "", "")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.remoteHas("ci/" + id + "-failfirst") {
		t.Fatalf("ci/%s-failfirst has a commit main lacks and must stay:\n%s", id, out)
	}
	if !strings.Contains(out, "kept origin/ci/"+id+"-failfirst") || !strings.Contains(out, extra) || !strings.Contains(out, "a test main never got") || !strings.Contains(out, "fix: ") {
		t.Fatalf("the line must say kept, name commit %s and its subject, and end with a fix: line:\n%s", extra, out)
	}
}

// Check 3: ci/ID-land of an earlier land is removed by hug task done ID,
// which knows no land ref of its own.
func TestDoneRemovesTheLandBranchAnEarlierLandLeft(t *testing.T) {
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	if code, out := f.land(id); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	f.pushRef(tip, "ci/"+id+"-land") // what an earlier land left behind
	if !f.remoteHas("ci/" + id + "-land") {
		t.Fatal("the step must change something: ci/ID-land must be on origin")
	}
	code, out := runText(f.a, "done", id, "--as", "w"+id, "--reflect", "none")
	if code != 0 {
		t.Fatalf("done: exit %d\n%s", code, out)
	}
	if f.remoteHas("ci/"+id+"-land") || !strings.Contains(out, "removed origin/ci/"+id+"-land") {
		t.Fatalf("done must remove origin/ci/%s-land and say so:\n%s\n%s", id, out, f.ciRefs())
	}
}

// A commit with the subject and the author date of one on main, but dated
// after the approved tip, is not the approved work in another form: kept.
func TestLandKeepsAFailFirstCommitDatedAfterTheApprovedTip(t *testing.T) {
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	lgit(t, f.a.Cwd, "checkout", "-q", id)
	lgit(t, f.a.Cwd, "commit", "-q", "--amend", "--no-edit", "--date=2099-01-01T00:00:00")
	future := lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	f.pushRef(future, "ci/"+id+"-failfirst")
	f.rebased(id, "feature, resolved\n", "")
	if code, out := f.land(id); code != 0 || !strings.Contains(out, "kept origin/ci/"+id+"-failfirst") || !f.remoteHas("ci/"+id+"-failfirst") {
		t.Fatalf("a commit dated after the approved tip must be kept and named (exit %d):\n%s", code, out)
	}
}

// A stopped or earlier batch land leaves ci/A-B-land, and a batch that runs
// now leaves the same kind of name. Any ci/...-land or ...-failfirst branch
// holding the task's id as a whole token goes when every commit on it is on
// main; a branch with a commit main lacks may be a land that runs now: it
// stays and nothing is said about it.
func TestLandRemovesABatchLandBranchWhoseCommitsAreOnMain(t *testing.T) {
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	f.pushRef(tip, "ci/"+id+"-zzzzzz-land")
	f.pushRef(tip, "ci/yyyyyy-"+id+"-land")
	f.pushRef(tip, "ci/"+id+"x-zzzzzz-land") // the id is not a whole token here: another task's
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	for _, n := range []string{"ci/" + id + "-zzzzzz-land", "ci/yyyyyy-" + id + "-land"} {
		if f.remoteHas(n) {
			t.Fatalf("origin still has %s, whose commits are on main:\n%s", n, out)
		}
	}
	if !f.remoteHas("ci/" + id + "x-zzzzzz-land") {
		t.Fatalf("ci/%sx-zzzzzz-land is another task's and must stay:\n%s", id, out)
	}
}

func TestLandKeepsARunningBatchBranchAndDoesNotNameIt(t *testing.T) {
	f := newLandFix(t, "")
	id, tip := f.task("Feature", "feature.txt", "feature\n")
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", "batch", tip)
	if err := os.WriteFile(filepath.Join(f.a.Cwd, "other.txt"), []byte("other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", "another task of the batch")
	batch := lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	name := "ci/" + id + "-zzzzzz-land"
	f.pushRef(batch, name)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.remoteHas(name) {
		t.Fatalf("%s has a commit main lacks (a land that runs now) and must stay:\n%s", name, out)
	}
	if strings.Contains(out, name) || strings.Contains(out, batch[:7]) {
		t.Fatalf("nothing may be said about %s: a fix: line that deletes it would break that land:\n%s", name, out)
	}
}

// B: the local ci/ID-failfirst, judged by the same content test.
func TestLandRemovesALocalFailFirstBranchThatWasRebased(t *testing.T) {
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	lgit(t, f.a.Cwd, "branch", "ci/"+id+"-failfirst", old)
	f.rebased(id, "", "2001-01-01T00:00:00")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if f.localHas("ci/"+id+"-failfirst") || !strings.Contains(out, "removed branch ci/"+id+"-failfirst") {
		t.Fatalf("the local ci/%s-failfirst is on main in another form and must go:\n%s", id, out)
	}
}

func TestLandKeepsALocalFailFirstBranchWithACommitMainLacks(t *testing.T) {
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	br := "ci/" + id + "-failfirst"
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", br, old)
	if err := os.WriteFile(filepath.Join(f.a.Cwd, "extra.txt"), []byte("extra\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", "a test main never got")
	extra := lgit(t, f.a.Cwd, "rev-parse", "--short", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	f.rebased(id, "", "")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.localHas(br) || !strings.Contains(out, "kept branch "+br) || !strings.Contains(out, extra) || !strings.Contains(out, "fix: ") {
		t.Fatalf("the local %s has a commit main lacks: keep it, name %s, fix: line:\n%s", br, extra, out)
	}
}

func TestLandKeepsALocalFailFirstBranchACheckoutHolds(t *testing.T) {
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	br := "ci/" + id + "-failfirst"
	lgit(t, f.a.Cwd, "branch", br, old)
	wt := filepath.Join(f.a.Cwd, ".hug", "wt", "ff-"+id)
	lgit(t, f.a.Cwd, "worktree", "add", "-q", wt, br)
	f.rebased(id, "", "2001-01-01T00:00:00")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.localHas(br) || !exists(wt) {
		t.Fatalf("a worktree has %s checked out: it must stay:\n%s", br, out)
	}
}
