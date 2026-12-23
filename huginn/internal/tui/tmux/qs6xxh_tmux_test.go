package tmux

import (
	"strings"
	"testing"
)

// qs6xxh check 2: on p87ngv's board copy, L puts the next heading at the top
// of the page and H the one before (the unit test TestJumpToNotesAndBackGolden walks back); j scrolls one line past it and opens
// or folds nothing.
func TestTmuxHLJumpBetweenHeadings(t *testing.T) {
	a := newLinkTmux(t, "headings")
	a.open("p87ngv", "Inline marks on a task's text; resolved dialogue moves to a history file")
	isHeading := func(row string) bool {
		r := strings.TrimLeft(row, "▸›⌄ ")
		name, _, _ := strings.Cut(r, " ")
		return name != "" && strings.ToUpper(name) == name && strings.Trim(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
	}
	first := pageRows(a.screen())
	a.send("L")
	down := a.waitScreen("L puts a heading at the top", func(s string) bool {
		rows := pageRows(s)
		return len(rows) > 0 && isHeading(rows[0]) && strings.Join(rows, "\n") != strings.Join(first, "\n")
	})
	at := down
	rows := pageRows(at)
	a.send("j")
	after := a.waitScreen("j scrolls one line past the heading", func(s string) bool {
		got := pageRows(s)
		return len(got) > 0 && len(rows) > 1 && got[0] == rows[1]
	})
	if strings.Count(after, "⌄") != strings.Count(at, "⌄") || strings.Count(after, "›") != strings.Count(at, "›") {
		t.Fatalf("j changed what is folded:\nbefore:\n%s\nafter:\n%s", at, after)
	}
}
