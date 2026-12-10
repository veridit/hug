package project

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// crab 08:08 on finch's review of 40d2d948: a plain folder that becomes a
// checkout (git init and a commit, or a clone) is seen at once, not after a
// memo of the plain folder runs out.
func TestFoundProjectPlainFolderBecomesCheckout(t *testing.T) {
	for _, how := range []string{"init", "clone"} {
		t.Run(how, func(t *testing.T) {
			dir := t.TempDir()
			plain, err := Find(dir, true) // a plain folder: an id file is made
			if err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(filepath.Join(dir, ".muninn")); err != nil {
				t.Fatal(err)
			}
			if how == "init" {
				gitInit(t, dir)
			} else {
				src := filepath.Join(t.TempDir(), "src")
				os.MkdirAll(src, 0o755)
				gitInit(t, src)
				if err := os.Remove(dir); err != nil {
					t.Fatal(err)
				}
				gitArgs(t, filepath.Dir(dir), "clone", "-q", "file://"+src, dir)
			}
			p, err := Find(dir, true)
			if err != nil || p.ID == plain.ID || p.Notes == "" {
				t.Fatalf("after git %s: %+v %v, want the checkout's project, not the plain folder's %s", how, p, err, plain.ID)
			}
		})
	}
}

// A project found in a checkout is not reused once .git is gone, not even
// within the memo's 2 s (finch C9).
func TestFoundProjectGoneWithItsGit(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	if _, err := Find(dir, false); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, ".git")); err != nil {
		t.Fatal(err)
	}
	if p, err := Find(dir, false); !errors.Is(err, ErrNoProject) {
		t.Fatalf("after .git was removed: %+v %v, want ErrNoProject", p, err)
	}
}

// GIT_DIR names the repository, as for git itself: hug never reads a state
// from the .git it would find by walking up (finch C6), so a GIT_DIR moved to
// another repository is seen once the 2 s memo has run out.
func TestFoundProjectHonoursGitDir(t *testing.T) {
	dir, a, b := t.TempDir(), t.TempDir(), t.TempDir()
	gitArgs(t, dir, "init", "-q") // the .git a walk would find
	gitArgs(t, dir, "commit", "-q", "--allow-empty", "-m", "dir's own root")
	gitInit(t, a)
	gitArgs(t, b, "init", "-q")
	gitArgs(t, b, "commit", "-q", "--allow-empty", "-m", "another root")
	clock := time.Now()
	findNow = func() time.Time { return clock }
	t.Cleanup(func() { findNow = time.Now })
	t.Setenv("GIT_DIR", filepath.Join(a, ".git"))
	pa, err := Find(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_DIR", filepath.Join(b, ".git"))
	clock = clock.Add(3 * time.Second)
	pb, err := Find(dir, false)
	if err != nil || pb.ID == pa.ID {
		t.Fatalf("GIT_DIR moved to another repository: %+v %v, want an id other than %s", pb, err, pa.ID)
	}
	os.Unsetenv("GIT_DIR") // unset, not empty (t.Setenv restores it after)
	own, err := Find(dir, false)
	if err != nil || own.ID == pa.ID || own.ID == pb.ID {
		t.Fatalf("GIT_DIR unset: %+v %v, want dir's own repository", own, err)
	}
}

// Outside a checkout a found project is reused for 2 s and found again
// after (finch C7), with the memo's clock moved instead of waiting.
func TestFoundProjectPlainFolderReusedTwoSeconds(t *testing.T) {
	dir := t.TempDir()
	clock := time.Now()
	findNow = func() time.Time { return clock }
	t.Cleanup(func() { findNow = time.Now })
	first, err := Find(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".muninn", "project"), []byte("jpt1cq-replaced\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	clock = clock.Add(time.Second)
	if p, err := Find(dir, true); err != nil || p.ID != first.ID {
		t.Fatalf("1 s later: %+v %v, want the kept %s", p, err, first.ID)
	}
	clock = clock.Add(2 * time.Second)
	if p, err := Find(dir, true); err != nil || p.ID != "jpt1cq-replaced" {
		t.Fatalf("3 s later: %+v %v, want jpt1cq-replaced", p, err)
	}
}

// finch's review of eae1a572 (1): the common git dir's mtime on its own, from
// a linked worktree, whose .git file, HEAD and shallow file do not change: a
// file added to the common git dir (as git does when it packs refs or adds a
// worktree) changes the state, so the project is found again.
func TestCheckoutStateSeesTheCommonGitDir(t *testing.T) {
	main := t.TempDir()
	gitInit(t, main)
	wt := filepath.Join(t.TempDir(), "wt")
	gitArgs(t, main, "worktree", "add", "-q", "--detach", wt)
	before, ok := gitState(wt)
	if !ok {
		t.Fatal("the worktree's state cannot be read")
	}
	time.Sleep(10 * time.Millisecond) // an mtime that can differ
	if err := os.WriteFile(filepath.Join(main, ".git", "jpt1cq-added"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	after, ok := gitState(wt)
	if !ok || after == before {
		t.Fatalf("a file added to the common git dir left the worktree's state as it was (%v)", ok)
	}
}
