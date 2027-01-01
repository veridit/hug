package cli

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// fxd9xd test gaps (crab's mutants regate, namefb, dedupe, gitnil): the
// stale gate's own rules in cli, each pinned.

// A repeated take of a task already the taker's (doing) adds nothing and
// passes, even while the taker holds stale tasks, that one among them.
func TestStaleGateLetsARetakeOfYourOwnDoingTask(t *testing.T) {
	f := staleBoard(t)
	for _, id := range []string{f.done, f.plain} {
		code, out := runText(f.a, "take", id, "--as", "crab", "--model", "m")
		if code != 0 || strings.Contains(out, "untouched") {
			t.Errorf("re-take of crab's own doing %s while crab holds stale tasks: exit %d\n%s", id, code, out)
		}
	}
	// New work is still refused.
	if code, _ := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m"); code != 3 {
		t.Errorf("new work after the re-takes: exit %d, want 3", code)
	}
}

// A take with a model and no agent name (no --as, no HUG_USER, no harness
// session: the MCP task_take without agent) is gated as the model, the name
// hug records it under. Unpinned, that is a way round the gate.
func TestStaleGateWithoutAnAgentName(t *testing.T) {
	now := time.Now().Truncate(time.Minute)
	staleClock(t, now.Add(-48*time.Hour))
	a := app(t)
	a.Env["HUG_USER"] = ""
	a.Env["HUG_MODEL"] = "gpt-6.1-sol"
	execute(t, a, "init")
	old := newStaleTask(t, a, "Old work", "built")
	execute(t, a, "take", old)
	// waiting, so the one-active-ticket rule does not refuse the next take
	execute(t, a, "wait", old, "CI run 7")
	if tk := stateOf(t, a, old); tk.State != "doing" || len(tk.Assignee) != 1 || tk.Assignee[0] != "gpt-6.1-sol" {
		t.Fatalf("fixture: %s %v, want doing by gpt-6.1-sol", tk.State, tk.Assignee)
	}
	staleClock(t, now)
	todo := newStaleTask(t, a, "New work", "built")
	code, out := runText(a, "take", todo, "--model", "gpt-6.1-sol")
	if code != 3 || !strings.Contains(out, "gpt-6.1-sol holds 1 doing task untouched") || !strings.Contains(out, "\n"+old+" (") {
		t.Fatalf("a nameless take by gpt-6.1-sol, which holds %s untouched 48 hours: exit %d, want 3 naming it\n%s", old, code, out)
	}
	if tk := stateOf(t, a, todo); tk.State != "todo" {
		t.Fatalf("refused take moved %s to %s", todo, tk.State)
	}
}

// An epic whose step is its child's and the child are both in hand (d2vn0m):
// two task lines, each parked by its own command, once (text and JSON).
func TestStaleRefusalSaysASharedFixOnce(t *testing.T) {
	now := time.Now().Truncate(time.Minute)
	staleClock(t, now.Add(-48*time.Hour))
	a := boardApp(t)
	epic := newStaleTask(t, a, "Epic", "built")
	kid := newStaleTask(t, a, "Child", "built")
	execute(t, a, "set", kid, "--parent", epic)
	execute(t, a, "take", epic, "--as", "crab", "--model", "m")
	execute(t, a, "take", kid, "--with", epic, "--as", "crab", "--model", "m")
	staleClock(t, now)
	todo := newStaleTask(t, a, "New work", "built")
	code, out := runText(a, "take", todo, "--as", "crab", "--model", "m")
	want := []string{"hug task wait " + epic + ` "on what"`, "hug task wait " + kid + ` "on what"`}
	var fixes []string
	for _, m := range staleFixLine.FindAllStringSubmatch(out, -1) {
		fixes = append(fixes, m[1])
	}
	if code != 3 || len(fixes) != 2 || fixes[0] != want[0] || fixes[1] != want[1] || !strings.Contains(out, "\n"+epic+" (") || !strings.Contains(out, "\n"+kid+" (") {
		t.Fatalf("epic %s and child %s are both parked: exit %d, fix: lines %q, want %q\n%s", epic, kid, code, fixes, want, out)
	}
	_, stdout, _ := runJSON(a, "take", todo, "--as", "crab", "--model", "m", "--json")
	// One fix is the reply's fix; fixes lists them only when there are more.
	var r struct {
		Fix     string   `json:"fix"`
		Fixes   []string `json:"fixes"`
		Waiting []string `json:"waiting"`
	}
	if e := json.Unmarshal([]byte(stdout), &r); e != nil || r.Fix != want[0] || len(r.Fixes) != 2 || len(r.Waiting) != 3 {
		t.Fatalf("JSON: %v fix %q fixes %q waiting %d, want 2 fixes and 3 waiting (two rows, the other ways)\n%s", e, r.Fix, r.Fixes, len(r.Waiting), stdout)
	}
}

// fxd9xd design section 2 (crab's ruling 13:10Z): when git cannot read the
// board's history, hug cannot say what is stale, so take goes through and
// says so: one warning naming why the stale check was skipped, and a fix:
// line that runs. A bad log.date breaks git log and nothing else take does.
func TestStaleCheckSkippedWarnsWhenGitCannotRead(t *testing.T) {
	f := staleBoard(t)
	git(t, f.a.Cwd, "config", "log.date", "no-such-format")
	code, out := runText(f.a, "take", f.todo, "--with", f.done, "--as", "crab", "--model", "m")
	if code != 0 {
		t.Fatalf("git unreadable: take exit %d, want 0 (nothing is stale when hug cannot say)\n%s", code, out)
	}
	var warns []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "warning: ") {
			warns = append(warns, l)
		}
	}
	if len(warns) != 1 || !strings.Contains(warns[0], "stale check skipped") || !strings.Contains(warns[0], "unknown date format") {
		t.Fatalf("git unreadable: warnings %q, want one saying the stale check was skipped and git's reason\n%s", warns, out)
	}
	fix := "hug task ls --state doing --mine --as crab"
	if !strings.Contains(out, "\nfix: "+fix+"\n") {
		t.Fatalf("git unreadable: no fix: %s line\n%s", fix, out)
	}
	if code, ls := runText(f.a, strings.Fields(strings.TrimPrefix(fix, "hug task "))...); code != 0 || !strings.Contains(ls, f.plain) {
		t.Fatalf("the fix does not run: exit %d\n%s", code, ls)
	}
	if tk := stateOf(t, f.a, f.todo); tk.State != "doing" {
		t.Fatalf("git unreadable: %s is %s, want taken", f.todo, tk.State)
	}
}

// When git cannot read the board, hug cannot say what was touched:
// workTouched is nil (not an empty history, which would make every doing
// task stale), and nothing is stale.
func TestStaleNothingWhenGitCannotRead(t *testing.T) {
	t.Parallel()
	gone := filepath.Join(t.TempDir(), "no-such-board")
	ts := []task.Task{{ID: "abc123", Title: "Old", State: "doing", Assignee: []string{"crab"}, Fields: map[string]string{"doing_since": "2026-11-01T09:00"}, Acceptance: []task.Acceptance{{Text: "c"}}}}
	last, why := workTouched(context.Background(), gone, gone, "crab", ts)
	if last != nil || why == "" {
		t.Errorf("git unreadable: workTouched %v, why %q; want nil (hug cannot say) and git's reason", last, why)
	}
	if st := task.StaleTasks(ts, "crab", last, task.StepConfig{}, time.Date(2026, 12, 9, 12, 0, 0, 0, time.Local)); len(st) != 0 {
		t.Errorf("git unreadable: %d stale, want none: %+v", len(st), st)
	}
}
