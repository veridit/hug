package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ayvw9p: hug task edit ID gives a draft of the task's text in a file of the
// editor's own; --save merges it into the board, whatever others wrote
// meanwhile. The board's file is never the editor's.

// draftPath runs hug task edit ID as name (no terminal: it returns at once)
// and returns the path of the draft it made.
func draftPath(t *testing.T, a *App, id, name string) string {
	t.Helper()
	r, e := a.Execute(context.Background(), []string{"edit", id, "--as", name})
	if e != nil {
		t.Fatalf("edit %s --as %s: %v", id, name, e)
	}
	p, _ := r["draft"].(string)
	if p == "" {
		t.Fatalf("edit %s returned no draft path: %v", id, r)
	}
	return p
}

// changeDraft replaces the first from with to in the draft, as the editor would.
func changeDraft(t *testing.T, path, from, to string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), from) {
		t.Fatalf("%q is not in the draft %s:\n%s", from, path, b)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), from, to, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// ayvw9p check 1: edit returns at once with the draft's path; the draft holds
// the text and the open checks, no notes, answers, state or History.
func TestEditReturnsAtOnceWithTheDraftPath(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	execute(t, a, "note", id, "a note that belongs to the board")
	execute(t, a, "check", id, "1", "a tick that belongs to the board")
	p := draftPath(t, a, id, "alice")
	sameFile(t, p, filepath.Join(a.Cwd, ".hug", "drafts", "alice", id+".md"))
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	draft := string(b)
	for _, want := range []string{"Goal as written.", "## Purpose", "## Principle", "## Details", "Second"} {
		if !strings.Contains(draft, want) {
			t.Errorf("%q is not in the draft:\n%s", want, draft)
		}
	}
	for _, not := range []string{"a note that belongs to the board", "which rows?", "state:", "History", "## Notes", "## Questions", "First"} {
		if strings.Contains(draft, not) {
			t.Errorf("%q is in the draft, which holds text and open checks only:\n%s", not, draft)
		}
	}
}

// ayvw9p check 2: two names have drafts of one task; both save, and a note,
// a tick and an answer made meanwhile are all in the file.
func TestTwoDraftsOfOneTaskBothSave(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	alice := draftPath(t, a, id, "alice")
	bob := draftPath(t, a, id, "bob")
	changeDraft(t, alice, "Goal as written.", "Goal by alice.")
	changeDraft(t, bob, "## Purpose\nP", "## Purpose\nP by bob")
	execute(t, a, "note", id, "note written while the drafts were open")
	execute(t, a, "check", id, "1", "tick written while the drafts were open")
	execute(t, a, "answer", id, "the IN PROGRESS rows", "--as", "jhf")
	for _, name := range []string{"alice", "bob"} {
		r := execute(t, a, "edit", id, "--save", "--as", name)
		if r["edit_kept"] != nil {
			t.Fatalf("%s: nothing collided, but the reply says %v", name, r["edit_kept"])
		}
	}
	out := shownTask(t, a, id)
	for _, want := range []string{"Goal by alice.", "P by bob", "note written while the drafts were open", "tick written while the drafts were open", "the IN PROGRESS rows"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is gone after both saved:\n%s", want, out)
		}
	}
	for _, p := range []string{alice, bob} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("the draft %s is left after its save", p)
		}
	}
}

// ayvw9p check 3: a save that would break the board saves nothing; the draft
// stays and the reply names the line and the command.
func TestSaveThatBreaksLintSavesNothing(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	p := draftPath(t, a, id, "alice")
	changeDraft(t, p, "## Details\nD", "## Details\nsee task:zzzzzz/run.log")
	code, out := runText(a, "edit", id, "--save", "--as", "alice")
	if code == 0 {
		t.Fatalf("the save of a link to no task succeeded:\n%s", out)
	}
	for _, want := range []string{"zzzzzz", "fix: hug task "} {
		if !strings.Contains(out, want) {
			t.Errorf("the reply lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(shownTask(t, a, id), "zzzzzz") {
		t.Errorf("the refused text is on the board")
	}
	if _, err := os.Stat(p); err != nil {
		t.Errorf("the draft did not stay: %v", err)
	}
}

// ayvw9p check 3 and crab's ruling 2: the same lines changed by both save
// nothing and the draft gets both texts between marked lines; the save
// refuses while a marked line is left and names it; settled, the save keeps
// both authors' other changes.
func TestCollisionHasAWayOut(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	p := draftPath(t, a, id, "alice")
	changeDraft(t, p, "Goal as written.", "Goal from alice.")
	changeDraft(t, p, "## Purpose\nP", "## Purpose\nP from alice")
	execute(t, a, "set", id, "--goal", "Goal from the board.")
	execute(t, a, "set", id, "--details", "D from the board")
	code, out := runText(a, "edit", id, "--save", "--as", "alice")
	if code == 0 {
		t.Fatalf("a collision was saved:\n%s", out)
	}
	for _, want := range []string{"Goal", "fix: hug task edit " + id} {
		if !strings.Contains(out, want) {
			t.Errorf("the reply lacks %q:\n%s", want, out)
		}
	}
	board := shownTask(t, a, id)
	if !strings.Contains(board, "Goal from the board.") || strings.Contains(board, "from alice") {
		t.Fatalf("the collision saved something:\n%s", board)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("the draft did not stay: %v", err)
	}
	draft := string(b)
	for _, want := range []string{">>> the board now says:", "Goal from the board.", ">>> your text:", "Goal from alice.", ">>> end", "P from alice", "D from the board"} {
		if !strings.Contains(draft, want) {
			t.Errorf("%q is not in the draft after the collision:\n%s", want, draft)
		}
	}
	// A second save, marked lines still there: refused, naming the line.
	code, out = runText(a, "edit", id, "--save", "--as", "alice")
	if code == 0 || !strings.Contains(out, ">>> ") || !strings.Contains(out, "line ") {
		t.Fatalf("a save with marked lines left was not refused with the line (code %d):\n%s", code, out)
	}
	// Settled: his line kept, the markers and the board's line gone.
	settled := strings.NewReplacer(
		">>> the board now says:\nGoal from the board.\n>>> your text:\nGoal from alice.\n>>> end\n", "Goal settled by alice.\n").Replace(draft)
	if settled == draft {
		t.Fatalf("the marked block is not laid out as the test expects:\n%s", draft)
	}
	if err := os.WriteFile(p, []byte(settled), 0o644); err != nil {
		t.Fatal(err)
	}
	execute(t, a, "edit", id, "--save", "--as", "alice")
	out = shownTask(t, a, id)
	for _, want := range []string{"Goal settled by alice.", "P from alice", "D from the board"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is gone after the settled save:\n%s", want, out)
		}
	}
}

// ayvw9p check 4: a tick, state or answer written into a draft is refused
// with its line and the command that does it; nothing is saved.
func TestDraftWithATickStateOrAnswerIsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, from, to, line, cmd string }{
		{"tick", "2. Second", "2. [x] Second", "[x] Second", "hug task check "},
		{"state", "## Title", "state: done\n## Title", "state: done", "hug task "},
		{"answer", "## Open checks", "## Questions\n- which rows? answer: all\n## Open checks", "## Questions", "hug task answer "},
		{"note", "## Open checks", "## Notes\nmy note\n## Open checks", "## Notes", "hug task note "},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, id := editBoard(t)
			p := draftPath(t, a, id, "alice")
			changeDraft(t, p, c.from, c.to)
			code, out := runText(a, "edit", id, "--save", "--as", "alice")
			if code == 0 {
				t.Fatalf("the draft with %q was saved:\n%s", c.line, out)
			}
			for _, want := range []string{c.line, "line ", "fix: " + c.cmd} {
				if !strings.Contains(out, want) {
					t.Errorf("the reply lacks %q:\n%s", want, out)
				}
			}
			if _, err := os.Stat(p); err != nil {
				t.Errorf("the draft did not stay: %v", err)
			}
		})
	}
}

// ruling 3: a task with a draft left: edit opens that one and says so; the
// board having moved on meanwhile without a collision, it is brought up to
// the board's text first.
func TestEditOfATaskWithADraftReopensItAndBringsItUp(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	p := draftPath(t, a, id, "alice")
	changeDraft(t, p, "Goal as written.", "Goal from alice.")
	execute(t, a, "set", id, "--details", "D from the board")
	r := execute(t, a, "edit", id, "--as", "alice")
	if r["draft"] != p {
		t.Fatalf("the second edit made another draft: %v", r["draft"])
	}
	if note, _ := r["note"].(string); !strings.Contains(note, "draft") || strings.Contains(note, "\n") {
		t.Errorf("the reply does not say in one line that this is a draft left behind: %q", note)
	}
	b, _ := os.ReadFile(p)
	for _, want := range []string{"Goal from alice.", "D from the board"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("%q is not in the draft brought up to the board:\n%s", want, b)
		}
	}
	execute(t, a, "edit", id, "--save", "--as", "alice")
	out := shownTask(t, a, id)
	if !strings.Contains(out, "Goal from alice.") || !strings.Contains(out, "D from the board") {
		t.Errorf("the save lost one side:\n%s", out)
	}
}

// ruling 3: a draft that is unchanged when the editor closes leaves nothing
// behind.
func TestUnchangedDraftLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	useEditor(t, a, "", "")
	r := execute(t, a, "edit", id, "--open", "--as", "alice")
	if r["draft"] != nil {
		t.Errorf("the reply names a draft after nothing changed: %v", r["draft"])
	}
	if _, err := os.Stat(filepath.Join(a.Cwd, ".hug", "drafts", "alice", id+".md")); err == nil {
		t.Errorf("an unchanged draft is left behind")
	}
	if n := strings.Count(git(t, filepath.Join(a.Cwd, ".hug", "tasks"), "log", "--oneline"), "hug task edit"); n != 0 {
		t.Errorf("an unchanged edit made %d commits", n)
	}
}

// ruling 1: with a terminal on stdin and stdout, plain edit opens the editor on
// the draft and saves when it closes.
func TestEditInATerminalOpensTheEditorOnTheDraftAndSaves(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	a.Interactive = func() bool { return true }
	useEditor(t, a, "Goal as written.", "Goal from the editor.")
	execute(t, a, "edit", id, "--as", "alice")
	if out := shownTask(t, a, id); !strings.Contains(out, "Goal from the editor.") {
		t.Errorf("the edit made in the editor was not saved:\n%s", out)
	}
}

// --discard removes the draft and changes nothing.
func TestDiscardRemovesTheDraft(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	p := draftPath(t, a, id, "alice")
	changeDraft(t, p, "Goal as written.", "Goal from alice.")
	execute(t, a, "edit", id, "--discard", "--as", "alice")
	if _, err := os.Stat(p); err == nil {
		t.Errorf("the draft is left after --discard")
	}
	if out := shownTask(t, a, id); strings.Contains(out, "from alice") {
		t.Errorf("--discard saved:\n%s", out)
	}
}

// crab, 1 January: the editor saves its copy midway and stays open; another
// writes note TWO; it closes. Both notes and the edit are there, and the
// editor's first save is not a collision: the board's file is never its own.
func TestEditorThatSavesMidwayKeepsBothNotes(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	h := openHeld(t, a, id, "Goal as written.", "Goal as edited.")
	execute(t, a, "note", id, "note ONE")
	h.midway(t)
	execute(t, a, "note", id, "note TWO")
	r, e := h.close(t)
	if e != nil {
		t.Fatalf("edit: %v", e)
	}
	if r["edit_kept"] != nil {
		t.Fatalf("nothing collided, but the reply says %v", r["edit_kept"])
	}
	out := shownTask(t, a, id)
	for _, want := range []string{"Goal as edited.", "note ONE", "note TWO"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is gone:\n%s", want, out)
		}
	}
}

// ayvw9p review 1: without a terminal, the first line of the reply is the
// draft's path, in the text as in JSON.
func TestEditWithoutATerminalPrintsThePathFirst(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	code, out := runText(a, "edit", id, "--as", "alice")
	if code != 0 {
		t.Fatalf("edit: %d\n%s", code, out)
	}
	want := filepath.Join(a.Cwd, ".hug", "drafts", "alice", id+".md")
	first := strings.SplitN(out, "\n", 2)[0]
	if filepath.Base(first) != filepath.Base(want) {
		t.Fatalf("the first line of the reply is %q, want the path %q; reply:\n%s", first, want, out)
	}
	sameFile(t, first, want)
}

// sameFile fails unless a and b name one file: a temp dir may be spelled
// C:\Users\runneradmin or C:\Users\RUNNER~1, the same folder.
func sameFile(t *testing.T, a, b string) {
	t.Helper()
	ia, err := os.Stat(a)
	if err != nil {
		t.Fatalf("%s: %v", a, err)
	}
	ib, err := os.Stat(b)
	if err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	if !os.SameFile(ia, ib) {
		t.Fatalf("%s and %s are not the same file", a, b)
	}
}

// ayvw9p review 3: a check line deleted in the draft saves nothing and says so.
func TestDeletedCheckLineIsNotDroppedInSilence(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	p := draftPath(t, a, id, "alice")
	changeDraft(t, p, "2. Second\n", "")
	code, out := runText(a, "edit", id, "--save", "--as", "alice")
	if code == 0 {
		t.Fatalf("a draft with check 2's line deleted was saved:\n%s", out)
	}
	for _, want := range []string{"check 2", "is gone", "fix: hug task strike " + id + " 2 --reason"} {
		if !strings.Contains(out, want) {
			t.Errorf("the reply lacks %q:\n%s", want, out)
		}
	}
	if _, err := os.Stat(p); err != nil {
		t.Errorf("the draft did not stay: %v", err)
	}
	if !strings.Contains(shownTask(t, a, id), "Second") {
		t.Errorf("check 2 is gone from the board")
	}
}

// ayvw9p review 4: a heading deleted in the draft names the section, and the
// fix is the command that sets it, not hug task edit again.
func TestDeletedHeadingIsNamedWithItsOwnFix(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	p := draftPath(t, a, id, "alice")
	changeDraft(t, p, "## Details\nD\n", "")
	code, out := runText(a, "edit", id, "--save", "--as", "alice")
	if code == 0 {
		t.Fatalf("a draft without its Details heading was saved:\n%s", out)
	}
	if !strings.Contains(out, "Details: the section is empty") {
		t.Errorf("the reply does not name the section:\n%s", out)
	}
	if !strings.Contains(out, "fix: hug task set "+id+" --details") {
		t.Errorf("the fix is not the command that sets Details:\n%s", out)
	}
}

// ayvw9p review 5: the text is written before the base, so a stop between
// them leaves the new text on the old base, never the old text on a new one.
func TestDraftWritesTheTextBeforeTheBase(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	df := draftFile{path: filepath.Join(dir, "x.md"), base: filepath.Join(dir, "x.base")}
	if err := os.Mkdir(df.base, 0o755); err != nil { // the base cannot be written
		t.Fatal(err)
	}
	if err := df.write("new text", []byte("new base")); err == nil {
		t.Fatal("writing the base into a directory did not fail")
	}
	got, err := os.ReadFile(df.path)
	if err != nil || string(got) != "new text" {
		t.Fatalf("the text was not written before the base: %q, %v", got, err)
	}
}

// ayvw9p review S1: a second broken finding of a kind the task already has
// is a new finding: it is counted, not compared by its text.
func TestSecondBrokenFindingOfTheSameKindIsRefused(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	mustFileEdit(t, a, id, "\nD\n", "\nsee task:zzzzzz/run.log\n")
	p := draftPath(t, a, id, "alice")
	changeDraft(t, p, "## Purpose\nP", "## Purpose\nsee task:zzzzzz/run.log")
	code, out := runText(a, "edit", id, "--save", "--as", "alice")
	if code == 0 {
		t.Fatalf("a second link to no task was saved:\n%s", out)
	}
	if _, err := os.Stat(p); err != nil {
		t.Errorf("the draft did not stay: %v", err)
	}
}
