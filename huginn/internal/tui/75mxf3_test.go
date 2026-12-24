package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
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
	if _, err := m.store.Ask("bbbbbb", task.Question{What: "Jørgen confirms the setup after release", For: "jhf", Check: 2}, "crab"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	return m
}

func releaseView(t *testing.T, m model, w, h int) string {
	t.Helper()
	m.width, m.height = w, h
	m.resize()
	m.setView("overview")
	return ansi.Strip(m.View())
}

// 75mxf3 check 14: tickets of one release sit under a heading with its tag
// and count, made by the tag heading code, written without #; a release with
// one ticket makes no heading, as a tag does not. Golden at 80 and 100.
func TestReleaseHeadingGroupsItsTickets(t *testing.T) {
	m := releaseBoard(t)
	var golden []string
	for _, w := range []int{80, 100} {
		view := releaseView(t, m, w, 40)
		if !strings.Contains(view, "v0.1.2  [2]") {
			t.Fatalf("at %d no release heading \"v0.1.2  [2]\":\n%s", w, view)
		}
		if strings.Contains(view, "#v0.1") {
			t.Fatalf("at %d a release is written with #:\n%s", w, view)
		}
		if strings.Contains(view, "v0.1.1  [") {
			t.Fatalf("at %d a release with one ticket has a heading:\n%s", w, view)
		}
		// The ask order holds inside a heading (aaaaaa before bbbbbb, as in
		// ASKED without it), and the heading stands where its first row did.
		head, a, b := strings.Index(view, "v0.1.2  [2]"), strings.Index(view, "aaaaaa"), strings.Index(view, "bbbbbb")
		if !(head < a && a < b) {
			t.Fatalf("at %d the heading is at %d, aaaaaa at %d, bbbbbb at %d:\n%s", w, head, a, b, view)
		}
		golden = append(golden, "== overview at "+strconv.Itoa(w)+"x40", view)
	}
	goldenFile(t, "testdata/75mxf3/release-headings.txt", strings.Join(golden, "\n")+"\n")
}

// 75mxf3 check 15: the RELEASES section is gone; a board with no shipped
// ticket draws as it did.
func TestNoReleasesSection(t *testing.T) {
	m := releaseBoard(t)
	if view := releaseView(t, m, 100, 40); strings.Contains(view, "RELEASES") {
		t.Fatalf("a RELEASES section is drawn:\n%s", view)
	}
	plain := stageBoard(t)
	t.Setenv("NO_COLOR", "1")
	if view := releaseView(t, plain, 100, 40); strings.Contains(view, "RELEASES") || strings.Contains(view, "v0.1") {
		t.Fatalf("a board with no release shows one:\n%s", view)
	}
}

// 75mxf3 check 10: the release is derived, never written: drawing leaves the
// files byte-identical and the task's own tags are only the ones written.
func TestReleaseTagIsNeverWritten(t *testing.T) {
	m := releaseBoard(t)
	before := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(m.store.Root, "*.md"))
	for _, f := range files {
		b, _ := os.ReadFile(f)
		before[f] = string(b)
	}
	releaseView(t, m, 100, 40)
	for f, was := range before {
		if b, _ := os.ReadFile(f); string(b) != was {
			t.Fatalf("%s changed by drawing the release headings", f)
		}
	}
	for _, x := range m.all {
		if slices.ContainsFunc(x.Labels, func(l string) bool { return strings.HasPrefix(l, "v0.1") }) {
			t.Fatalf("%s has the release among its written tags: %v", x.ID, x.Labels)
		}
	}
	tk, _ := task.Resolve(m.all, "aaaaaa")
	editor, _ := m.setValues("tag", tk)
	for _, v := range append(m.values("tag"), editor...) {
		if strings.HasPrefix(v, "v0.1") {
			t.Fatalf("the palette offers the release %q as a tag to set", v)
		}
	}
}

// 75mxf3 check 16: a member's question under the release heading in ASKED is
// answered with the keys that exist: Space on its check, Enter; AfterAnswer
// closes the shipped task under its release.
func TestReleaseMemberAnsweredUnderItsHeading(t *testing.T) {
	m := releaseBoard(t)
	m.store.Actor = m.me()
	m.width, m.height = 120, 40
	m.resize()
	m.setView("overview")
	m.pane = sectionAsked
	found := false
	for _, i := range m.paneIndices(sectionAsked) {
		if m.visible[i].ID == "aaaaaa" {
			m.cursor, found = i, true
		}
	}
	if !found {
		t.Fatalf("aaaaaa is not in ASKED:\n%s", ansi.Strip(m.View()))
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
