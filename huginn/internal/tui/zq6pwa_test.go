package tui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// zq6pwa (Jørgen 2026-11-20 and again 2026-12-19: "if I scroll ... and
// then start navigating, I jump back to where I was before I scrolled"):
// focus follows the screen. After scrolling so the focus is off screen, l
// focuses the first focusable item in view and h the last; j and k scroll,
// never pulling the view back to an off-screen focus.

// longChecks is a task with 30 checks, opened at 100x20 with the first
// check focused, as a page opens.
func longChecks(t *testing.T) model {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	var checks []string
	for i := 1; i <= 30; i++ {
		checks = append(checks, fmt.Sprintf("check number %d of the long list", i))
	}
	r, err := s.New(task.NewOptions{Title: "Long", Goal: "g", Acceptance: checks})
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 100, 20
	m.resize()
	m = openID(t, m, r.Task.ID)
	if m.detailPane != focusAcceptance || m.acceptance != 0 {
		t.Fatalf("fixture: opened on pane %d check %d, want the first check", m.detailPane, m.acceptance)
	}
	return m
}

var checkRow = regexp.MustCompile(`^[> ·] [☐☑] (\d+)\. `)

// checksInView are the numbers (1-based) of the checks whose first line is on screen.
func checksInView(m model) []int {
	t, _ := m.selected()
	lines := m.pageLines(t)
	var out []int
	for i := m.viewport.YOffset; i < min(len(lines), m.viewport.YOffset+m.viewport.Height); i++ {
		if g := checkRow.FindStringSubmatch(ansi.Strip(lines[i])); g != nil {
			n, _ := strconv.Atoi(g[1])
			out = append(out, n)
		}
	}
	return out
}

// scrolledPast is m scrolled down with J until check 1 is off screen.
func scrolledPast(t *testing.T, m model) model {
	t.Helper()
	for i := 0; i < 10; i++ {
		if v := checksInView(m); len(v) > 0 && v[0] > 3 {
			return m
		}
		m = press(m, "J")
	}
	t.Fatalf("J never scrolled check 1 off screen: in view %v", checksInView(m))
	return m
}

func TestLFocusesTheFirstItemInView(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	y, view := m.viewport.YOffset, checksInView(m)
	m = press(m, "l")
	if m.viewport.YOffset != y {
		t.Fatalf("l scrolled the page from %d to %d: the view jumped away", y, m.viewport.YOffset)
	}
	if m.detailPane != focusAcceptance || m.acceptance != view[0]-1 {
		t.Fatalf("l: pane %d check %d, want check %d, the first in view %v", m.detailPane, m.acceptance+1, view[0], view)
	}
}

func TestHFocusesTheLastItemInView(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	y, view := m.viewport.YOffset, checksInView(m)
	m = press(m, "h")
	if m.viewport.YOffset != y {
		t.Fatalf("h scrolled the page from %d to %d", y, m.viewport.YOffset)
	}
	if m.detailPane != focusAcceptance || m.acceptance != view[len(view)-1]-1 {
		t.Fatalf("h: pane %d check %d, want check %d, the last in view %v", m.detailPane, m.acceptance+1, view[len(view)-1], view)
	}
}

func TestJKScrollWhileTheFocusIsOffScreen(t *testing.T) {
	t.Parallel()
	m := scrolledPast(t, longChecks(t))
	for _, k := range []string{"j", "k", "down", "up"} {
		y := m.viewport.YOffset
		want := y + 1
		if k == "k" || k == "up" {
			want = y - 1
		}
		next := press(m, k)
		if next.viewport.YOffset != want || next.acceptance != 0 {
			t.Fatalf("%s with check 1 off screen: offset %d check %d, want offset %d, check 1 kept", k, next.viewport.YOffset, next.acceptance+1, want)
		}
	}
	// Once the focus is in view, j steps as before.
	m = press(m, "l")
	at := m.acceptance
	if m = press(m, "j"); m.acceptance != at+1 {
		t.Fatalf("j on a check in view: check %d, want %d", m.acceptance+1, at+2)
	}
	_ = strings.TrimSpace
}
