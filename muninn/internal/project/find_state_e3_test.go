package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// gitArgs runs git in dir for finch's cases (jpt1cq, review of 40d2d948).
func gitArgs(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@example.invalid", "-c", "user.name=t", "-c", "protocol.file.allow=always"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// finch's review of 40d2d948: what changes a checkout's project without a
// change in the HEAD files the first state read. A shallow clone deepened
// (its root commit moves, HEAD does not) and a reftable repository (no ref
// files at all), each also from a linked worktree, whose .git file does not
// change. Each is found again once the 2 s memo that still serves a state
// hug cannot read has passed.
func TestFoundProjectAfterShallowCloneDeepened(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(src, 0o755)
	gitArgs(t, src, "init", "-q", "-b", "main")
	for _, m := range []string{"one", "two", "three"} {
		gitArgs(t, src, "commit", "-q", "--allow-empty", "-m", m)
	}
	dst := filepath.Join(t.TempDir(), "dst")
	gitArgs(t, filepath.Dir(dst), "clone", "-q", "--depth", "1", "file://"+src, dst)
	_, err := Find(dst, false)
	if err != nil {
		t.Fatal(err)
	}
	gitArgs(t, dst, "fetch", "-q", "--unshallow")
	time.Sleep(2100 * time.Millisecond) // past the old 2 s memo
	p2, err := Find(dst, false)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := findUncached(dst, false)
	if err != nil {
		t.Fatal(err)
	}
	if p2.ID != fresh.ID {
		t.Errorf("Find still answers the shallow clone's id %s after the history was deepened; git now says %s", p2.ID, fresh.ID)
	}
}

// A repository whose refs are in a reftable has no ref files: does the
// first commit on an unborn branch change gitState?
func TestFoundProjectReftableBranchWithAnotherRoot(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "rt")
	os.MkdirAll(dir, 0o755)
	if out, err := exec.Command("git", "-C", dir, "init", "-q", "-b", "main", "--ref-format=reftable").CombinedOutput(); err != nil {
		t.Skipf("this git has no reftable: %v %s", err, out)
	}
	gitArgs(t, dir, "commit", "-q", "--allow-empty", "-m", "one")
	_, err := Find(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	gitArgs(t, dir, "checkout", "-q", "--orphan", "other")
	gitArgs(t, dir, "commit", "-q", "--allow-empty", "-m", "another root")
	gitArgs(t, dir, "branch", "-q", "-D", "main")
	gitArgs(t, dir, "branch", "-q", "-m", "main")
	time.Sleep(2100 * time.Millisecond)
	p2, _ := Find(dir, false)
	fresh, _ := findUncached(dir, false)
	if p2.ID != fresh.ID {
		t.Errorf("reftable: main now has another root commit, Find still answers %s, git says %s", p2.ID, fresh.ID)
	}
}

// The same from a linked worktree, whose .git is a file (its stat does not
// move when the repository changes).
func TestFoundProjectWorktreeAfterShallowCloneDeepened(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(src, 0o755)
	gitArgs(t, src, "init", "-q", "-b", "main")
	for _, m := range []string{"one", "two", "three"} {
		gitArgs(t, src, "commit", "-q", "--allow-empty", "-m", m)
	}
	dst := filepath.Join(t.TempDir(), "dst")
	gitArgs(t, filepath.Dir(dst), "clone", "-q", "--depth", "1", "file://"+src, dst)
	wt := filepath.Join(t.TempDir(), "wt")
	gitArgs(t, dst, "worktree", "add", "-q", "--detach", wt)
	_, err := Find(wt, false)
	if err != nil {
		t.Fatal(err)
	}
	gitArgs(t, dst, "fetch", "-q", "--unshallow")
	time.Sleep(2100 * time.Millisecond)
	p2, _ := Find(wt, false)
	fresh, _ := findUncached(wt, false)
	if p2.ID != fresh.ID {
		t.Errorf("worktree: Find still answers the shallow id %s after the history was deepened; git now says %s", p2.ID, fresh.ID)
	}
}

func TestFoundProjectReftableWorktreeOrphan(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "rt")
	os.MkdirAll(dir, 0o755)
	if out, err := exec.Command("git", "-C", dir, "init", "-q", "-b", "main", "--ref-format=reftable").CombinedOutput(); err != nil {
		t.Skipf("this git has no reftable: %v %s", err, out)
	}
	gitArgs(t, dir, "commit", "-q", "--allow-empty", "-m", "one")
	wt := filepath.Join(t.TempDir(), "wt")
	gitArgs(t, dir, "worktree", "add", "-q", "-b", "topic", wt)
	_, err := Find(wt, false)
	if err != nil {
		t.Fatal(err)
	}
	gitArgs(t, wt, "checkout", "-q", "--orphan", "fresh")
	gitArgs(t, wt, "commit", "-q", "--allow-empty", "-m", "another root")
	time.Sleep(2100 * time.Millisecond)
	p2, _ := Find(wt, false)
	fresh, _ := findUncached(wt, false)
	if p2.ID != fresh.ID {
		t.Errorf("reftable worktree on a branch with another root: Find still answers %s, git says %s", p2.ID, fresh.ID)
	}
}
