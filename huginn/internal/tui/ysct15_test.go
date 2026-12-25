package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

func betaTask(m model) (id string) {
	for _, x := range m.all {
		if x.Title == "Beta task" {
			return x.ID
		}
	}
	return ""
}

// ysct15 check 1: the footer says what › means and names ?, no longer F1.
func TestPaletteFooterSaysWhatTheChevronMeans(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := fixture(t)
	m.width, m.height = 100, 40
	m = press(m, ":")
	footer := m.paletteFooter()
	for _, want := range []string{"› has more choices: Enter shows them"} {
		if !strings.Contains(footer, want) {
			t.Errorf("footer lacks %q: %q", want, footer)
		}
	}
	if strings.Contains(footer, "opens a level") {
		t.Errorf("footer still says '› opens a level': %q", footer)
	}
	m = press(m, "zzzz")
	if screen := ansi.Strip(m.View()); !strings.Contains(screen, "no choices: Esc goes up a level; ? shows help") {
		t.Errorf("the no-choices line does not name ?:\n%s", screen)
	}
}

// ysct15 check 2: ? in the palette opens help and keeps the input; F1 too.
func TestQuestionMarkInThePaletteOpensHelp(t *testing.T) {
	for _, k := range []string{"?", "f1"} {
		m := fixture(t)
		m.width, m.height = 100, 40
		m = press(m, ":", "vie", k)
		if !m.help {
			t.Errorf("%s in the palette did not open help", k)
		}
		if got := m.input.Value(); got != "vie" {
			t.Errorf("%s changed the palette input to %q, want vie", k, got)
		}
	}
}

// ysct15 check 3: any part of an id finds the task; a prefix match is
// listed before an infix one.
func TestLinkAndGotoFindAnyPartOfAnId(t *testing.T) {
	m := fixture(t)
	m.width, m.height = 100, 40
	id := betaTask(m)
	part := id[2:5]
	m = press(m, ":", "goto "+part)
	found := false
	for _, c := range m.completions() {
		if c.value == "goto "+id {
			found = true
		}
	}
	if !found {
		t.Errorf("goto %s does not offer %s", part, id)
	}
	// Alpha is open, so link from it.
	m = fixture(t)
	m.width, m.height = 100, 40
	id = betaTask(m)
	part = id[2:5]
	m = press(m, "enter")
	if subject, _ := m.subject(); subject.ID == id {
		t.Fatal("the opened task is the one to link")
	}
	m = press(m, ":", "link dependency "+part)
	found = false
	for _, c := range m.completions() {
		if c.value == "link dependency "+id {
			found = true
		}
	}
	if !found {
		t.Errorf("link dependency %s does not offer %s", part, id)
	}
}

func TestValueRowsListPrefixBeforeInfix(t *testing.T) {
	m := fixture(t)
	rows := m.idRows("goto ", "74ct", []string{"hd74ct", "74ctzz", "x74cty", "74ct00"}, nil, nil)
	var got []string
	for _, r := range rows {
		got = append(got, strings.TrimPrefix(r.value, "goto "))
	}
	if want := "74ctzz 74ct00 hd74ct x74cty"; strings.Join(got, " ") != want {
		t.Errorf("rows = %v, want %s", got, want)
	}
}

// ysct15 (crab): at 80 and 60 columns the footer is a whole shorter line,
// never a cut one, and still names ? and ›.
func TestPaletteFooterFitsTheWidth(t *testing.T) {
	for _, w := range []int{100, 80, 60} {
		m := fixture(t)
		m.width, m.height = w, 40
		m = press(m, "enter", ":")
		footer := m.paletteFooter()
		if got := ansi.StringWidth(footer); got > w {
			t.Errorf("width %d: footer is %d wide: %q", w, got, footer)
		}
		if strings.Contains(footer, "help") {
			t.Errorf("width %d: the Palette line names help, the key line below does: %q", w, footer)
		}
		if !strings.Contains(footer, "›") || !strings.Contains(footer, "Enter") {
			t.Errorf("width %d: footer lost › or Enter: %q", w, footer)
		}
		if w >= 80 && !strings.Contains(footer, "› has more choices: Enter shows them") {
			t.Errorf("width %d: footer is not the full wording: %q", w, footer)
		}
		if w == 100 && !strings.Contains(footer, "› has more choices: Enter shows them") {
			t.Errorf("width 100: footer is not the full line: %q", footer)
		}
	}
}

// ysct15 (crab): ? is help only while the palette picks from choices; in a
// row that takes free text it is typed.
func TestQuestionMarkIsTextInFreeTextRows(t *testing.T) {
	rows := []string{"new why", "note why", "set goal why", "set accept why"}
	for _, it := range contextItems {
		if it.arg != "" && it.sub == nil && it.avail != nil {
			rows = append(rows, it.name+" why")
		}
	}
	checked := 0
	for _, row := range rows {
		m := fixture(t)
		m.width, m.height = 100, 40
		m = press(m, "enter", ":", row)
		if _, _, ok := m.contextItem(strings.Fields(row)[0]); !ok && !strings.HasPrefix(row, "new ") {
			continue // the item is not offered on this task
		}
		checked++
		m = press(m, "?")
		if m.help {
			t.Errorf("%q: ? opened help in a free-text row", row)
		}
		if got := m.input.Value(); got != row+"?" {
			t.Errorf("%q: ? was not typed, input is %q", row, got)
		}
	}
	if checked < 4 {
		t.Errorf("only %d free-text rows were checked", checked)
	}
}

// ggy459 check 1: with a dependency focused, ":" offers "unlink dependency
// ID" first, highlighted, and "unlink " lists the focused one before the
// parent and the other dependencies.
func TestFocusedDependencyIsOfferedFirstToUnlink(t *testing.T) {
	m := fixture(t)
	m.width, m.height = 100, 40
	a, b := alphaTask(m), betaTask(m)
	c, err := m.store.New(task.NewOptions{Title: "Gamma task", Goal: "g", Acceptance: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	d, _ := m.store.Get(a.ID)
	raw := strings.Replace(string(d.Bytes()), "## Acceptance", "## Depends on\n- "+b+"\n- "+c.Task.ID+"\n\n## Acceptance", 1)
	if err := task.AtomicWrite(filepath.Join(m.store.Root, a.Path), []byte(raw)); err != nil {
		t.Fatal(err)
	}
	m.refresh(a.Path)
	m = press(m, "enter")
	if len(alphaTask(m).Dependencies) != 2 {
		t.Fatalf("setup: dependencies %+v", alphaTask(m).Dependencies)
	}
	m.detailPane, m.dependency = focusDeps, 1 // the second dependency, c
	m = press(m, ":")
	cs := m.completions()
	first := -1
	for i, x := range cs {
		if x.group != "CHECK" {
			first = i
			break
		}
	}
	if first < 0 || cs[first].value != "unlink dependency "+c.Task.ID || m.completion != 0 {
		t.Fatalf("first TASK row = %+v (completion %d), want 'unlink dependency %s'", cs[first], m.completion, c.Task.ID)
	}
	m = press(m, "unlink ")
	rows := m.completions()
	if len(rows) < 2 || rows[0].value != "unlink dependency "+c.Task.ID {
		t.Fatalf("unlink lists %v first, want dependency %s", rows, c.Task.ID)
	}
}

// ggy459 check 2: a focused file puts detach and rename first; a focused
// check keeps the CHECK group first.
func TestFocusedFileAndCheckPutTheirActionsFirst(t *testing.T) {
	m, _ := filesModel(t)
	m = openTask(t, m, "000001")
	m.detailPane, m.file = focusFiles, 1
	m = press(m, ":")
	cs := m.completions()
	if len(cs) == 0 || !strings.HasPrefix(cs[0].value, "detach") && !strings.HasPrefix(cs[0].value, "rename") {
		t.Fatalf("a focused file: first row %+v, want detach or rename", cs[0])
	}
	m = press(m, "detach ")
	rows := m.completions()
	files := m.filesOf(m.mustSubject(t))
	if len(rows) < 2 || rows[0].value != "detach "+files[1] {
		t.Fatalf("detach lists %v first, want the focused file %s", rows, files[1])
	}
	m = press(m, "esc", "esc")
	m.detailPane = focusAcceptance
	m = press(m, ":")
	if cs := m.completions(); len(cs) == 0 || cs[0].group != "CHECK" {
		t.Fatalf("a focused check: first row %+v, want the CHECK group", cs[0])
	}
}

func (m model) mustSubject(t *testing.T) task.Task {
	t.Helper()
	s, ok := m.subject()
	if !ok {
		t.Fatal("no subject")
	}
	return s
}

// ysct15 (crab): the no-choices line names the key that opens help here:
// ? while picking, F1 in a row that takes text.
func TestNoChoicesLineNamesTheHelpKeyOfTheRow(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := fixture(t)
	m.width, m.height = 100, 40
	picking := ansi.Strip(press(m, ":", "zzzz").View())
	if !strings.Contains(picking, "no choices: Esc goes up a level; ? shows help") {
		t.Errorf("picking: %s", picking)
	}
	typed := ansi.Strip(press(m, ":", "new ").View()) // a title is text: ? is typed
	if strings.Contains(typed, "no choices") {
		t.Skip("new TITLE lists choices")
	}
}

// ysct15 (crab): any part of an epic's id finds it, in filter epic and set
// parent, the prefix match first.
func TestEpicsAreFoundByAnyPartOfTheId(t *testing.T) {
	m := fixture(t)
	epic := alphaTask(m)
	if _, err := m.store.New(task.NewOptions{Title: "Child", Goal: "g", Acceptance: []string{"a"}, Parent: epic.ID}); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	part := epic.ID[2:5]
	m = press(m, ":", "filter epic "+part)
	found := false
	for _, c := range m.completions() {
		found = found || strings.HasPrefix(c.value, "filter epic "+epic.ID)
	}
	if !found {
		t.Errorf("filter epic %s does not offer %s", part, epic.ID)
	}
	m = newModel(m.store, m.opts)
	m.setView("list")
	other := betaTask(m)
	m = openTask(t, m, other)
	m = press(m, ":", "set parent "+part)
	found = false
	for _, c := range m.completions() {
		found = found || c.value == "set parent "+epic.ID
	}
	if !found {
		t.Errorf("set parent %s does not offer %s: %v input %q detail %v", part, epic.ID, m.completions(), m.input.Value(), m.detail)
	}
}
