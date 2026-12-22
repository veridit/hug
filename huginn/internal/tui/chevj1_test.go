package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// chevj1: the key bar offers the few most common keys of where you are,
// then ': cmd' and '? help', always last and never cut; every key left off
// it is a row in the ':' palette (with its key) and a row in '?' help.

// barCase is one place the bar is judged in: the model is built fresh.
type barCase struct {
	name  string
	model func(t *testing.T, w int) model
}

func barCases() []barCase {
	in := func(view string) func(t *testing.T, w int) model {
		return func(t *testing.T, w int) model {
			m, _ := glanceModel(t, w, 24)
			m.setView(view)
			m.move(0, true)
			return m
		}
	}
	task := func(t *testing.T, w int) model {
		m, _ := glanceModel(t, w, 24)
		m = openTask(t, m, "000001")
		for i := 0; m.detailPane != focusPage && i < 8; i++ {
			m = press(m, "h")
		}
		return m
	}
	checks := func(t *testing.T, w int) model {
		m := task(t, w)
		for i := 0; m.detailPane != focusAcceptance; i++ {
			if i > 8 {
				t.Fatal("checks never focused")
			}
			m = press(m, "l")
		}
		return m
	}
	files := func(t *testing.T, w int) model {
		m, _ := glanceModel(t, w, 24)
		m = toFiles(t, openTask(t, m, "000001"))
		return press(m, " ")
	}
	return []barCase{
		{"overview", in("overview")}, {"list", in("list")}, {"board", in("board")}, {"lint", in("lint")},
		{"task", task}, {"checks", checks}, {"files", files},
	}
}

func lastLine(m model) string {
	lines := strings.Split(strings.TrimRight(ansi.Strip(m.View()), "\n"), "\n")
	return strings.TrimRight(lines[len(lines)-1], " ")
}

// Check 2: at most 4 context keys, then ': cmd' and '? help', at 80 and
// 180 columns, in every main view.
func TestKeyBarHasFewKeysThenCmdAndHelp(t *testing.T) {
	for _, c := range barCases() {
		for _, w := range []int{80, 180} {
			bar := lastLine(c.model(t, w))
			parts := strings.Split(bar, " · ")
			if n := len(parts); n < 2 || parts[n-2] != ": cmd" || parts[n-1] != "? help" {
				t.Errorf("%s %d: the bar does not end ': cmd · ? help':\n%s", c.name, w, bar)
				continue
			}
			if ctx := len(parts) - 2; ctx > 4 {
				t.Errorf("%s %d: %d context keys, at most 4:\n%s", c.name, w, ctx, bar)
			}
		}
	}
}

// Check 2 goldens: the bar's line per view at 80 and 180.
func TestKeyBarGoldens(t *testing.T) {
	for _, c := range barCases() {
		for _, w := range []int{80, 180} {
			name := fmt.Sprintf("%s-%d.txt", c.name, w)
			golden(t, filepath.Join("testdata", "keybar", name), "TestKeyBarGoldens", lastLine(c.model(t, w))+"\n")
		}
	}
}

// Check 4: narrow, ': cmd' and '? help' stay and the context keys drop
// whole from the least common end, never with an ellipsis.
func TestKeyBarNarrowKeepsCmdAndHelp(t *testing.T) {
	for _, w := range []int{60, 50, 30, 16} {
		m := barCases()[1].model(t, w)
		bar := lastLine(m)
		golden(t, filepath.Join("testdata", "keybar", fmt.Sprintf("narrow-%d.txt", w)), "TestKeyBarNarrowKeepsCmdAndHelp", bar+"\n")
		if !strings.HasSuffix(bar, ": cmd · ? help") || strings.Contains(bar, "…") {
			t.Errorf("%d columns: %q", w, bar)
		}
	}
}

// droppedRows are the keys the bar no longer names, and the palette word
// that runs each (crab, kaskyc): a row shows where its key does something.
var droppedRows = []struct{ word, key string }{
	{"next section", "l"}, {"previous section", "h"}, {"next column", "L"}, {"previous column", "H"},
	{"order", "o"}, {"up to the epic", "u"}, {"page down", "J"}, {"page up", "K"}, {"quit", "q"},
}

func paletteRow(m model, word string) (completion, bool) {
	m = press(m, ":")
	m.input.SetValue(word)
	for _, c := range m.completions() {
		if strings.TrimSpace(c.value) == word {
			return c, true
		}
	}
	return completion{}, false
}

func helpListsKey(m model, key string) bool {
	for _, s := range m.helpSections() {
		for _, r := range s.rows {
			for _, k := range strings.FieldsFunc(r.key, func(c rune) bool { return c == ' ' || c == '/' }) {
				if k == key {
					return true
				}
			}
		}
	}
	return false
}

// Check 3: every key the bar dropped is a palette row showing it, in the
// places the key does something, and is in '?' help.
func TestDroppedKeysAreInPaletteAndHelp(t *testing.T) {
	for _, c := range barCases() {
		m := c.model(t, 100)
		for _, d := range droppedRows {
			_, does := pressed(m, d.key)
			row, shown := paletteRow(m, d.word)
			switch {
			case does && !shown:
				t.Errorf("%s: the palette has no row %q for %s, which does something here", c.name, d.word, d.key)
			case !does && shown:
				t.Errorf("%s: the palette shows %q for %s, which does nothing here", c.name, d.word, d.key)
			case shown && row.key != d.key:
				t.Errorf("%s: row %q shows key %q, want %q", c.name, d.word, row.key, d.key)
			}
			if does && !m.glance && !helpListsKey(m, d.key) {
				t.Errorf("%s: ? help lists no row for %s", c.name, d.key)
			}
		}
	}
}

// The new rows rank below the task actions: 'd' still finds done first.
func TestKeyRowsRankBelowTaskActions(t *testing.T) {
	m := barCases()[4].model(t, 100)
	m = press(m, ":")
	m.input.SetValue("")
	cs := m.completions()
	last := -1
	for i, c := range cs {
		if c.group == "TASK" {
			last = i
		}
	}
	for i, c := range cs {
		for _, d := range droppedRows {
			if c.value == d.word && i < last {
				t.Errorf("row %q (%d) is above a TASK row (%d)", d.word, i, last)
			}
		}
	}
}

// A key row runs its key through the keyboard's own handler: the same
// state comes out as when the key is pressed.
func TestKeyRowRunsItsKey(t *testing.T) {
	for _, c := range barCases() {
		m := c.model(t, 100)
		for _, d := range droppedRows {
			if d.key == "q" {
				continue
			}
			if _, shown := paletteRow(m, d.word); !shown {
				continue
			}
			want, _ := key(m, d.key)
			got := press(m, ":", d.word, "enter")
			if state(got) != state(want) {
				t.Errorf("%s: %q gave a different state than %s", c.name, d.word, d.key)
			}
		}
	}
}
