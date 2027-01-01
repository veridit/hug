package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// bigTask is a task whose note is 50 KB: the reply of a write to it must not
// carry that back (7df33r: Jørgen, after hug task set bkeg94 --budget 15).
func bigTask(t *testing.T) (*App, string, string) {
	t.Helper()
	a := boardApp(t)
	id := execute(t, a, "new", "Big", "--goal", "g", "--purpose", "p", "--principle", "q", "--details", "d",
		"--accept", "first", "--accept", "second", "--tag", "parser")["task"].(Reply)["id"].(string)
	other := execute(t, a, "new", "Other", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--tag", "parser")["task"].(Reply)["id"].(string)
	execute(t, a, "note", id, strings.Repeat("BIGNOTE a line of the task's own history. ", 1200))
	if r := execute(t, a, "show", id); len(r["task"].(Reply)["notes"].(string)) < 50000 {
		t.Fatalf("the fixture's notes are %d bytes, want 50 KB", len(r["task"].(Reply)["notes"].(string)))
	}
	return a, id, other
}

// Check 1: each write says what it changed in under 600 bytes of text, the
// field or item and its new value, and not the task.
func TestWritesReplyInUnder600BytesAndNameWhatChanged(t *testing.T) {
	t.Parallel()
	a, id, other := bigTask(t)
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"set budget", []string{"set", id, "--budget", "15"}, []string{"budget: (none) -> 15"}},
		{"set tag", []string{"set", id, "--tag", "cost"}, []string{"cost"}},
		{"note", []string{"note", id, "the short note"}, []string{"the short note"}},
		{"check", []string{"check", id, "1", "evidence that shows it holds"}, []string{"ticked check 1: first"}},
		{"strike", []string{"strike", id, "2", "--reason", "no longer needed"}, []string{"struck check 2", "no longer needed"}},
		{"strike undo", []string{"strike", id, "2", "--undo"}, []string{"restored check 2"}},
		{"dep add", []string{"dep", id, "--add", other}, []string{"depends on", other}},
		{"dep remove", []string{"dep", id, "--remove", other}, []string{"no longer depends on", other}},
		{"ask", []string{"ask", id, "--to", "jhf", "which way do we go?"}, []string{"question 1 to jhf: which way do we go?"}},
		{"answer", []string{"answer", id, "this way", "--as", "jhf"}, []string{"answered question 1: this way"}},
		{"move", []string{"move", id, "--after", other}, []string{"moved", id, "after " + other}},
	}
	for _, c := range cases {
		code, out := runText(a, c.args...)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s", c.name, code, out)
		}
		if len(out) >= 600 {
			t.Errorf("%s: the reply is %d bytes, want under 600:\n%.700s", c.name, len(out), out)
		}
		if strings.Contains(out, "BIGNOTE") {
			t.Errorf("%s: the reply carries the task's notes", c.name)
		}
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("%s: the reply lacks %q:\n%s", c.name, w, out)
			}
		}
	}
}

// Check 2: --json and MCP (the same reply) hold no notes, details or history,
// and keep what a reader of the reply uses: the task's id, state and stage.
func TestWritesJSONReplyHoldsNoNotesDetailsOrHistory(t *testing.T) {
	t.Parallel()
	a, id, other := bigTask(t)
	for _, args := range [][]string{
		{"set", id, "--priority", "high"},
		{"note", id, "short"},
		{"check", id, "1", "evidence that shows it holds"},
		{"ask", id, "--to", "jhf", "which way?"},
		{"answer", id, "this way", "--as", "jhf"},
		{"strike", id, "2", "--reason", "no longer needed"},
		{"dep", id, "--add", other},
		{"move", id, "--top"},
	} {
		r := execute(t, a, args...)
		tj, ok := r["task"].(Reply)
		if !ok {
			t.Fatalf("%v: no task in the reply: %v", args, r)
		}
		for _, k := range []string{"notes", "details", "goal", "purpose", "principle", "sections", "acceptance", "questions", "history", "requests"} {
			if _, has := tj[k]; has {
				t.Errorf("%v: the reply's task holds %q", args, k)
			}
		}
		for _, k := range []string{"id", "slug", "title", "state"} {
			if tj[k] == nil || tj[k] == "" {
				t.Errorf("%v: the reply's task lacks %q: %v", args, k, tj)
			}
		}
		if tj["id"] != id {
			t.Errorf("%v: task id %v, want %s", args, tj["id"], id)
		}
		b, _ := json.Marshal(r)
		if len(b) > 2500 || strings.Contains(string(b), "BIGNOTE") {
			t.Errorf("%v: the JSON reply is %d bytes and holds the notes: %.300s", args, len(b), b)
		}
	}
}

// Check 3: what hug has to tell is never cut: a lint finding, a warning and
// a delivery receipt stay in the short reply.
func TestWritesKeepFindingsWarningsAndReceipts(t *testing.T) {
	t.Parallel()
	a, id, _ := bigTask(t)
	_, out := runText(a, "set", id, "--title", strings.Repeat("a", 90))
	if !strings.Contains(out, "lint: 1 finding") || !strings.Contains(out, "fix: ") {
		t.Errorf("the lint finding is not in the reply:\n%s", out)
	}
	if strings.Contains(out, "BIGNOTE") {
		t.Errorf("the reply carries the task's notes:\n%.300s", out)
	}
	execute(t, a, "take", id, "--as", "piglet", "--model", "m")
	_, out = runText(a, "set", id, "--assignee", "other")
	if !strings.Contains(out, "warning: set --assignee changes only the assignee") || !strings.Contains(out, "fix: hug task take") {
		t.Errorf("the set --assignee warning is not in the reply:\n%s", out)
	}
	if strings.Contains(out, "BIGNOTE") {
		t.Errorf("the reply carries the task's notes:\n%.300s", out)
	}

	b, pid, _ := pigBoard(t)
	lodgebook := newFakePigAs(t, "octopus", "pig-octopus-lodgebook", otherRepo(t), true)
	b.PigAgentDirs = pigDirs(lodgebook)
	_, out = runText(b, "answer", pid, "yes, in the caller", "--as", "jhf")
	if !strings.Contains(out, "receipt: pending, not delivered: ") {
		t.Errorf("the delivery receipt is not in the reply:\n%s", out)
	}
}
