package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// reasonBoard is a WAITING section with an epic Epic (taken, so its row is
// in IN PROGRESS and WAITING draws its line), four waiting children of it,
// T1 and T2 tagged #team, U1 and U2 not, and a plain waiting task Solo.
func reasonBoard(t *testing.T, width int) (model, map[string]string) {
	t.Helper()
	titles := []string{"Epic", "T1", "T2", "U1", "U2", "Solo"}
	kids := map[string]string{"T1": "Epic", "T2": "Epic", "U1": "Epic", "U2": "Epic"}
	m, ids := epicBoard(t, titles, kids, "Epic")
	for i, title := range []string{"T1", "T2", "U1", "U2", "Solo"} {
		who := fmt.Sprintf("w%d", i)
		if title == "T1" || title == "T2" {
			if _, err := m.store.Set(ids[title], "label", "team"); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := m.store.Take(ids[title], who); err != nil {
			t.Fatal(err)
		}
		if _, err := m.store.Wait(ids[title], "release v2612.0.21", who); err != nil {
			t.Fatal(err)
		}
	}
	m.refresh("")
	m.width, m.height = width, 40
	m.resize()
	m.setView("overview")
	m.pane = sectionWaiting
	m.clamp()
	return m, ids
}

// focus puts the cursor on the row of id in the WAITING section.
func focus(t *testing.T, m model, id string) model {
	t.Helper()
	for _, i := range m.paneIndices(sectionWaiting) {
		if !isHead(i) && m.visible[i].ID == id {
			m.cursor = i
			return m
		}
	}
	t.Fatalf("%s is not a row of WAITING", id)
	return m
}

// waitingLines is the WAITING section of a screen: its rule to the next.
func waitingLines(s string) string {
	lines := strings.Split(s, "\n")
	from := lineOf(lines, "═══ WAITING")
	rest := lines[from:]
	to := 1
	for to < len(rest) && !strings.HasPrefix(rest[to], "────") {
		to++
	}
	return strings.TrimRight(strings.Join(rest[:to], "\n"), " ")
}

// n6etkg: the reason line hangs from its row's tree mark.
func TestReasonLineHangsFromItsRowsTreeMark(t *testing.T) {
	m, ids := reasonBoard(t, 120)
	// Ids are random and the stamp is the wall clock: the golden names the
	// rows by title and the time as HH:MM.
	clock := regexp.MustCompile(`since \d\d:\d\d`)
	var all []string
	for _, title := range []string{"T1", "T2", "U1", "U2", "Solo"} {
		text := waitingLines(screen(focus(t, m, ids[title])))
		for name, id := range ids {
			text = strings.ReplaceAll(text, id, fmt.Sprintf("%-6s", name))
		}
		all = append(all, "focus "+title+"\n"+clock.ReplaceAllString(text, "since HH:MM")+"\n")
	}
	goldenFile(t, "testdata/n6etkg/reason-120x40.txt", strings.Join(all, "\n"))
}
