package cli

import (
	"os"
	"os/exec"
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
	t.Parallel()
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

// The rebase changed the patch (a conflict resolved by hand, or an amend with
// unrelated content): --amend --no-edit keeps the subject and the author
// date, so they prove nothing. Every unmatched patch is kept and named.
func TestLandKeepsAFailFirstBranchWhosePatchChangedInTheRebase(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	f.pushRef(old, "ci/"+id+"-failfirst")
	f.rebased(id, "feature, resolved\n", "")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.remoteHas("ci/"+id+"-failfirst") || !strings.Contains(out, "kept origin/ci/"+id+"-failfirst") || !strings.Contains(out, old[:7]) {
		t.Fatalf("a patch main lacks must keep the branch and name %s:\n%s", old[:7], out)
	}
	noDestructiveFix(t, out)
}

// noDestructiveFix: a fix: line inspects; it never deletes.
func noDestructiveFix(t *testing.T, out string) {
	t.Helper()
	for _, bad := range []string{"branch -D", "branch -d", "--delete", "worktree remove", "push --force"} {
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "fix: ") && strings.Contains(l, bad) {
				t.Fatalf("a fix: line must inspect, not delete (%q):\n%s", bad, out)
			}
		}
	}
}

// gitFailing puts a git on PATH that fails the land environment's git
// (recognised by its -c merge.conflictStyle=merge) when its arguments hold
// every word of words, as a git that cannot do the one thing would.
func (f *landFix) gitFailing(words ...string) {
	f.t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		f.t.Fatal(err)
	}
	dir := filepath.Join(f.root, "failgit")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		f.t.Fatal(err)
	}
	cond := "[ -n \"$land\" ]"
	for _, w := range words {
		cond += " && case \" $* \" in *\" " + w + " \"*) true;; *) false;; esac"
	}
	script := "#!/bin/sh\nland=; for a in \"$@\"; do [ \"$a\" = merge.conflictStyle=merge ] && land=1; done\nif " + cond + "; then echo \"fatal: injected failure\" >&2; exit 128; fi\nexec \"" + real + "\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		f.t.Fatal(err)
	}
	f.t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// Check 2: a fail-first branch with a commit main lacks stays, and the line
// names that commit.
func TestLandKeepsAFailFirstBranchWithACommitMainLacks(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

// A stopped or earlier batch land leaves ci/A-B-land, and a batch that runs
// now leaves the same kind of name. Any ci/...-land or ...-failfirst branch
// holding the task's id as a whole token goes when every commit on it is on
// main; a branch with a commit main lacks may be a land that runs now: it
// stays and nothing is said about it.
func TestLandRemovesABatchLandBranchWhoseCommitsAreOnMain(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

// A merge has no patch id: git cherry prints nothing for it. A fail-first
// branch whose merge adds a file main lacks is kept and the merge is named.
func TestLandKeepsAFailFirstBranchWhoseMergeAddsWhatMainLacks(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	f.rebased(id, "", "2001-01-01T00:00:00") // main now holds moved.txt and the task's patch
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", "ff-merge", old)
	lgit(t, f.a.Cwd, "merge", "-q", "--no-ff", "--no-commit", "main")
	if err := os.WriteFile(filepath.Join(f.a.Cwd, "only-in-merge.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", "merge main into the tests")
	merge := lgit(t, f.a.Cwd, "rev-parse", "--short", "HEAD")
	if lgit(t, f.a.Cwd, "cherry", "main", "HEAD") == "" {
		t.Log("git cherry prints nothing for the merge, as the case needs")
	}
	lgit(t, f.a.Cwd, "push", "-q", "origin", "HEAD:refs/heads/ci/"+id+"-failfirst")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.remoteHas("ci/"+id+"-failfirst") || !strings.Contains(out, "kept origin/ci/"+id+"-failfirst") || !strings.Contains(out, merge) {
		t.Fatalf("a merge main may lack must keep the branch and name %s:\n%s", merge, out)
	}
	noDestructiveFix(t, out)
}

// git cherry compares patch ids, which ignore whitespace and are blind to
// more: a string "a b" and "ab" have one patch id. Only a byte-identical
// record (paths, modes, both blob ids) on main proves a commit landed.
func TestLandJudgesAFailFirstCommitByItsExactContent(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                string
		mainBytes, ffBytes  string
		mainMode, ffMode    os.FileMode
		kept                bool
		cherryCallsItLanded bool
	}{
		{name: "whitespace in a string", mainBytes: "const word = \"ab\"\n", ffBytes: "const word = \"a b\"\n", mainMode: 0o644, ffMode: 0o644, kept: true, cherryCallsItLanded: true},
		{name: "binary file that differs", mainBytes: "\x00ab\x01", ffBytes: "\x00a b\x01", mainMode: 0o644, ffMode: 0o644, kept: true},
		{name: "mode change", mainBytes: "echo hi\n", ffBytes: "echo hi\n", mainMode: 0o644, ffMode: 0o755, kept: true},
		{name: "identical text", mainBytes: "const word = \"ab\"\n", ffBytes: "const word = \"ab\"\n", mainMode: 0o644, ffMode: 0o644},
		{name: "identical binary and mode", mainBytes: "\x00ab\x01", ffBytes: "\x00ab\x01", mainMode: 0o755, ffMode: 0o755},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newLandFix(t, "")
			id, old := f.task("Feature", "feature.txt", "feature\n")
			// main gets a commit editing base.txt (it exists on both sides: a new file has another patch id), as its own commit
			lgit(t, f.other, "pull", "-q", "origin", "main")
			if err := os.WriteFile(filepath.Join(f.other, "base.txt"), []byte(c.mainBytes), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(filepath.Join(f.other, "base.txt"), c.mainMode); err != nil { // WriteFile keeps the mode of a file that exists
				t.Fatal(err)
			}
			lgit(t, f.other, "add", "-A")
			lgit(t, f.other, "commit", "-q", "-m", "edit base")
			lgit(t, f.other, "push", "-q", "origin", "HEAD:main")
			// the fail-first branch holds the task's commit and an edit of base.txt
			lgit(t, f.a.Cwd, "checkout", "-q", "-b", "ff-blob", old)
			if err := os.WriteFile(filepath.Join(f.a.Cwd, "base.txt"), []byte(c.ffBytes), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(filepath.Join(f.a.Cwd, "base.txt"), c.ffMode); err != nil {
				t.Fatal(err)
			}
			lgit(t, f.a.Cwd, "add", "-A")
			lgit(t, f.a.Cwd, "commit", "-q", "-m", "edit base")
			blob := lgit(t, f.a.Cwd, "rev-parse", "--short", "HEAD")
			lgit(t, f.a.Cwd, "push", "-q", "origin", "HEAD:refs/heads/ci/"+id+"-failfirst")
			lgit(t, f.a.Cwd, "checkout", "-q", "main")
			f.rebased(id, "", "2001-01-01T00:00:00")
			if c.cherryCallsItLanded {
				if got := lgit(t, f.a.Cwd, "cherry", "origin/main", "ff-blob"); !strings.Contains(got, "- "+lgit(t, f.a.Cwd, "rev-parse", "ff-blob")) {
					t.Fatalf("the case needs git cherry to call the edit landed ('- SHA'), it said:\n%s", got)
				}
			}
			code, out := f.land(id)
			if code != 0 {
				t.Fatalf("land: exit %d\n%s", code, out)
			}
			name := "ci/" + id + "-failfirst"
			if c.kept {
				if !f.remoteHas(name) || !strings.Contains(out, "kept origin/"+name) || !strings.Contains(out, blob) {
					t.Fatalf("content main lacks: %s must stay and the line name %s:\n%s", name, blob, out)
				}
				noDestructiveFix(t, out)
			} else if f.remoteHas(name) {
				t.Fatalf("every commit on %s is on main byte for byte; it must go:\n%s", name, out)
			}
		})
	}
}

// A comparison that fails is not a proof: the branch stays, never reads as
// landed.
func TestLandKeepsAFailFirstBranchWhenTheComparisonFails(t *testing.T) {
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	f.pushRef(old, "ci/"+id+"-failfirst")
	f.rebased(id, "", "2001-01-01T00:00:00") // its records match main
	f.gitFailing("rev-list", "--no-merges")  // the read of the commits only main lacks
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.remoteHas("ci/"+id+"-failfirst") || !strings.Contains(out, "cannot compare") {
		t.Fatalf("a failed comparison must keep the branch and say it could not compare:\n%s", out)
	}
	noDestructiveFix(t, out)
}

// When git cannot list the worktrees, no local ref is removed: one of them
// may be checked out.
func TestLandRemovesNoLocalRefWhenTheWorktreeListFails(t *testing.T) {
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	br := "ci/" + id + "-failfirst"
	lgit(t, f.a.Cwd, "branch", br, old)
	f.rebased(id, "", "2001-01-01T00:00:00")
	f.gitFailing("worktree", "list")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.localHas(br) || !f.localHas(id) || !strings.Contains(out, "cannot list") {
		t.Fatalf("with no worktree list %s and %s must stay, and the output say so:\n%s", br, id, out)
	}
	noDestructiveFix(t, out)
}

// B: the local ci/ID-failfirst, judged by the same content test.
func TestLandRemovesALocalFailFirstBranchThatWasRebased(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	noDestructiveFix(t, out)
}

func TestLandKeepsALocalFailFirstBranchACheckoutHolds(t *testing.T) {
	t.Parallel()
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
	noDestructiveFix(t, out)
}

// An empty commit has the empty record, which every empty commit shares: it
// proves nothing, so a branch holding one main "has" is kept.
func TestLandKeepsAFailFirstBranchWithAnEmptyCommit(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	lgit(t, f.other, "pull", "-q", "origin", "main")
	lgit(t, f.other, "commit", "-q", "--allow-empty", "-m", "nothing")
	lgit(t, f.other, "push", "-q", "origin", "HEAD:main")
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", "ff-empty", old)
	lgit(t, f.a.Cwd, "commit", "-q", "--allow-empty", "-m", "nothing")
	empty := lgit(t, f.a.Cwd, "rev-parse", "--short", "HEAD")
	lgit(t, f.a.Cwd, "push", "-q", "origin", "HEAD:refs/heads/ci/"+id+"-failfirst")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	f.rebased(id, "", "2001-01-01T00:00:00")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.remoteHas("ci/"+id+"-failfirst") || !strings.Contains(out, empty) {
		t.Fatalf("an empty commit proves nothing: keep the branch and name %s:\n%s", empty, out)
	}
}

// A record's last path may end in a space: trimming the output lost it, and
// "file" and "file " (same bytes) read as one change.
func TestLandKeepsAFailFirstBranchWhosePathEndsInASpace(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, old := f.task("Feature", "feature.txt", "feature\n")
	lgit(t, f.other, "pull", "-q", "origin", "main")
	if err := os.WriteFile(filepath.Join(f.other, "file"), []byte("same bytes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.other, "add", "-A")
	lgit(t, f.other, "commit", "-q", "-m", "add file")
	lgit(t, f.other, "push", "-q", "origin", "HEAD:main")
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", "ff-space", old)
	if err := os.WriteFile(filepath.Join(f.a.Cwd, "file "), []byte("same bytes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", "add file")
	sp := lgit(t, f.a.Cwd, "rev-parse", "--short", "HEAD")
	lgit(t, f.a.Cwd, "push", "-q", "origin", "HEAD:refs/heads/ci/"+id+"-failfirst")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	f.rebased(id, "", "2001-01-01T00:00:00")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !f.remoteHas("ci/"+id+"-failfirst") || !strings.Contains(out, sp) {
		t.Fatalf("a file named %q is not %q: keep the branch and name %s:\n%s", "file ", "file", sp, out)
	}
}
