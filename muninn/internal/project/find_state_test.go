package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@example.invalid", "-c", "user.name=t"}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// jpt1cq: a found project is kept, with no git process, while the checkout
// is unchanged, and found again as soon as it changes: never stale. Each
// change below is seen at once (no 2 s wait, no forgetFinds).
func TestFoundProjectKeptOnlyWhileCheckoutUnchanged(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	first, err := Find(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	before := GitRuns.Load()
	if p, err := Find(dir, false); err != nil || p.ID != first.ID {
		t.Fatalf("again: %+v %v, want %s", p, err, first.ID)
	}
	if n := GitRuns.Load() - before; n != 0 {
		t.Errorf("an unchanged checkout was looked up again with %d git processes, want 0", n)
	}
	// A new commit: HEAD moved, so the project is found again (same root).
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "second")
	before = GitRuns.Load()
	if p, err := Find(dir, false); err != nil || p.ID != first.ID {
		t.Fatalf("after a commit: %+v %v, want %s", p, err, first.ID)
	}
	if n := GitRuns.Load() - before; n == 0 {
		t.Errorf("after a new commit the project was not looked up again")
	}
	// The repository replaced by another history: another project, at once.
	if err := os.RemoveAll(filepath.Join(dir, ".git")); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "another root")
	other, err := Find(dir, false)
	if err != nil || other.ID == first.ID {
		t.Fatalf("after the repository was replaced: %+v %v, want an id other than %s", other, err, first.ID)
	}
	// An id file written beside .git wins, at once.
	if err := os.MkdirAll(filepath.Join(dir, ".muninn"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".muninn", "project"), []byte("jpt1cq-fixed-id\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, err := Find(dir, false); err != nil || p.ID != "jpt1cq-fixed-id" {
		t.Fatalf("after .muninn/project was written: %+v %v, want jpt1cq-fixed-id", p, err)
	}
}

// A checkout of another branch with another root (an orphan branch) is
// another HEAD: the project is found again from it.
func TestFoundProjectFollowsBranchCheckout(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	first, err := Find(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	branch, err := exec.Command("git", "-C", dir, "symbolic-ref", "--short", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "checkout", "-q", "--orphan", "other")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "orphan root")
	p, err := Find(dir, false)
	if err != nil || p.ID == first.ID {
		t.Fatalf("on an orphan branch: %+v %v, want an id other than %s", p, err, first.ID)
	}
	gitIn(t, dir, "pack-refs", "--all") // the ref now lives in packed-refs only
	gitIn(t, dir, "checkout", "-q", strings.TrimSpace(string(branch)))
	if back, err := Find(dir, false); err != nil || back.ID != first.ID {
		t.Fatalf("back on the first branch (packed ref): %+v %v, want %s", back, err, first.ID)
	}
}

// In a linked worktree .git is a file that never changes and HEAD names the
// same branch throughout: only the commit the branch points to tells that
// the checkout now has another history, in a loose ref or, once packed, in
// packed-refs alone.
func TestFoundProjectInWorktreeFollowsItsBranch(t *testing.T) {
	main := t.TempDir()
	gitInit(t, main)
	def, err := exec.Command("git", "-C", main, "symbolic-ref", "--short", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, main, "checkout", "-q", "--orphan", "b")
	gitIn(t, main, "commit", "-q", "--allow-empty", "-m", "root B")
	gitIn(t, main, "checkout", "-q", strings.TrimSpace(string(def)))
	rev := func(r string) string {
		b, err := exec.Command("git", "-C", main, "rev-parse", r).Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	a, b := rev("HEAD"), rev("b")
	wt := filepath.Join(t.TempDir(), "wt")
	gitIn(t, main, "worktree", "add", "-q", "-b", "w", wt, a)
	onA, err := Find(wt, false)
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, main, "update-ref", "refs/heads/w", b) // a loose ref, now another history
	onB, err := Find(wt, false)
	if err != nil || onB.ID == onA.ID {
		t.Fatalf("branch w moved to another root: %+v %v, want an id other than %s", onB, err, onA.ID)
	}
	gitIn(t, main, "pack-refs", "--all")
	if packed, err := Find(wt, false); err != nil || packed.ID != onB.ID { // w on B, packed
		t.Fatalf("branch w packed on B: %+v %v, want %s", packed, err, onB.ID)
	}
	gitIn(t, main, "update-ref", "refs/heads/w", a)
	gitIn(t, main, "pack-refs", "--all") // w back on the first root, in packed-refs only
	if _, err := os.Stat(filepath.Join(main, ".git", "refs", "heads", "w")); err == nil {
		t.Fatal("precondition: w should be in packed-refs only")
	}
	if back, err := Find(wt, false); err != nil || back.ID != onA.ID {
		t.Fatalf("branch w back on the first root (packed): %+v %v, want %s", back, err, onA.ID)
	}
}
