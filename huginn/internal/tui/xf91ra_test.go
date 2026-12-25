package tui

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// xf91ra: r on a picture in the file frame opens the request box under it and
// the picture stays drawn, fitted to the rows above the box (jhf 2026-12-20:
// it hid the image he was commenting on).

var overlayHeight = regexp.MustCompile(`height=(\d+)`)

// sentHeight is the rows the picture is sent in by the frame now; 0: no
// picture is sent.
func sentHeight(t *testing.T, m model) int {
	t.Helper()
	_, after := m.imageOverlay()
	h := overlayHeight.FindStringSubmatch(after)
	if h == nil {
		return 0
	}
	n, err := strconv.Atoi(h[1])
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Check 1: the picture is still sent with the box open, in the rows the file
// has now (above the box), and the screen is repainted when that changes.
func TestPictureStaysDrawnWhileTheRequestBoxIsOpen(t *testing.T) {
	for _, w := range []int{80, 100} {
		m := sheetViewer(t, w, 24, iterm)
		before := sentHeight(t, m)
		if before == 0 || before != m.viewport.Height {
			t.Fatalf("%d cols: the picture is sent in %d rows, the file has %d", w, before, m.viewport.Height)
		}
		r := press(m, "r")
		if r.prompt != requestPrompt {
			t.Fatalf("r did not open the request box: prompt %q", r.prompt)
		}
		got := sentHeight(t, r)
		if got == 0 {
			t.Fatalf("%d cols: with the request box open no picture is sent", w)
		}
		if got != r.viewport.Height || got >= before {
			t.Fatalf("%d cols: picture sent in %d rows, want the %d above the box (< %d)", w, got, r.viewport.Height, before)
		}
		if r.viewWasDrawn == m.viewWasDrawn {
			t.Fatalf("%d cols: the picture changed size and the screen is not repainted", w)
		}
	}
}

// Check 2: Esc and Enter give the rows back, the picture is sent as it was
// before r, also zoomed and scrolled.
func TestPictureComesBackAtItsSizeAfterTheBox(t *testing.T) {
	for _, closing := range []string{"esc", "enter"} {
		m := press(sheetViewer(t, 100, 24, iterm), "+", "+", "j")
		want, wantView := sentHeight(t, m), m.picView()
		if want == 0 || m.picZoom != 2 {
			t.Fatalf("fixture: zoom %d, sent %d rows", m.picZoom, want)
		}
		r := press(m, "r")
		if sentHeight(t, r) == 0 {
			t.Fatal("the zoomed picture is not drawn with the box open")
		}
		back := press(r, closing)
		if back.prompt != "" {
			t.Fatalf("%s left the box open", closing)
		}
		if got := sentHeight(t, back); got != want || back.picView() != wantView || back.picZoom != 2 {
			t.Fatalf("%s: picture sent in %d rows crop %+v zoom %d, want %d rows crop %+v zoom 2", closing, got, back.picView(), back.picZoom, want, wantView)
		}
		if back.viewWasDrawn != m.viewWasDrawn {
			t.Fatalf("%s: the recorded picture is %+v, want %+v", closing, back.viewWasDrawn, m.viewWasDrawn)
		}
	}
}

// Review 1: the box grows with Alt-Enter and with a line that wraps: the
// picture is sent in the rows left each time, and each change repaints the
// screen, so no old picture rows stay under the box.
func TestPictureShrinksAsTheBoxGrows(t *testing.T) {
	m := press(sheetViewer(t, 100, 30, iterm), "r")
	last := sentHeight(t, m)
	for i := 0; i < 3; i++ {
		prev := m
		m = press(m, "alt+enter")
		got := sentHeight(t, m)
		if got != m.viewport.Height || got >= last {
			t.Fatalf("Alt-Enter %d: picture sent in %d rows, file has %d, was %d", i+1, got, m.viewport.Height, last)
		}
		if m.viewWasDrawn == prev.viewWasDrawn {
			t.Fatalf("Alt-Enter %d: the picture shrank and the screen is not repainted", i+1)
		}
		last = got
	}
	// A long line that wraps takes rows the same way.
	prev := m
	for _, c := range strings.Split(strings.Repeat("word ", 60), "") {
		m = press(m, c)
	}
	if got := sentHeight(t, m); got != m.viewport.Height || got >= last {
		t.Fatalf("a wrapped line: picture sent in %d rows, file has %d, was %d", got, m.viewport.Height, last)
	}
	if m.viewWasDrawn == prev.viewWasDrawn {
		t.Fatal("a wrapped line shrank the picture and the screen is not repainted")
	}
}

// Review 2: a letter typed in the box sends no picture again: the lines of the
// frame that carry the picture's codes (the first and the last) are the same
// before and after, so the renderer rewrites neither, and nothing repaints.
func TestTypingSendsThePictureOnlyWhenItsSizeChanges(t *testing.T) {
	m := press(sheetViewer(t, 100, 24, iterm), "r")
	carrier := func(m model) (first, last string) {
		l := strings.Split(m.View(), "\n")
		return l[0], l[len(l)-1]
	}
	if !strings.Contains(m.View(), "\x1b]1337;File=") {
		t.Fatal("the frame carries no picture: nothing to compare")
	}
	f0, l0 := carrier(m)
	for _, c := range []string{"a", "b", "c"} {
		next, cmd := key(m, c)
		if f, l := carrier(next); f != f0 || l != l0 {
			t.Fatalf("typing %q changes the lines that carry the picture: the renderer would send it again", c)
		}
		if next.viewWasDrawn != m.viewWasDrawn {
			t.Fatalf("typing %q repainted the picture", c)
		}
		_ = cmd
		m = next
	}
	if again := m; again.eraseImage() != nil {
		t.Fatal("drawing the same picture again repaints the screen")
	}
}

// Review 3: fewer than minPictureRows rows left: no picture, rather than a sliver.
func TestPictureIsHiddenWhenTheBoxLeavesTooFewRows(t *testing.T) {
	m := press(sheetViewer(t, 100, 14, iterm), "r")
	for i := 0; i < 8 && m.viewport.Height >= minPictureRows; i++ {
		if sentHeight(t, m) == 0 {
			t.Fatalf("with %d rows left the picture is already hidden", m.viewport.Height)
		}
		m = press(m, "alt+enter")
	}
	if m.viewport.Height >= minPictureRows {
		t.Fatalf("fixture: %d rows left, the box never took enough", m.viewport.Height)
	}
	if got := sentHeight(t, m); got != 0 {
		t.Fatalf("with %d rows left a %d-row sliver is sent", m.viewport.Height, got)
	}
	if m.imageWasDrawn != nil {
		t.Fatal("a hidden picture is still recorded as drawn: its rows are not repainted")
	}
}

// Other prompts still hide the picture (the palette, search): only the
// request box draws it.
func TestOtherPromptsStillHideThePicture(t *testing.T) {
	m := press(sheetViewer(t, 100, 24, iterm), ":")
	if sentHeight(t, m) != 0 {
		t.Fatal("the palette prompt draws the picture over itself")
	}
}
