package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// alphaTask is the fixture's Alpha task as the store has it now.
func alphaTask(m model) task.Task {
	for _, x := range m.all {
		if x.Title == "Alpha task" {
			return x
		}
	}
	return task.Task{}
}

// 7s8f61 check 1: + on the task page takes a typed line, Enter adds it as the
// last check and focus lands on it; Esc and an empty line add nothing.
func TestPlusAddsACheck(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := fixture(t)
	m.width, m.height = 100, 40
	m = press(m, "enter") // open Alpha task, checks focused
	if m.detailPane != focusAcceptance {
		t.Fatal("checks not focused")
	}
	before := len(alphaTask(m).Acceptance)
	m = press(m, "+")
	if m.prompt == "" || !strings.Contains(m.input.Prompt, "Add check") {
		t.Fatalf("+ did not open a line for the check: prompt %q input prompt %q message %q", m.prompt, m.input.Prompt, m.message)
	}
	// Esc adds nothing.
	for _, r := range "dropped" {
		m = press(m, string(r))
	}
	m = press(m, "esc")
	if got := len(alphaTask(m).Acceptance); got != before {
		t.Fatalf("Esc added a check: %d checks, was %d", got, before)
	}
	// An empty line adds nothing either.
	m = press(m, "+", "enter")
	if got := len(alphaTask(m).Acceptance); got != before {
		t.Fatalf("an empty line added a check: %d checks, was %d", got, before)
	}
	m = press(m, "+")
	for _, r := range "a third check" {
		m = press(m, string(r))
	}
	m = press(m, "enter")
	tk := alphaTask(m)
	if len(tk.Acceptance) != before+1 || tk.Acceptance[before].Text != "a third check" {
		t.Fatalf("Enter did not add the check last: %+v (message %q)", tk.Acceptance, m.message)
	}
	if m.detailPane != focusAcceptance || m.acceptance != before {
		t.Fatalf("focus is on check %d of pane %v, want the new check %d in the checks", m.acceptance+1, m.detailPane, before+1)
	}
	// + works from anywhere on the page, not only in the checks.
	m.detailPane = focusFiles
	m = press(m, "+")
	for _, r := range "from the files" {
		m = press(m, string(r))
	}
	m = press(m, "enter")
	if tk := alphaTask(m); len(tk.Acceptance) != before+2 || tk.Acceptance[before+1].Text != "from the files" {
		t.Fatalf("+ with the files focused did not add the check: %+v (message %q)", tk.Acceptance, m.message)
	}
	// Space still ticks, - still strikes, j/k still move.
	m = press(m, "k", "j")
	if m.acceptance != before+1 {
		t.Fatalf("k then j moved to check %d", m.acceptance+1)
	}
}

// 7s8f61 check 2: the ACCEPTANCE heading names + adds beside - strikes out, at
// 80 and 100 columns and when the task has no checks.
func TestAcceptanceHeadingNamesPlusAdds(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, w := range []int{80, 100} {
		m := fixture(t)
		m.width, m.height = w, 40
		m.resize()
		m = press(m, "enter")
		tk := alphaTask(m)
		for _, line := range strings.Split(ansi.Strip(m.detailText(tk)), "\n") {
			if strings.Contains(line, "ACCEPTANCE") {
				for _, want := range []string{"Space ticks", "- strikes out", "+ adds"} {
					if !strings.Contains(line, want) {
						t.Errorf("at %d the heading %q does not say %q", w, line, want)
					}
				}
			}
		}
	}
	m := fixture(t)
	m.width, m.height = 100, 40
	m.resize()
	bare := alphaTask(m)
	bare.Acceptance = nil
	text := ansi.Strip(m.detailText(bare))
	if !strings.Contains(text, "+ adds") {
		t.Errorf("a task with no checks does not say how to add one:\n%s", text)
	}
}

// 7s8f61 check 3: typing free text after ": set accept" shows what Enter will
// do, not "no choices".
func TestSetAcceptShowsWhatEnterDoes(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := fixture(t)
	m.width, m.height = 100, 40
	m = press(m, "enter", ":")
	for _, r := range "set accept a second check" {
		m = press(m, string(r))
	}
	screen := ansi.Strip(m.View())
	defer func() {
		// Enter adds it at once, with no second question (crab).
		m = press(m, "enter")
		if tk := alphaTask(m); tk.Acceptance[len(tk.Acceptance)-1].Text != "a second check" || m.confirm != "" {
			t.Errorf("Enter did not add the check at once: %+v confirm %q message %q", tk.Acceptance, m.confirm, m.message)
		}
	}()
	if strings.Contains(screen, "no choices") {
		t.Fatalf("free text after set accept reads as an error:\n%s", screen)
	}
	if !strings.Contains(screen, "Enter adds the check") || !strings.Contains(screen, "a second check") {
		t.Fatalf("the palette does not say what Enter does:\n%s", screen)
	}
}

// 85shye check 2: - on a FILES row asks "remove NAME?", Enter removes it and
// notes it, Esc keeps it, and focus lands on the next file.
func TestMinusRemovesTheMarkedFile(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m, commits := filesModel(t)
	m = openTask(t, m, "000001")
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	tk, name, ok := m.markedFileName()
	if !ok {
		t.Fatal("no file marked")
	}
	files := slices.Clone(m.filesOf(tk))
	m = press(m, "-")
	if screen := ansi.Strip(m.View()); !strings.Contains(screen, "remove "+name+"?") {
		t.Fatalf("- does not ask remove %s?:\n%s", name, screen)
	}
	m = press(m, "esc")
	if got := m.filesOf(tk); !slices.Equal(got, files) {
		t.Fatalf("Esc removed a file: %v, was %v", got, files)
	}
	m = press(m, "-", "enter")
	tk, _ = m.selected()
	if got := m.filesOf(tk); slices.Contains(got, name) || len(got) != len(files)-1 {
		t.Fatalf("Enter did not remove %s: %v (message %q)", name, got, m.message)
	}
	if !slices.ContainsFunc(*commits, func(c string) bool { return strings.Contains(c, "detach") && strings.Contains(c, name) }) {
		t.Fatalf("the removal is not committed as a detach of %s: %v", name, *commits)
	}
	_, now, ok := m.markedFileName()
	if !ok || now != files[1] || m.detailPane != focusFiles {
		t.Fatalf("focus is on %q (ok %v), want the next file %q", now, ok, files[1])
	}
}

// 85shye check 3: the FILES heading names - removes, at 80 and 100 columns.
func TestFilesHeadingNamesMinusRemoves(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, w := range []int{80, 100} {
		m, _ := filesModel(t)
		m.width, m.height = w, 40
		m.resize()
		m = openTask(t, m, "000001")
		for m.detailPane != focusFiles {
			m = press(m, "l")
		}
		tk, _ := m.selected()
		found := false
		for _, line := range strings.Split(ansi.Strip(m.detailText(tk)), "\n") {
			if strings.HasPrefix(strings.TrimLeft(line, "›⌄▸ "), "FILES") {
				found = true
				if !strings.Contains(line, "- removes") {
					t.Errorf("at %d the heading %q does not say - removes", w, line)
				}
			}
		}
		if !found {
			t.Errorf("at %d no FILES heading", w)
		}
	}
}

// 85shye check 4: delete, remove and rm in the palette offer detach, shown
// with the word typed.
func TestPaletteFindsDetachAsDelete(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, word := range []string{"delete", "remove", "rm"} {
		m, _ := filesModel(t)
		m = openTask(t, m, "000001")
		m = press(m, ":")
		for _, r := range word {
			m = press(m, string(r))
		}
		var row string
		for _, c := range m.completions() {
			if strings.HasPrefix(c.value, "detach") {
				row = c.value + " | " + c.description
			}
		}
		if row == "" {
			t.Errorf("%q offers no detach: %q", word, ansi.Strip(m.View()))
			continue
		}
		if !strings.Contains(row, word) {
			t.Errorf("%q finds detach but does not show the word typed: %q", word, row)
		}
	}
}

// 7s8f61 (crab): + works on a task with no checks at all.
func TestPlusAddsTheFirstCheck(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m, _ := filesModel(t)
	var bare task.Task
	for _, x := range m.all {
		if len(x.Acceptance) == 0 {
			bare = x
		}
	}
	if bare.ID == "" {
		t.Skip("the fixture has no task without checks")
	}
	m = openTask(t, m, bare.ID)
	m = press(m, "+")
	for _, r := range "the first check" {
		m = press(m, string(r))
	}
	m = press(m, "enter")
	d, e := m.store.Get(bare.ID)
	if e != nil || len(d.Task.Acceptance) != 1 || d.Task.Acceptance[0].Text != "the first check" {
		t.Fatalf("no first check: %+v (message %q)", d.Task.Acceptance, m.message)
	}
}

// 85shye (crab): removing the only file takes the FILES heading with it and
// the focus lands on the checks.
func TestMinusRemovesTheOnlyFile(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m, _ := filesModel(t)
	m = openTask(t, m, "000001")
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	for i := 0; i < 2; i++ {
		before := len(m.filesOf(mustSel(t, m)))
		m = press(m, "-", "enter")
		if got := len(m.filesOf(mustSel(t, m))); got != before-1 {
			t.Fatalf("removal %d left %d files, was %d (message %q)", i+1, got, before, m.message)
		}
	}
	tk := mustSel(t, m)
	if len(m.filesOf(tk)) != 0 {
		t.Fatalf("files left: %v", m.filesOf(tk))
	}
	if m.detailPane != focusAcceptance {
		t.Fatalf("focus is %v, want the checks", m.detailPane)
	}
	if strings.Contains(ansi.Strip(m.detailText(tk)), "FILES") {
		t.Fatalf("the FILES heading is still there:\n%s", ansi.Strip(m.detailText(tk)))
	}
}

func mustSel(t *testing.T, m model) task.Task {
	t.Helper()
	tk, ok := m.selected()
	if !ok {
		t.Fatal("nothing selected")
	}
	return tk
}
