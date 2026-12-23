package cli

import (
	"regexp"
	"strings"
	"testing"
)

// approvedBoardTask takes a planned task, ticks it, has crab approve it
// with a SHA, and returns its id; nothing lands it.
func approvedBoardTask(t *testing.T, a *App) string {
	t.Helper()
	id := planTask(t, a, "Approved work")
	execute(t, a, "take", id, "--model", "test-model", "--as", "robin")
	execute(t, a, "check", id, "1", "--as", "robin")
	if code, out := runText(a, "review", id, "--by", "crab", "--as", "robin"); code != 0 {
		t.Fatalf("review: exit %d\n%s", code, out)
	}
	if code, out := runText(a, "answer", id, "APPROVE a4f1e4f41234567 green", "--as", "crab"); code != 0 {
		t.Fatalf("approve: exit %d\n%s", code, out)
	}
	return id
}

// kwfnsj: hug task plan says landing in place of doing for an approved task
// no land note names, and keeps its member.
func TestPlanSaysLandingForApprovedTask(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := approvedBoardTask(t, a)
	execute(t, a, "plan", id)
	code, out := runText(a, "plan")
	want := regexp.MustCompile(`^1\. ` + id + `  landing  Approved work  \[robin\]\n`)
	if code != 0 || !want.MatchString(out) {
		t.Fatalf("plan (exit %d), want %q:\n%s", code, want, out)
	}
	// A wait is not masked: the stage says what the task waits on.
	execute(t, a, "wait", id, "CI", "--as", "robin")
	if _, out = runText(a, "plan"); strings.Contains(out, "landing") {
		t.Fatalf("plan of a waiting approved task says landing:\n%s", out)
	}
	execute(t, a, "resume", id)
	execute(t, a, "note", id, "landed a4f1e4f on main 2026-12-23: Approved work", "--as", "crab")
	if _, out = runText(a, "plan"); strings.Contains(out, "landing") || !strings.Contains(out, id+"  doing  Approved work") {
		t.Fatalf("plan after the land note:\n%s", out)
	}
}

// kwfnsj check 2: the board holding an approved task costs ls the same 2
// git processes TestGitProcessesPerCommand counts for any board.
func TestLsWithApprovedTaskStartsTwoGitProcesses(t *testing.T) {
	a := app(t)
	execute(t, a, "init")
	approvedBoardTask(t, a)
	count := gitCounter(t)
	execute(t, a, "ls")
	calls := count(func() { execute(t, a, "ls") })
	if len(calls) != 2 {
		t.Fatalf("hug task ls starts %d git processes, want 2:\n  %s", len(calls), strings.Join(calls, "\n  "))
	}
}
