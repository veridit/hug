package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 5dvty2: every prompt of Claude Code or Codex starts hug, which finds the
// project (Bound) and then asks whether a background pass is wanted
// (NudgeIfStale). The pass asks only what the project lookup did not: the
// top level is the found project's, and hug.toml is read from the branch
// without a rev-parse --git-dir first. The count is pinned so it cannot creep
// up again; every git process costs 6-7 ms CPU on a Mac, 45 ms on Windows.
func gitStarts(t *testing.T, f func()) []string {
	t.Helper()
	log := filepath.Join(t.TempDir(), "calls")
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_TRACE2_PARENT_SID", "")
	t.Setenv("GIT_TRACE2_EVENT", log)
	f()
	b, _ := os.ReadFile(log)
	var calls []string
	for _, line := range strings.Split(string(b), "\n") {
		var e struct {
			Event, SID string
			Argv       []string
		}
		if json.Unmarshal([]byte(line), &e) == nil && e.Event == "start" && !strings.Contains(e.SID, "/") && len(e.Argv) > 1 {
			args := e.Argv[1:]
			if len(args) >= 2 && args[0] == "-C" {
				args = args[2:]
			}
			calls = append(calls, strings.Join(args, " "))
		}
	}
	return calls
}

func sharingCheckout(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitInit(t, dir)
	gitIn(t, dir, "remote", "add", "origin", "https://example.invalid/x.git")
	gitIn(t, dir, "checkout", "-q", "--orphan", "hug/tasks")
	if err := os.WriteFile(filepath.Join(dir, "hug.toml"), []byte("[memory]\nshare = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "hug.toml")
	gitIn(t, dir, "commit", "-q", "-m", "config")
	gitIn(t, dir, "checkout", "-q", "-f", "master")
	return dir
}

func TestNudgeAfterFindAsksOnlyWhatFindDidNot(t *testing.T) {
	dir := sharingCheckout(t)
	old := Spawn
	Spawn = []string{"hug-test-never-run"}
	t.Cleanup(func() { Spawn = old })
	sharing(t, localDefault) // read hug.toml from the branch, as the hook does
	forgetFinds()
	var n *PreparedNudge
	find := gitStarts(t, func() {
		if _, err := Find(dir, false); err != nil {
			t.Fatal(err)
		}
	})
	nudge := gitStarts(t, func() { n = PrepareNudge(dir) })
	if n == nil {
		t.Fatalf("setup: no pass wanted at a checkout with a remote and share = true (git: %q)", nudge)
	}
	t.Logf("find=%q nudge=%q", find, nudge)
	if len(find) != 2 {
		t.Errorf("Find starts %d git processes, want 2 (top level, root commit): %q", len(find), find)
	}
	if want := 2; len(nudge) != want {
		t.Errorf("the pass check after Find starts %d git processes, want %d (remote, hug.toml): %q", len(nudge), want, nudge)
	}
}

// The top level taken from Find is the one git names: in a linked worktree
// its own folder, not the main checkout's; and outside a repository no pass.
func TestNudgeTopLevelInWorktreeAndOutsideARepo(t *testing.T) {
	dir := sharingCheckout(t)
	old := Spawn
	Spawn = []string{"hug-test-never-run"}
	t.Cleanup(func() { Spawn = old })
	sharing(t, localDefault)
	linked := filepath.Join(t.TempDir(), "linked")
	gitIn(t, dir, "worktree", "add", "-q", "-b", "side", linked)
	forgetFinds()
	if _, err := Find(linked, false); err != nil {
		t.Fatal(err)
	}
	want, err := git(linked, "rev-parse", "--show-toplevel")
	if err != nil {
		t.Fatal(err)
	}
	n := PrepareNudge(linked)
	want = filepath.FromSlash(want) // git answers with / on Windows
	if n == nil || n.top != want {
		t.Errorf("PrepareNudge in a linked worktree: %+v, want top %q", n, want)
	}
	plain := t.TempDir()
	if n := PrepareNudge(plain); n != nil {
		t.Errorf("PrepareNudge outside a repository = %+v, want nil", n)
	}
}
