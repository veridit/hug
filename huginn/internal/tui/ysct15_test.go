package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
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
	for _, want := range []string{"› has more choices: Enter shows them", "? help"} {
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
		if !strings.Contains(footer, "? help") || !strings.Contains(footer, "›") || !strings.Contains(footer, "Enter") {
			t.Errorf("width %d: footer lost ›, Enter or ? help: %q", w, footer)
		}
		if w == 100 && !strings.Contains(footer, "› has more choices: Enter shows them") {
			t.Errorf("width 100: footer is not the full line: %q", footer)
		}
		if w == 80 && strings.Contains(footer, "type to narrow") {
			t.Errorf("width 80: footer kept 'type to narrow' and does not fit or is not shortened: %q", footer)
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
