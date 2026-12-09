package board_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/board"
	"github.com/veridit/hug/huginn/internal/cache"
	"github.com/veridit/hug/huginn/internal/task"
)

// 19z3db: the board part of hug upgrade, read cheaply for the recall hook
// and MCP replies, so hug itself tells the agent on an old board.

const cleanTask = `---
id: "abc123"
title: "Board nudges"
state: "todo"
rank: "a"
---

## Goal
G

## Purpose
P

## Principle
Q

## Acceptance
- [ ] one
`

// upgradeBoard is a repository with a layout-3 board holding cleanTask,
// committed; it returns the repository and the board folder.
func upgradeBoard(t *testing.T) (string, string) {
	t.Helper()
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	git(t, repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	b := filepath.Join(repo, ".hug/tasks")
	write(t, filepath.Join(b, "hug.toml"), "layout = 3\n")
	write(t, filepath.Join(b, "a/abc123.md"), cleanTask)
	git(t, b, "add", "-A")
	git(t, b, "commit", "-q", "-m", "board")
	return repo, b
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// commitFile writes rel on the board and commits it, as an older hug did.
func commitFile(t *testing.T, b, rel, s string) {
	t.Helper()
	write(t, filepath.Join(b, rel), s)
	git(t, b, "add", "-A")
	git(t, b, "commit", "-q", "-m", "older hug")
}

func upgradeOf(t *testing.T, cwd string) board.UpgradeWork {
	t.Helper()
	w, err := board.Upgrade(context.Background(), cwd)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// Check 1 (board half): an old-layout line (a group: from before v0.7.125)
// is board work pending, said in one line with its fix.
func TestUpgradeWorkOldLayoutLine(t *testing.T) {
	repo, b := upgradeBoard(t)
	if w := upgradeOf(t, repo); w.Pending() || w.Line() != "" {
		t.Fatalf("a current board: pending %v, line %q", w.Pending(), w.Line())
	}
	commitFile(t, b, "a/abc123.md", strings.Replace(cleanTask, "rank: \"a\"\n", "rank: \"a\"\ngroup: \"later\"\n", 1))
	sub := filepath.Join(repo, "src")
	os.MkdirAll(sub, 0o755)
	w := upgradeOf(t, sub)
	if !w.Pending() || w.Files != 1 || w.Repo != repo {
		t.Fatalf("group: line: %+v pending %v", w, w.Pending())
	}
	want := "hug was upgraded: the board in " + repo + " has hug upgrade work pending (1 task file on an old layout)\nfix: hug upgrade, then hug upgrade --apply"
	if w.Line() != want {
		t.Fatalf("line:\n got %q\nwant %q", w.Line(), want)
	}
	// Read-only: the board's checkout is as it was.
	if out, _ := exec.Command("git", "-C", b, "status", "--porcelain").Output(); len(out) != 0 {
		t.Fatalf("Upgrade changed the board: %s", out)
	}
}

// Check 2 (board half): once the board is upgraded (a new board commit),
// nothing is pending: the count follows the board's HEAD, never a stale
// cached answer.
func TestUpgradeWorkFollowsBoardHead(t *testing.T) {
	repo, b := upgradeBoard(t)
	commitFile(t, b, "a/abc123.md", strings.Replace(cleanTask, "state: \"todo\"\n", "status: \"todo\"\n", 1))
	if w := upgradeOf(t, repo); !w.Pending() || w.Files != 1 {
		t.Fatalf("status: line: %+v", w)
	}
	commitFile(t, b, "a/abc123.md", cleanTask)
	if w := upgradeOf(t, repo); w.Pending() || w.Line() != "" {
		t.Fatalf("after the upgrade commit: %+v line %q", w, w.Line())
	}
}

// An older board layout in hug.toml is board work too.
func TestUpgradeWorkBoardLayout(t *testing.T) {
	repo, b := upgradeBoard(t)
	commitFile(t, b, "hug.toml", "layout = 2\n")
	w := upgradeOf(t, repo)
	if !w.Pending() || w.Layout != 2 || w.Known != 3 || !strings.Contains(w.Line(), "board layout 2, this hug writes 3") || !strings.HasSuffix(w.Line(), "fix: hug upgrade, then hug upgrade --apply") {
		t.Fatalf("layout 2: %+v line %q", w, w.Line())
	}
}

// Mutant (d): this machine's part (old variable names in a hook config) is
// hug upgrade --apply --machine, another decision: it is never board work.
func TestUpgradeWorkIgnoresTheMachine(t *testing.T) {
	repo, _ := upgradeBoard(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	write(t, filepath.Join(home, ".claude/settings.json"), `{"hooks":{"UserPromptSubmit":[{"hooks":[{"type":"command","command":"`+"MUN"+"INN_HOME"+`=/m muninn hook claude"}]}]}}`)
	write(t, filepath.Join(home, ".jcode/config.toml"), "[hooks]\nturn_start = \""+"MUN"+"INN_HOME"+"=/m muninn hook jcode\"\n")
	if w := upgradeOf(t, repo); w.Pending() || w.Line() != "" {
		t.Fatalf("the machine part counted as board work: %+v line %q", w, w.Line())
	}
}

// No repository, or a repository without a board: nothing to say.
func TestUpgradeWorkNoBoard(t *testing.T) {
	if w := upgradeOf(t, t.TempDir()); w.Pending() {
		t.Fatalf("outside git: %+v", w)
	}
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	if w := upgradeOf(t, repo); w.Pending() {
		t.Fatalf("no board: %+v", w)
	}
}

// crab's review (4): a release with a new migration bumps the cache schema
// (or this hug's layout) while the board's HEAD stays the same. A count
// kept under the older key is not served: the board is counted again.
func TestUpgradeWorkRecountsOnANewSchema(t *testing.T) {
	repo, b := upgradeBoard(t)
	commitFile(t, b, "a/abc123.md", strings.Replace(cleanTask, "rank: \"a\"\n", "rank: \"a\"\ngroup: \"later\"\n", 1))
	if w := upgradeOf(t, repo); w.Files != 1 {
		t.Fatalf("first count: %+v", w)
	}
	head := strings.TrimSpace(gitOut(t, b, "rev-parse", "HEAD"))
	p := filepath.Join(repo, ".git", "huginn", "upgrade-work")
	got, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(got), head) {
		t.Fatalf("no count kept for HEAD %s: %q %v", head, got, err)
	}
	// What the hug before the release kept: nothing pending, same HEAD.
	for _, key := range []string{
		fmt.Sprintf("%s %d %s", "0", task.Layout, head),                   // an older schema
		fmt.Sprintf("%s %d %s", cache.SchemaVersion, task.Layout-1, head), // an older layout
	} {
		write(t, p, key+" files 0\n")
		if w := upgradeOf(t, repo); w.Files != 1 || !w.Pending() {
			t.Fatalf("key %q: the stale count was served: %+v", key, w)
		}
	}
	// The count kept under this hug's key is served without a recount.
	write(t, p, fmt.Sprintf("%s %d %s files 7\n", cache.SchemaVersion, task.Layout, head))
	if w := upgradeOf(t, repo); w.Files != 7 {
		t.Fatalf("this hug's key was not served: %+v", w)
	}
}

// crab's review (1): the tasks still on the old huginn branch, or its
// .huginn checkout, are board work (hug upgrade moves them).
func TestUpgradeWorkOldTaskBranch(t *testing.T) {
	repo, _ := upgradeBoard(t)
	git(t, repo, "branch", "huginn")
	if w := upgradeOf(t, repo); !w.Branch || !strings.Contains(w.Line(), "tasks on the old huginn branch") {
		t.Fatalf("refs/heads/huginn: %+v %q", w, w.Line())
	}
	git(t, repo, "branch", "-D", "huginn")
	if w := upgradeOf(t, repo); w.Pending() {
		t.Fatalf("branch gone: %+v", w)
	}
	write(t, filepath.Join(repo, ".huginn", ".git"), "gitdir: /nowhere\n")
	if w := upgradeOf(t, repo); !w.Branch || !w.Pending() {
		t.Fatalf(".huginn/.git: %+v", w)
	}
}

// crab's review (2): project memories on the old muninn-notes branch are
// board work: locally, or only as a remote branch, which hug upgrade makes
// the hug/memory branch (memory_layout.go), so it is counted too.
func TestUpgradeWorkOldMemoryBranch(t *testing.T) {
	repo, _ := upgradeBoard(t)
	git(t, repo, "branch", "muninn-notes")
	if w := upgradeOf(t, repo); !w.Memory || !strings.Contains(w.Line(), "project memories on the old muninn-notes branch") {
		t.Fatalf("refs/heads/muninn-notes: %+v %q", w, w.Line())
	}
	git(t, repo, "branch", "-D", "muninn-notes")
	if w := upgradeOf(t, repo); w.Pending() {
		t.Fatalf("branch gone: %+v", w)
	}
	// Remote only, loose ref and packed.
	head := strings.TrimSpace(gitOut(t, repo, "rev-parse", "HEAD"))
	git(t, repo, "update-ref", "refs/remotes/origin/muninn-notes", head)
	if w := upgradeOf(t, repo); !w.Memory {
		t.Fatalf("refs/remotes/origin/muninn-notes (loose): %+v", w)
	}
	git(t, repo, "pack-refs", "--all")
	if w := upgradeOf(t, repo); !w.Memory {
		t.Fatalf("refs/remotes/origin/muninn-notes (packed): %+v", w)
	}
	// Once hug/memory exists the remote one is history: nothing to do.
	git(t, repo, "branch", "hug/memory")
	if w := upgradeOf(t, repo); w.Memory {
		t.Fatalf("hug/memory exists, remote muninn-notes still counted: %+v", w)
	}
}

// crab's review (3): huginn.toml without hug.toml is board work (hug
// upgrade renames it); with hug.toml beside it, it is not.
func TestUpgradeWorkOldSettingsFile(t *testing.T) {
	repo, b := upgradeBoard(t)
	git(t, b, "mv", "hug.toml", "huginn.toml")
	git(t, b, "commit", "-qm", "an older hug's settings file")
	if w := upgradeOf(t, repo); !w.Settings || !strings.Contains(w.Line(), "huginn.toml to rename hug.toml") {
		t.Fatalf("huginn.toml alone: %+v %q", w, w.Line())
	}
	write(t, filepath.Join(b, "hug.toml"), "layout = 3\n")
	if w := upgradeOf(t, repo); w.Settings || w.Pending() {
		t.Fatalf("hug.toml beside huginn.toml: %+v", w)
	}
}

// crab's review (5): a board newer than this hug is not hug upgrade work
// (upgrade refuses there; the fix is a newer hug, dx9vw2): silent.
func TestUpgradeWorkNewerBoardSilent(t *testing.T) {
	repo, b := upgradeBoard(t)
	commitFile(t, b, "hug.toml", fmt.Sprintf("layout = %d\n", task.Layout+1))
	if w := upgradeOf(t, repo); w.Pending() || w.Line() != "" {
		t.Fatalf("a newer board: %+v %q", w, w.Line())
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// yffd5b check 2 (board half): a .hug/memory checkout whose HEAD names
// muninn-notes, unborn (no ref), is the half-move an older hug upgrade left:
// board work, said in the line. HEAD is read from the files, so a relative
// gitdir in .git and a CRLF in HEAD count the same; a detached HEAD or one
// on hug/memory is no work.
func TestUpgradeWorkUnbornMemoryCheckout(t *testing.T) {
	for _, kind := range []string{"absolute", "relative-gitdir", "crlf-head"} {
		t.Run(kind, func(t *testing.T) {
			repo, _ := upgradeBoard(t)
			mem := filepath.Join(repo, ".hug", "memory")
			git(t, repo, "worktree", "add", "-q", "--orphan", "-b", "muninn-notes", mem)
			adjustCheckout(t, repo, mem, kind)
			if w := upgradeOf(t, repo); !w.Memory || !strings.Contains(w.Line(), "project memories on the old muninn-notes branch") {
				t.Fatalf("unborn muninn-notes at .hug/memory (%s): %+v %q", kind, w, w.Line())
			}
		})
	}
	t.Run("detached", func(t *testing.T) {
		repo, _ := upgradeBoard(t)
		git(t, repo, "worktree", "add", "-q", "--detach", filepath.Join(repo, ".hug", "memory"), "HEAD")
		if w := upgradeOf(t, repo); w.Memory || w.Pending() {
			t.Fatalf("detached .hug/memory counted: %+v", w)
		}
	})
	t.Run("unborn hug/memory", func(t *testing.T) {
		repo, _ := upgradeBoard(t)
		git(t, repo, "worktree", "add", "-q", "--orphan", "-b", "hug/memory", filepath.Join(repo, ".hug", "memory"))
		if w := upgradeOf(t, repo); w.Memory || w.Pending() {
			t.Fatalf("unborn hug/memory counted: %+v", w)
		}
	})
}

// yffd5b check 3 (board half): the same for an unborn huginn tasks
// checkout an older hug moved to .hug/tasks.
func TestUpgradeWorkUnbornTasksCheckout(t *testing.T) {
	for _, kind := range []string{"absolute", "relative-gitdir", "crlf-head"} {
		t.Run(kind, func(t *testing.T) {
			repo := t.TempDir()
			git(t, repo, "init", "-q", "-b", "main")
			git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
			tasks := filepath.Join(repo, ".hug", "tasks")
			git(t, repo, "worktree", "add", "-q", "--orphan", "-b", "huginn", tasks)
			adjustCheckout(t, repo, tasks, kind)
			if w := upgradeOf(t, repo); !w.Branch || !strings.Contains(w.Line(), "tasks on the old huginn branch") {
				t.Fatalf("unborn huginn at .hug/tasks (%s): %+v %q", kind, w, w.Line())
			}
		})
	}
}

// adjustCheckout rewrites a linked checkout's .git to a relative gitdir, or
// its HEAD with a CRLF ending, as other git versions and editors leave them.
func adjustCheckout(t *testing.T, repo, dir, kind string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	gitdir := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(b)), "gitdir:"))
	switch kind {
	case "relative-gitdir":
		// Relative from the real path, as git reads it: macOS's temp dir
		// is under /var, a symlink to /private/var (CI 48196922756).
		realDir, err := filepath.EvalSymlinks(dir)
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
		write(t, filepath.Join(dir, ".git"), "gitdir: "+filepath.ToSlash(rel)+"\n")
		if out := strings.TrimSpace(gitOut(t, dir, "rev-parse", "--absolute-git-dir")); out == "" {
			t.Fatalf("relative gitdir unusable")
		}
	case "crlf-head":
		head, err := os.ReadFile(filepath.Join(gitdir, "HEAD"))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(gitdir, "HEAD"), strings.TrimSpace(string(head))+"\r\n")
	}
}
