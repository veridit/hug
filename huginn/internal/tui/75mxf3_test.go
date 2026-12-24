package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// releaseBoard is stageBoard with jhf as the viewer and three shipped
// tasks (75mxf3): aaaaaa shipped in v0.1.2 with a question to jhf on its
// open check, bbbbbb shipped in v0.1.1 and again in v0.1.2, ffffff shipped
// in v0.1.1 only. gggggg shipped nowhere.
func releaseBoard(t *testing.T) model {
	t.Helper()
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.opts.User = "jhf"
	if err := os.WriteFile(filepath.Join(m.store.Root, "hug.toml"), []byte("[people.jhf]\nname = \"Jørgen H. Fjeld\"\nemail = [\"jorgen@veridit.no\"]\n\n[board]\ncoordinator = \"crab\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, n := range []struct{ id, note string }{
		{"aaaaaa", "shipped in v0.1.2 (abcdef0)"},
		{"bbbbbb", "shipped in v0.1.1 (abcdef1)"},
		{"bbbbbb", "shipped in v0.1.2 (abcdef2)"},
		{"ffffff", "shipped in v0.1.1 (abcdef1)"},
	} {
		if _, err := m.store.Note(n.id, n.note); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.store.Ask("aaaaaa", task.Question{What: "Jørgen confirms on his board after release", For: "jhf", Check: 2}, "crab"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	return m
}

func releaseView(t *testing.T, m model, w, h int, focus bool) string {
	t.Helper()
	m.width, m.height = w, h
	m.resize()
	m.setView("overview")
	if focus {
		m.pane = sectionReleases
		if idx := m.paneIndices(sectionReleases); len(idx) > 0 {
			m.cursor = idx[0]
		}
	}
	return ansi.Strip(m.View())
}

// 75mxf3 check 12: the overview has a RELEASES section, one line per
// release, newest first, with its ticket count and how many are asked to
// the viewer; a task counts under its newest release only. Unfocused it is
// the lines alone; the focused section opens, members under their release.
func TestReleasesSectionIsOneLinePerRelease(t *testing.T) {
	m := releaseBoard(t)
	view := releaseView(t, m, 80, 24, false)
	sec := section(view, "RELEASES")
	if sec == "" {
		t.Fatalf("no RELEASES section:\n%s", view)
	}
	for _, want := range []string{"v0.1.2  2 tickets · 1 asked to you", "v0.1.1  1 ticket"} {
		if !strings.Contains(sec, want) {
			t.Fatalf("RELEASES lacks %q:\n%s", want, sec)
		}
	}
	if strings.Index(sec, "v0.1.2") > strings.Index(sec, "v0.1.1") {
		t.Fatalf("newest release not first:\n%s", sec)
	}
	if strings.Contains(sec, "Release, then hug setup") || strings.Contains(sec, "Depend on a group") {
		t.Fatalf("an unfocused RELEASES draws members:\n%s", sec)
	}
	if strings.Contains(sec, "gggggg") {
		t.Fatalf("an unshipped task is in RELEASES:\n%s", sec)
	}

	tight := releaseView(t, m, 80, 24, true)
	focused := releaseView(t, m, 80, 30, true)
	sec = section(focused, "RELEASES")
	for _, want := range []string{"v0.1.2  2 tickets · 1 asked to you", "├ Status colors", "└ Release, then hug setup", "v0.1.1  1 ticket", "└ Depend on a group"} {
		if !strings.Contains(sec, want) {
			t.Fatalf("focused RELEASES lacks %q:\n%s", want, focused)
		}
	}
	goldenFile(t, "testdata/75mxf3/releases-80x24.txt", "== overview at 80x24, RELEASES unfocused\n"+view+"\n== RELEASES focused at 80x24\n"+tight+"\n== RELEASES focused at 80x30\n"+focused+"\n")
}

// A release held by no task is no section line, and the view changes no file.
func TestReleasesSectionWritesNothing(t *testing.T) {
	m := releaseBoard(t)
	before := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(m.store.Root, "*.md"))
	for _, f := range files {
		b, _ := os.ReadFile(f)
		before[f] = string(b)
	}
	releaseView(t, m, 80, 24, true)
	for f, was := range before {
		if b, _ := os.ReadFile(f); string(b) != was {
			t.Fatalf("%s changed by drawing RELEASES", f)
		}
	}
}

// 75mxf3 check 12: answering a member's question from RELEASES is the
// ordinary tick: Space on the check, Enter, and AfterAnswer closes the
// shipped task under its release.
func TestReleasesMemberAnsweredInPlace(t *testing.T) {
	m := releaseBoard(t)
	m.store.Actor = m.me()
	m.width, m.height = 120, 30
	m.resize()
	m.setView("overview")
	m.pane = sectionReleases
	for _, i := range m.paneIndices(sectionReleases) {
		if m.visible[i].ID == "aaaaaa" {
			m.cursor = i
		}
	}
	if sel, ok := m.selected(); !ok || sel.ID != "aaaaaa" {
		t.Fatalf("the cursor is not on aaaaaa in RELEASES: %v", sel.ID)
	}
	m = press(m, "enter", " ", "enter")
	d, err := m.store.Get("aaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	if d.Task.State != "done" || d.Task.Fields["done_release"] != "v0.1.2" {
		t.Fatalf("after the tick: %s done_release %q; message %q", d.Task.State, d.Task.Fields["done_release"], m.message)
	}
}
