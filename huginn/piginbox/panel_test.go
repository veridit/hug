package piginbox

import (
	"strings"
	"testing"
	"time"
)

func panelRows() []Row {
	return []Row{
		{Name: "crab", Task: "zzzzzz", Done: 1, Total: 2, Check: "own check"},
		{Name: "sheep", Task: "h89d0c", Done: 1, Total: 5, Check: "Test: the key and the command fold the panel"},
		{Name: "panda", Task: "q5t0yh", Done: 0, Total: 5, Check: "Test: a", Wait: "in review by crab", Since: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)},
		{Name: "wren", Task: "k1k1k1", Done: 2, Total: 3, Wait: "waiting on a CI run"},
	}
}

func TestWaitsOn(t *testing.T) {
	for wait, want := range map[string]string{
		"in review by crab":     "crab",
		"asked jhf: which key?": "jhf",
		"waiting on a CI run":   "a CI run",
		"in review":             "",
		"":                      "",
	} {
		if got := WaitsOn(wait); got != want {
			t.Errorf("WaitsOn(%q) = %q, want %q", wait, got, want)
		}
	}
}

// Check 2: the panel names each live member once, and not the session it is
// drawn for; one row only, the waiting ones first (those waiting on this
// session before the others).
func TestPanelFoldedNamesEachOtherMemberOnceWaitersFirst(t *testing.T) {
	got := PanelFolded(panelRows(), "crab", 120)
	for _, n := range []string{"panda", "wren", "sheep"} {
		if strings.Count(got, n) != 1 {
			t.Errorf("folded line names %s %d times, want 1: %q", n, strings.Count(got, n), got)
		}
	}
	if strings.Contains(got, "zzzzzz") {
		t.Errorf("the folded line holds the coordinator's own task: %q", got)
	}
	if !(strings.Index(got, "panda") < strings.Index(got, "wren") && strings.Index(got, "wren") < strings.Index(got, "sheep")) {
		t.Errorf("order: want panda (waits on crab), wren (waits), sheep (works): %q", got)
	}
	if !strings.Contains(got, "panda q5t0yh 0/5 waits on crab") {
		t.Errorf("want 'panda q5t0yh 0/5 waits on crab' in %q", got)
	}
	if strings.Contains(got, "\n") {
		t.Errorf("not one line: %q", got)
	}
}

func TestPanelFoldedNobodyElseLiveIsNoPanel(t *testing.T) {
	if got := PanelFolded([]Row{{Name: "crab"}}, "crab", 80); got != "" {
		t.Errorf("only the coordinator live: folded = %q, want none", got)
	}
	if got := PanelFolded(nil, "crab", 80); got != "" {
		t.Errorf("nobody live: folded = %q, want none", got)
	}
	if got := PanelOpen([]Row{{Name: "crab"}}, "crab", 80, 30, time.Now()); got != nil {
		t.Errorf("only the coordinator live: open = %q, want none", got)
	}
}

// 4: at 80 columns the line says who waits first, what does not fit becomes
// +N, and no name or task id is cut in the middle.
func TestPanelFoldedFitsTheWidthAndCountsWhatDoesNot(t *testing.T) {
	rows := panelRows()
	for _, w := range []int{20, 30, 40, 50, 60, 79, 80, 100, 200} {
		got := PanelFolded(rows, "crab", w)
		if Cells(got) > w {
			t.Errorf("width %d: line is %d cells: %q", w, Cells(got), got)
		}
		shown := 0
		for _, r := range rows[1:] {
			if strings.Contains(got, r.Name) {
				shown++
			}
		}
		if shown < 3 {
			if !strings.Contains(got, "+") {
				t.Errorf("width %d: %d of 3 members shown and no +N: %q", w, shown, got)
			}
		}
	}
	got := PanelFolded(rows, "crab", 45)
	if !strings.HasPrefix(got, "🐼 panda q5t0yh") || !strings.HasSuffix(got, "+2") && !strings.HasSuffix(got, "+1") {
		t.Errorf("width 45: want panda first and a +N at the end: %q", got)
	}
	if wide := PanelFolded(rows, "crab", 120); strings.Contains(wide, "+") {
		t.Errorf("width 120 holds all three, got %q", wide)
	}
}

// Open: one row per other member, a waiting one shows its wait instead of the
// check's text, the waiting first, at most a third of the screen, then +N more.
func TestPanelOpenRowsWaitInsteadOfCheck(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 4, 0, 0, time.UTC)
	got := PanelOpen(panelRows(), "crab", 100, 30, now)
	if len(got) != 3 {
		t.Fatalf("rows = %d, want 3 (the other members only): %q", len(got), got)
	}
	if !strings.Contains(got[0], "panda") || !strings.Contains(got[0], "◷ in review by crab · 4m") || strings.Contains(got[0], "Test: a") {
		t.Errorf("panda's row must show the wait instead of the check: %q", got[0])
	}
	if !strings.Contains(got[1], "wren") || !strings.Contains(got[2], "sheep") || !strings.Contains(got[2], "Test: the key and the command") {
		t.Errorf("order wren then sheep, sheep with its check: %q", got)
	}
	for _, l := range got {
		if strings.Contains(l, "crab ") && !strings.Contains(l, "in review by crab") || strings.Contains(l, "zzzzzz") {
			t.Errorf("the coordinator's own row: %q", l)
		}
		if Cells(l) > 100 {
			t.Errorf("row wider than 100: %q", l)
		}
	}
}

func TestPanelOpenIsAtMostAThirdOfTheScreenThenMore(t *testing.T) {
	var rows []Row
	for _, n := range []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8"} {
		rows = append(rows, Row{Name: n, Task: "t" + n, Total: 2})
	}
	got := PanelOpen(rows, "crab", 80, 12, time.Now()) // a third of 12 rows is 4
	if len(got) != 4 {
		t.Fatalf("rows = %d, want 4: %q", len(got), got)
	}
	if last := got[3]; !strings.Contains(last, "+5 more") {
		t.Errorf("last row = %q, want '+5 more' (3 of 8 members shown)", last)
	}
	if n := len(PanelOpen(rows[:3], "crab", 80, 12, time.Now())); n != 3 {
		t.Errorf("3 members in 12 rows: %d rows, want 3 and no +N", n)
	}
}

// Check 3 (changed by crab): F2 and the command open and fold; sending a
// message folds; a new session starts folded; nothing is kept in a file.
func TestPanelStateOpensFoldsAndFoldsOnAMessage(t *testing.T) {
	var p PanelState
	if p.Open() {
		t.Fatal("a new session starts folded")
	}
	if !p.Toggle() || !p.Open() {
		t.Fatal("the key opens it")
	}
	if p.Toggle() || p.Open() {
		t.Fatal("the key again folds it")
	}
	p.Toggle()
	p.Input("extension") // hug's own inbox message is not the user sending one
	if !p.Open() {
		t.Fatal("a message an extension sends folded the panel")
	}
	p.Input("interactive")
	if p.Open() {
		t.Fatal("a message the user sends must fold the panel")
	}
}
