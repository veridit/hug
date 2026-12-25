package cli

import (
	"strings"
	"testing"
)

// 33yvtg step A: hug writes the review record from what it reads of the
// process: the verified agent's harness and id, JCODE_SESSION_ID, else none.

func reviewed(t *testing.T, a *App, id, reviewer string) string {
	t.Helper()
	if code, out := runText(a, "review", id, "--by", reviewer); code != 0 {
		t.Fatalf("review: %d\n%s", code, out)
	}
	code, out := runText(a, "answer", id, "APPROVE abc1234", "--as", reviewer)
	if code != 0 {
		t.Fatalf("answer: %d\n%s", code, out)
	}
	return out
}

func TestReviewRecordNamesThePigSessionAndTheWorkersSession(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a, id := agentBoard(t, ag)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	if f := taskFile(t, a, id); !strings.Contains(f, " session pig:w1 by panda\n") {
		t.Fatalf("no work session recorded:\n%s", f)
	}
	ag.caller = &Agent{Harness: "pig", ID: "r2", Name: "sheep"}
	reviewed(t, a, id, "sheep")
	f := taskFile(t, a, id)
	if !strings.Contains(f, ": approve abc1234, findings unknown, model ") || !strings.Contains(f, ", session pig:r2, context separate\n") {
		t.Fatalf("no separate review record:\n%s", f)
	}
}

func TestReviewRecordFromTheWorkersOwnSessionIsSame(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a, id := agentBoard(t, ag)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	ag.caller = &Agent{Harness: "pig", ID: "w1", Name: "sheep"} // the same session, another name
	reviewed(t, a, id, "sheep")
	if f := taskFile(t, a, id); !strings.Contains(f, ", session pig:w1, context same\n") {
		t.Fatalf("a review from the worker's own session did not read as same:\n%s", f)
	}
}

func TestReviewRecordReadsJcodeFromItsSessionVariable(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.Env["HUG_USER"] = ""
	execute(t, a, "init")
	id := execute(t, a, "new", "J work", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one holds")["task"].(Reply)["id"].(string)
	a.Env["JCODE_SESSION_ID"] = "session_panda_111_aa"
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5")
	execute(t, a, "check", id, "1")
	a.Env["JCODE_SESSION_ID"] = "session_sheep_222_bb"
	reviewed(t, a, id, "sheep")
	f := taskFile(t, a, id)
	if !strings.Contains(f, " session jcode:session_panda_111_aa by panda\n") || !strings.Contains(f, ", session jcode:session_sheep_222_bb, context separate\n") {
		t.Fatalf("jcode sessions not recorded:\n%s", f)
	}
}

func TestAReviewWithNoSessionSaysItDoesNotCountAndHowToFixIt(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.Env["HUG_USER"] = ""
	a.Env["JCODE_SESSION_ID"] = ""
	execute(t, a, "init")
	id := execute(t, a, "new", "N work", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one holds")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	out := reviewed(t, a, id, "sheep")
	if !strings.Contains(out, "does not count") || !strings.Contains(out, "fix: answer from the reviewer's own session") {
		t.Fatalf("answer output:\n%s", out)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, ", session unknown, context unknown\n") {
		t.Fatalf("record:\n%s", f)
	}
}

// Finding the session walks the process tree (about 0.17 s): a note by a
// holder does not look for it, a tick does and records it.
func TestANoteByAHolderDoesNotRecordTheSessionATickDoes(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a := app(t)
	a.Env["HUG_USER"] = ""
	a.Agents = ag
	execute(t, a, "init")
	id := execute(t, a, "new", "Two", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one holds", "--accept", "two holds")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	ag.caller = &Agent{Harness: "pig", ID: "w2", Name: "panda"}
	execute(t, a, "note", id, "a note", "--as", "panda")
	if f := taskFile(t, a, id); strings.Contains(f, "pig:w2") {
		t.Fatalf("a note looked for and recorded the session:\n%s", f)
	}
	execute(t, a, "check", id, "2", "--as", "panda")
	if f := taskFile(t, a, id); !strings.Contains(f, " session pig:w2 by panda\n") {
		t.Fatalf("a tick did not record the session:\n%s", f)
	}
}
