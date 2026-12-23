package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func planTask(t *testing.T, a *App, title string, extra ...string) string {
	t.Helper()
	args := append([]string{"new", title, "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"}, extra...)
	return execute(t, a, args...)["task"].(Reply)["id"].(string)
}

func nextID(t *testing.T, a *App, args ...string) string {
	t.Helper()
	return execute(t, a, append([]string{"next"}, args...)...)["task"].(Reply)["id"].(string)
}

// pyb4x1 check 4: plan A B C, then next returns A though C ranks above it;
// after done A it returns B.
func TestPlanDrivesNext(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	x := planTask(t, a, "First by rank")
	pa := planTask(t, a, "Planned A")
	pb := planTask(t, a, "Planned B")
	if got := nextID(t, a); got != x {
		t.Fatalf("without a plan next = %s, want the first by rank %s", got, x)
	}
	execute(t, a, "plan", pb, pa)
	if got := nextID(t, a); got != pb {
		t.Fatalf("next = %s, want planned %s", got, pb)
	}
	execute(t, a, "take", pb, "--model", "m")
	execute(t, a, "check", pb, "1", "test TestPlan passes")
	execute(t, a, "done", pb)
	if got := nextID(t, a); got != pa {
		t.Fatalf("after done next = %s, want %s", got, pa)
	}
	// Done leaves the plan on read: the plan prints only the open one.
	if _, out := runText(a, "plan"); !strings.Contains(out, "1. "+pa) || strings.Contains(out, pb) {
		t.Fatalf("plan after done:\n%s", out)
	}
}

// pyb4x1 check 5: each member's next is its first fit from the same plan.
func TestPlanFirstFitPerMember(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	k1 := planTask(t, a, "Kestrel one")
	o1 := planTask(t, a, "Osprey one")
	k2 := planTask(t, a, "Kestrel two")
	execute(t, a, "set", k1, "--assignee", "kestrel")
	execute(t, a, "set", k2, "--assignee", "kestrel")
	execute(t, a, "set", o1, "--assignee", "osprey")
	execute(t, a, "plan", o1, k2, k1)
	if got := nextID(t, a, "--mine", "--as", "kestrel"); got != k2 {
		t.Fatalf("kestrel next = %s, want %s (osprey's %s skipped)", got, k2, o1)
	}
	if got := nextID(t, a, "--mine", "--as", "osprey"); got != o1 {
		t.Fatalf("osprey next = %s, want %s", got, o1)
	}
	// A planned task nobody may take now falls back to rank.
	execute(t, a, "plan", o1)
	// k2 was moved above k1 by the first plan and keeps that rank.
	if got := nextID(t, a, "--mine", "--as", "kestrel"); got != k2 {
		t.Fatalf("with nothing planned for kestrel next = %s, want rank order %s", got, k2)
	}
}

// pyb4x1 check 6: plan prints the plan numbered; ls shows it on top.
func TestPlanPrintsAndLsShowsItOnTop(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	x := planTask(t, a, "Unplanned")
	p1 := planTask(t, a, "Planned one")
	p2 := planTask(t, a, "Planned two")
	if _, out := runText(a, "ls"); strings.Contains(out, "plan:") {
		t.Fatalf("ls without a plan has a plan section:\n%s", out)
	}
	execute(t, a, "plan", p2, p1)
	if code, out := runText(a, "plan"); code != 0 || !strings.HasPrefix(out, "1. "+p2+"  todo  Planned two\n2. "+p1+"  todo  Planned one\n") {
		t.Fatalf("plan (exit %d):\n%s", code, out)
	}
	_, out := runText(a, "ls")
	i2, i1, ix := strings.Index(out, p2), strings.Index(out, p1), strings.Index(out, x)
	if !strings.HasPrefix(out, "plan:\n 1. "+p2) || !(i2 < i1 && i1 < ix) || !strings.Contains(out, " 2. "+p1) || !strings.Contains(out, "rest, by priority:\n"+x) {
		t.Fatalf("ls:\n%s", out)
	}
	// A filter that hides plan item 1 keeps item 2's number.
	execute(t, a, "set", p2, "--type", "bug")
	if _, out = runText(a, "ls", "--type", "!bug"); !strings.Contains(out, " 2. "+p1) || strings.Contains(out, p2) {
		t.Fatalf("ls --type !bug:\n%s", out)
	}
	_, out, _ = runJSON(a, "ls", "--jsonl")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if !strings.Contains(lines[0], `"plan":1`) || !strings.Contains(lines[1], `"plan":2`) || strings.Contains(lines[2], `"plan"`) {
		t.Fatalf("ls --jsonl:\n%s", out)
	}
}

// pyb4x1 check 7: a new task never re-ranks the plan; 25 items work.
func TestPlanHasNoCapAndNewTasksDoNotReorderIt(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	var ids []string
	for i := 0; i < 25; i++ {
		ids = append(ids, planTask(t, a, fmt.Sprintf("Item %d", i)))
	}
	rev := make([]string, len(ids))
	for i, id := range ids {
		rev[len(ids)-1-i] = id
	}
	execute(t, a, append([]string{"plan"}, rev...)...)
	planTask(t, a, "Later", "--top")
	_, out := runText(a, "plan")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	lines = lines[:len(lines)-1] // the next: line
	if len(lines) != 25 || !strings.HasPrefix(lines[0], "1. "+rev[0]) || !strings.HasPrefix(lines[24], "25. "+rev[24]) {
		t.Fatalf("plan of 25 after a new --top task (%d lines):\n%s", len(lines), out)
	}
	if got := nextID(t, a); got != rev[0] {
		t.Fatalf("next = %s, want plan item 1 %s", got, rev[0])
	}
}

// crab 2026-12-19: an unknown, a closed or a repeated id refuses the whole
// call, with the same command minus those ids.
func TestPlanRefusesBadIDs(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	p1 := planTask(t, a, "One")
	p2 := planTask(t, a, "Two")
	d := planTask(t, a, "Closed")
	execute(t, a, "take", d, "--model", "m")
	execute(t, a, "check", d, "1", "test TestPlan passes")
	execute(t, a, "done", d)
	code, out := runText(a, "plan", p1, d, "zzzzzz", p2, p1)
	for _, want := range []string{d + " is done", "zzzzzz is not a task", p1 + " is listed twice", "fix: hug task plan " + p1 + " " + p2 + "\n"} {
		if code == 0 || !strings.Contains(out, want) {
			t.Fatalf("plan with bad ids lacks %q (exit %d):\n%s", want, code, out)
		}
	}
	if _, out = runText(a, "plan"); !strings.Contains(out, "empty") {
		t.Fatalf("a refused plan changed the plan:\n%s", out)
	}
}

func TestPlanAddAfterDrop(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	p1, p2, p3 := planTask(t, a, "One"), planTask(t, a, "Two"), planTask(t, a, "Three")
	execute(t, a, "plan", p1, p3)
	execute(t, a, "plan", "--add", p2, "--after", p1)
	if _, out := runText(a, "plan"); !strings.Contains(out, "1. "+p1) || !strings.Contains(out, "2. "+p2) || !strings.Contains(out, "3. "+p3) {
		t.Fatalf("after --add --after:\n%s", out)
	}
	if code, out := runText(a, "plan", "--add", p2); code == 0 || !strings.Contains(out, "fix: hug task plan --drop "+p2) {
		t.Fatalf("add of a planned id (exit %d):\n%s", code, out)
	}
	execute(t, a, "plan", "--drop", p2)
	if _, out := runText(a, "plan"); strings.Contains(out, p2) || !strings.Contains(out, "2. "+p3) {
		t.Fatalf("after --drop:\n%s", out)
	}
	if code, out := runText(a, "plan", "--drop", p2); code == 0 || !strings.Contains(out, "fix: hug task plan\n") {
		t.Fatalf("drop of an unplanned id (exit %d):\n%s", code, out)
	}
	execute(t, a, "plan", "--add", p2)
	if _, out := runText(a, "plan"); !strings.Contains(out, "3. "+p2) {
		t.Fatalf("--add without --after goes last:\n%s", out)
	}
}

// crab 2026-12-19: the plan is the tag plan in rank order; a task loses the
// tag on every close path, in the same write.
func TestPlanTagLeavesOnEveryClosePath(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	keep := planTask(t, a, "Stays")
	cases := map[string][]string{
		"done":     {"done"},
		"drop":     {"drop", "no longer needed"},
		"set done": {"set", "--state", "done"},
	}
	for name, closer := range cases {
		id := planTask(t, a, "Closes by "+name)
		execute(t, a, "plan", keep, id)
		execute(t, a, "take", id, "--model", "m")
		execute(t, a, "check", id, "1", "test TestPlan passes")
		args := append([]string{closer[0], id}, closer[1:]...)
		if code, out := runText(a, args...); code != 0 {
			t.Fatalf("%s: exit %d\n%s", name, code, out)
		}
		if f := taskFile(t, a, id); strings.Contains(f, "plan") && strings.Contains(strings.SplitN(f, "\n## ", 2)[0], "plan") {
			t.Fatalf("%s: the closed task still carries the tag:\n%s", name, f)
		}
		if _, out := runText(a, "plan"); strings.Contains(out, id) || !strings.Contains(out, keep) {
			t.Fatalf("%s: plan after close:\n%s", name, out)
		}
	}
}

// set --state dropped is refused without a reason today (drop needs one);
// the refused call leaves the tag, and the task, as they were.
func TestPlanSetStateDroppedRefusedKeepsTag(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := planTask(t, a, "Stays planned")
	execute(t, a, "plan", id)
	if code, _ := runText(a, "set", id, "--state", "dropped"); code == 0 {
		t.Fatal("set --state dropped without a reason succeeded")
	}
	if _, out := runText(a, "plan"); !strings.HasPrefix(out, "1. "+id) {
		t.Fatalf("plan after the refused set:\n%s", out)
	}
}

// The plan is only the tag: setting it by hand with set --tag plan is the
// same plan, and lint never calls the tag unlisted.
func TestPlanTagIsThePlanAndLintAllowsIt(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	x := planTask(t, a, "One")
	y := planTask(t, a, "Two")
	execute(t, a, "set", y, "--tag", "plan")
	if _, out := runText(a, "plan"); !strings.HasPrefix(out, "1. "+y) {
		t.Fatalf("tagged by hand:\n%s", out)
	}
	// Tagged by hand it is the plan though x ranks above it: next goes to y.
	if got := nextID(t, a); got != y {
		t.Fatalf("next = %s, want the planned %s, not %s by rank", got, y, x)
	}
	execute(t, a, "tags", "add", "other")
	execute(t, a, "set", x, "--tag", "stray")
	code, out := runText(a, "lint", x)
	if !strings.Contains(out, "unlisted tag: stray") {
		t.Fatalf("lint no longer flags an unlisted tag, so this test proves nothing (exit %d):\n%s", code, out)
	}
	if _, out = runText(a, "lint", y); strings.Contains(out, "unlisted tag: plan") {
		t.Fatalf("lint flags the plan tag (exit %d):\n%s", code, out)
	}
}

// yh3hpt: next says when age lifted its pick, as text and in JSON (MCP
// task_next runs this command); hug.toml [next] sets the span.
func TestNextSaysAgeLiftedIt(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	first := planTask(t, a, "First by rank")
	old := planTask(t, a, "Waited a long time")
	if got := nextID(t, a); got != first {
		t.Fatalf("a fresh board: next = %s, want %s", got, first)
	}
	// Age the second task: its created day, a month back.
	path := filepath.Join(a.Cwd, TaskDir)
	files, _ := filepath.Glob(filepath.Join(path, "*", old+".md"))
	if len(files) != 1 {
		t.Fatalf("task file of %s: %v", old, files)
	}
	b, _ := os.ReadFile(files[0])
	b = regexp.MustCompile(`(?m)^created: .*$`).ReplaceAll(b, []byte("created: 2020-01-02"))
	if e := os.WriteFile(files[0], b, 0o644); e != nil {
		t.Fatal(e)
	}
	r := execute(t, a, "next")
	if r["task"].(Reply)["id"] != old || !strings.HasPrefix(r["lifted"].(string), "lifted: waited ") || !strings.HasSuffix(r["lifted"].(string), "days; none of the last 4 taken had; to leave it: hug task set "+old+" --tag later") {
		t.Fatalf("next: %v", r)
	}
	if _, out := runText(a, "next"); !strings.Contains(out, "lifted: waited ") {
		t.Fatalf("text next does not say it:\n%s", out)
	}
	// The way out the line names works: tagged later, it is left alone.
	execute(t, a, "set", old, "--tag", "later")
	if got := nextID(t, a); got != first {
		t.Fatalf("after set --tag later: next = %s, want %s", got, first)
	}
	execute(t, a, "set", old, "--tag", "later=")
	if got := nextID(t, a); got != old {
		t.Fatalf("tag later removed: next = %s, want %s", got, old)
	}
	if e := os.WriteFile(filepath.Join(path, "hug.toml"), []byte("[next]\naging_every = 0\n"), 0o644); e != nil {
		t.Fatal(e)
	}
	if got := nextID(t, a); got != first {
		t.Fatalf("aging_every = 0: next = %s, want %s", got, first)
	}
}
