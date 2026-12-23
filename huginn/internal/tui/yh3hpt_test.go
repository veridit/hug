package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// agedBoard is Alpha..Echo as slotBoard, with Delta created the 2026-10-20
// and the others on the 2026-11-19: on the 2026-11-20 Delta has waited 31
// days, the rest one.
func agedBoard(t *testing.T, toml string) model {
	t.Helper()
	old, oldTask := now, task.Now
	now = func() time.Time { return time.Date(2026, 11, 20, 9, 53, 0, 0, time.Local) }
	task.Now = func() time.Time { return time.Date(2026, 11, 20, 9, 50, 0, 0, time.Local) }
	t.Cleanup(func() { now, task.Now = old, oldTask })
	s := &task.Store{Root: t.TempDir()}
	for _, title := range []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo"} {
		id := strings.Repeat(strings.ToLower(title[:1]), 6)
		created := "2026-11-19"
		if title == "Delta" {
			created = "2026-10-20"
		}
		body := "---\nid: \"" + id + "\"\ntitle: \"" + title + " task\"\nstate: \"todo\"\ntype: \"feature\"\npriority: \"high\"\nlabels: []\nassignee: []\ncreated: \"" + created + "\"\nupdated: \"" + created + "\"\n---\n\n## Goal\ng\n\n## Purpose\np\n\n## Principle\nq\n\n## Acceptance\n- [ ] one\n"
		if err := os.WriteFile(filepath.Join(s.Root, "0"+id[:1]+"."+id+".t.md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if toml != "" {
		if err := os.WriteFile(filepath.Join(s.Root, "hug.toml"), []byte(toml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s.Actor = "jhf"
	m := newModel(s, Options{User: "jhf"})
	m.width, m.height = 100, 30
	m.resize()
	m.setView("overview")
	return m
}

// nextUpIDs are the ids NEXT UP draws, top to bottom, and its headings.
func nextUpIDs(m model) []string {
	var out []string
	for _, r := range m.paneRows(sectionNext) {
		if isHead(r) {
			out = append(out, m.headText(r, sectionNext, 60, false))
			continue
		}
		out = append(out, m.visible[r].ID)
	}
	for i, s := range out {
		out[i] = strings.TrimSpace(ansi.Strip(s))
	}
	return out
}

// yh3hpt: NEXT UP shows the task age lifted first, with no heading of its
// own and its waiting time where the others say their stage;
// the others keep their rank order; aging_every = 0 turns it off.
func TestNextUpShowsTheLiftedTaskFirst(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := agedBoard(t, "[next]\naging_days = 7\n")
	got := strings.Join(nextUpIDs(m), " | ")
	if want := "dddddd | aaaaaa | bbbbbb | cccccc | eeeeee"; got != want {
		t.Fatalf("NEXT UP rows %q, want %q", got, want)
	}
	goldenFile(t, "testdata/yh3hpt/nextup-100x30.txt", ansi.Strip(m.View())+"\n")
	off := agedBoard(t, "[next]\naging_every = 0\n")
	if got := strings.Join(nextUpIDs(off), " | "); got != "aaaaaa | bbbbbb | cccccc | dddddd | eeeeee" {
		t.Fatalf("aging off: NEXT UP rows %q", got)
	}
	// Moving other rows by hand works as before: Echo to the top of the
	// rest keeps the lifted task first.
	moved := agedBoard(t, "[next]\naging_days = 7\n")
	if _, err := moved.store.Move("eeeeee", task.MoveOptions{Top: true}); err != nil {
		t.Fatal(err)
	}
	moved.apply(loadSnapshot(moved.store, &loadCounter{}, &closeLog{}, func() ([]task.Finding, error) { return nil, nil }), "")
	moved.setView("overview")
	if got := strings.Join(nextUpIDs(moved), " | "); got != "dddddd | eeeeee | aaaaaa | bbbbbb | cccccc" {
		t.Fatalf("after moving Echo to the top: %q", got)
	}
}

// The cursor starts on the lifted task (the pick); a refresh, or a task
// lifted while the TUI is open, leaves it on the task it is on.
func TestLiftDoesNotMoveTheCursor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := agedBoard(t, "[next]\naging_days = 7\n")
	if got := rowID(m); got != "dddddd" {
		t.Fatalf("at the start the cursor is on %s, want the lifted dddddd", got)
	}
	if !strings.Contains(ansi.Strip(m.View()), "wait 31 d") {
		t.Fatalf("the lifted row does not say how long it waited:\n%s", ansi.Strip(m.View()))
	}
	m = press(m, "j")
	if got := rowID(m); got != "aaaaaa" {
		t.Fatalf("after j: %s, want aaaaaa", got)
	}
	reload := func() {
		m.applyKeeping(loadSnapshot(m.store, &loadCounter{}, &closeLog{}, func() ([]task.Finding, error) { return nil, nil }))
	}
	reload()
	if got := rowID(m); got != "aaaaaa" {
		t.Fatalf("after a refresh the cursor is on %s, want aaaaaa", got)
	}
	// Echo is lifted while the TUI is open: Delta is taken out of the way.
	path := filepath.Join(m.store.Root, "0e.eeeeee.t.md")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), "2026-11-19", "2026-10-01", 2)), 0o644); err != nil {
		t.Fatal(err)
	}
	dp := filepath.Join(m.store.Root, "0d.dddddd.t.md")
	d, _ := os.ReadFile(dp)
	if err := os.WriteFile(dp, []byte(strings.Replace(string(d), "2026-10-20", "2026-11-19", 2)), 0o644); err != nil {
		t.Fatal(err)
	}
	m.store.Invalidate()
	reload()
	if got := strings.Join(nextUpIDs(m), " "); !strings.HasPrefix(got, "eeeeee ") {
		t.Fatalf("Echo should lead NEXT UP now: %q", got)
	}
	if got := rowID(m); got != "aaaaaa" {
		t.Fatalf("a task lifted while open moved the cursor to %s, want aaaaaa", got)
	}
}
