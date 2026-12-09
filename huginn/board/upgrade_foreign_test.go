package board_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// yffd5b: a checkout at .hug/memory or .hug/tasks whose HEAD names the old
// branch, unborn, but which is another repository's (its own git init, or
// its .git a file naming another repository's gitdir) is no upgrade work
// here: hug upgrade leaves it alone and says nothing to do, so a notice
// would nag with a fix that does nothing.
func TestUpgradeWorkForeignUnbornCheckout(t *testing.T) {
	for _, kind := range []string{"init", "separate-gitdir", "worktree"} {
		t.Run("memory "+kind, func(t *testing.T) {
			repo, _ := upgradeBoard(t)
			foreignCheckout(t, filepath.Join(repo, ".hug", "memory"), "muninn-notes", kind)
			if w := upgradeOf(t, repo); w.Memory || w.Pending() || w.Line() != "" {
				t.Fatalf("another repository's unborn muninn-notes at .hug/memory (%s) counted: %+v %q", kind, w, w.Line())
			}
		})
		t.Run("tasks "+kind, func(t *testing.T) {
			repo := t.TempDir()
			git(t, repo, "init", "-q", "-b", "main")
			git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
			foreignCheckout(t, filepath.Join(repo, ".hug", "tasks"), "huginn", kind)
			// Only the branch: a folder at .hug/tasks without hug.toml reads as
			// layout 1, a separate matter from whose checkout it is.
			if w := upgradeOf(t, repo); w.Branch || strings.Contains(w.Line(), "huginn") {
				t.Fatalf("another repository's unborn huginn at .hug/tasks (%s) counted: %+v %q", kind, w, w.Line())
			}
		})
	}
}

// foreignCheckout makes dir a checkout of another repository, on branch,
// unborn: its own git init (a .git folder), its own repository with the
// gitdir elsewhere (a .git file), or a worktree of another repository.
func foreignCheckout(t *testing.T, dir, branch, kind string) {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	switch kind {
	case "init":
		git(t, filepath.Dir(other), "init", "-q", "-b", branch, dir)
	case "separate-gitdir":
		git(t, filepath.Dir(other), "init", "-q", "-b", branch, "--separate-git-dir", other, dir)
	case "worktree":
		git(t, filepath.Dir(other), "init", "-q", "-b", "main", other)
		git(t, other, "commit", "-q", "--allow-empty", "-m", "other")
		git(t, other, "worktree", "add", "-q", "--orphan", "-b", branch, dir)
	}
	if kind != "init" {
		if b, err := os.ReadFile(filepath.Join(dir, ".git")); err != nil || !strings.HasPrefix(string(b), "gitdir: ") {
			t.Fatalf("fixture: %s/.git is no gitdir file: %v %q", dir, err, b)
		}
	}
	if got := strings.TrimSpace(gitOut(t, dir, "symbolic-ref", "HEAD")); got != "refs/heads/"+branch {
		t.Fatalf("fixture: %s HEAD is %q", dir, got)
	}
}
