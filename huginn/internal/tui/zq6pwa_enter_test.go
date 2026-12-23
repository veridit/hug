package tui

import (
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// zq6pwa checks 2 and 3 (crab's rulings): j and k always scroll one line,
// through Questions and Acceptance too; an item list is entered only when
// h/l put the focus on an item of it or Enter opens it, and j/k step in it
// only then; Esc or scrolling the focused item off screen leaves it. The
// mouse wheel is a pure scroll everywhere. Each focusable item in view
// carries one dim sign in the gutter, the focused one the cursor.

func TestJKScrollUntilTheListIsEntered(t *testing.T) {
	t.Parallel()
	m := longChecks(t) // opened: check 1 focused, no list entered
	y := m.viewport.YOffset
	for _, k := range []string{"j", "down", "k", "up"} {
		before := m.viewport.YOffset
		m = press(m, k)
		if m.acceptance != 0 {
			t.Fatalf("%s on a freshly opened page stepped to check %d: the list was never entered", k, m.acceptance+1)
		}
		if m.viewport.YOffset == before {
			t.Fatalf("%s on a freshly opened page did not scroll (offset %d)", k, before)
		}
	}
	if m.viewport.YOffset != y {
		t.Fatalf("j, down, k, up should net to the start: offset %d, want %d", m.viewport.YOffset, y)
	}
	// Enter opens the list: now j steps.
	m = press(m, "enter")
	if m = press(m, "j"); m.acceptance != 1 {
		t.Fatalf("j after Enter on a check: check %d, want 2", m.acceptance+1)
	}
}

func TestLEntersTheListAndJKStepInIt(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	m = press(m, "l")
	at := m.acceptance
	m = press(m, "j")
	if m.acceptance != at+1 {
		t.Fatalf("j after l: check %d, want %d", m.acceptance+1, at+2)
	}
	m = press(m, "k", "k")
	if m.acceptance != at-1 {
		t.Fatalf("k k: check %d, want %d", m.acceptance+1, at)
	}
}

func TestEscLeavesTheEnteredList(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	m = press(m, "l")
	at, y := m.acceptance, m.viewport.YOffset
	m = press(m, "esc")
	if !m.detail {
		t.Fatalf("the first Esc closed the page; it leaves the entered list and keeps the focus")
	}
	if m.acceptance != at || m.detailPane != focusAcceptance {
		t.Fatalf("Esc moved the focus: pane %d check %d, want check %d kept", m.detailPane, m.acceptance+1, at+1)
	}
	m = press(m, "j")
	if m.acceptance != at || m.viewport.YOffset != y+1 {
		t.Fatalf("j after Esc: check %d offset %d, want check %d kept and offset %d", m.acceptance+1, m.viewport.YOffset, at+1, y+1)
	}
	if m = press(m, "esc"); m.detail {
		t.Fatalf("the second Esc did not go back")
	}
}

func TestScrollingTheFocusOffScreenLeavesTheList(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	m = press(m, "l")
	at := m.acceptance
	// J until the entered check is off screen, then K back until it is in view again.
	inView := func() bool {
		for _, n := range checksInView(m) {
			if n == at+1 {
				return true
			}
		}
		return false
	}
	for i := 0; i < 20 && inView(); i++ {
		m = press(m, "J")
	}
	if inView() {
		t.Fatalf("J never scrolled check %d off screen", at+1)
	}
	for i := 0; i < 20 && !inView(); i++ {
		m = press(m, "K")
	}
	if !inView() {
		t.Fatalf("K never brought check %d back", at+1)
	}
	y := m.viewport.YOffset
	m = press(m, "j")
	if m.acceptance != at || m.viewport.YOffset != y+1 {
		t.Fatalf("j after the focus left the screen and came back: check %d offset %d, want check %d kept, offset %d (the list was left)", m.acceptance+1, m.viewport.YOffset, at+1, y+1)
	}
}

func TestWheelIsAPureScrollInAnEnteredList(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	m = press(m, "l")
	at := m.acceptance
	for _, b := range []tea.MouseButton{tea.MouseButtonWheelDown, tea.MouseButtonWheelUp} {
		y := m.viewport.YOffset
		next, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: b})
		m = next.(model)
		want := y + 1
		if b == tea.MouseButtonWheelUp {
			want = y - 1
		}
		if m.acceptance != at || m.viewport.YOffset != want {
			t.Fatalf("wheel %v in an entered list: check %d offset %d, want check %d kept and offset %d", b, m.acceptance+1, m.viewport.YOffset, at+1, want)
		}
	}
}

var gutterRow = regexp.MustCompile(`^([> ·]) ([☐☑☒]) (\d+)\. (.*)$`)

func TestFocusableItemsCarryAGutterSign(t *testing.T) {
	t.Parallel()
	m := longChecks(t)
	m = press(m, "j") // scroll a line: the signs are on the items in view
	t0, _ := m.selected()
	rows := func(m model) map[int]string {
		out := map[int]string{}
		for _, l := range m.pageLines(t0) {
			if g := gutterRow.FindStringSubmatch(l); g != nil {
				n := 0
				for _, c := range g[3] {
					n = n*10 + int(c-'0')
				}
				out[n] = g[1] + "|" + g[4]
			}
		}
		return out
	}
	a := rows(m)
	if len(a) != 30 {
		t.Fatalf("found %d check rows with a gutter column, want 30", len(a))
	}
	for n, r := range a {
		sign, _, _ := strings.Cut(r, "|")
		want := "·"
		if n == 1 {
			want = ">"
		}
		if sign != want {
			t.Fatalf("check %d carries %q in the gutter, want %q (the cursor on the focused one, a dim · on the rest)", n, sign, want)
		}
	}
	// Moving the focus changes the signs and nothing else: the text stays put.
	m3 := press(press(m, "enter"), "j")
	c := rows(m3)
	for n := range a {
		_, ta, _ := strings.Cut(a[n], "|")
		_, tc, _ := strings.Cut(c[n], "|")
		if ta != tc {
			t.Fatalf("check %d's text moved when the focus did: %q then %q", n, ta, tc)
		}
	}
	if !strings.HasPrefix(c[2], ">") {
		t.Fatalf("after Enter and j the cursor is on check 2, got %q", c[2])
	}
}

func TestNoCheckRowInViewHasABlankGutter(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	blank := regexp.MustCompile(`^ {1,3}[☐☑☒] \d+\. `)
	rows := 0
	for _, l := range strings.Split(ansi.Strip(m.View()), "\n") {
		if regexp.MustCompile(`[☐☑☒] \d+\. `).MatchString(l) {
			rows++
		}
		if blank.MatchString(l) {
			t.Fatalf("a check row in view has a blank gutter: %q", l)
		}
	}
	if rows < 3 {
		t.Fatalf("only %d check rows in view", rows)
	}
}

// The frame, 100x30: scrolled into the checks, the focus entered with l.
// No date from the real clock is on it (7phakt).
func TestGutterFrame100x30(t *testing.T) {
	t.Parallel()
	m := longChecks(t)
	m.width, m.height = 100, 30
	m.resize()
	m.syncDetail()
	m = scrolledPast(t, m)
	m = press(m, "l")
	// The header (created/updated dates) is the real clock's: the frame
	// starts at the title row under it.
	screen := ansi.Strip(m.View())
	_, page, ok := strings.Cut(screen, "\nLong")
	if !ok {
		t.Fatalf("no title row in the frame:\n%s", screen)
	}
	goldenFile(t, "testdata/zq6pwa/gutter-100x30.txt", "Long"+page+"\n")
}

// A page that opens (a followed dependency, n/p to another task) starts
// with no list entered, whatever the last page had.
func TestANewPageStartsWithNoListEntered(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	m = press(m, "l") // entered
	m.startFocus()
	m.syncDetail()
	m.openTop()
	y := m.viewport.YOffset
	if m = press(m, "j"); m.acceptance != 0 || m.viewport.YOffset != y+1 {
		t.Fatalf("j on a new page: check %d offset %d, want check 1 kept and offset %d (a list entered on the last page carried over)", m.acceptance+1, m.viewport.YOffset, y+1)
	}
}
