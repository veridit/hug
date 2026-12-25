package cli

import (
	"context"
	"strings"
	"testing"
	"time"
)

// 3cxk52: what waits on the foreman: a review by it, a question to it.
func TestWaitsOnListsAReviewAndAQuestionOldestFirst(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	rev := newTicket(t, a, "Needs review")
	askd := newTicket(t, a, "Has a question")
	execute(t, a, "take", rev, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "check", rev, "1", "evidence")
	execute(t, a, "review", rev, "--by", "foxy")
	execute(t, a, "take", askd, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "ask", askd, "--to", "foxy", "which way?")
	ws, err := a.WaitsOn(context.Background(), "foxy")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	for _, w := range ws {
		kinds[w.Kind] = w.ID
		if w.Since.IsZero() || !strings.Contains(w.Command, w.ID) {
			t.Errorf("%+v: want a time and a command naming the task", w)
		}
	}
	if kinds["review"] != rev || kinds["question"] != askd || len(ws) != 2 {
		t.Errorf("waits %+v, want the review of %s and the question on %s", ws, rev, askd)
	}
	if none, _ := a.WaitsOn(context.Background(), "nobody"); len(none) != 0 {
		t.Errorf("waits on nobody: %+v", none)
	}
}

// stamp() writes local time: in a zone four hours from UTC the time read back
// is the one written, not four hours off.
func TestWaitsOnReadsStampsAsLocalTime(t *testing.T) {
	old := time.Local
	time.Local = time.FixedZone("T", -4*3600)
	defer func() { time.Local = old }()
	a := boardApp(t)
	rev := newTicket(t, a, "Needs review")
	execute(t, a, "take", rev, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "check", rev, "1", "evidence")
	execute(t, a, "review", rev, "--by", "foxy")
	ws, err := a.WaitsOn(context.Background(), "foxy")
	if err != nil || len(ws) != 1 {
		t.Fatalf("%v %+v", err, ws)
	}
	got := ws[0].Since.In(time.Local).Format("2006-01-02T15:04")
	if file := taskFile(t, a, rev); !strings.Contains(file, `review_since: "`+got+`"`) {
		t.Errorf("WaitsOn says %s in local time, the task's own review_since is another:\n%s", got, file)
	}
}

// 33yvtg: the foreman is not poked about its doing tasks, so its own
// finished work is listed with what waits on it.
func TestWaitsOnNamesTheForemansOwnFinishedTaskOnce(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	git(t, a.Cwd, "branch", "own")
	tip := git(t, a.Cwd, "rev-parse", "own")
	id := newTicket(t, a, "Own work")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "foxy", "--branch", "own")
	count := func() []WaitOn {
		ws, err := a.WaitsOn(context.Background(), "foxy")
		if err != nil {
			t.Fatal(err)
		}
		var own []WaitOn
		for _, w := range ws {
			if w.Kind == "own review" {
				own = append(own, w)
			}
		}
		return own
	}
	if n := len(count()); n != 0 {
		t.Fatalf("a task with an open check is listed: %d", n)
	}
	execute(t, a, "check", id, "1", "evidence")
	own := count()
	if len(own) != 1 || own[0].ID != id || !strings.Contains(own[0].Command, "hug task review "+id+" --by NAME") || !strings.Contains(own[0].Command, "git diff origin/main..."+tip) {
		t.Fatalf("own review waits: %+v", own)
	}
	// Covered by a review of another name: silent.
	execute(t, a, "review", id, "--by", "sheep", "--as", "foxy")
	if n := len(count()); n != 0 {
		t.Fatalf("a task in review is listed: %d", n)
	}
	execute(t, a, "answer", id, "APPROVE "+tip, "--as", "sheep")
	if n := len(count()); n != 0 {
		t.Fatalf("a covered task is listed: %d", n)
	}
}

func TestWaitsOnDoesNotNameAParkedOwnTask(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Own parked work")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "foxy")
	execute(t, a, "check", id, "1", "evidence")
	execute(t, a, "wait", id, "CI run 9", "--as", "foxy")
	ws, _ := a.WaitsOn(context.Background(), "foxy")
	for _, w := range ws {
		if w.Kind == "own review" {
			t.Fatalf("a waiting task is listed: %+v", w)
		}
	}
}

func TestWaitsOnIsSilentForAnOwnTaskASeparateReviewCovers(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
	a, id := agentBoard(t, ag)
	git(t, a.Cwd, "branch", "work")
	tip := git(t, a.Cwd, "rev-parse", "work")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda", "--branch", "work")
	execute(t, a, "check", id, "1")
	own := func() int {
		ws, err := a.WaitsOn(context.Background(), "panda")
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, w := range ws {
			if w.Kind == "own review" {
				n++
			}
		}
		return n
	}
	if own() != 1 {
		t.Fatalf("an unreviewed own task is not listed once")
	}
	ag.caller = &Agent{Harness: "pig", ID: "r2", Name: "sheep"}
	execute(t, a, "review", id, "--by", "sheep")
	execute(t, a, "answer", id, "APPROVE "+tip, "--as", "sheep")
	if n := own(); n != 0 {
		t.Fatalf("a task a separate review covers is listed: %d", n)
	}
}

// An approved and landed task is active again, often while a person's check
// is open: its review is not missing (crab, 33yvtg round 4).
func TestWaitsOnAndLsKnowALandedTaskIsReviewed(t *testing.T) {
	t.Parallel()
	for _, personCheck := range []bool{false, true} {
		ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "w1", Name: "panda"}}
		a := app(t)
		a.Env["HUG_USER"] = ""
		a.Agents = ag
		execute(t, a, "init")
		args := []string{"new", "Landed", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one holds"}
		if personCheck {
			args = append(args, "--accept", "@jhf: confirms on his board")
		}
		id := execute(t, a, args...)["task"].(Reply)["id"].(string)
		git(t, a.Cwd, "branch", "work")
		tip := git(t, a.Cwd, "rev-parse", "work")
		execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda", "--branch", "work")
		execute(t, a, "check", id, "1")
		own := func() int {
			ws, err := a.WaitsOn(context.Background(), "panda")
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			for _, w := range ws {
				if w.Kind == "own review" {
					n++
				}
			}
			return n
		}
		if own() != 1 || lsRow(t, a, id)["review_cover"] != "none" {
			t.Fatalf("person check %v: an unreviewed task is not listed once, or its row is not none", personCheck)
		}
		ag.caller = &Agent{Harness: "pig", ID: "r2", Name: "sheep"}
		execute(t, a, "review", id, "--by", "sheep")
		execute(t, a, "answer", id, "APPROVE "+tip, "--as", "sheep")
		ag.caller = &Agent{Harness: "pig", ID: "w1", Name: "panda"}
		execute(t, a, "note", id, "landed "+tip+" on main 2026-12-25: Land it")
		git(t, a.Cwd, "branch", "-D", "work")
		if n := own(); n != 0 {
			t.Fatalf("person check %v: a landed, reviewed task is listed %d times", personCheck, n)
		}
		if c := lsRow(t, a, id)["review_cover"]; c != "covered" {
			t.Fatalf("person check %v: the member's row says review_cover %v, want covered (its poke then says hug task done)", personCheck, c)
		}
	}
}

// The command a covered poke prints (piginbox: hug task ask ID --to NAME
// --check N -, the question on stdin) works when pasted.
func TestThePrintedAskCommandOfACoveredPokeWorks(t *testing.T) {
	t.Parallel()
	a := reviewBoardPeople(t)
	id := execute(t, a, "new", "Covered", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one holds", "--accept", "@jhf: confirms on his board")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "panda")
	execute(t, a, "check", id, "1")
	a.In = strings.NewReader("Does it hold on your board?\n")
	r := execute(t, a, "ask", id, "--to", "jhf", "--check", "2", "-", "--as", "panda")
	if r["task"] == nil {
		t.Fatalf("ask reply: %v", r)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, "Does it hold on your board?") {
		t.Fatalf("the question from stdin is not on the task:\n%s", f)
	}
}

func reviewBoardPeople(t *testing.T) *App {
	t.Helper()
	a := app(t)
	a.Env["HUG_USER"] = ""
	execute(t, a, "init")
	if code, out := runText(a, "people", "add", "jhf", "jorgen@veridit.no"); code != 0 {
		t.Fatalf("people add: %d\n%s", code, out)
	}
	return a
}
