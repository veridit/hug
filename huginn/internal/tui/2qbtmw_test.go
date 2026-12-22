package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// treeRow matches a drawn task row that hangs from a tree mark: the id,
// then ├ or └ (a child under its epic or tag line).
var epicLine = regexp.MustCompile(`^[>↑↓ ] [ ·!]?[0-9a-z]{6}\s+\S.* · [A-Z][A-Z ]+\s*$`)

var treeRow = regexp.MustCompile(`^[>↑↓ ] [ ·!]?[0-9a-z]{6}\s+[├└]`)

// 2qbtmw (jhf, screen-1258 and paste-1332): the first ├/└ group of an
// overview section hung from nothing, the next group had its epic line.
// Every section's first drawn row is a heading or a task with no tree
// mark, never a ├/└ row, whatever the rows' budget and the cursor.
func TestOverviewTreeRowsHangFromAnEpicLine(t *testing.T) {
	titles := []string{"Epic", "Epic2", "Solo"}
	kids := map[string]string{"Solo": "Epic2"}
	for i := 1; i <= 12; i++ {
		k := fmt.Sprintf("Kid %02d", i)
		titles = append(titles, k)
		kids[k] = "Epic"
	}
	titles = append(titles, "Other", "Another")
	for _, height := range []int{20, 24, 30, 40} {
		epicRows := 0
		for _, pane := range []int{sectionNext, sectionRecent, sectionNext, sectionRecent} {
			// Twice each: the epic taken (IN PROGRESS holds it, the children
			// hang from its dim line), then a todo epic that is a NEXT UP row.
			taken := []string{"Epic", "Epic2"}
			if epicRows++; epicRows > 2 {
				taken = []string{"Epic2"}
			}
			// The epic is taken, so IN PROGRESS holds it and the children
			// in NEXT UP and RECENTLY CLOSED hang from its dim line.
			m, ids := epicBoard(t, titles, kids, taken...)
			for i := 1; i <= 8; i++ {
				id := ids[fmt.Sprintf("Kid %02d", i)]
				if _, err := m.store.Take(id, "erin"); err != nil {
					t.Fatal(err)
				}
				if _, err := m.store.CheckWith(id, 1, "e"); err != nil {
					t.Fatal(err)
				}
				if _, err := m.store.Done(id); err != nil {
					t.Fatal(err)
				}
			}
			// Solo, the only child of Epic2, closes last, so RECENTLY CLOSED
			// opens with Epic2's line, Solo, and then Epic's line: a window of
			// three lines ends on a heading.
			for _, f := range []func() error{
				func() error { _, err := m.store.Take(ids["Solo"], "erin"); return err },
				func() error { _, err := m.store.CheckWith(ids["Solo"], 1, "e"); return err },
				func() error { _, err := m.store.Done(ids["Solo"]); return err },
			} {
				if err := f(); err != nil {
					t.Fatal(err)
				}
			}
			m.refresh("")
			m.width, m.height = 120, height
			m.resize()
			m.setView("overview")
			m.pane = pane
			m.clamp()
			for step := 0; step < 14; step++ {
				what := fmt.Sprintf("height %d, focus %s, %d steps down", height, overviewSections[pane], step)
				var section, last string
				first := true
				// A heading is never a section's last row: it would head nothing.
				closing := func() {
					if epicLine.MatchString(last) {
						t.Fatalf("%s: %s ends on the epic line %q\n%s", what, section, last, ansi.Strip(m.overviewText()))
					}
					last = ""
				}
				if n := len(strings.Split(m.overviewText(), "\n")); n > m.bodyHeight() {
					t.Fatalf("%s: %d lines in a body of %d\n%s", what, n, m.bodyHeight(), ansi.Strip(m.overviewText()))
				}
				for _, line := range strings.Split(ansi.Strip(m.overviewText()), "\n") {
					plain := strings.TrimLeft(line, "↑↓─═ ")
					isTitle := false
					for _, s := range overviewSections {
						if strings.HasPrefix(plain, s) {
							closing()
							section, first, isTitle = s, true, true
						}
					}
					if isTitle || section == "" || strings.TrimSpace(line) == "" || strings.HasPrefix(line, "↓─") || strings.HasPrefix(line, "───") {
						if !isTitle {
							closing()
						}
						continue
					}
					last = line
					if first && treeRow.MatchString(line) {
						t.Fatalf("%s: the first row of %s hangs from nothing: %q\n%s", what, section, line, ansi.Strip(m.overviewText()))
					}
					first = false
				}
				closing()
				m = press(m, "j")
			}
		}
	}
}
