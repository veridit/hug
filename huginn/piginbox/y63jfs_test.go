package piginbox

import (
	"strings"
	"testing"
	"time"
)

// y63jfs: who the agent is stands in one place: the name on hug's upper line
// (a member's own line, the foreman's panel row), the model only on pig's own
// line, and hug's bottom line is only usage.

// Check 2 and 4: a member's widget is one line, never wider than the
// terminal, and holds no model.
func TestSelfLinesAreOneLineWithoutTheModel(t *testing.T) {
	tok := 41000
	row := Row{Name: "sheep", Task: "y63jfs", Done: 1, Total: 5, Check: "Test: the foreman's name starts the panel's row, folded and open"}
	wait := row
	wait.Wait, wait.Since = "in review by crab", time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	for name, in := range map[string]SelfInfo{
		"task":      {Name: "sheep", Role: "engineer", Model: "anthropic/claude-sonnet-5-5", Row: row, Tokens: &tok, Window: 200000},
		"wait":      {Name: "sheep", Role: "engineer", Model: "anthropic/claude-sonnet-5-5", Row: wait, Now: time.Date(2026, 12, 26, 11, 0, 0, 0, time.Local), Tokens: &tok, Window: 200000},
		"no task":   {Name: "sheep", Role: "engineer", Model: "anthropic/claude-sonnet-5-5", Tokens: &tok, Window: 200000},
		"unnamed":   {Project: "hug", Model: "anthropic/claude-sonnet-5-5", Tokens: &tok, Window: 200000},
		"no tokens": {Name: "sheep", Role: "engineer", Model: "anthropic/claude-sonnet-5-5", Row: row},
	} {
		for _, w := range []int{40, 60, 80, 100, 160} {
			got := SelfLines(in, w)
			if len(got) != 1 {
				t.Errorf("%s at %d: %d lines %q, want one", name, w, len(got), got)
				continue
			}
			if Cells(got[0]) > w {
				t.Errorf("%s at %d: %d cells: %q", name, w, Cells(got[0]), got[0])
			}
			if strings.Contains(got[0], "claude") {
				t.Errorf("%s at %d holds the model: %q", name, w, got[0])
			}
			if name != "unnamed" && !strings.Contains(got[0], "🐑 sheep") && !strings.Contains(got[0], Icon("sheep")+" sheep") {
				t.Errorf("%s at %d does not start with the name: %q", name, w, got[0])
			}
		}
	}
	// The role only when there is room; the name never goes.
	wide := SelfLines(SelfInfo{Name: "sheep", Role: "engineer", Row: row, Tokens: &tok, Window: 200000}, 160)[0]
	narrow := SelfLines(SelfInfo{Name: "sheep", Role: "engineer", Row: row, Tokens: &tok, Window: 200000}, 60)[0]
	if !strings.Contains(wide, "engineer") || strings.Contains(narrow, "engineer") || !strings.Contains(narrow, "sheep") {
		t.Errorf("role at 160: %q; at 60: %q; want the role only when it fits, the name always", wide, narrow)
	}
}


// Check 3: the foreman's name starts the panel's row, folded and open, and
// at rest it is one row of at most the width.
func TestFoldedPanelStartsWithTheForeman(t *testing.T) {
	rows := panelRows()
	got := PanelFolded(rows, "crab", "foreman", 100)
	if !strings.HasPrefix(got, Icon("crab")+" crab · foreman │ ") || !strings.Contains(got, "panda q5t0yh 0/5 waits on crab") {
		t.Errorf("folded at 100: %q", got)
	}
	for _, w := range []int{30, 50, 80, 100} {
		got := PanelFolded(rows, "crab", "foreman", w)
		if strings.Contains(got, "\n") || Cells(got) > w || !strings.HasPrefix(got, Icon("crab")+" crab") {
			t.Errorf("folded at %d: %q: want one line of at most %d cells that starts with the foreman", w, got, w)
		}
	}
	// Narrow: the role goes first, the name never.
	if got := PanelFolded(rows, "crab", "foreman", 20); strings.Contains(got, "foreman") || !strings.HasPrefix(got, Icon("crab")+" crab") {
		t.Errorf("folded at 20: %q; want the name without the role", got)
	}
	// Nobody else live: the row is the foreman alone.
	for _, rs := range [][]Row{nil, {{Name: "crab"}}} {
		if got := PanelFolded(rs, "crab", "foreman", 80); got != Icon("crab")+" crab · foreman" {
			t.Errorf("nobody else live: %q", got)
		}
	}
	if got := PanelFolded(nil, "crab", "", 80); got != Icon("crab")+" crab" {
		t.Errorf("no role: %q", got)
	}
}

func TestOpenPanelStartsWithTheForemanOnItsFirstRow(t *testing.T) {
	got := PanelOpen(panelRows(), "crab", "foreman", 100, 30, time.Date(2026, 12, 26, 11, 0, 0, 0, time.Local))
	if len(got) < 2 || got[0] != Icon("crab")+" crab · foreman" || strings.Count(strings.Join(got, "\n"), "crab · foreman") != 1 {
		t.Errorf("open: %q; want the foreman on the first row, once", got)
	}
	if got := PanelOpen(nil, "crab", "foreman", 100, 30, time.Now()); len(got) != 1 || got[0] != Icon("crab")+" crab · foreman" {
		t.Errorf("open, nobody else: %q", got)
	}
	// Three rows of height: the foreman's row counts in the limit.
	for _, h := range []int{3, 6, 9, 30} {
		if got := PanelOpen(panelRows(), "crab", "foreman", 100, h, time.Now()); len(got) > max(h/3, 1) {
			t.Errorf("height %d: %d rows, limit %d", h, len(got), max(h/3, 1))
		}
	}
}
