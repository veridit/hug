package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
)

// yffd5b: an unborn branch (a checkout made with git worktree add --orphan,
// never committed to) has no ref. hug upgrade --apply moved such a
// muninn-notes checkout to .hug/memory and left it on muninn-notes, and a
// second upgrade called that "nothing to do". The same held for an unborn
// huginn tasks checkout.

// unbornApp is a repository with hug's board and this test's own home, and
// no memory checkout yet; board is false for a repository without hug/tasks.
func unbornApp(t *testing.T, board bool) *App {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("JCODE_HOME", filepath.Join(home, "jcode"))
	t.Setenv("HUG_HOME", filepath.Join(home, "hug"))
	t.Setenv("HUG_SYNC", "off")
	a := app(t)
	git(t, a.Cwd, "config", "core.autocrlf", "false")
	a.Env["HOME"], a.Env["JCODE_HOME"], a.Env["HUG_HOME"], a.Env["HUG_SYNC"] = home, filepath.Join(home, "jcode"), filepath.Join(home, "hug"), "off"
	if board {
		execute(t, a, "init")
	}
	return a
}

// onBranch fails unless the checkout at rel names branch in its HEAD and
// git worktree list shows it there, and nowhere the old name.
func onBranch(t *testing.T, root, rel, branch, old string) {
	t.Helper()
	if got := git(t, filepath.Join(root, filepath.FromSlash(rel)), "symbolic-ref", "HEAD"); got != "refs/heads/"+branch {
		t.Fatalf("%s HEAD is %q, want refs/heads/%s", rel, got, branch)
	}
	trees := strings.ReplaceAll(git(t, root, "worktree", "list", "--porcelain"), "\r\n", "\n") + "\n"
	if !strings.Contains(trees, "branch refs/heads/"+branch+"\n") || strings.Contains(trees, "branch refs/heads/"+old+"\n") {
		t.Fatalf("git worktree list, want %s and no %s:\n%s", branch, old, trees)
	}
}

// fixLine is the last fix: line of out, "" when none.
func fixLine(out string) string {
	fix := ""
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "fix: ") {
			fix = l
		}
	}
	return fix
}

// Check 1: an unborn .muninn-notes is moved and renamed, as the preview says.
func TestMemoryLayoutUnbornCheckoutIsRenamed(t *testing.T) {
	a := unbornApp(t, true)
	git(t, a.Cwd, "worktree", "add", "--orphan", "-b", "muninn-notes", ".muninn-notes")
	code, out := runText(a, "upgrade")
	want := "layout: would: .muninn-notes/ moves to .hug/memory/, branch muninn-notes becomes hug/memory"
	if code != UpgradePending || !strings.Contains(out, want) {
		t.Fatalf("preview: exit %d, want %q:\n%s", code, want, out)
	}
	code, out = runText(a, "upgrade", "--apply")
	if code != 0 || !strings.Contains(out, "layout: branch muninn-notes renamed to hug/memory") || !strings.Contains(out, "layout: .muninn-notes/ moved to .hug/memory/") {
		t.Fatalf("apply: exit %d, want the rename and the move:\n%s", code, out)
	}
	onBranch(t, a.Cwd, ".hug/memory", "hug/memory", "muninn-notes")
	if _, err := os.Lstat(filepath.Join(a.Cwd, ".muninn-notes")); !os.IsNotExist(err) {
		t.Fatalf("old checkout remains: %v", err)
	}
	if code, out = runText(a, "upgrade", "--apply"); code != 0 || strings.Contains(out, "muninn-notes") {
		t.Fatalf("second apply: exit %d\n%s", code, out)
	}
}

// Check 2: a .hug/memory an older hug left on unborn muninn-notes is
// reported by the preview, and --apply renames it in place.
func TestMemoryLayoutHalfMovedUnbornCheckoutIsReported(t *testing.T) {
	a := unbornApp(t, true)
	git(t, a.Cwd, "worktree", "add", "--orphan", "-b", "muninn-notes", ".hug/memory")
	code, out := runText(a, "upgrade")
	want := "layout: would: branch muninn-notes becomes hug/memory"
	if code != UpgradePending || !strings.Contains(out, want) {
		t.Fatalf("preview: exit %d, want %q:\n%s", code, want, out)
	}
	code, out = runText(a, "upgrade", "--apply")
	if code != 0 || !strings.Contains(out, "layout: branch muninn-notes renamed to hug/memory") || strings.Contains(out, "moved to") {
		t.Fatalf("apply: exit %d, want the rename only:\n%s", code, out)
	}
	onBranch(t, a.Cwd, ".hug/memory", "hug/memory", "muninn-notes")
	if code, out = runText(a, "upgrade", "--apply"); code != 0 || strings.Contains(out, "muninn-notes") {
		t.Fatalf("second apply: exit %d\n%s", code, out)
	}
}

// An unborn checkout is never pointed at a name that has commits: its
// files would all show as deleted. Preview and apply refuse alike, nothing
// changes, and the fix line removes the empty checkout without --force.
func TestMemoryLayoutUnbornRefusesNameWithCommits(t *testing.T) {
	for _, kind := range []string{"local-new", "remote-new", "remote-old"} {
		for _, at := range []string{".muninn-notes", ".hug/memory"} {
			t.Run(kind+" "+at, func(t *testing.T) {
				a := unbornApp(t, true)
				switch kind {
				case "local-new":
					git(t, a.Cwd, "branch", "hug/memory", "HEAD")
				case "remote-new":
					git(t, a.Cwd, "update-ref", "refs/remotes/origin/hug/memory", "HEAD")
				case "remote-old":
					git(t, a.Cwd, "update-ref", "refs/remotes/origin/muninn-notes", "HEAD")
				}
				git(t, a.Cwd, "worktree", "add", "--orphan", "-b", "muninn-notes", at)
				refs := git(t, a.Cwd, "show-ref")
				trees := git(t, a.Cwd, "worktree", "list", "--porcelain")
				for _, args := range [][]string{{"upgrade"}, {"upgrade", "--apply"}} {
					code, out := runText(a, args...)
					fix := fixLine(out)
					if code != 1 || !strings.Contains(out, "empty checkout of muninn-notes") || !strings.Contains(fix, "worktree remove") || !strings.Contains(fix, "hug upgrade") || strings.Contains(fix, "--force") {
						t.Fatalf("%v: exit %d, want a refusal with a worktree remove && hug upgrade fix:\n%s", args, code, out)
					}
					if got := git(t, a.Cwd, "show-ref"); got != refs {
						t.Fatalf("%v changed refs:\n%s\n%s", args, refs, got)
					}
					if got := git(t, a.Cwd, "worktree", "list", "--porcelain"); got != trees {
						t.Fatalf("%v changed worktrees:\n%s\n%s", args, trees, got)
					}
				}
				// The fix line: the empty checkout goes, and upgrade has nothing
				// left to refuse.
				git(t, a.Cwd, "worktree", "remove", at)
				code, out := runText(a, "upgrade", "--apply")
				if kind == "remote-old" {
					// The remote's memories are next: upgrade's own recovery line.
					if code != 1 || !strings.Contains(fixLine(out), "worktree add -b muninn-notes") {
						t.Fatalf("after the fix, remote muninn-notes: exit %d\n%s", code, out)
					}
				} else if code != 0 {
					t.Fatalf("after the fix: exit %d\n%s", code, out)
				}
				if got := git(t, a.Cwd, "show-ref"); got != refs {
					t.Fatalf("after the fix refs changed:\n%s\n%s", refs, got)
				}
			})
		}
	}
}

// crab ruling 2: an unborn checkout holding a memory file not yet committed,
// with hug/memory already there. Upgrade refuses before anything moves, the
// file stays byte-identical, and the fix line saves the file first (git
// worktree remove would refuse it, and --force would lose it).
func TestMemoryLayoutUnbornUncommittedFileKept(t *testing.T) {
	for _, at := range []string{".muninn-notes", ".hug/memory"} {
		t.Run(at, func(t *testing.T) {
			a := unbornApp(t, true)
			if at == ".muninn-notes" {
				git(t, a.Cwd, "branch", "hug/memory", "HEAD")
			}
			git(t, a.Cwd, "worktree", "add", "--orphan", "-b", "muninn-notes", at)
			file := filepath.Join(a.Cwd, filepath.FromSlash(at), "memories.jsonl")
			raw := "{\"id\":\"memory-one\",\"content\":\"not yet committed\",\"active\":true}\n"
			if err := os.WriteFile(file, []byte(raw), 0o644); err != nil {
				t.Fatal(err)
			}
			refs := git(t, a.Cwd, "show-ref")
			trees := git(t, a.Cwd, "worktree", "list", "--porcelain")
			for _, args := range [][]string{{"upgrade"}, {"upgrade", "--apply"}} {
				code, out := runText(a, args...)
				fix := fixLine(out)
				if code != 1 || !strings.Contains(out, "uncommitted changes") || !strings.Contains(fix, "commit") || !strings.HasSuffix(fix, "&& hug upgrade") || strings.Contains(fix, "worktree remove") || strings.Contains(fix, "--force") {
					t.Fatalf("%v: exit %d, want a refusal whose fix commits the file, then hug upgrade:\n%s", args, code, out)
				}
				if b, err := os.ReadFile(file); err != nil || string(b) != raw {
					t.Fatalf("%v changed the memory file: %v %q", args, err, b)
				}
				if got := git(t, a.Cwd, "show-ref"); got != refs {
					t.Fatalf("%v changed refs:\n%s\n%s", args, refs, got)
				}
				if got := git(t, a.Cwd, "worktree", "list", "--porcelain"); got != trees {
					t.Fatalf("%v changed worktrees:\n%s\n%s", args, trees, got)
				}
			}
			// The fix line commits the file; the next upgrade keeps it.
			dir := filepath.Join(a.Cwd, filepath.FromSlash(at))
			git(t, dir, "add", "--all")
			git(t, dir, "commit", "-qm", "Save before upgrade")
			code, out := runText(a, "upgrade", "--apply")
			if at == ".hug/memory" {
				if code != 0 || !strings.Contains(out, "layout: branch muninn-notes renamed to hug/memory") {
					t.Fatalf("after the fix: exit %d\n%s", code, out)
				}
				onBranch(t, a.Cwd, ".hug/memory", "hug/memory", "muninn-notes")
				if got := git(t, a.Cwd, "show", "hug/memory:memories.jsonl"); got != strings.TrimSpace(raw) {
					t.Fatalf("memory lost after the fix: %q", got)
				}
			} else {
				// Two branches with commits: upgrade's existing refusal, and the
				// file is safe on muninn-notes.
				if code != 1 || !strings.Contains(out, "both branches muninn-notes and hug/memory exist") {
					t.Fatalf("after the fix: exit %d\n%s", code, out)
				}
				if got := git(t, a.Cwd, "show", "muninn-notes:memories.jsonl"); got != strings.TrimSpace(raw) {
					t.Fatalf("memory lost after the fix: %q", got)
				}
			}
			if b, err := os.ReadFile(file); err != nil || string(b) != raw {
				t.Fatalf("after the fix the memory file changed: %v %q", err, b)
			}
		})
	}
}

// The remote has memories this clone has not fetched: upgrade's existing
// ls-remote sees them (no new network call), and the unborn checkout is
// not renamed over them. The fix fetches, then upgrade's local refusal
// takes over.
func TestMemoryLayoutUnbornRefusesUnfetchedRemote(t *testing.T) {
	a := unbornApp(t, true)
	remote := filepath.Join(t.TempDir(), "remote.git")
	git(t, a.Cwd, "init", "--bare", "-b", "main", remote)
	gitquiet.Remote(t, remote)
	git(t, a.Cwd, "remote", "add", "origin", remote)
	git(t, a.Cwd, "push", "origin", "main")
	git(t, a.Cwd, "push", "origin", "HEAD:refs/heads/muninn-notes")
	git(t, a.Cwd, "update-ref", "-d", "refs/remotes/origin/muninn-notes")
	git(t, a.Cwd, "worktree", "add", "--orphan", "-b", "muninn-notes", ".muninn-notes")
	refs := git(t, a.Cwd, "show-ref")
	trees := git(t, a.Cwd, "worktree", "list", "--porcelain")
	code, out := runText(a, "upgrade", "--apply")
	fix := fixLine(out)
	if code != 1 || !strings.Contains(out, "would show as deleted") || !strings.Contains(fix, " fetch ") || !strings.HasSuffix(fix, "&& hug upgrade") {
		t.Fatalf("apply: exit %d, want a refusal whose fix fetches:\n%s", code, out)
	}
	if got := git(t, a.Cwd, "show-ref"); got != refs {
		t.Fatalf("refusal changed refs:\n%s\n%s", refs, got)
	}
	if got := git(t, a.Cwd, "worktree", "list", "--porcelain"); got != trees {
		t.Fatalf("refusal changed worktrees:\n%s\n%s", trees, got)
	}
	git(t, a.Cwd, "fetch", "origin")
	if code, out = runText(a, "upgrade", "--apply"); code != 1 || !strings.Contains(fixLine(out), "worktree remove") {
		t.Fatalf("after fetch: exit %d, want the local refusal:\n%s", code, out)
	}
}

// Check 3: an unborn huginn tasks checkout, moved or half-moved, is renamed
// to hug/tasks like the memory one.
func TestUpgradeUnbornTasksCheckoutIsRenamed(t *testing.T) {
	a := unbornApp(t, false)
	git(t, a.Cwd, "worktree", "add", "--orphan", "-b", "huginn", ".huginn")
	code, out := runText(a, "upgrade")
	want := "layout: would: .huginn/ moves to .hug/tasks/, branch huginn becomes hug/tasks"
	if code != UpgradePending || !strings.Contains(out, want) {
		t.Fatalf("preview: exit %d, want %q:\n%s", code, want, out)
	}
	code, out = runText(a, "upgrade", "--apply")
	if code != 0 || !strings.Contains(out, "layout: branch huginn renamed to hug/tasks") || !strings.Contains(out, "layout: .huginn/ moved to .hug/tasks/") {
		t.Fatalf("apply: exit %d, want the rename and the move:\n%s", code, out)
	}
	onBranch(t, a.Cwd, ".hug/tasks", "hug/tasks", "huginn")
}

func TestUpgradeHalfMovedUnbornTasksCheckoutIsReported(t *testing.T) {
	a := unbornApp(t, false)
	git(t, a.Cwd, "worktree", "add", "--orphan", "-b", "huginn", ".hug/tasks")
	code, out := runText(a, "upgrade")
	want := "layout: would: branch huginn becomes hug/tasks"
	if code != UpgradePending || !strings.Contains(out, want) {
		t.Fatalf("preview: exit %d, want %q:\n%s", code, want, out)
	}
	code, out = runText(a, "upgrade", "--apply")
	if code != 0 || !strings.Contains(out, "layout: branch huginn renamed to hug/tasks") || strings.Contains(out, "moved to") {
		t.Fatalf("apply: exit %d, want the rename only:\n%s", code, out)
	}
	onBranch(t, a.Cwd, ".hug/tasks", "hug/tasks", "huginn")
}
