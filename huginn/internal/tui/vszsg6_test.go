package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// vszsg6 (jhf 2026-12-22 17:26Z): a tag every row of a group has is said
// once, in the heading, and a tag reads #tag wherever it is shown.

// sharedTagsBoard is a list view of tasks with the given tags, hug.toml
// listing order.
func sharedTagsBoard(t *testing.T, order []string, rows [][]string) (model, []string) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	var list []string
	for _, o := range order {
		list = append(list, `"`+o+`"`)
	}
	if err := os.WriteFile(filepath.Join(s.Root, task.ConfigName), []byte("tags = ["+strings.Join(list, ", ")+"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i, tags := range rows {
		r, err := s.New(task.NewOptions{Title: "Row " + string(rune('A'+i)), Goal: "G", Acceptance: []string{"C"}, Labels: tags})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.Task.ID)
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 100, 30
	m.resize()
	m.setView("list")
	return m, ids
}

// Check 1: three rows that share two tags get one heading naming both,
// and show neither tag themselves.
func TestHeadingNamesEveryTagTheRowsShare(t *testing.T) {
	t.Parallel()
	// hug.toml lists b before a: the heading follows it, not a-z.
	m, ids := sharedTagsBoard(t, []string{"b", "a", "c"}, [][]string{{"a", "b"}, {"b", "a"}, {"a", "b", "c"}})
	lines := strings.Split(screen(m), "\n")
	h := lineOf(lines, "#b #a  [3]")
	if h < 0 {
		t.Fatalf("no '#b #a  [3]' heading:\n%s", strings.Join(lines, "\n"))
	}
	for n, id := range ids {
		row := lines[h+1+n]
		if !strings.Contains(row, id) {
			t.Fatalf("row %d under the heading is not %s: %q", n, id, row)
		}
		if strings.Contains(row, "#a ·") || strings.Contains(row, "#b ·") || strings.Contains(row, "#a #b") || strings.Contains(row, "#b #a") {
			t.Fatalf("row %d repeats a tag its heading names: %q", n, row)
		}
	}
	// The one tag only the third row has stays on that row.
	if !strings.Contains(lines[h+3], "#c · Row C") || strings.Contains(lines[h+1], "#c") || strings.Contains(lines[h+2], "#c") {
		t.Fatalf("#c is not on Row C alone:\n%s", strings.Join(lines, "\n"))
	}
}

// Check 2: a tag only some rows share stays on those rows.
func TestTagOnlySomeRowsShareStaysOnThem(t *testing.T) {
	t.Parallel()
	m, _ := sharedTagsBoard(t, []string{"x", "y", "z"}, [][]string{{"x", "y"}, {"x"}, {"x", "y", "z"}})
	lines := strings.Split(screen(m), "\n")
	h := lineOf(lines, "#x  [3]")
	if h < 0 {
		t.Fatalf("no '#x  [3]' heading (y is on two of three rows):\n%s", strings.Join(lines, "\n"))
	}
	if !strings.Contains(lines[h+1], "#y · Row A") || strings.Contains(lines[h+2], "#") || !strings.Contains(lines[h+3], "#y #z · Row C") {
		t.Fatalf("#y and #z are not on the rows that alone have them:\n%s", strings.Join(lines, "\n"))
	}
}
