package tui

import "testing"

// yd8wd1 (Jørgen 2027-01-01): back from a file shown with Space, or from a
// dependency opened with Enter, j and k go on stepping through the list they
// stepped through before; they do not scroll the page.

func TestEscFromAShownFileStaysInTheFiles(t *testing.T) {
	m, _ := filesModel(t)
	m.height = 14 // short: the files sit below the first screen, as on a real page
	m.resize()
	m = openTask(t, m, "000001")
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	m = press(m, "j")
	if m.file != 1 || !m.listEntered() {
		t.Fatalf("fixture: file %d, entered %v; want the second file, entered", m.file, m.listEntered())
	}
	if m.viewport.YOffset == 0 {
		t.Fatal("fixture: the files are on the first screen; make the page longer")
	}
	m = press(m, " ")
	if !m.glance {
		t.Fatal("Space did not show the file")
	}
	m = press(m, "esc")
	if m.glance || m.detailPane != focusFiles || m.file != 1 {
		t.Fatalf("Esc: glance %v pane %d file %d, want the files with the second marked", m.glance, m.detailPane, m.file)
	}
	m = press(m, "k")
	if s, e, ok := m.markedBlock(); m.file != 0 || !ok || e < m.viewport.YOffset || s >= m.viewport.YOffset+m.viewport.Height {
		t.Fatalf("k after Esc: file %d, entered %v, its row at %d in a view from %d; want the first file, in sight", m.file, m.listEntered(), s, m.viewport.YOffset)
	}
	// The next file shown from within: Esc marks it, and k steps from it.
	m = press(press(m, " ", "n"), "esc", "k")
	if m.file != 0 || !m.listEntered() {
		t.Fatalf("Space, n, Esc, k: file %d, entered %v; want the first file, entered", m.file, m.listEntered())
	}
}

func TestEscFromADependencyStaysInTheDependencies(t *testing.T) {
	t.Parallel()
	m, ids := idBoard(t)
	m = openID(t, m, ids["Main"])
	m = tabUntil(t, m, "the dependency", func(m model) bool { return m.detailPane == focusDeps && m.dependency == 0 })
	for _, entered := range []bool{true, false} {
		m.entered = entered
		back := press(m, "enter", "esc")
		if tk, _ := back.selected(); tk.ID != ids["Main"] || back.detailPane != focusDeps {
			t.Fatalf("Esc: open %s, pane %d; want Main's dependencies", tk.ID, back.detailPane)
		}
		if back.listEntered() != entered {
			t.Errorf("left with the list entered %v, came back with %v", entered, back.listEntered())
		}
	}
}
