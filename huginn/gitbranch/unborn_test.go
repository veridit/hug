package gitbranch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// yffd5b, crab ruling 3: HeadBranch reads the branch a checkout names from
// its files, unborn or not: a relative gitdir in .git, a CRLF in HEAD, and
// a detached HEAD (a hash, so no branch and nothing unborn).
func TestHeadBranchFromFiles(t *testing.T) {
	root := t.TempDir()
	run(t, root, "init", "-q", "-b", "main")
	run(t, root, "commit", "-q", "--allow-empty", "-m", "code")
	if got := HeadBranch(root); got != "main" {
		t.Fatalf("main worktree (.git folder): %q", got)
	}
	unborn := filepath.Join(root, ".hug", "memory")
	run(t, root, "worktree", "add", "-q", "--orphan", "-b", "muninn-notes", unborn)
	if got := HeadBranch(unborn); got != "muninn-notes" {
		t.Fatalf("unborn, absolute gitdir: %q", got)
	}
	gitdir := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(headFile(t, filepath.Join(unborn, ".git"))), "gitdir:"))

	// Relative from the real path, as git reads it: macOS's temp dir is
	// under /var, a symlink to /private/var (CI 48196922756).
	realDir, err := filepath.EvalSymlinks(unborn)
	if err != nil {
		t.Fatal(err)
	}
	realGitdir, err := filepath.EvalSymlinks(gitdir)
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(realDir, realGitdir)
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, filepath.Join(unborn, ".git"), "gitdir: "+filepath.ToSlash(rel)+"\n")
	if got := run(t, unborn, "symbolic-ref", "HEAD"); got != "refs/heads/muninn-notes" {
		t.Fatalf("fixture: git does not read the relative gitdir: %q", got)
	}
	if got := HeadBranch(unborn); got != "muninn-notes" {
		t.Fatalf("relative gitdir: %q", got)
	}

	putFile(t, filepath.Join(gitdir, "HEAD"), "ref: refs/heads/muninn-notes\r\n")
	if got := HeadBranch(unborn); got != "muninn-notes" {
		t.Fatalf("CRLF in HEAD: %q", got)
	}

	detached := filepath.Join(root, "detached")
	run(t, root, "worktree", "add", "-q", "--detach", detached, "HEAD")
	if got := HeadBranch(detached); got != "" {
		t.Fatalf("detached HEAD: %q, want none", got)
	}
	if got := HeadBranch(filepath.Join(root, "nowhere")); got != "" {
		t.Fatalf("no checkout: %q, want none", got)
	}
}

func headFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func putFile(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}
