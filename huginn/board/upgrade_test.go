package board_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/board"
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
