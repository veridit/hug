package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// w40cmk check 12, the TUI part: J (m j Enter) and K (m k Enter) move a task
// in the list; its file stays at C/ID.md and its files folder at C/ID/, byte
// for byte (the move edits rank: only; the CLI half is in
// huginn/internal/cli/link_test.go).
func TestMoveJAndKKeepPathAndFolder(t *testing.T) {
	t.Parallel()
	m, ids, _ := moveBoard(t, "Alpha", "Beta", "Gamma")
	a, b, c := ids["Alpha"], ids["Beta"], ids["Gamma"]
	if _, _, err := m.store.Attach(b, "bench/runs.txt", []byte("13ms\n"), "", false); err != nil {
		t.Fatal(err)
	}
	root := m.store.Root
	path := filepath.Join(root, filepath.FromSlash(task.PathFor(b)))
	files := filepath.Join(root, filepath.FromSlash(task.FolderFor(b)), "bench", "runs.txt")
	check := func(step string) {
		t.Helper()
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %s is gone: %v", step, task.PathFor(b), err)
		}
		if raw, err := os.ReadFile(files); err != nil || string(raw) != "13ms\n" {
			t.Fatalf("%s: %s/bench/runs.txt: %q %v", step, task.FolderFor(b), raw, err)
		}
		var names []string
		filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
			if e == nil && !d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				names = append(names, filepath.ToSlash(rel))
			}
			return nil
		})
		for _, id := range []string{a, b, c} {
			found := false
			for _, n := range names {
				if n == task.PathFor(id) {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s: %s is not at %s; files: %v", step, id, task.PathFor(id), names)
			}
		}
		if len(names) != 4 { // three tasks and the one attachment
			t.Fatalf("%s: %d files, want 4 (nothing added or left behind): %v", step, len(names), names)
		}
	}
	check("before")
	m = selectRow(t, m, b)
	m = press(m, "m", "j", "enter")
	check("after J")
	m = press(m, "m", "k", "enter")
	check("after K")
	m = press(m, "m", "k", "enter")
	check("after K to the top")
}
