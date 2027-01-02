package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// fxd9xd (Jørgen 2026-12-08 21:51Z and 21:57Z, crab's ruling 2026-12-09
// 09:35Z): hug task take refuses new work while the taker holds a doing
// task nothing has touched for 24 hours, and lists each with its one step.
// hug moves none of them.

// staleClock sets hug's clock and git's commit dates to at: what happens
// now is stamped and committed at at.
func staleClock(t *testing.T, at time.Time) {
	t.Helper()
	pinClock(t, at)
	d := at.Format(time.RFC3339)
	t.Setenv("GIT_AUTHOR_DATE", d)
	t.Setenv("GIT_COMMITTER_DATE", d)
}

type staleFixture struct {
	a   *App
	now time.Time
	// crab's doing tasks: done (every check holds), answered (jhf
	// answered its question), person (its open check is jhf's, no
	// question open), plain (an open check of its own); asked (a question
	// open to jhf), fresh (a note today): not stale. other is wyvern's.
	done, answered, person, plain, asked, fresh, other string
	// todo is new work for crab.
	todo string
}

func newStaleTask(t *testing.T, a *App, title string, accept ...string) string {
	t.Helper()
	args := []string{"new", title, "--goal", "G", "--purpose", "P", "--principle", "Q"}
	for _, c := range accept {
		args = append(args, "--accept", c)
	}
	return execute(t, a, args...)["task"].(Reply)["id"].(string)
}

// staleBoard is a board two days old: crab took its tasks and wrote on
// them 48 hours ago; today jhf answered one question (a person's write,
// Model: human) and crab noted on fresh.
func staleBoard(t *testing.T) staleFixture {
	t.Helper()
	now := time.Now().Truncate(time.Minute)
	staleClock(t, now.Add(-48*time.Hour))
	a := app(t)
	a.Env["HUG_MODEL"] = "" // --model is the model here; a harness HUG_MODEL would win (33320s)
	execute(t, a, "init")
	execute(t, a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
	f := staleFixture{a: a, now: now}
	f.done = newStaleTask(t, a, "All checks hold", "built")
	f.answered = newStaleTask(t, a, "Answered", "built")
	f.person = newStaleTask(t, a, "Person check", "built", "Jørgen confirms on his board after release")
	f.plain = newStaleTask(t, a, "Plain", "built")
	f.asked = newStaleTask(t, a, "Asked", "built")
	f.fresh = newStaleTask(t, a, "Fresh", "built")
	f.other = newStaleTask(t, a, "Wyvern's", "built")
	execute(t, a, "take", f.done, "--as", "crab", "--model", "m")
	for _, id := range []string{f.answered, f.person, f.plain, f.asked, f.fresh} {
		execute(t, a, "take", id, "--with", f.done, "--as", "crab", "--model", "m")
	}
	execute(t, a, "take", f.other, "--as", "wyvern", "--model", "m")
	execute(t, a, "check", f.done, "1", "--as", "crab", "--model", "m")
	execute(t, a, "check", f.person, "1", "--as", "crab", "--model", "m")
	execute(t, a, "ask", f.answered, "--to", "jhf", "Shall I?", "--as", "crab", "--model", "m")
	execute(t, a, "ask", f.asked, "--to", "jhf", "Which one?", "--as", "crab", "--model", "m")
	staleClock(t, now)
	execute(t, a, "answer", f.answered, "yes, go ahead", "--as", "jhf", "--model", "human")
	execute(t, a, "note", f.fresh, "on it", "--as", "crab", "--model", "m")
	f.todo = newStaleTask(t, a, "New work", "built")
	return f
}

// staleFixes are the fix: lines a refusal for crab gives on staleBoard.
func (f staleFixture) staleFixes() map[string]string {
	return map[string]string{
		f.done:     "hug task done " + f.done,
		f.answered: "hug task note " + f.answered + ` "what I did on jhf's answer"`,
		f.person:   "hug task ask " + f.person + ` --to jhf --check 2 "Jørgen confirms on his board after release"`,
		f.plain:    "hug task note " + f.plain + ` "where it stands"`,
	}
}

// takeFixes are the fix: lines a refusal of take for crab gives on staleBoard
// (d2vn0m): a stale task in hand is parked (a note frees nothing), and
// fresh, in hand and held with done, has its row too.
func (f staleFixture) takeFixes() map[string]string {
	return map[string]string{
		f.done:     "hug task done " + f.done,
		f.answered: "hug task wait " + f.answered + ` "on what"`,
		f.person:   "hug task ask " + f.person + ` --to jhf --check 2 "Jørgen confirms on his board after release"`,
		f.plain:    "hug task wait " + f.plain + ` "on what"`,
		f.fresh:    "hug task wait " + f.fresh + ` "on what"`,
	}
}

// staleRow says whether out has a row for id that calls it untouched.
func staleRow(out, id string) bool {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, id+" (") && strings.Contains(l, " untouched ") {
			return true
		}
	}
	return false
}

var staleFixLine = regexp.MustCompile(`(?m)^fix: (.*)$`)

// fxd9xd check 1: take is refused with exit 3, the problem says up front
// that hug moves none of them, one line per stale task and one fix: line
// each; --with does not get past it; the task is not taken.
func TestTakeRefusedWhileHoldingStaleTasks(t *testing.T) {
	f := staleBoard(t)
	code, out := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m")
	if code != 3 {
		t.Fatalf("take with 4 stale tasks: exit %d, want 3:\n%s", code, out)
	}
	first := strings.SplitN(out, "\n", 2)[0]
	if !strings.Contains(first, "not taking "+f.todo) || !strings.Contains(first, "crab holds 5 doing tasks in the way of a new one (4 untouched for 24 hours or more)") || !strings.Contains(first, "hug moves none of them") {
		t.Fatalf("first line does not say what and that hug moves none:\n%s", out)
	}
	want := f.takeFixes()
	var got []string
	for _, m := range staleFixLine.FindAllStringSubmatch(out, -1) {
		got = append(got, m[1])
	}
	if len(got) != len(want) {
		t.Fatalf("got %d fix: lines, want one per stale task (%d):\n%s", len(got), len(want), out)
	}
	for id, fix := range want {
		if !strings.Contains(out, "\n"+id+" (") {
			t.Errorf("no line for stale %s:\n%s", id, out)
		}
		found := false
		for _, g := range got {
			found = found || g == fix
		}
		if !found {
			t.Errorf("no fix: %s\n%s", fix, out)
		}
	}
	for what, id := range map[string]string{"open question": f.asked, "wyvern's": f.other} {
		if strings.Contains(out, id) {
			t.Errorf("%s task %s listed:\n%s", what, id, out)
		}
	}
	for _, s := range []string{"every check holds", `jhf answered`, `"yes, go ahead"`, "check 2 is jhf's", "or give it back: hug task set " + f.plain + " --state todo", "\n" + f.fresh + " (Fresh) is in hand"} {
		if !strings.Contains(out, s) {
			t.Errorf("refusal misses %q:\n%s", s, out)
		}
	}
	// --with is no way past it (fxd9xd principle: no bypass).
	code, out = runText(f.a, "take", f.todo, "--with", f.done, "--as", "crab", "--model", "m")
	if code != 3 || !strings.Contains(out, "untouched for 24 hours") {
		t.Fatalf("take --with got past the stale tasks: exit %d\n%s", code, out)
	}
	if tk := stateOf(t, f.a, f.todo); tk.State != "todo" || len(tk.Assignee) > 0 {
		t.Fatalf("refused take changed the task: %s %v", tk.State, tk.Assignee)
	}
	// hug moved none of them.
	for _, id := range []string{f.done, f.answered, f.person, f.plain} {
		if tk := stateOf(t, f.a, id); tk.State != "doing" {
			t.Errorf("%s moved to %s", id, tk.State)
		}
	}
	// JSON: the same, as fixes and waiting lists.
	code, stdout, _ := runJSON(f.a, "take", f.todo, "--as", "crab", "--model", "m", "--json")
	var r struct {
		Code    int      `json:"exit_code"`
		Fixes   []string `json:"fixes"`
		Waiting []string `json:"waiting"`
	}
	if e := json.Unmarshal([]byte(stdout), &r); e != nil || code != 3 || r.Code != 3 || len(r.Fixes) != 5 || len(r.Waiting) != 6 {
		t.Fatalf("JSON refusal: exit %d %v %+v\n%s", code, e, r, stdout)
	}
	// Another taker with no stale task takes as before.
	if code, out := runText(f.a, "take", f.todo, "--as", "puffin", "--model", "m"); code != 0 {
		t.Fatalf("puffin, who holds nothing stale, is refused: exit %d\n%s", code, out)
	}
}

// fxd9xd check 1: each step clears its task from the refusal; what is in
// hand stays until it is parked (d2vn0m).
func TestStaleStepsClearTheRefusal(t *testing.T) {
	f := staleBoard(t)
	execute(t, f.a, "done", f.done, "--as", "crab", "--model", "m")
	execute(t, f.a, "wait", f.answered, "did what jhf said", "--as", "crab", "--model", "m")
	execute(t, f.a, "ask", f.person, "--to", "jhf", "--check", "2", "Jørgen confirms on his board after release", "--as", "crab", "--model", "m")
	_, out := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m")
	if !strings.Contains(out, "(1 untouched for 24 hours") || !strings.Contains(out, "fix: hug task wait "+f.plain) {
		t.Fatalf("after three steps only %s is stale:\n%s", f.plain, out)
	}
	for _, id := range []string{f.done, f.answered, f.person} {
		if strings.Contains(out, "\n"+id+" (") {
			t.Errorf("%s still listed after its step:\n%s", id, out)
		}
	}
	execute(t, f.a, "wait", f.plain, "where it stands", "--as", "crab", "--model", "m")
	execute(t, f.a, "wait", f.fresh, "where it stands", "--as", "crab", "--model", "m")
	if code, out := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m"); code != 0 {
		t.Fatalf("every task parked, still refused: exit %d\n%s", code, out)
	}
}

// fxd9xd check 2 (crab's ruling: ta6fy6 was 'touched' by a rebalance of
// 408 files on 12-08): a task-branch commit that changes the file but
// whose subject does not name the task does not reset the clock; a person's
// write does not either (answered, above); a commit on main naming it, a
// note or a check by the holder does.
func TestStaleClockResetsOnlyByTheHoldersWork(t *testing.T) {
	f := staleBoard(t)
	board := filepath.Join(f.a.Cwd, TaskDir)
	m, _ := globID(board, f.plain)
	b, e := os.ReadFile(m[0])
	if e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(m[0], append(b, '\n'), 0o644); e != nil {
		t.Fatal(e)
	}
	git(t, board, "commit", "-q", "-am", "hug task new zzzzzz")
	_, out := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m")
	if !staleRow(out, f.plain) {
		t.Fatalf("a commit not naming %s reset its clock:\n%s", f.plain, out)
	}
	git(t, f.a.Cwd, "commit", "-q", "--allow-empty", "-m", "work on it ("+f.done+")")
	execute(t, f.a, "check", f.person, "2", "--as", "crab", "--model", "m")
	execute(t, f.a, "note", f.plain, "where it stands", "--as", "crab", "--model", "m")
	_, out = runText(f.a, "take", f.todo, "--as", "crab", "--model", "m")
	for what, id := range map[string]string{"main commit naming it": f.done, "check": f.person, "note": f.plain} {
		if staleRow(out, id) {
			t.Errorf("a %s did not reset %s:\n%s", what, id, out)
		}
	}
	if !staleRow(out, f.answered) {
		t.Errorf("jhf's answer is a person's write, not crab's work: %s should stay stale:\n%s", f.answered, out)
	}
}

// fxd9xd check 3: next --mine lists the taker's stale tasks first, with the
// same steps; next: is the first one's fix.
func TestNextMineListsStaleTasksFirst(t *testing.T) {
	f := staleBoard(t)
	code, out := runText(f.a, "next", "--mine", "--as", "crab", "--model", "m")
	if code != 0 {
		t.Fatalf("next --mine: exit %d\n%s", code, out)
	}
	for _, fix := range f.staleFixes() {
		if !strings.Contains(out, "fix: "+fix) {
			t.Errorf("next --mine misses %s:\n%s", fix, out)
		}
	}
	if !strings.Contains(out, "hug moves none of them") {
		t.Errorf("next --mine does not say hug moves none:\n%s", out)
	}
	_, stdout, _ := runJSON(f.a, "next", "--mine", "--as", "crab", "--model", "m", "--json")
	var r struct {
		Next  string `json:"next"`
		Stale []struct {
			ID   string `json:"id"`
			Line string `json:"line"`
			Fix  string `json:"fix"`
		} `json:"stale"`
	}
	if e := json.Unmarshal([]byte(stdout), &r); e != nil || len(r.Stale) != 4 || r.Next != r.Stale[0].Fix {
		t.Fatalf("next --mine JSON: %v %+v\n%s", e, r, stdout)
	}
	want := f.staleFixes()
	for _, s := range r.Stale {
		if want[s.ID] != s.Fix {
			t.Errorf("%s: fix %q, want %q", s.ID, s.Fix, want[s.ID])
		}
	}
}

// fxd9xd (crab's ruling): next --mine for a taker with no stale task reads
// exactly as before (a guard: green before and after the change).
func TestNextMineUnchangedWithoutStaleTasks(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newStaleTask(t, a, "Mine", "C")
	execute(t, a, "take", id)
	code, out := runText(a, "next", "--mine")
	want := "mine  Mine  " + id + "  doing\nstage: active\ntaken by: tester · test-model · main\ngoal: G\npurpose: P\nprinciple: Q\n1. [ ] C\nnext: hug task check " + id + " 1\n"
	if code != 0 || out != want {
		t.Fatalf("next --mine changed: exit %d\ngot:\n%s\nwant:\n%s", code, out, want)
	}
}

// boardStateCodes are the six codes that left lint (fxd9xd, Jørgen
// 2026-12-08 21:57Z): board state, not file correctness.
var boardStateCodes = []string{"doing-idle", "stale-owner", "shipped-not-done", "checks-all-hold", "landed-unchecked", "todo-has-commit"}

// fxd9xd checks 6 and 7: lint on a board with every board state reports
// none of the six codes, and they are gone from its code list; a broken
// file is still reported. A part-shipped task with only plain open checks
// gets no finding.
func TestLintReportsFilesNotBoardState(t *testing.T) {
	f := staleBoard(t)
	a := f.a
	// shipped, an open check of crab's own (hktdgs check 4, 24403z, 7zg9mf)
	execute(t, a, "note", f.plain, task.ShippedNote("v0.1.0", task.Commit{Hash: "61bfb21aaaaaaa"}), "--as", "crab", "--model", "m")
	// landed, nothing ticked
	execute(t, a, "note", f.asked, task.LandedNote(task.Commit{Hash: "71bfb21aaaaaaa", Subject: "work (" + f.asked + ")", Date: "2026-12-07"}, "main"), "--as", "crab", "--model", "m")
	// todo with a commit on main
	execute(t, a, "note", f.todo, task.LandedNote(task.Commit{Hash: "81bfb21aaaaaaa", Subject: "work (" + f.todo + ")", Date: "2026-12-07"}, "main"))
	for _, c := range boardStateCodes {
		for _, n := range task.CodeNames() {
			if n == c {
				t.Errorf("lint's code list still has %s", c)
			}
		}
	}
	// A broken file: no Goal.
	m, _ := globID(filepath.Join(a.Cwd, TaskDir), f.other)
	b, _ := os.ReadFile(m[0])
	if e := os.WriteFile(m[0], []byte(strings.Replace(string(b), "## Goal\nG\n", "", 1)), 0o644); e != nil {
		t.Fatal(e)
	}
	r := execute(t, a, "lint")
	fs, _ := r["findings"].([]task.Finding)
	broken := false
	for _, x := range fs {
		code := task.FindingCode(x.Problem)
		for _, c := range boardStateCodes {
			if code == c {
				t.Errorf("lint reports board state %s: %s", c, x.Problem)
			}
		}
		if id, _ := task.IDOf(x.Path); id == f.other && code == "missing-goal" {
			broken = true
		}
	}
	if !broken {
		t.Errorf("the file with no Goal is not reported: %v", fs)
	}
	if _, out := runText(a, "show", f.fresh); strings.Contains(out, "doing-idle") {
		t.Errorf("show still asks the idle question:\n%s", out)
	}
}

// fxd9xd checks 7 and 8: a doing task whose every open check is a
// [people] person's, with no question open to them, has the step hug task
// ask ID --to NAME (show's next:, next --mine, the board's step); asking
// clears it. A task with an open check of its own keeps its check step.
func TestPersonCheckStepIsAsk(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	execute(t, a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
	person := newStaleTask(t, a, "Person check", "built", "Jørgen confirms on his board after release")
	mixed := newStaleTask(t, a, "Mixed", "built", "a tmux test drives it", "Jørgen confirms on his board after release")
	execute(t, a, "take", person, "--as", "crab", "--model", "m")
	execute(t, a, "check", person, "1", "--as", "crab", "--model", "m")
	execute(t, a, "note", person, task.ShippedNote("v0.1.0", task.Commit{Hash: "61bfb21aaaaaaa"}), "--as", "crab", "--model", "m")
	ask := "hug task ask " + person + ` --to jhf --check 2 "Jørgen confirms on his board after release"`
	if r := execute(t, a, "show", person); r["next"] != ask {
		t.Fatalf("show %s next: %q, want %q", person, r["next"], ask)
	}
	if r := execute(t, a, "next", "--mine", "--as", "crab"); r["next"] != ask {
		t.Fatalf("next --mine next: %q, want %q", r["next"], ask)
	}
	execute(t, a, "ask", person, "--to", "jhf", "--check", "2", "Jørgen confirms on his board after release", "--as", "crab", "--model", "m")
	if r := execute(t, a, "show", person); strings.HasPrefix(r["next"].(string), "hug task ask ") {
		t.Fatalf("asked, still the ask step: %q", r["next"])
	}
	execute(t, a, "set", person, "--state", "todo")
	execute(t, a, "take", mixed, "--as", "crab", "--model", "m")
	execute(t, a, "check", mixed, "1", "--as", "crab", "--model", "m")
	if r := execute(t, a, "show", mixed); r["next"] != "hug task check "+mixed+" 2" {
		t.Fatalf("an own open check comes first: next %q", r["next"])
	}
}
