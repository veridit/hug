package tmux

import (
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
		if strings.HasPrefix(l, "───") || strings.HasPrefix(l, "↑───") {
			rules++
			if rules == 3 {
				break // the footer's rule
			}
			continue
		}
		if rules == 2 {
			l = strings.NewReplacer("▸", " ", "> ", "  ").Replace(l)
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
