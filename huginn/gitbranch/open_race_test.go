//go:build !windows

package gitbranch

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// 8d9nne (CI 47851686041 attempt 1, TestWriteEndsInterruptedSyncRebase):
// a foreground sync opened the board while a background pass fast-forwarded
// it with git rebase. Git detaches HEAD for the rebase, puts it back, then
// removes rebase-merge. Open's symbolic-ref saw the detached HEAD, the pass
// ended, and Open's rebase check found no rebase-merge: "not a working
// checkout of hug/tasks (git no longer knows it as a worktree)". Here a git
// on PATH ends the rebase right after symbolic-ref returns, as the pass did.
func TestOpenWhileARebaseEnds(t *testing.T) {
	root, _ := fixture(t, false)
	r := openRepo(t, root, "hug/tasks", ".hug/tasks")
	writeFile(t, r, "f.md", "base\n")
	must(t, r.Commit(nil, "base"))
	command(t, r.Dir, "checkout", "-q", "-b", "side")
	writeFile(t, r, "f.md", "side\n")
	command(t, r.Dir, "commit", "-q", "-am", "side")
	command(t, r.Dir, "checkout", "-q", "hug/tasks")
	writeFile(t, r, "g.md", "mine\n")
	must(t, r.Commit(nil, "mine"))
	c := exec.Command("git", "-C", r.Dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "rebase", "-q", "--exec", "false", "side")
	c.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1")
	if out, e := c.CombinedOutput(); e == nil {
		t.Fatalf("rebase did not stop: %s", out)
	}
	if _, e := os.Stat(filepath.Join(command(t, r.Dir, "rev-parse", "--absolute-git-dir"), "rebase-merge")); e != nil {
		t.Fatalf("no rebase in progress: %v", e)
	}
	real, e := exec.LookPath("git")
	if e != nil {
		t.Fatal(e)
	}
	bin := t.TempDir()
	ended := filepath.Join(bin, "ended")
	script := "#!/bin/sh\n'" + real + "' \"$@\"\nst=$?\n" +
		"case \" $* \" in *' symbolic-ref '*) if [ ! -e '" + ended + "' ]; then '" + real + "' -C '" + r.Dir + "' rebase --abort >/dev/null 2>&1 && : > '" + ended + "'; fi ;; esac\n" +
		"exit $st\n"
	must(t, os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	got, e := Open(root, "hug/tasks", ".hug/tasks", WithIdentity("Test", "test@example.invalid"))
	if _, se := os.Stat(ended); se != nil {
		t.Fatalf("the rebase was not ended after symbolic-ref (%v); Open: %v", se, e)
	}
	if e != nil {
		t.Fatalf("Open as a rebase ends: %v", e)
	}
	if !within(got.Dir, r.Dir) || !within(r.Dir, got.Dir) {
		t.Fatalf("Open as a rebase ends: board at %s, want %s", got.Dir, r.Dir)
	}
}
