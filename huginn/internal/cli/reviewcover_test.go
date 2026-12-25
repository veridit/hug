package cli

import (
	"strings"
	"testing"
)

// 33yvtg step B: hug task ls says what the reviews of a task cover and
// whether a finished task was never reviewed; the poke reads the first.

func lsRow(t *testing.T, a *App, id string) Reply {
	t.Helper()
	r := execute(t, a, "ls", "--jsonl")
	for _, row := range r["tasks"].([]Reply) {
		if row["id"] == id {
			return row
		}
	}
	t.Fatalf("no row for %s in ls", id)
	return nil
}

func TestLsSaysNotReviewedForAFinishedTaskNobodyReviewed(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a, id := agentBoard(t, ag)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	execute(t, a, "done", id)
	if row := lsRow(t, a, id); row["not_reviewed"] != true {
		t.Fatalf("a done task with no review: not_reviewed = %v", row["not_reviewed"])
	}
	if code, out := runText(a, "ls"); code != 0 || !strings.Contains(out, "not reviewed") {
		t.Fatalf("ls text lacks 'not reviewed' (%d):\n%s", code, out)
	}
}

func TestLsDoesNotSayNotReviewedAfterASeparateReview(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a, id := agentBoard(t, ag)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	ag.caller = &Agent{Harness: "pig", ID: "r2", Name: "sheep"}
	reviewed(t, a, id, "sheep")
	ag.caller = &Agent{Harness: "pig", ID: "w1", Name: "panda"}
	execute(t, a, "done", id)
	if row := lsRow(t, a, id); row["not_reviewed"] == true {
		t.Fatalf("a reviewed done task is marked not reviewed")
	}
	if code, out := runText(a, "ls"); code != 0 || strings.Contains(out, "not reviewed") {
		t.Fatalf("ls text says 'not reviewed' of a reviewed task (%d):\n%s", code, out)
	}
}

func TestLsRowOfAFinishedDoingTaskSaysWhatTheReviewsCover(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a, id := agentBoard(t, ag)
	git(t, a.Cwd, "branch", "work")
	tip := git(t, a.Cwd, "rev-parse", "work")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda", "--branch", "work")
	if row := lsRow(t, a, id); row["review_cover"] != nil {
		t.Fatalf("a task with an open check has review_cover %v", row["review_cover"])
	}
	execute(t, a, "check", id, "1")
	if row := lsRow(t, a, id); row["review_cover"] != "none" || row["review_tip"] != tip {
		t.Fatalf("all checks ticked, no review: review_cover %v review_tip %v, want none %s", row["review_cover"], row["review_tip"], tip)
	}
	ag.caller = &Agent{Harness: "pig", ID: "r2", Name: "sheep"}
	execute(t, a, "review", id, "--by", "sheep")
	execute(t, a, "answer", id, "APPROVE "+tip, "--as", "sheep")
	row := lsRow(t, a, id)
	if row["review_cover"] != "covered" || row["review_tip"] != tip {
		t.Fatalf("the approved tip: review_cover %v review_tip %v, want covered %s", row["review_cover"], row["review_tip"], tip)
	}
	// A commit on the branch after the approval: the review is older.
	next := git(t, a.Cwd, "commit-tree", "HEAD^{tree}", "-p", tip, "-m", "more")
	git(t, a.Cwd, "update-ref", "refs/heads/work", next)
	row = lsRow(t, a, id)
	if row["review_cover"] != "older" || row["review_tip"] != next {
		t.Fatalf("a commit after the approval: review_cover %v review_tip %v, want older %s", row["review_cover"], row["review_tip"], next)
	}
}

func TestLsNamesNoCommitForWorkTakenOnTheMainBranch(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a, id := agentBoard(t, ag)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	row := lsRow(t, a, id)
	if row["review_cover"] != "none" || row["review_tip"] != nil {
		t.Fatalf("work on the main branch: review_cover %v review_tip %v, want none and no tip", row["review_cover"], row["review_tip"])
	}
}

func TestLsAsksGitForTheCoverOnlyWithJsonl(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a, id := agentBoard(t, ag)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	for _, row := range execute(t, a, "ls")["tasks"].([]Reply) {
		if row["review_cover"] != nil {
			t.Fatalf("plain ls has review_cover %v", row["review_cover"])
		}
	}
}
