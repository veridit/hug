package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// reasonBoard is a WAITING section with an epic Epic (taken, so its row is
// in IN PROGRESS and WAITING draws its line), four waiting children of it,
// T1 and T2 tagged #team, U1 and U2 not, and a plain waiting task Solo.
func reasonBoard(t *testing.T, width int, reason string) (model, map[string]string) {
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
		if _, err := m.store.Wait(ids[title], reason, who); err != nil {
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
	m, ids := reasonBoard(t, 120, "release v2612.0.21")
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

// n6etkg check 3: at 80 and 180 columns the reason line is one row no
// wider than the screen, its └ one level below its row's mark, and "since"
// stays at the right edge while the reason is cut first.
func TestReasonLineFitsAndSinceStaysRight(t *testing.T) {
	long := "release v2612.0.21 and the notes of every package in the tree, then the brew formula"
	for _, width := range []int{80, 180} {
		m, ids := reasonBoard(t, width, long)
		for _, title := range []string{"T1", "T2", "U1", "U2", "Solo"} {
			lines := strings.Split(waitingLines(screen(focus(t, m, ids[title]))), "\n")
			at := -1
			for i, l := range lines {
				if strings.Contains(l, "waiting on release") {
					at = i
				}
			}
			if at < 1 {
				t.Fatalf("%d %s: no reason line:\n%s", width, title, strings.Join(lines, "\n"))
			}
			note := lines[at]
			if n := lipgloss.Width(note); n != width {
				t.Errorf("%d %s: the reason line is %d cells wide, want the screen's:\n%s", width, title, n, note)
			}
			if !regexp.MustCompile(`since \d\d:\d\d$`).MatchString(note) {
				t.Errorf("%d %s: since is not at the right edge:\n%s", width, title, note)
			}
			if width == 80 && !strings.Contains(note, "…") {
				t.Errorf("%d %s: the reason is not cut at 80:\n%s", width, title, note)
			}
			// └ stands under the row's title: one level below its mark.
			row := lines[at-1]
			want := strings.Index(row, title+" ")
			if title == "Solo" {
				want = strings.Index(row, "Solo")
			}
			if got := strings.Index(note, "└"); lipgloss.Width(note[:got]) != lipgloss.Width(row[:want]) {
				t.Errorf("%d %s: └ is not at the row's title column:\n%s\n%s", width, title, row, note)
			}
		}
	}
}

// n6etkg: in a board column too narrow for the tree mark the row drops it
// and its reason line drops the marks with it (one rule, the row's own
// cells); "since" gives way before the reason does, and the line fits.
func TestReasonLineInANarrowBoardColumn(t *testing.T) {
	m, ids := reasonBoard(t, 30, "release v2612.0.21")
	m.setView("board")
	m.pane = 1 // DOING
	m.clamp()
	for _, i := range m.paneIndices(m.pane) {
		if !isHead(i) && m.visible[i].ID == ids["T1"] {
			m.cursor = i
		}
	}
	lines := strings.Split(screen(m), "\n")
	at := lineOf(lines, "└ waiting on")
	if at < 1 || !strings.Contains(lines[at-1], "T1") {
		t.Fatalf("no reason line under T1:\n%s", strings.Join(lines, "\n"))
	}
	row, note := lines[at-1], lines[at]
	if strings.Contains(row, "├") || strings.Contains(row, "│ ") {
		t.Fatalf("the row keeps its tree mark in a column this narrow (the fixture no longer tests the drop):\n%s", row)
	}
	col := lipgloss.Width(row[:strings.Index(row, "T1")])
	if want := strings.Repeat(" ", col) + "└ waiting on"; !strings.HasPrefix(note, want) {
		t.Errorf("the reason line does not hang from the title column %d without marks:\n%s\n%s", col, row, note)
	}
	if lipgloss.Width(note) > 30 || strings.Contains(note, "since") || !strings.Contains(note, "waiting on rele") {
		t.Errorf("want one 30-cell line whose since gave way to the reason (cut at the edge):\n%s", note)
	}
}
