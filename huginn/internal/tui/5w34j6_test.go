package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// 5w34j6 (jhf 2026-12-21 13:39, screen-1339.ans): focus on a section with
// no row under the cursor (an empty section) showed no > anywhere. The >
// takes cell 0 of the focused heading's ═ lead: '>══ LINT', and the
// arrows move one cell right: '>↑═ ', '>↓═ ', '>↓↑ '.
//
// Check 2: the empty section, focused, golden.
func TestEmptyFocusedSectionHeadingTakesTheSign(t *testing.T) {
	sectionFrame = "focus"
	m := stageBoard(t)
	m.width, m.height = 100, 30
	m.resize()
	m.setView("overview")
	empty := -1
	for p := range overviewSections {
		if len(m.paneIndices(p)) == 0 {
			empty = p
		}
	}
	if empty < 0 {
		t.Fatal("the board has no empty section")
	}
	m.pane = empty
	text := ansi.Strip(m.overviewText())
	want := ">══ " + overviewSections[empty] + "  [0]"
	if !strings.Contains(text, "\n"+want) && !strings.HasPrefix(text, want) {
		t.Fatalf("focused empty %s: no heading begins with %q:\n%s", overviewSections[empty], want, text)
	}
	goldenFile(t, filepath.Join("testdata", "5w34j6", "empty-focus-100x30.txt"), text)
}

// Check 3: whichever section is focused and wherever the cursor stands in
// it, exactly one > is on the overview's screen, at 80x24 and 100x30.
func TestEveryFocusPositionShowsOneSign(t *testing.T) {
	sectionFrame = "focus"
	for _, size := range [][2]int{{80, 24}, {100, 30}} {
		m := stageBoard(t)
		m.width, m.height = size[0], size[1]
		m.resize()
		m.setView("overview")
		for _, col := range []int{-1, 3} { // no column marked, then one marked
			mm := m
			mm.column = col
			for visit := 0; visit < len(overviewSections); visit++ {
				for step := 0; step <= len(mm.paneRows(mm.pane))+1; step++ {
					what := fmt.Sprintf("%dx%d column %d, focus %s, %d rows down", size[0], size[1], col, overviewSections[mm.pane], step)
					screen := ansi.Strip(mm.overviewText())
					if n := strings.Count(screen, ">"); n != 1 {
						t.Fatalf("%s: %d > on screen, want 1:\n%s", what, n, screen)
					}
					mm = press(mm, "j")
				}
				mm = press(mm, "l")
			}
		}
	}
}

// The arrows move one cell right (crab's ruling): '>══ ', '>↑═ ', '>↓═ ',
// '>↓↑ '; the text stays at cell 4. The sign blinks as on rows: its off
// phase is the dim glyph, not the bright one.
func TestSignLeadKeepsTextAtCellFour(t *testing.T) {
	for _, c := range []struct {
		up, down bool
		want     string
	}{{false, false, ">══"}, {true, false, ">↑═"}, {false, true, ">↓═"}, {true, true, ">↓↑"}} {
		if got := signLead(c.up, c.down); got != c.want {
			t.Errorf("signLead(%v, %v) = %q, want %q", c.up, c.down, got, c.want)
		}
	}
	m := colourModel(t, 100, "overview") // colour: the phases differ
	on := m.sectionRule(">══", "T", 40, true)
	m.pulse.off = true
	off := m.sectionRule(">══", "T", 40, true)
	if ansi.Strip(on) != ansi.Strip(off) || on == off {
		t.Errorf("the sign's phases: on %q off %q", on, off)
	}
}
