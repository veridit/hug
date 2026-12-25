package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/piginbox"
)

// snn616 review M1 (finch): hug itself leaves the restart marker, when
// hug task done succeeds, never an extension that reads a bash exit status
// (a done piped into tail exits 0 even when hug refused it).
func TestDoneLeavesTheRestartMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	marker := filepath.Join(t.TempDir(), "restart", "tester.json")
	a.Env[piginbox.RestartEnv] = marker
	execute(t, a, "init")
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	id := newTicket(t, a, "Marked")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")

	// A done hug refuses (a check is open) leaves nothing.
	if _, e := a.Execute(context.Background(), []string{"done", id}); e == nil {
		t.Fatal("done went through with an open check")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a refused done left the restart marker")
	}
	// A done that succeeds leaves it, with the member and the task.
	execute(t, a, "check", id, "1")
	execute(t, a, "done", id)
	r, ok := piginbox.TakeRestart(marker)
	if !ok || r.Task != id || r.Member != "tester" {
		t.Fatalf("marker after a successful done: %+v %v, want member tester, task %s", r, ok, id)
	}
}

// Only under hug team run (HUG_TEAM_RESTART set) and only for a team member
// (HUG_USER): any other session's done leaves nothing.
func TestDoneWithoutRunLeavesNoMarker(t *testing.T) {
	t.Parallel()
	for name, env := range map[string]map[string]string{
		"no HUG_TEAM_RESTART": {},
		"no HUG_USER":         {"HUG_USER": "", "marker": "yes"},
	} {
		a := app(t)
		marker := filepath.Join(t.TempDir(), "m.json")
		if env["marker"] != "" {
			a.Env[piginbox.RestartEnv] = marker
			a.Env[piginbox.BoardEnv] = boardOf(t, a)
			a.Env["HUG_USER"] = ""
		}
		execute(t, a, "init")
		id := newTicket(t, a, "Plain")
		execute(t, a, "take", id, "--as", "x", "--model", "m")
		execute(t, a, "check", id, "1")
		execute(t, a, "done", id)
		if _, err := os.Stat(marker); err == nil {
			t.Errorf("%s: a marker was left", name)
		}
	}
}

// A done of a task that is already done is not a task finished now.
func TestRepeatedDoneLeavesNoMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	marker := filepath.Join(t.TempDir(), "m.json")
	execute(t, a, "init")
	id := newTicket(t, a, "Twice")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "check", id, "1")
	execute(t, a, "done", id)
	a.Env[piginbox.RestartEnv] = marker
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	execute(t, a, "done", id)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a repeated done left the marker")
	}
}

// boardOf is the board key a run serves for a's repository: what hug team
// run records in HUG_TEAM_BOARD.
func boardOf(t *testing.T, a *App) string {
	t.Helper()
	loc, err := gitbranch.Locate(a.Cwd)
	if err != nil {
		t.Fatal(err)
	}
	return loc.Common
}

// finch, snn616 re-review M1 (1): both variables reach everything a member's
// pig starts, so the marker is left only by a done on the board the run
// serves. A done in another repository (a test's store, a scratch board)
// leaves none; the same done on the run's board does.
func TestDoneOnAnotherBoardLeavesNoMarker(t *testing.T) {
	t.Parallel()
	other := app(t)
	run := app(t) // the board the run serves
	marker := filepath.Join(t.TempDir(), "restart", "tester.json")
	other.Env[piginbox.RestartEnv] = marker
	other.Env[piginbox.BoardEnv] = boardOf(t, run)
	execute(t, other, "init")
	id := newTicket(t, other, "Scratch")
	execute(t, other, "take", id, "--as", "tester", "--model", "m")
	execute(t, other, "check", id, "1")
	execute(t, other, "done", id)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a done on another board left the restart marker")
	}
	// No board named at all: the run did not say what it serves: no marker.
	delete(other.Env, piginbox.BoardEnv)
	id = newTicket(t, other, "Scratch 2")
	execute(t, other, "take", id, "--as", "tester", "--model", "m")
	execute(t, other, "check", id, "1")
	execute(t, other, "done", id)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a done with no HUG_TEAM_BOARD left the restart marker")
	}
	// The run's own board does.
	run.Env[piginbox.RestartEnv] = marker
	run.Env[piginbox.BoardEnv] = boardOf(t, run)
	execute(t, run, "init")
	id = newTicket(t, run, "Real")
	execute(t, run, "take", id, "--as", "tester", "--model", "m")
	execute(t, run, "check", id, "1")
	execute(t, run, "done", id)
	if r, ok := piginbox.TakeRestart(marker); !ok || r.Task != id {
		t.Fatalf("a done on the run's board: %+v %v, want a marker for %s", r, ok, id)
	}
}

// L3 (finch): a marker hug cannot write is said, with what to do.
func TestDoneSaysWhenItCannotLeaveTheMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	blocker := filepath.Join(t.TempDir(), "file")
	os.WriteFile(blocker, []byte("x"), 0o644)
	a.Env[piginbox.RestartEnv] = filepath.Join(blocker, "sub", "tester.json") // the parent is a file
	execute(t, a, "init")
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	id := newTicket(t, a, "Blocked")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "check", id, "1")
	r := execute(t, a, "done", id)
	g, _ := r["guide"].([]string)
	if !strings.Contains(strings.Join(g, "\n"), "cannot leave the restart marker") {
		t.Fatalf("guide %q does not say the marker could not be left", g)
	}
}

// 7f21nd: a member's last tick puts its task in review by the coordinator;
// the member's done is then refused (no marker, the task stays in review),
// and the coordinator's APPROVE then done closes it. Today's marker is the
// closer's own (HUG_USER, HUG_TEAM_RESTART of the process that runs done):
// the coordinator's done leaves the coordinator's marker, never the member's.
func TestMemberDoneInCoordinatorReviewIsRefused(t *testing.T) {
	t.Parallel()
	a := app(t)
	marker := filepath.Join(t.TempDir(), "restart", "nautilus.json")
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	a.Env[piginbox.RestartEnv] = marker
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	a.Env["HUG_USER"] = "nautilus"
	id := newTicket(t, a, "Reviewed")
	execute(t, a, "take", id, "--model", "m")
	execute(t, a, "check", id, "1", "evidence: it holds")
	if tk := stateOf(t, a, id); tk.State != "doing" || tk.Stage != "review" || tk.Fields["review_by"] != "crab" {
		t.Fatalf("after the last tick: %s/%s %v", tk.State, tk.Stage, tk.Fields)
	}
	_, e := a.Execute(context.Background(), []string{"done", id})
	if e == nil {
		t.Fatal("the member's done closed a task in review by the coordinator")
	}
	if _, p, fix := ErrorDetails(e); !strings.Contains(p, "in review by crab") || fix != "hug task next" {
		t.Fatalf("refusal: %q fix %q", p, fix)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a refused done left the restart marker")
	}
	if tk := stateOf(t, a, id); tk.State != "doing" || tk.Stage != "review" {
		t.Fatalf("after the refusal: %s/%s", tk.State, tk.Stage)
	}
	// The coordinator answers and closes it; its marker names it.
	a.Env["HUG_USER"] = "crab"
	execute(t, a, "answer", id, "APPROVE")
	execute(t, a, "done", id)
	if tk := stateOf(t, a, id); tk.State != "done" {
		t.Fatalf("after the coordinator's done: %s", tk.State)
	}
	if r, ok := piginbox.TakeRestart(marker); !ok || r.Member != "crab" || r.Task != id {
		t.Fatalf("marker after the coordinator's done: %+v %v", r, ok)
	}
}

// 7f21nd (crab's AMEND): set --state done is the same close as done, and the
// same refusal; the coordinator's set --state done goes through.
func TestMemberSetStateDoneInCoordinatorReviewIsRefused(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	a.Env["HUG_USER"] = "nautilus"
	id := newTicket(t, a, "Reviewed")
	execute(t, a, "take", id, "--model", "m")
	execute(t, a, "check", id, "1", "evidence: it holds")
	_, e := a.Execute(context.Background(), []string{"set", id, "--state", "done"})
	if e == nil {
		t.Fatal("the member's set --state done closed a task in review by the coordinator")
	}
	if _, p, fix := ErrorDetails(e); !strings.Contains(p, "in review by crab") || fix != "hug task next" {
		t.Fatalf("refusal: %q fix %q", p, fix)
	}
	if tk := stateOf(t, a, id); tk.State != "doing" || tk.Stage != "review" {
		t.Fatalf("after the refusal: %s/%s", tk.State, tk.Stage)
	}
	a.Env["HUG_USER"] = "crab"
	execute(t, a, "set", id, "--state", "done")
	if tk := stateOf(t, a, id); tk.State != "done" {
		t.Fatalf("after the coordinator's set: %s", tk.State)
	}
}

// mmmpk9: a review verdict (hug task answer on a task in review) by a member
// under hug team run leaves the restart marker, as done does: the reviewer's
// session ends and the next starts fresh. Another board, a non-review answer
// and a refused answer leave none.
func TestReviewVerdictLeavesTheRestartMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	marker := filepath.Join(t.TempDir(), "restart", "finch.json")
	execute(t, a, "init")
	id := newTicket(t, a, "Reviewed")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "review", id, "--by", "finch", "--as", "tester")
	a.Env[piginbox.RestartEnv] = marker
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	a.Env["HUG_USER"] = "finch"

	// A refused answer (no text) leaves nothing.
	if _, e := a.Execute(context.Background(), []string{"answer", id, "", "--as", "finch"}); e == nil {
		t.Fatal("an empty answer went through")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a refused answer left the restart marker")
	}
	execute(t, a, "answer", id, "APPROVE abc123 fine", "--as", "finch")
	r, ok := piginbox.TakeRestart(marker)
	if !ok || r.Task != id || r.Member != "finch" || r.Handover {
		t.Fatalf("marker after a review verdict: %+v %v, want member finch, task %s, no handover", r, ok, id)
	}
}

// The verdict on another board than the run's leaves no marker.
func TestReviewVerdictOnAnotherBoardLeavesNoMarker(t *testing.T) {
	t.Parallel()
	a, run := app(t), app(t)
	marker := filepath.Join(t.TempDir(), "restart", "finch.json")
	execute(t, a, "init")
	id := newTicket(t, a, "Reviewed")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "review", id, "--by", "finch", "--as", "tester")
	a.Env[piginbox.RestartEnv] = marker
	a.Env[piginbox.BoardEnv] = boardOf(t, run)
	a.Env["HUG_USER"] = "finch"
	execute(t, a, "answer", id, "APPROVE abc123 fine", "--as", "finch")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a verdict on another board left the restart marker")
	}
}

// An answer to a question that is not a review (asked stage) is no verdict.
func TestAnswerToAQuestionLeavesNoMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	marker := filepath.Join(t.TempDir(), "restart", "finch.json")
	execute(t, a, "init")
	id := newTicket(t, a, "Asked")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "ask", id, "--to", "finch", "which way?", "--as", "tester")
	a.Env[piginbox.RestartEnv] = marker
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	a.Env["HUG_USER"] = "finch"
	execute(t, a, "answer", id, "left", "--as", "finch")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("an answer to a question left the restart marker")
	}
}

// mmmpk9, crab's AMEND: an engineer who answers a review while its own task is
// active keeps its session: ending it would cut that work off (panda reviewed
// bhw8he that way). The marker is left only when the member has no active
// task of its own on the board.
func TestReviewVerdictByAMemberWithActiveWorkLeavesNoMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	marker := filepath.Join(t.TempDir(), "restart", "panda.json")
	execute(t, a, "init")
	mine := newTicket(t, a, "Panda's own work")
	execute(t, a, "take", mine, "--as", "panda", "--model", "m")
	theirs := newTicket(t, a, "Reviewed by panda")
	execute(t, a, "take", theirs, "--as", "tester", "--model", "m")
	execute(t, a, "review", theirs, "--by", "panda", "--as", "tester")
	a.Env[piginbox.RestartEnv] = marker
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	a.Env["HUG_USER"] = "panda"
	execute(t, a, "answer", theirs, "APPROVE abc123 fine", "--as", "panda")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a verdict by a member with an active task of its own left the restart marker")
	}
	// Once its own task is done it has no active work: the same verdict restarts it.
	execute(t, a, "check", mine, "1")
	execute(t, a, "done", mine)
	_ = os.Remove(marker) // the done left its own marker
	again := newTicket(t, a, "Reviewed by panda, later")
	execute(t, a, "take", again, "--as", "tester2", "--model", "m")
	execute(t, a, "review", again, "--by", "panda", "--as", "tester2")
	execute(t, a, "answer", again, "APPROVE abc123 fine", "--as", "panda")
	if r, ok := piginbox.TakeRestart(marker); !ok || r.Task != again {
		t.Fatalf("a verdict by a member with no active task: %+v %v, want a marker for %s", r, ok, again)
	}
}
