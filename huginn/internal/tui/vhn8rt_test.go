package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// vhn8rt (jhf 2026-12-21 12:17: '═══ left of the headings ... allows the eyes
// to land on the headings'): every overview section heading begins with
// ═══, bright on the focused section, dim on the others. An arrow (↑/↓,
// rows hidden) keeps the first cell of the focused heading's lead.
func TestOverviewHeadingsBeginWithDoubleRule(t *testing.T) {
	sectionFrame = "focus"
	for _, size := range gridSizes {
		w, h := size[0], size[1]
		m := gridModel(t, w, h, "overview")
		for _, keys := range [][]string{nil, {"l", "l"}, {"l", "l", "l"}, {"n"}} {
			mm := press(m, keys...)
			what := fmt.Sprintf("overview at %dx%d, keys %v, focus %s", w, h, keys, overviewSections[mm.pane])
			raw := strings.Split(mm.overviewText(), "\n")
			seen := 0
			for _, line := range raw {
				plain := ansi.Strip(line)
				for p, s := range overviewSections {
					if !strings.Contains(plain, s+"  [") {
						continue
					}
					seen++
					focused := p == mm.pane
					if !strings.HasPrefix(plain, "═══ "+s) && !(focused && (strings.HasPrefix(plain, "↑══ "+s) || strings.HasPrefix(plain, "↓══ "+s) || strings.HasPrefix(plain, "↓↑═ "+s))) {
						t.Fatalf("%s: heading %q does not begin with ═══\n%s", what, plain, ansi.Strip(mm.overviewText()))
					}
					// jhf 13:38: the text stays at cell 4, where v2612.0.20 had it;
					// the ═ run fills the cells before it.
					if col := ansi.StringWidth(plain[:strings.Index(plain, s)]); col != 4 {
						t.Fatalf("%s: heading %q text starts at cell %d, want 4: %q", what, s, col, plain)
					}
					if !focused && !strings.HasPrefix(line, mm.ruleInk("═══ ", false)) {
						t.Fatalf("%s: unfocused heading %q is not dim ═══ first: %q", what, s, line)
					}
					if focused && strings.HasPrefix(plain, "═══ ") && !strings.HasPrefix(line, mm.ruleInk("═══ ", true)) {
						t.Fatalf("%s: focused heading %q is not bright ═══ first: %q", what, s, line)
					}
				}
			}
			if seen != len(overviewSections) {
				t.Fatalf("%s: %d headings seen, want %d", what, seen, len(overviewSections))
			}
		}
	}
}
