package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// jorgenEdit is the exact line Jørgen added to qawmnb's Depends on (rx74bp).
const jorgenEdit = "Is there a task:asdfasdf or ticket:asdlfkjasldkfj?"

// editWith goes through the TUI's own edit path (e, Enter), lets "the
// editor" rewrite the selected task file with change, then delivers the
// editor's result as Bubble Tea would.
func editWith(t *testing.T, m model, change func(string) string) model {
	t.Helper()
	t.Setenv("VISUAL", "true")
	sel, ok := m.selected()
	if !ok {
		t.Fatal("nothing selected")
	}
	m, cmd := key(m, "e")
	if cmd == nil {
		// The ordinary edit asks first; with the notice up, e goes at once.
		m, cmd = key(m, "enter")
	}
	if cmd == nil {
		t.Fatal("no editor command: " + m.message)
	}
	file := filepath.Join(m.store.Root, sel.Path)
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	after := change(string(b))
	if after == string(b) {
		t.Fatal("edit changed nothing")
	}
	if err := os.WriteFile(file, []byte(after), 0600); err != nil {
		t.Fatal(err)
	}
	// The message the editor's close reports, as e recorded it.
	next, _ := m.Update(m.lastEdit)
	return next.(model)
}
func addDep(line string) func(string) string {
	return func(s string) string {
		return strings.Replace(s, "## Depends on\n", "## Depends on\n"+line+"\n", 1)
	}
}

// After the editor closes on Jørgen's edit, the TUI says what is wrong and
// how to fix it, e reopens the editor on that task without a question, the
// task is not blocked and shows no dependency row; Esc dismisses.
func TestEditNoticeShowsFindingFixAndReopens(t *testing.T) {
	m := fixture(t)
	m.width, m.height = 160, 30
	m.resize()
	target, _ := m.selected()
	m = editWith(t, m, addDep(jorgenEdit))
	view := ansi.Strip(m.View())
	t.Log("\n" + view)
	for _, want := range []string{
		"⚠ " + target.ID + " line ",
		`not a dependency: "Is there a task:asdfasdf or ticket:asdlfkjasldkfj?"`,
		"▶ fix: hug task edit " + target.ID + " · edit again · Esc dismiss",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q in:\n%s", want, view)
		}
	}
	// Only what the edit introduced: the fixture's older missing-section
	// finding is not the notice.
	if strings.Contains(view, "(+") {
		t.Fatal("notice counts findings the edit did not introduce:\n" + view)
	}
	if strings.Contains(view, "dangling") || strings.Contains(view, "re-linted") {
		t.Fatal("old wording:\n" + view)
	}
	if m.blocked[target.Path] {
		t.Fatal("prose made the task blocked")
	}
	again, cmd := key(m, "e")
	if cmd == nil || again.confirm != "" {
		t.Fatal("e must reopen the editor at once while the notice shows")
	}
	// The detail header carries the finding, its line and its fix; there
	// is no dependency row and nothing open.
	d := press(m, "enter")
	detail := ansi.Strip(d.View())
	t.Log("\n" + detail)
	for _, want := range []string{"⚠ line ", `not a dependency: "Is there`, "  fix: hug task edit " + target.ID, "no dependencies"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("detail missing %q:\n%s", want, detail)
		}
	}
	if strings.Contains(detail, "] open") {
		t.Fatalf("prose shown as a dependency:\n%s", detail)
	}
	m = press(m, "esc")
	if strings.Contains(ansi.Strip(m.View()), "edit again") {
		t.Fatal("notice survived Esc")
	}
	if _, cmd := key(m, "e"); cmd != nil {
		t.Fatal("after Esc, e is the ordinary edit that asks first")
	}
}

// Undoing the edit clears the notice and its key.
func TestEditNoticeGoneWhenClean(t *testing.T) {
	m := fixture(t)
	m.width, m.height = 160, 30
	m.resize()
	m = editWith(t, m, addDep(jorgenEdit))
	if !strings.Contains(ansi.Strip(m.View()), "edit again") {
		t.Fatal("no notice")
	}
	m = editWith(t, m, func(s string) string { return strings.Replace(s, jorgenEdit+"\n", "", 1) })
	v := ansi.Strip(m.View())
	if strings.Contains(v, "edit again") || !strings.Contains(v, "editor closed; re-linted") {
		t.Fatalf("clean edit:\n%s", v)
	}
}

// A missing dependency gets the notice too, with its remove command.
func TestEditNoticeMissingDependency(t *testing.T) {
	m := fixture(t)
	m.width, m.height = 160, 30
	m.resize()
	target, _ := m.selected()
	m = editWith(t, m, addDep("- zz9zz9"))
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "depends on zz9zz9, but no task has that id or alias") || !strings.Contains(view, "▶ fix: hug task dep "+target.ID+" --remove zz9zz9 · edit again") {
		t.Fatal(view)
	}
}

// Narrow terminals cut the fix, never the key that works.
func TestEditNoticeNarrowKeepsKey(t *testing.T) {
	m := fixture(t)
	m.width, m.height = 60, 20
	m.resize()
	m = editWith(t, m, addDep(jorgenEdit))
	if !strings.Contains(ansi.Strip(m.View()), "· edit again · Esc dismiss") {
		t.Fatal(ansi.Strip(m.View()))
	}
}

// t01kqm: a closed task is not judged. Its advice and its broken findings
// leave the header count, the lint view, the marks and its own detail, and
// the overview names nothing hidden, matching hug task lint.
func TestClosedTaskIsNotJudged(t *testing.T) {
	t.Parallel()
	m := fixture(t)
	m.width, m.height = 160, 30
	m.resize()
	target, _ := m.selected()
	// Advice (section-order) and broken (a Depends on line that is not one).
	file := filepath.Join(m.store.Root, target.Path)
	b, _ := os.ReadFile(file)
	text := strings.Replace(string(b), "\n## Depends on\n", "\n", 1)
	if err := os.WriteFile(file, []byte(strings.Replace(text, "\n## Goal\n", "\n## Depends on\nNothing\n\n## Goal\n", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	m.refresh(target.Path)
	before, brokenBefore := len(m.findings), m.brokenCount()
	if !m.linted[target.Path] || !m.broken[target.Path] {
		t.Fatal("fixture task has no advice and broken finding")
	}
	for i := range target.Acceptance {
		if _, e := m.store.Check(target.ID, i+1); e != nil {
			t.Fatal(e)
		}
	}
	if _, err := m.store.Take(target.ID, "tester"); err != nil { // take before done (6ephqk)
		t.Fatal(err)
	}
	if _, err := m.store.Done(target.ID); err != nil {
		t.Fatal(err)
	}
	m.refresh(target.Path)
	if m.linted[target.Path] || m.broken[target.Path] || len(m.findings) >= before || m.brokenCount() >= brokenBefore {
		t.Fatalf("closed task still judged: %d of %d findings, %d of %d broken", len(m.findings), before, m.brokenCount(), brokenBefore)
	}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, fmt.Sprintf("! %d broken", m.brokenCount())) && m.brokenCount() > 0 {
		t.Fatal(view)
	}
	m.setView("overview")
	if v := ansi.Strip(m.View()); strings.Contains(v, "hidden") {
		t.Fatal(v)
	}
	m.setView("lint")
	for _, i := range m.indices() {
		if m.visible[i].Path == target.Path {
			t.Fatal("closed task in the lint view")
		}
	}
	m.detailPath, m.detail = target.Path, true
	if h := strings.Join(m.detailHeader(target), "\n"); strings.Contains(h, "⚠") {
		t.Fatal("closed task's detail shows a finding: " + h)
	}
}

// The editor's e runs Options.AfterEdit for the task it opened, with the task
// and its file as they were, before the commit and inside the turn (finch's
// zknz8h round 3: e started the editor and skipped the guard and the holders).
func TestEditRunsAfterEditHookBeforeCommit(t *testing.T) {
	m := fixture(t)
	var calls []string
	m.opts.AfterEdit = func(before task.Task, original []byte) error {
		calls = append(calls, "after "+before.ID+" "+before.State+" "+fmt.Sprint(strings.Contains(string(original), "state: todo")))
		return nil
	}
	m.opts.Commit = func(msg string) error { calls = append(calls, "commit"); return nil }
	m.opts.Turn = func() func() { calls = append(calls, "turn"); return func() { calls = append(calls, "release") } }
	sel, _ := m.selected()
	m = editWith(t, m, addDep("task:"+sel.ID))
	_ = m
	// One turn over the guard and the commit.
	want := []string{"turn", "after " + sel.ID + " todo true", "commit", "release"}
	if strings.Join(calls, "|") != strings.Join(want, "|") {
		t.Fatalf("calls %q, want %q", calls, want)
	}
}

// A refusal by the hook is shown, not "editor closed".
func TestEditAfterEditRefusalIsShown(t *testing.T) {
	m := fixture(t)
	m.opts.AfterEdit = func(task.Task, []byte) error { return errors.New("X holds this task; the file is as it was") }
	m = editWith(t, m, addDep("x"))
	if got := m.message; !strings.Contains(got, "holds this task") {
		t.Fatalf("message %q", got)
	}
}

// The marked tasks' editor (editMarked) runs the hook for each task it
// opened, with that task as it was.
func TestEditMarkedRunsAfterEditHookForEach(t *testing.T) {
	t.Setenv("VISUAL", "true")
	m := fixture(t)
	var seen []string
	m.opts.AfterEdit = func(before task.Task, original []byte) error {
		seen = append(seen, before.ID)
		return nil
	}
	m = press(m, " ", " ") // marks both tasks
	m, cmd := key(m, "e")
	if cmd == nil {
		m, cmd = key(m, "enter")
	}
	if cmd == nil || len(m.lastEdit.edited) != 2 {
		t.Fatalf("editor not started for both: cmd %v, edited %d, message %q", cmd != nil, len(m.lastEdit.edited), m.message)
	}
	m.Update(m.lastEdit)
	if len(seen) != 2 || seen[0] == seen[1] {
		t.Fatalf("hook ran for %q, want the two marked tasks", seen)
	}
}

// The guard judges against the file the editor opened, not the TUI's loaded
// copy: another writer made the task doing after the TUI loaded it.
func TestEditHookGetsTheTaskAsOnDisk(t *testing.T) {
	t.Setenv("VISUAL", "true")
	m := fixture(t)
	sel, _ := m.selected()
	file := filepath.Join(m.store.Root, sel.Path)
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(b), "state: todo", "state: doing", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	var got string
	m.opts.AfterEdit = func(before task.Task, original []byte) error { got = before.State; return nil }
	m, cmd := key(m, "e")
	if cmd == nil {
		m, cmd = key(m, "enter")
	}
	if cmd == nil {
		t.Fatal("no editor: " + m.message)
	}
	m.Update(m.lastEdit)
	if got != "doing" {
		t.Fatalf("hook got state %q, the disk has doing (the loaded copy todo)", got)
	}
}

// m31gkd check 2 (this side): e hands Options.AfterEdit the file as it was
// when the editor opened it, though the file changed on disk meanwhile: that
// is the base the merge of what others wrote needs. The merge is afterEdit's
// (cli, TestTUIEditorCloseKeepsWhatOthersWroteMeanwhile).
func TestEditHandsTheOpenedBytesToAfterEditNotTheFileNow(t *testing.T) {
	m := fixture(t)
	t.Setenv("VISUAL", "true")
	sel, _ := m.selected()
	file := filepath.Join(m.store.Root, sel.Path)
	opened, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var got []byte
	m.opts.AfterEdit = func(before task.Task, original []byte) error { got = original; return nil }
	m, cmd := key(m, "e")
	if cmd == nil {
		m, cmd = key(m, "enter")
	}
	if cmd == nil {
		t.Fatal("no editor command: " + m.message)
	}
	// Another writer changes the file after the editor opened it.
	if err := os.WriteFile(file, append(append([]byte(nil), opened...), []byte("\nwritten meanwhile\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	m.Update(m.lastEdit)
	if string(got) != string(opened) {
		t.Fatalf("AfterEdit got %d bytes, not the %d the editor opened:\n%s", len(got), len(opened), got)
	}
}

// ayvw9p review 6: after e on a draft the footer says what happened to it:
// saved, nothing changed, or why it was not saved, in words for a person.
func TestEditDraftFooterSaysWhatHappened(t *testing.T) {
	for _, c := range []struct {
		name, result string
		err          error
		want         string
	}{
		{"saved", "saved", nil, "saved"},
		{"unchanged", "nothing changed", nil, "nothing changed"},
		{"collision", "", errors.New("not saved: the board changed Details too; press e, both texts are in your draft"), "not saved: the board changed Details too; press e, both texts are in your draft"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := fixture(t)
			m.opts.OpenDraft = func(task.Task) (string, string, error) {
				d := filepath.Join(t.TempDir(), "d.md")
				return d, "you have a draft of X since earlier: opening it", os.WriteFile(d, []byte("draft\n"), 0o600)
			}
			m.opts.AfterDraft = func(task.Task) (string, error) { return c.result, c.err }
			m = editWith(t, m, func(s string) string { return s + "\nx\n" })
			if !strings.Contains(m.message, c.want) {
				t.Fatalf("message %q lacks %q", m.message, c.want)
			}
			for _, not := range []string{"editor closed", "you have a draft"} {
				if strings.Contains(m.message, not) {
					t.Fatalf("message %q says %q, not what happened to the draft", m.message, not)
				}
			}
		})
	}
}
