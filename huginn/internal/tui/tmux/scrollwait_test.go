package tmux

import (
	"strings"
	"testing"
	"time"
)

// 9j9gsk: what the J loops of zq6pwa wait for is the page scrolling, not
// the screen changing. A change that is not the scroll (an async redraw, a
// clock, a frame caught half drawn) must not end the wait: the loop would
// judge the focus on the old page and send one J too many.

// frame is a page screen: top rule, head, rule, rows, footer rule.
func frame(rows ...string) string {
	return "hug\n───\nhead\n───\n" + strings.Join(rows, "\n") + "\n───\nfooter"
}

// scrollWait is the screen once the page has scrolled away from prev (its
// first row is another) and the frame has settled (two captures in a row
// alike). read gives the next capture, ok false when there are no more.
func scrollWait(read func() (string, bool), prev string) (string, bool) {
	pr := pageRows(prev)
	last := ""
	for {
		s, more := read()
		if !more {
			return s, false
		}
		r := pageRows(s)
		if len(r) == 0 || (len(pr) > 0 && r[0] == pr[0]) {
			last = ""
			continue
		}
		if s == last {
			return s, true
		}
		last = s
	}
}

// scrolledFrom is the screen once J (or anything that scrolls) has moved the
// page off prev: not the first change of the screen.
func (a *askedTmux) scrolledFrom(prev string) string {
	a.t.Helper()
	deadline := time.Now().Add(12 * time.Second)
	read := func() (string, bool) {
		time.Sleep(50 * time.Millisecond)
		return a.screen(), time.Now().Before(deadline)
	}
	s, ok := scrollWait(read, prev)
	if !ok {
		a.t.Fatalf("the page never scrolled off:\n%s", s)
	}
	return s
}

func TestScrollWaitIgnoresAChangeThatIsNotTheScroll(t *testing.T) {
	before := frame("row 1", "row 2", "row 3")
	redrawn := frame("row 1", "row 2", "row 3 *") // an async redraw: not a scroll
	scrolled := frame("row 2", "row 3 *", "row 4")
	seq := []string{before, redrawn, redrawn, scrolled, scrolled}
	i := 0
	read := func() (string, bool) {
		s := seq[min(i, len(seq)-1)]
		i++
		return s, i <= len(seq)
	}
	got, ok := scrollWait(read, before)
	if !ok || got != scrolled {
		t.Errorf("the wait ended on a screen that is not the scrolled page (ok=%v):\n%s\nwant the page that starts at row 2:\n%s", ok, got, scrolled)
	}
}

// A frame caught half drawn (the new rows on top, the old below) is not the
// settled page: the wait ends on the second capture that is alike.
func TestScrollWaitWaitsForTheFrameToSettle(t *testing.T) {
	before := frame("row 1", "row 2", "row 3")
	torn := frame("row 2", "row 3", "row 3")
	scrolled := frame("row 2", "row 3", "row 4")
	seq := []string{before, torn, scrolled, scrolled}
	i := 0
	read := func() (string, bool) { s := seq[min(i, len(seq)-1)]; i++; return s, i <= len(seq) }
	if got, ok := scrollWait(read, before); !ok || got != scrolled {
		t.Errorf("ended on a half-drawn frame (ok=%v):\n%s", ok, got)
	}
}

// boardRead reports that screen is past a first start's empty board (as44eb).
// On a cold cache hug tui draws its header at once, with no task under it, and
// reads the board after that: a key that needs a row (Space, j) sent on the
// header alone finds none. Every wait of a screen test asks this, so no key is
// sent before the tasks are there.
func boardRead(screen string) bool { return !strings.Contains(screen, "reading the board") }
