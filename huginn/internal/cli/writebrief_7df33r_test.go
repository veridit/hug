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

// crab's AMEND 1: a text from stdin is reported by what was stored, its
// first line, not by its dash; an answer names the question's number.
func TestWritesNameTheStoredTextNotTheDash(t *testing.T) {
	t.Parallel()
	a, id, _ := bigTask(t)
	stdin := func(text string, args ...string) string {
		t.Helper()
		a.In = strings.NewReader(text)
		code, out := runText(a, args...)
		if code != 0 {
			t.Fatalf("%v: exit %d\n%s", args, code, out)
		}
		return out
	}
	out := stdin("first line of a note\nsecond line\n", "note", id, "-")
	if !strings.Contains(out, "noted: first line of a note …") || strings.Contains(out, "noted: -") {
		t.Errorf("note from stdin:\n%s", out)
	}
	out = stdin("which way first?\nand why\n", "ask", id, "--to", "jhf", "-")
	if !strings.Contains(out, "question 1 to jhf: which way first? …") {
		t.Errorf("ask from stdin:\n%s", out)
	}
	out = stdin("a second question\nmore\n", "ask", id, "--to", "jhf", "-")
	if !strings.Contains(out, "question 2 to jhf: a second question …") {
		t.Errorf("second ask from stdin:\n%s", out)
	}
	out = stdin("the answer to two\nwith a reason\n", "answer", id, "2", "-", "--as", "jhf")
	if !strings.Contains(out, "answered question 2: the answer to two …") || strings.Contains(out, "answered: -") {
		t.Errorf("answer 2 from stdin:\n%s", out)
	}
	out = stdin("the answer to one\n", "answer", id, "-", "--as", "jhf")
	if !strings.Contains(out, "answered question 1: the answer to one") {
		t.Errorf("answer (the one open) from stdin:\n%s", out)
	}
}

// crab's AMEND 2: request, resolve and promote are writes too.
func TestRequestResolveAndPromoteReplyShortToo(t *testing.T) {
	t.Parallel()
	a, id, _ := bigTask(t)
	out := func(args ...string) string {
		t.Helper()
		code, o := runText(a, args...)
		if code != 0 {
			t.Fatalf("%v: exit %d\n%s", args, code, o)
		}
		if len(o) >= 600 || strings.Contains(o, "BIGNOTE") {
			t.Errorf("%v: the reply is %d bytes (want under 600), notes in it: %v\n%.700s", args, len(o), strings.Contains(o, "BIGNOTE"), o)
		}
		return o
	}
	if o := out("request", id, "change the goal\nit is vague", "--as", "jhf"); !strings.Contains(o, "request 1: change the goal …") {
		t.Errorf("request:\n%s", o)
	}
	if o := out("resolve", id, "1", "made the goal one sentence\nsee the diff", "--as", "crab"); !strings.Contains(o, "resolved request 1: made the goal one sentence …") {
		t.Errorf("resolve:\n%s", o)
	}
	o := out("promote", id, "2")
	idx := strings.Index(o, "promoted item 2 to ")
	if idx < 0 || !strings.Contains(o, "second") {
		t.Fatalf("promote does not say what it made:\n%s", o)
	}
	newID := strings.Fields(o[idx+len("promoted item 2 to "):])[0]
	newID = strings.TrimSuffix(newID, ":")
	if r := execute(t, a, "show", newID); r["task"].(Reply)["id"] != newID {
		t.Errorf("the id %q in the reply is not the new task: %v", newID, r["task"])
	}
	// The JSON reply keeps the new task's id.
	r := execute(t, a, "promote", id, "1")
	if tj, _ := r["task"].(Reply); tj["id"] == nil || tj["id"] == id || !isBrief(tj) {
		t.Errorf("promote JSON: want the new task, short: %v", tj)
	}
}

// crab's AMEND 2: every command that is not read-only, once, on a task with a
// 50 KB note. Any reply over 600 bytes fails, unless the command is named in
// bigReplyOK with its reason. A command this table does not know fails too, so
// a new command must be looked at.
func TestEveryWriteRepliesUnder600BytesOnABigTask(t *testing.T) {
	t.Parallel()
	// steps run before the measured command, on the same fresh big task.
	type row struct {
		pre  [][]string
		args []string // ID and OTHER are replaced
	}
	table := map[string]row{
		"drop":    {nil, []string{"drop", "ID", "not needed"}},
		"wait":    {[][]string{{"take", "ID", "--as", "piglet", "--model", "m"}}, []string{"wait", "ID", "--until", "2099-01-01", "a date"}},
		"resume":  {[][]string{{"take", "ID", "--as", "piglet", "--model", "m"}, {"wait", "ID", "--until", "2099-01-01", "a date"}}, []string{"resume", "ID"}},
		"design":  {nil, []string{"design", "ID", "which design?", "--for", "jhf"}},
		"done":    {[][]string{{"take", "ID", "--as", "piglet", "--model", "m"}, {"check", "ID", "1", "evidence one is here"}, {"check", "ID", "2", "evidence two is here"}}, []string{"done", "ID", "--reflect", "a short reflection on this work"}},
		"review":  {[][]string{{"take", "ID", "--as", "piglet", "--model", "m"}}, []string{"review", "ID", "--by", "crab"}},
		"move":    {nil, []string{"move", "ID", "--top"}},
		"check":   {nil, []string{"check", "ID", "1", "evidence one is here"}},
		"strike":  {nil, []string{"strike", "ID", "1", "--reason", "not needed"}},
		"promote": {nil, []string{"promote", "ID", "1"}},
		"note":    {nil, []string{"note", "ID", "a short note"}},
		"dep":     {nil, []string{"dep", "ID", "--add", "OTHER"}},
		"set":     {nil, []string{"set", "ID", "--priority", "high"}},
		"ask":     {nil, []string{"ask", "ID", "--to", "jhf", "which way?"}},
		"answer":  {[][]string{{"ask", "ID", "--to", "jhf", "which way?"}}, []string{"answer", "ID", "this way", "--as", "jhf"}},
		"request": {nil, []string{"request", "ID", "change the goal", "--as", "jhf"}},
		"resolve": {[][]string{{"request", "ID", "change the goal", "--as", "jhf"}}, []string{"resolve", "ID", "1", "changed it", "--as", "crab"}},
		"attach":  {nil, []string{"attach", "ID", "--content", "text of the file", "--name", "f.txt"}},
		"detach":  {[][]string{{"attach", "ID", "--content", "text of the file", "--name", "f.txt"}}, []string{"detach", "ID", "f.txt"}},
		"file":    {[][]string{{"attach", "ID", "--content", "text of the file", "--name", "f.txt"}}, []string{"file", "rename", "ID", "f.txt", "g.txt"}},
	}
	// bigReplyOK are the commands that may reply long, and why.
	bigReplyOK := map[string]string{
		"new":  "echoes what was typed, and the new task is small",
		"take": "crab's ruling on 7df33r: take stays whole, who takes a task reads it next, and its size is h4e7f1's work (it prints 50,903 bytes on this fixture)",
	}
	// notATaskWrite are writes that do not read a task (or only print a
	// board-wide list), so a big task cannot make their reply long.
	notATaskWrite := map[string]string{
		"init": "makes the board", "edit": "opens an editor", "coordinator": "names the coordinator",
		"memory": "memory, not a task", "plan": "the plan's ids, not a task", "rebalance": "one line of counts",
		"states": "a list", "people": "a list", "tags": "a list", "models": "a list", "defects": "a board list",
		"sync": "one line", "deduce": "a board report", "land": "a branch, not a task", "import": "an importer's count",
		"tui": "interactive", "install": "not tasks", "uninstall": "not tasks", "reflections": "a list of reflections",
	}
	for _, c := range Commands {
		if readOnly[c] {
			continue
		}
		if _, ok := table[c]; ok {
			continue
		}
		if _, ok := bigReplyOK[c]; ok {
			continue
		}
		if _, ok := notATaskWrite[c]; ok {
			continue
		}
		t.Errorf("command %q is a write this test does not know: add it to the table (a task write) or to notATaskWrite/bigReplyOK with the reason", c)
	}
	for name, row := range table {
		a, id, other := bigTask(t)
		sub := func(args []string) []string {
			var out []string
			for _, x := range args {
				switch x {
				case "ID":
					x = id
				case "OTHER":
					x = other
				}
				out = append(out, x)
			}
			return out
		}
		for _, p := range row.pre {
			if code, out := runText(a, sub(p)...); code != 0 {
				t.Fatalf("%s: the step %v failed (exit %d):\n%s", name, p, code, out)
			}
		}
		args := sub(row.args)
		code, out := runText(a, args...)
		if code != 0 {
			t.Errorf("%s: %v exit %d:\n%.400s", name, args, code, out)
			continue
		}
		if len(out) >= 600 || strings.Contains(out, "BIGNOTE") {
			t.Errorf("%s: %v replied %d bytes (want under 600; notes in it: %v):\n%.500s", name, args, len(out), strings.Contains(out, "BIGNOTE"), out)
		}
	}
}

// crab's AMEND 1 (second round): the question an answer names is the one that
// was answered, not the first whose text matches: "yes" twice.
func TestAnswersAndRequestsWithTheSameTextNameTheirOwnNumber(t *testing.T) {
	t.Parallel()
	a, id, _ := bigTask(t)
	for _, q := range []string{"first?", "second?"} {
		execute(t, a, "ask", id, "--to", "jhf", q)
	}
	for _, c := range []struct{ n, want string }{{"2", "answered question 2: yes"}, {"1", "answered question 1: yes"}} {
		code, out := runText(a, "answer", id, c.n, "yes", "--as", "jhf")
		if code != 0 || !strings.Contains(out, c.want) {
			t.Errorf("answer %s yes (exit %d): want %q:\n%s", c.n, code, c.want, out)
		}
	}
	// the one open question, answered without its number, with a text an
	// earlier answer already had
	execute(t, a, "ask", id, "--to", "jhf", "third?")
	if code, out := runText(a, "answer", id, "yes", "--as", "jhf"); code != 0 || !strings.Contains(out, "answered question 3: yes") {
		t.Errorf("the only open question is 3 (exit %d):\n%s", code, out)
	}
	for i, want := range []string{"request 1: same words", "request 2: same words"} {
		code, out := runText(a, "request", id, "same words", "--as", "jhf")
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("request %d (exit %d): want %q:\n%s", i+1, code, want, out)
		}
	}
}
