package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 8dmgp2 (crab ruling, option 3): the upgrade commit names who ran it, and
// hug task next shows the newest upgrade commit, with its id, for 24 hours.
func TestUpgradeCommitNamesTheMemberAndNextShowsIt(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.Env["HOME"] = t.TempDir()
	a.Env["HUG_USER"] = "plover9"
	groupedBoard(t, a)
	board := filepath.Join(a.Cwd, TaskDir)
	if _, out := runText(a, "next"); strings.Contains(out, "board upgraded") {
		t.Fatalf("a board nobody upgraded says so:\n%s", out)
	}
	if code, out := runText(a, "upgrade", "--apply"); code != 0 {
		t.Fatalf("--apply: %d\n%s", code, out)
	}
	subject := git(t, board, "log", "-1", "--format=%s")
	if subject != "hug upgrade by plover9: groups become tags in 3 tasks" {
		t.Fatalf("commit subject %q", subject)
	}
	id := git(t, board, "log", "-1", "--format=%h")
	_, out := runText(a, "next")
	want := "board upgraded 0h ago: " + subject + " (commit " + id + ")"
	if !strings.Contains(out, want) {
		t.Fatalf("hug task next has no %q:\n%s", want, out)
	}
	// With no name at all the commit still names someone.
	b := app(t)
	b.Env["HOME"] = t.TempDir()
	b.Env["HUG_USER"] = ""
	b.Env["HUG_MODEL"] = ""
	groupedBoard(t, b)
	runText(b, "upgrade", "--apply")
	if s := git(t, filepath.Join(b.Cwd, TaskDir), "log", "-1", "--format=%s"); s != "hug upgrade by an unnamed session: groups become tags in 3 tasks" {
		t.Fatalf("unnamed: %q", s)
	}
}

func TestNextDropsTheUpgradeLineAfterADay(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	execute(t, a, "new", "T", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")
	board := filepath.Join(a.Cwd, TaskDir)
	cmd := exec.Command("git", "-C", board, "commit", "-q", "--allow-empty", "-m", "hug upgrade by x: groups become tags in 1 tasks")
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z", "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z")
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%s %v", out, e)
	}
	if _, out := runText(a, "next"); strings.Contains(out, "board upgraded") {
		t.Fatalf("an old upgrade is still shown:\n%s", out)
	}
}

// 8dmgp2: the empty queue's next says it too.
func TestNextEmptyQueueNamesAFreshUpgrade(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.Env["HOME"] = t.TempDir()
	a.Env["HUG_USER"] = "plover9"
	ids := groupedBoard(t, a)
	runText(a, "upgrade", "--apply")
	for _, id := range ids {
		execute(t, a, "take", id, "--model", "m")
		execute(t, a, "check", id, "1", "a test passed")
		execute(t, a, "done", id)
	}
	code, out := runText(a, "next")
	if code != 4 || !strings.Contains(out, "board upgraded 0h ago: hug upgrade by plover9: groups become tags in 3 tasks (commit ") {
		t.Fatalf("empty queue:\n%s", out)
	}
}
