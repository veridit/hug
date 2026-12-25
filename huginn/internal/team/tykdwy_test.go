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

// worktreeCommandIn runs the worktree command of a start message (from the first
// "git -C " after "Your worktree" to its closing "; fi")
// in sh and returns the new worktree's folder.
func worktreeCommandIn(t *testing.T, msg, wt string) {
	t.Helper()
	i := strings.Index(msg, "Your worktree")
	if i < 0 {
		t.Fatalf("no worktree command in:\n%s", msg)
	}
	rest := msg[i:]
	rest = rest[strings.Index(rest, "git -C "):]
	j := strings.Index(rest, "; fi;")
	if j < 0 {
		t.Fatalf("no end of the command (\"; fi;\") in:\n%s", msg)
	}
	cmd := rest[:j+len("; fi")]
	if out, err := exec.Command("sh", "-c", cmd).CombinedOutput(); err != nil {
		t.Fatalf("the worktree command failed: %v\n%s\ncommand: %s", err, out, cmd)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Fatalf("the command made no %s: %v", wt, err)
	}
}

// tykdwy: a reviewer (the architect role) started on a task whose branch the
// engineer has checked out in its own worktree gets a command that works:
// a detached worktree at the pushed tip, never a second checkout of the branch.
func TestReviewerWorktreeCommandIsDetachedWhenTheBranchIsCheckedOutElsewhere(t *testing.T) {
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
	// The engineer's worktree: branch rv1 checked out there, one commit pushed.
	eng := filepath.Join(repo, ".hug", "wt", "sheep-rv1")
	git(repo, "worktree", "add", "-q", eng, "-b", "rv1", "origin/main")
	git(eng, "commit", "-q", "--allow-empty", "-m", "the work")
	git(eng, "push", "-q", "origin", "rv1")
	tip := git(eng, "rev-parse", "HEAD")
	// A later local commit the engineer has not pushed: the reviewer reads what was pushed.
	git(eng, "commit", "-q", "--allow-empty", "-m", "not pushed yet")

	msg := startMessage("finch", "architect", "rv1", "t", "m", repo, false, false)
	wt := filepath.Join(repo, ".hug", "wt", "finch-rv1")
	worktreeCommandIn(t, msg, wt)
	if got := git(wt, "rev-parse", "HEAD"); got != tip {
		t.Fatalf("the reviewer's worktree is at %s, want the pushed tip %s", got, tip)
	}
	if b := git(wt, "rev-parse", "--abbrev-ref", "HEAD"); b != "HEAD" {
		t.Fatalf("the reviewer's worktree is on branch %q, want a detached HEAD", b)
	}
	if !strings.Contains(msg, "detached") {
		t.Fatalf("the message does not say the worktree is detached:\n%s", msg)
	}
	// The engineer's command is unchanged: it checks the branch out, no --detach.
	if m := startMessage("sheep", "engineer", "rv1", "t", "m", repo, false, false); strings.Contains(m, "--detach") {
		t.Fatalf("an engineer's command is detached:\n%s", m)
	}
}

// A reviewer on a task with no branch yet (a design to review) still gets a
// working detached worktree, at origin/main.
func TestReviewerWorktreeCommandWithoutABranch(t *testing.T) {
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
	// The project folder's own HEAD is ahead of origin/main: the fallback is origin/main.
	git(repo, "commit", "-q", "--allow-empty", "-m", "local only")
	msg := startMessage("finch", "architect", "nobranch", "t", "m", repo, false, false)
	wt := filepath.Join(repo, ".hug", "wt", "finch-nobranch")
	worktreeCommandIn(t, msg, wt)
	if got, want := git(wt, "rev-parse", "HEAD"), git(repo, "rev-parse", "origin/main"); got != want {
		t.Fatalf("worktree at %s, want origin/main %s", got, want)
	}
	if b := git(wt, "rev-parse", "--abbrev-ref", "HEAD"); b != "HEAD" {
		t.Fatalf("the reviewer's worktree is on branch %q, want a detached HEAD", b)
	}
}
