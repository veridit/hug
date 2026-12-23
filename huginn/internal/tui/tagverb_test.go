package tui

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// hthb2n: ': tag+ NAME' and ': tag- NAME' add or remove a tag on the marked
// rows, else on the focused row or the open task, through set --tag.

// tagVerbBoard is markBoard with hug.toml's tags ui, api and docs listed
// and the first task already tagged api.
func tagVerbBoard(t *testing.T) (model, []string) {
	t.Helper()
	m, order, _ := markBoard(t)
	if _, err := m.store.Tag(order[0], "api"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	m.tagOrder = map[string]int{"ui": 0, "api": 1, "docs": 2} // after refresh: it reads hug.toml
	return m, order
}

// tagAsked is the command a typed line asks to run, or fails.
func tagAsked(t *testing.T, m model, line string) []string {
	t.Helper()
	if !m.contextReady(line) {
		t.Fatalf("%q is not a whole action", line)
	}
	m.runContext(line)
	if m.confirm != runKey {
		t.Fatalf("%q asks %q, want the run confirm", line, m.confirm)
	}
	return m.pendingArgs
}

// check 1: three marked, one command naming all three.
func TestTagVerbActsOnTheMarkedRows(t *testing.T) {
	t.Parallel()
	m, order := tagVerbBoard(t)
	m = selectRow(t, m, order[1])
	m = press(m, " ", " ", " ")
	if len(m.marks) != 3 {
		t.Fatalf("marks %v, want 3", m.marks)
	}
	want := append(append([]string{"set"}, m.marks...), "--tag", "ui")
	if got := tagAsked(t, m, "tag+ ui"); !slices.Equal(got, want) {
		t.Errorf("tag+ asks %v, want %v", got, want)
	}
	want = append(append([]string{"set"}, m.marks...), "--tag", "ui=")
	if got := tagAsked(t, m, "tag- ui"); !slices.Equal(got, want) {
		t.Errorf("tag- asks %v, want %v", got, want)
	}
}

// check 2: nothing marked, the focused row; the open task on its page.
func TestTagVerbActsOnTheFocusedRowAndTheTaskPage(t *testing.T) {
	t.Parallel()
	m, order := tagVerbBoard(t)
	m = selectRow(t, m, order[3])
	if got, want := tagAsked(t, m, "tag+ ui"), []string{"set", order[3], "--tag", "ui"}; !slices.Equal(got, want) {
		t.Errorf("row: tag+ asks %v, want %v", got, want)
	}
	p := openID(t, m, order[4])
	if got, want := tagAsked(t, p, "tag- api"), []string{"set", order[4], "--tag", "api="}; !slices.Equal(got, want) {
		t.Errorf("task page: tag- asks %v, want %v", got, want)
	}
	// The palette lists the verb on the task page too.
	if got := rowValues(p, "tag"); !slices.Contains(got, "tag+ ") || !slices.Contains(got, "tag- ") {
		t.Errorf("task page offers %v for tag", got)
	}
}

// A name is needed: the bare verb is no action, and ': tag X' still filters.
func TestTagVerbNeedsAName(t *testing.T) {
	t.Parallel()
	m, order := tagVerbBoard(t)
	m = selectRow(t, m, order[0])
	for _, line := range []string{"tag+", "tag+ ", "tag- ", "tag+ two words", "tag+ a=b", "tag- a=b"} {
		if m.contextReady(line) {
			t.Errorf("%q is ready though it is not one tag name", line)
		}
	}
	m = commandLine(m, "tag api")
	if len(m.chips) == 0 || m.confirm != "" {
		t.Errorf("': tag api' did not filter (filters %v, confirm %q)", m.chips, m.confirm)
	}
}

// check 4: the rows, and the tags Tab offers.
func TestTagVerbCompletion(t *testing.T) {
	t.Parallel()
	m, order := tagVerbBoard(t)
	m = selectRow(t, m, order[0]) // tagged api
	if got := rowValues(m, "tag"); !slices.Contains(got, "tag+ ") || !slices.Contains(got, "tag- ") {
		t.Errorf("': tag' offers %v, want tag+ and tag- rows", got)
	}
	if got, want := rowValues(m, "tag+ "), []string{"tag+ ui", "tag+ docs"}; !slices.Equal(got, want) {
		t.Errorf("tag+ offers %v, want %v (hug.toml's tags the task lacks, in its order)", got, want)
	}
	if got, want := rowValues(m, "tag- "), []string{"tag- api"}; !slices.Equal(got, want) {
		t.Errorf("tag- offers %v, want %v (the tags the task has)", got, want)
	}
	// Marked: tag+ offers what at least one lacks, tag- what any has.
	m = press(m, " ", " ")
	if got, want := rowValues(m, "tag+ "), []string{"tag+ ui", "tag+ api", "tag+ docs"}; !slices.Equal(got, want) {
		t.Errorf("marked: tag+ offers %v, want %v", got, want)
	}
	if got, want := rowValues(m, "tag- "), []string{"tag- api"}; !slices.Equal(got, want) {
		t.Errorf("marked: tag- offers %v, want %v", got, want)
	}
	if got, want := rowValues(m, "tag+ u"), []string{"tag+ ui"}; !slices.Equal(got, want) {
		t.Errorf("tag+ u offers %v, want %v", got, want)
	}
	// A name the board has never seen is still accepted.
	if got := tagAsked(t, m, "tag+ brandnew"); got[len(got)-1] != "brandnew" {
		t.Errorf("a new name asks %v", got)
	}
}

// crab ruling 5 and 4: the message is what the command said, shown as is.
func TestTagVerbShowsWhatTheCommandSaid(t *testing.T) {
	t.Parallel()
	m, order := tagVerbBoard(t)
	var ran [][]string
	m.opts.Run = func(args []string) (string, error) {
		ran = append(ran, args)
		return "#ui on 1 task", nil
	}
	m = selectRow(t, m, order[2])
	m = commandLine(m, "tag+ ui")
	m = press(m, "enter")
	if len(ran) != 1 || !slices.Equal(ran[0], []string{"set", order[2], "--tag", "ui"}) {
		t.Fatalf("ran %v", ran)
	}
	if !strings.Contains(m.message, "#ui on 1 task") {
		t.Errorf("message %q", m.message)
	}
}

// check 4: the palette's rows for tag, tag+ and tag-, on a row, on marked
// rows and on the task page (reviewed golden).
func TestTagVerbGolden(t *testing.T) {
	// Not parallel: the task page shows the day the task was made, so the
	// golden needs a fixed one (it went red at midnight UTC, 2026-12-23).
	old, oldTask := now, task.Now
	at := func() time.Time { return time.Date(2026, 11, 20, 12, 0, 0, 0, time.Local) }
	now, task.Now = at, at
	t.Cleanup(func() { now, task.Now = old, oldTask })
	m, order := tagVerbBoard(t)
	m.width, m.height = 100, 30
	m.resize()
	names := map[string]string{}
	for i, title := range []string{"A", "B", "C", "D", "E", "F"} {
		names[title] = order[i]
	}
	var out []string
	row := selectRow(t, m, order[0])
	out = append(out, "== row A (tagged api), : tag", screenOf(press(row, ":", "tag")))
	out = append(out, "== row A, : tag+ ", screenOf(press(row, ":", "tag+ ")))
	out = append(out, "== row A, : tag- ", screenOf(press(row, ":", "tag- ")))
	marked := press(row, " ", " ")
	out = append(out, "== A and B marked, : tag+ ", screenOf(press(marked, ":", "tag+ ")))
	page := openID(t, m, order[0])
	out = append(out, "== task page A, : tag", screenOf(press(page, ":", "tag")))
	text := strings.NewReplacer(idsReplacer(names)...).Replace(strings.Join(out, "\n"))
	goldenFile(t, filepath.Join("testdata", "palette", "tag.txt"), text)
}

// Marks belong to the list: on a task page the open task is the target,
// whatever is marked behind it.
func TestTagVerbOnTheTaskPageIgnoresTheMarks(t *testing.T) {
	t.Parallel()
	m, order := tagVerbBoard(t)
	m = selectRow(t, m, order[0])
	m = press(m, " ", " ")
	if len(m.marks) != 2 {
		t.Fatalf("marks %v, want 2", m.marks)
	}
	page := openID(t, m, order[4])
	if got, want := tagAsked(t, page, "tag+ ui"), []string{"set", order[4], "--tag", "ui"}; !slices.Equal(got, want) {
		t.Errorf("task page with marks: tag+ asks %v, want %v", got, want)
	}
}
