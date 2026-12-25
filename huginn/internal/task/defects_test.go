package task

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// 8vw5fy: a project's lists of known defects, read by hug.

func TestDefectsConfigReadsTheListsAndIsOffWhenAbsent(t *testing.T) {
	d := t.TempDir()
	if got, err := DefectListGlobs(d); err != nil || got != nil {
		t.Fatalf("no hug.toml: %v, %v; want none", got, err)
	}
	os.WriteFile(filepath.Join(d, "hug.toml"), []byte("deps = \"block\"\n[defects]\nlists = [\"compiler/test/**/*known-red*.tsv\", \"parity-known-red.tsv\"]\n[models]\nx = [\"low\"]\n"), 0o644)
	got, err := DefectListGlobs(d)
	want := []string{"compiler/test/**/*known-red*.tsv", "parity-known-red.tsv"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("lists = %v, %v; want %v", got, err, want)
	}
}

func TestRowsSkipBlankAndCommentLinesAndFindTheirTask(t *testing.T) {
	tasks := []Task{
		{ID: "btbrtc", State: "todo"},
		{ID: "30z20h", State: "todo", Aliases: []string{"TASK-1939"}},
	}
	top := t.TempDir()
	os.WriteFile(filepath.Join(top, "a.tsv"), []byte("# comment\n\ncase one\tfails\tbtbrtc\ncase two\tTASK-1939 parity\ncase three\tzz9q8x leak\ncase four\tno task named\ncase five\tbtbrtc also pkys6b\n"), 0o644)
	rows, err := ReadRows(top, []string{"a.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	got := LinkRows(rows, tasks)
	ids := map[int]string{}
	miss := map[int]string{}
	for _, l := range got {
		ids[l.Row.Line], miss[l.Row.Line] = l.Task, l.Missing
	}
	if ids[3] != "btbrtc" || ids[4] != "30z20h" || ids[7] != "btbrtc" {
		t.Errorf("tasks of the rows: %v", ids)
	}
	if miss[5] != "zz9q8x" || ids[5] != "" {
		t.Errorf("row 5 should name the missing id zz9q8x: task %q missing %q", ids[5], miss[5])
	}
	if ids[6] != "" || miss[6] != "" {
		t.Errorf("row 6 names nothing: %q %q", ids[6], miss[6])
	}
	if len(got) != 5 {
		t.Errorf("%d rows, want 5 (comments and blank lines are not rows)", len(got))
	}
}

// Seid's 206 rows read "... TASK-2057 b6ezs6 ...": TASK-2057 is an alias of
// another task, b6ezs6 is the task. A board id anywhere on the line goes
// before any alias.
func TestABoardIdOnTheLineBeatsAnAliasBeforeIt(t *testing.T) {
	tasks := []Task{
		{ID: "n8zmjw", State: "doing", Aliases: []string{"TASK-2057"}},
		{ID: "b6ezs6", State: "todo"},
	}
	rows := []Row{
		{Text: "linux_memcheck\tTASK-2057 b6ezs6 Linux-only memcheck triage"},
		{Text: "only an alias\tTASK-2057"},
		{Text: "alias then an unknown id\tTASK-2057 zz9q8x"},
		{Text: "unknown alias then unknown id\tTASK-9999 zz9q8x"},
	}
	got := LinkRows(rows, tasks)
	if got[0].Task != "b6ezs6" {
		t.Errorf("the 206 rows read as task %q, want b6ezs6", got[0].Task)
	}
	if got[1].Task != "n8zmjw" {
		t.Errorf("an alias alone names %q, want n8zmjw", got[1].Task)
	}
	if got[2].Task != "n8zmjw" || got[2].Missing != "" {
		t.Errorf("a known alias beside an unknown id: task %q missing %q", got[2].Task, got[2].Missing)
	}
	if got[3].Task != "" || got[3].Missing != "zz9q8x" {
		t.Errorf("an unknown id before an unknown alias: task %q missing %q, want missing zz9q8x", got[3].Task, got[3].Missing)
	}
}
