package tmux

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// zq6pwa check 1 (Jørgen 2026-11-20 on p87ngv, again 2026-12-19: "if I
// scroll ... and then start navigating, I jump back to where I was before I
// scrolled"): on p87ngv's board copy, J scrolls the focus off screen; j then
// scrolls on (the view does not jump back), and l focuses a thing in view
// without moving the view.

// pageRows are the rows between the page's top rule and its footer, without
// the focus marks (> and ▸), so two screens compare by what they show.
func pageRows(screen string) []string {
	lines := strings.Split(screen, "\n")
	rules := 0
	var out []string
	for _, l := range lines {
		if strings.HasPrefix(l, "───") || strings.HasPrefix(l, "↑───") || strings.HasPrefix(l, "↓──") {
			rules++
			if rules == 3 {
				break // the footer's rule
			}
			continue
		}
		if rules == 2 {
			l = strings.NewReplacer("▸", " ", "> ", "  ", "· ", "  ").Replace(l)
			out = append(out, strings.TrimRight(l, " "))
		}
	}
	return out
}

func TestTmuxFocusFollowsTheScreen(t *testing.T) {
	a := newLinkTmux(t, "follow")
	a.open("p87ngv", "Inline marks on a task's text; resolved dialogue moves to a history file")
	before := pageRows(a.screen())
	// J until the focus (a > row) is off screen.
	focusInView := func(screen string) bool {
		lines := strings.Split(screen, "\n")
		for _, l := range lines[min(6, len(lines)):max(6, len(lines)-3)] {
			if strings.HasPrefix(l, "> ") {
				return true
			}
		}
		return false
	}
	scrolled := a.screen()
	for i := 0; i < 8 && focusInView(scrolled); i++ {
		a.send("J")
		time.Sleep(300 * time.Millisecond)
		scrolled = a.screen()
	}
	rows := pageRows(scrolled)
	if focusInView(scrolled) || len(rows) < 5 || strings.Join(rows, "\n") == strings.Join(before, "\n") {
		t.Fatalf("J did not scroll p87ngv's focus off screen:\n%s", scrolled)
	}
	// j with the focus off screen scrolls one line: the second row is now first.
	a.send("j")
	time.Sleep(300 * time.Millisecond)
	afterJ := a.screen()
	if got := pageRows(afterJ); len(got) == 0 || got[0] != rows[1] {
		t.Fatalf("j with the focus off screen did not scroll one line (it jumped?):\nbefore j:\n%s\nafter j:\n%s", scrolled, afterJ)
	}
	rows = pageRows(afterJ)
	// l focuses what is in view: the view stays, and a mark is drawn in it.
	a.send("l")
	time.Sleep(300 * time.Millisecond)
	afterL := a.screen()
	if strings.Join(pageRows(afterL), "\n") != strings.Join(rows, "\n") {
		t.Fatalf("l moved the view (it jumped back to the old focus):\nbefore l:\n%s\nafter l:\n%s", afterJ, afterL)
	}
	marked := false
	for _, l := range strings.Split(afterL, "\n")[6:] {
		if strings.HasPrefix(l, "> ") || strings.Contains(l, "▸") {
			marked = true
		}
	}
	if !marked {
		t.Fatalf("l marked nothing in view:\n%s", afterL)
	}
	a.save("p87ngv after J J j l")
}

// focusRowOf is the page row carrying the cursor, without it.
func focusRowOf(screen string) string {
	for _, l := range strings.Split(screen, "\n") {
		if strings.HasPrefix(l, "> ") {
			return strings.TrimRight(l[2:], " ")
		}
	}
	return ""
}

// waitScreen is the screen once ok holds of it.
func (a *askedTmux) waitScreen(what string, ok func(screen string) bool) string {
	a.t.Helper()
	last := ""
	for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if last = a.screen(); ok(last) {
			return last
		}
	}
	a.t.Fatalf("%s: the screen never changed so:\n%s", what, last)
	return ""
}

// zq6pwa check 2: on p87ngv, j scrolls one line even with a check focused
// in view; l enters the list and j then steps; Esc leaves it and j scrolls.
func TestTmuxJKScrollUntilTheListIsEntered(t *testing.T) {
	a := newLinkTmux(t, "enter")
	a.open("p87ngv", "Inline marks on a task's text; resolved dialogue moves to a history file")
	rows := pageRows(a.screen())
	a.send("j")
	a.waitScreen("j scrolls one line on a freshly opened page", func(s string) bool {
		got := pageRows(s)
		return len(got) > 0 && got[0] == rows[1]
	})
	// J until the focused check is off screen; l takes what is in view and enters it.
	cur := a.screen()
	for i := 0; i < 8 && focusRowOf(cur) != ""; i++ {
		prev := cur
		a.send("J")
		cur = a.waitScreen("J scrolls", func(s string) bool { return s != prev })
	}
	if focusRowOf(cur) != "" {
		t.Fatalf("J never scrolled the focus off screen:\n%s", cur)
	}
	a.send("l")
	entered := a.waitScreen("the cursor is on a check in view", func(s string) bool { return focusRowOf(s) != "" && strings.Contains(s, "j/k check") })
	at := focusRowOf(entered)
	a.send("j")
	a.waitScreen("j in the entered list moves the cursor", func(s string) bool { return focusRowOf(s) != "" && focusRowOf(s) != at })
	a.send("Escape")
	left := a.waitScreen("Esc leaves the list and keeps the page", func(s string) bool { return strings.Contains(s, "j/k scroll") && focusRowOf(s) != "" })
	rows = pageRows(left)
	a.send("j")
	a.waitScreen("j after Esc scrolls one line", func(s string) bool {
		got := pageRows(s)
		return len(got) > 0 && got[0] == rows[1]
	})
}

// The page with the gutter signs, 100x30, plain (zq6pwa check 3): p87ngv
// scrolled into its checks with l.
func TestTmuxGutterFrame(t *testing.T) {
	a := newLinkTmux(t, "gutter")
	a.open("p87ngv", "Inline marks on a task's text; resolved dialogue moves to a history file")
	cur := a.screen()
	for i := 0; i < 8 && focusRowOf(cur) != ""; i++ {
		prev := cur
		a.send("J")
		cur = a.waitScreen("J scrolls", func(s string) bool { return s != prev })
	}
	a.send("l")
	screen := a.waitScreen("l marks an item", func(s string) bool { return focusRowOf(s) != "" })
	if !strings.Contains(screen, "\n· ") {
		t.Fatalf("no focusable item in view carries the dim gutter sign:\n%s", screen)
	}
	// Ages ("33 d ago") are the real clock's (7phakt): not in the golden.
	screen = regexp.MustCompile(`\d+ (min|h|d|w|mo|y) ago`).ReplaceAllString(screen, "N ago")
	path := filepath.Join(testdataDir, "zq6pwa", "tmux-gutter-100x30.txt")
	if os.Getenv("HUG_UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(screen), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v\nfix: HUG_UPDATE_GOLDEN=1 go test -run TestTmuxGutterFrame ./huginn/internal/tui/tmux/", err)
	}
	if string(want) != screen {
		t.Fatalf("golden drift %s\nGOT:\n%s\nWANT:\n%s", path, screen, want)
	}
}
