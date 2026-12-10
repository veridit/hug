package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/muninn/internal/project"
)

func gitAt(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@example.invalid", "-c", "user.name=t", "-c", "protocol.file.allow=always", "-c", "maintenance.auto=false"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("git %v: %v %s", args, err, out)
	}
}

// jpt1cq: the branch a remember records is read from the checkout's files,
// fresh on every call, and says what git says: gitbranch.Where and
// DefaultBranch, in every layout ReadPlace accepts.
func TestBranchFromFilesIsWhatGitSays(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	os.MkdirAll(filepath.Join(src, "sub"), 0o755)
	gitAt(t, src, "init", "-q", "-b", "main")
	gitAt(t, src, "commit", "-q", "--allow-empty", "-m", "one")
	clone := filepath.Join(base, "clone")
	gitAt(t, base, "clone", "-q", "file://"+src, clone)
	trunk := filepath.Join(base, "trunk")
	os.MkdirAll(trunk, 0o755)
	gitAt(t, trunk, "init", "-q", "-b", "trunk")
	gitAt(t, trunk, "commit", "-q", "--allow-empty", "-m", "one")
	cloneTrunk := filepath.Join(base, "clone-trunk") // origin/HEAD -> trunk, no main or master
	gitAt(t, base, "clone", "-q", "file://"+trunk, cloneTrunk)
	wt := filepath.Join(base, "wt")
	gitAt(t, src, "worktree", "add", "-q", "-b", "feat/x", wt)
	wtd := filepath.Join(base, "wtd")
	gitAt(t, src, "worktree", "add", "-q", "--detach", wtd)
	check := func(what, dir string) {
		t.Helper()
		want, err := gitbranch.Where(dir)
		if err != nil {
			t.Fatalf("%s: gitbranch.Where: %v", what, err)
		}
		got, ok := project.ReadPlace(dir)
		if !ok {
			t.Fatalf("%s: ReadPlace could not read it", what)
		}
		if got.Branch != want.Branch || got.Worktree != want.Worktree || got.Main != want.Main || got.Linked != want.Linked {
			t.Errorf("%s: from files %+v, git says %+v", what, got, want)
		}
		wd := gitbranch.DefaultBranch(want.Main)
		if d, ok := project.ReadDefaultBranch(want.Main); !ok || d != wd {
			t.Errorf("%s: default branch from files %q (%v), git says %q", what, d, ok, wd)
		}
		if w, g := WorkBranch(dir), workBranchByGit(dir); w != g {
			t.Errorf("%s: WorkBranch %q, by git %q", what, w, g)
		}
	}
	check("main checkout on main", src)
	check("a subfolder", filepath.Join(src, "sub"))
	check("a clone (origin/HEAD)", clone)
	check("a repository whose branch is trunk", trunk)
	check("a clone whose origin's default is trunk", cloneTrunk)
	check("a linked worktree on feat/x", wt)
	check("a detached linked worktree", wtd)
	gitAt(t, src, "checkout", "-q", "-b", "topic")
	check("the main checkout on a feature branch", src)
	gitAt(t, src, "checkout", "-q", "--detach")
	check("the main checkout detached", src)
	gitAt(t, src, "checkout", "-q", "main")
	gitAt(t, src, "pack-refs", "--all")
	check("refs packed", src)
	check("a linked worktree, refs packed", wt)
}

// workBranchByGit is WorkBranch as it was, asking git (the reference).
func workBranchByGit(cwd string) string {
	here, err := gitbranch.Where(cwd)
	if err != nil || here.Branch == "" {
		return ""
	}
	if here.Linked {
		return here.Branch
	}
	if d := gitbranch.DefaultBranch(here.Main); d != "" && here.Branch != d {
		return here.Branch
	}
	return ""
}
