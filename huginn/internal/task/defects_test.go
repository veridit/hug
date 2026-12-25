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

func TestListMatchesGlobsWithDoubleStar(t *testing.T) {
	for _, c := range []struct {
		glob, path string
		want       bool
	}{
		{"compiler/test/**/*known-red*.tsv", "compiler/test/a/b/runtest-known-red.tsv", true},
		{"compiler/test/**/*known-red*.tsv", "compiler/test/runtest-known-red.tsv", true},
		{"compiler/test/**/*known-red*.tsv", "compiler/other/runtest-known-red.tsv", false},
		{"parity-known-red.tsv", "parity-known-red.tsv", true},
		{"parity-known-red.tsv", "sub/parity-known-red.tsv", false},
		{"*.tsv", "x.tsv", true},
		{"*.tsv", "sub/x.tsv", false},
		{"**/*.tsv", "a/b/x.tsv", true},
	} {
		if got := GlobMatch(c.glob, c.path); got != c.want {
			t.Errorf("GlobMatch(%q, %q) = %v, want %v", c.glob, c.path, got, c.want)
		}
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
