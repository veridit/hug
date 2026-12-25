package team

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
)

// bz2ae8 check 1: a built-in text names no scratch folder and no absolute
// home path: wren checked out a task inside the foreman's release worktree
// because common.md named it. Paths come from the first message instead.
func TestBuiltInTextsNameNoPath(t *testing.T) {
	texts := map[string]string{"common": defaultCommon}
	for _, role := range Roles {
		texts[role] = defaultText(role)
	}
	for name, text := range texts {
		for _, bad := range []string{"/.jcode/scratch/", "/Users/", "/home/", "rel-"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s.md names %q", name, bad)
			}
		}
	}
}

// bz2ae8 check 2: the first message of a member shows the worktree command
// with this project's folder, the member's name and the task.
func TestFirstMessageShowsTheWorktreeCommand(t *testing.T) {
	r := newRig(t)
	repo := filepath.Join(filepath.Dir(r.c.Cwd), "proj")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.c.Cwd, r.c.Task = repo, "wm44xf"
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	msg := r.exec[0][len(r.exec[0])-1]
	want := worktreeShell(repo, "wren", "wm44xf")
	if !strings.Contains(want, filepath.Join(repo, ".hug", "wt", "wren-wm44xf")) {
		t.Fatalf("the worktree is not under REPO/.hug/wt/NAME-ID: %s", want)
	}
	if !strings.Contains(msg, want) || !strings.Contains(msg, "The project folder is "+repo+";") {
		t.Fatalf("first message lacks %q:\n%s", want, msg)
	}
	// Without a task the command says ID.
	if m := startMessage("wren", "engineer", "", "", "", repo, "", false, false); !strings.Contains(m, ".hug/wt/wren-ID -b ID origin/main") {
		t.Fatalf("no task: %s", m)
	}
	// No repository: no command to run.
	if m := startMessage("wren", "engineer", "", "", "", "", "", false, false); strings.Contains(m, "worktree add") {
		t.Fatalf("no repo, yet a worktree command: %s", m)
	}
}

// A member started from its own linked worktree is told the main checkout,
// never its own worktree, as the project folder.
func TestRepoRootOfALinkedWorktree(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main")
	wt := filepath.Join(dir, "wt")
	if err := os.MkdirAll(filepath.Join(main, ".git", "worktrees", "wt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(wt, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitdir := filepath.Join(main, ".git", "worktrees", "wt")
	if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+gitdir+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := repoRoot(filepath.Join(wt, "sub")); got != main {
		t.Fatalf("repoRoot from a linked worktree = %q, want %q", got, main)
	}
	if got := repoRoot(filepath.Join(main, ".git")); got != main {
		t.Fatalf("repoRoot in the main checkout = %q, want %q", got, main)
	}
	if got := repoRoot(t.TempDir()); got != "" {
		t.Fatalf("repoRoot outside a repository = %q", got)
	}
}

// bz2ae8 amend (crab): the command works with a new branch, and with a branch
// that exists locally or only on origin (an amend round), never resetting it.
func TestWorktreeCommandWorksWhenTheBranchExists(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the command is for sh")
	}
	git := func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	dir := t.TempDir()
	origin, repo := filepath.Join(dir, "origin.git"), filepath.Join(dir, "repo")
	git(dir, "init", "-q", "--bare", "-b", "main", origin)
	gitquiet.Remote(t, origin)
	git(dir, "clone", "-q", origin, repo)
	git(repo, "checkout", "-q", "-b", "main")
	git(repo, "commit", "-q", "--allow-empty", "-m", "base")
	git(repo, "push", "-q", "origin", "main")
	run := func(task string) string {
		t.Helper()
		out, err := exec.Command("sh", "-c", worktreeShell(repo, "wren", task)).CombinedOutput()
		if err != nil {
			t.Fatalf("task %s: %v\n%s", task, err, out)
		}
		return filepath.Join(repo, ".hug", "wt", "wren-"+task)
	}
	// New branch: from origin/main.
	wt := run("new1")
	if got := git(wt, "rev-parse", "--abbrev-ref", "HEAD"); got != "new1" {
		t.Fatalf("new branch: on %q", got)
	}
	// Local branch with a commit of its own: checked out, commit kept.
	git(repo, "branch", "loc1", "main")
	loc := filepath.Join(dir, "scratch-loc")
	git(repo, "worktree", "add", "-q", loc, "loc1")
	git(loc, "commit", "-q", "--allow-empty", "-m", "mine")
	mine := git(loc, "rev-parse", "HEAD")
	git(repo, "worktree", "remove", "--force", loc)
	wt = run("loc1")
	if got := git(wt, "rev-parse", "HEAD"); got != mine {
		t.Fatalf("local branch was reset: HEAD %s, want %s", got, mine)
	}
	// A branch only on origin: checked out at origin's commit.
	git(repo, "commit", "-q", "--allow-empty", "-m", "only on origin")
	want := git(repo, "rev-parse", "HEAD")
	git(repo, "push", "-q", "origin", "HEAD:refs/heads/rem1")
	git(repo, "reset", "-q", "--hard", "origin/main")
	git(repo, "update-ref", "-d", "refs/remotes/origin/rem1")
	wt = run("rem1")
	if got := git(wt, "rev-parse", "HEAD"); got != want || git(wt, "rev-parse", "--abbrev-ref", "HEAD") != "rem1" {
		t.Fatalf("origin-only branch: HEAD %s, want %s", got, want)
	}
}
