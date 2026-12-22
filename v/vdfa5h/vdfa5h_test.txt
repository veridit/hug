package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// vdfa5h (jhf, screen-1248 and screen-1249): after > then < the first group
// of RECENTLY CLOSED lost its epic line and its #tag line. The top of a
// section looks the same however the cursor got there.
func TestTopOfSectionIsTheSameAfterLastFirst(t *testing.T) {
	titles := []string{"Epic", "Epic2"}
	kids := map[string]string{}
	for i := 1; i <= 24; i++ {
		k := fmt.Sprintf("Kid %02d", i)
		titles = append(titles, k)
		kids[k] = "Epic"
	}
	for _, tagged := range []bool{false, true} {
		for _, height := range []int{24, 30, 42} {
			m, ids := epicBoard(t, titles, kids, "Epic", "Epic2")
			for i := 1; i <= 24; i++ {
				id := ids[fmt.Sprintf("Kid %02d", i)]
				if tagged && (i == 13 || i == 14 || i == 1 || i == 2) {
					if _, err := m.store.Set(id, "label", "team"); err != nil {
						t.Fatal(err)
					}
				}
				if i <= 12 {
					continue
				}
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
			m.refresh("")
			m.width, m.height = 120, height
			m.resize()
			m.setView("overview")
			for _, pane := range []int{sectionNext, sectionRecent} {
				m.pane = pane
				m.clamp()
				m = press(m, "<")
				before := ansi.Strip(m.overviewText())
				m = press(m, ">")
				m = press(m, "<")
				after := ansi.Strip(m.overviewText())
				if before != after {
					t.Errorf("tagged %v, height %d, %s: the top differs after > <\nbefore:\n%s\nafter:\n%s", tagged, height, overviewSections[pane], before, after)
				}
				if tagged && !strings.Contains(after, "#team") {
					t.Errorf("height %d, %s: fixture draws no #team line\n%s", height, overviewSections[pane], after)
				}
			}
		}
	}
}
