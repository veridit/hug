package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/internal/gitquiet"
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

// finch's review of dbf631a2: the layouts ReadPlace leaves to git (a
// reftable repository, a submodule, a worktree of a bare repository) are
// not read from files (ok false), and the branch WorkBranch records there is
// still what git says; a repository with both main and master and no
// origin/HEAD defaults to main, as git's lookup does.
func TestBranchFallsBackToGitWhereFilesCannotTell(t *testing.T) {
	base := t.TempDir()
	declines := func(what, dir string) {
		t.Helper()
		if p, ok := project.ReadPlace(dir); ok {
			t.Errorf("%s: ReadPlace read it from files (%+v), want git asked", what, p)
		}
		want, err := gitbranch.Where(dir)
		if err != nil {
			t.Fatalf("%s: gitbranch.Where: %v", what, err)
		}
		if d, ok := project.ReadDefaultBranch(want.Main); ok && d != gitbranch.DefaultBranch(want.Main) {
			t.Errorf("%s: default branch from files %q, git says %q", what, d, gitbranch.DefaultBranch(want.Main))
		}
		got, err := where(dir)
		if err != nil || got != want {
			t.Errorf("%s: where %+v (%v), git says %+v", what, got, err, want)
		}
		if w, g := WorkBranch(dir), workBranchByGit(dir); w != g {
			t.Errorf("%s: WorkBranch %q, by git %q", what, w, g)
		}
	}
	// A reftable repository: HEAD names refs/heads/.invalid and no ref file exists.
	rt := filepath.Join(base, "reftable")
	os.MkdirAll(rt, 0o755)
	if out, err := exec.Command("git", "-C", rt, "init", "-q", "-b", "main", "--ref-format=reftable").CombinedOutput(); err == nil {
		gitAt(t, rt, "commit", "-q", "--allow-empty", "-m", "one")
		gitAt(t, rt, "checkout", "-q", "-b", "topic")
		declines("a reftable repository on topic", rt)
		if d, ok := project.ReadDefaultBranch(rt); ok {
			t.Errorf("a reftable repository: default branch read from files (%q), want git asked", d)
		}
	} else {
		t.Logf("this git has no reftable (%v %s); that case is not run", err, out)
	}
	// A submodule: its .git file points into the superproject's .git/modules.
	sub, super := filepath.Join(base, "subsrc"), filepath.Join(base, "super")
	os.MkdirAll(sub, 0o755)
	os.MkdirAll(super, 0o755)
	gitAt(t, sub, "init", "-q", "-b", "main")
	gitAt(t, sub, "commit", "-q", "--allow-empty", "-m", "sub")
	gitAt(t, super, "init", "-q", "-b", "main")
	gitAt(t, super, "commit", "-q", "--allow-empty", "-m", "super")
	gitAt(t, super, "submodule", "add", "-q", "file://"+sub, "mod")
	declines("a submodule", filepath.Join(super, "mod"))
	// A worktree of a bare repository: the common git dir is the bare one.
	bare := filepath.Join(base, "bare.git")
	gitAt(t, base, "clone", "-q", "--bare", "file://"+sub, bare)
	gitquiet.Remote(t, bare)
	bwt := filepath.Join(base, "bare-wt")
	gitAt(t, bare, "worktree", "add", "-q", "-b", "feat/y", bwt)
	declines("a worktree of a bare repository", bwt)
	// main and master both, no origin/HEAD: main.
	both := filepath.Join(base, "both")
	os.MkdirAll(both, 0o755)
	gitAt(t, both, "init", "-q", "-b", "master")
	gitAt(t, both, "commit", "-q", "--allow-empty", "-m", "one")
	gitAt(t, both, "branch", "main")
	if d, ok := project.ReadDefaultBranch(both); !ok || d != "main" || gitbranch.DefaultBranch(both) != "main" {
		t.Errorf("main and master, no origin/HEAD: from files %q (%v), git %q, want main", d, ok, gitbranch.DefaultBranch(both))
	}
}
