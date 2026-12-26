package tui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// zg8hme: after the TUI's own write the board is read again, but the
// attachments (a folder walk per task) are read again only for the task that
// was written; a full reload still reads them all.
func TestOwnWriteReadsTheAttachmentsOfTheWrittenTaskOnly(t *testing.T) {
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 120, 30
	m.resize()
	taskAt := func(id string) task.Task {
		for _, x := range m.all {
			if x.ID == id {
				return x
			}
		}
		t.Fatalf("%s not on the board", id)
		return task.Task{}
	}
	a, b := taskAt("ffffff"), taskAt("eeeeee")
	// A file appears in A's folder behind the TUI's back; B's list is a
	// plant the disk does not hold.
	dir := filepath.Join(m.store.Root, filepath.FromSlash(task.FolderOf(a)))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	m.files = map[string][]string{b.Path: {"planted.txt"}}
	r, err := m.store.Note("ffffff", "a note")
	if err != nil {
		t.Fatal(err)
	}
	m.finish(r, nil, "note")
	if got := m.files[b.Path]; !slices.Equal(got, []string{"planted.txt"}) {
		t.Fatalf("B's attachments after A's write: %v; they were read again (want the last read kept)", got)
	}
	if got := m.files[a.Path]; !slices.Equal(got, []string{"new.txt"}) {
		t.Fatalf("A's attachments after its own write: %v, want [new.txt]", got)
	}
	// A reload reads them all: the plant goes.
	m.refresh("")
	if got := m.files[b.Path]; len(got) != 0 {
		t.Fatalf("B's attachments after a full refresh: %v, want none", got)
	}
}

// Check 3: the board shows an own write in every view, also when another
// writer changed another task meanwhile: that task is on the board after it.
func TestOwnWriteShowsAnotherWritersTaskToo(t *testing.T) {
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 120, 30
	m.resize()
	other, err := m.store.New(task.NewOptions{Title: "Written by another agent", Goal: "g", Acceptance: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := m.store.Note("ffffff", "my note")
	if err != nil {
		t.Fatal(err)
	}
	m.finish(r, nil, "note")
	for _, view := range []string{"list", "board", "overview"} {
		m.setView(view)
		m.clamp()
		found := false
		for _, x := range m.all {
			found = found || x.ID == other.Task.ID
		}
		if !found {
			t.Fatalf("view %s: the other agent's task %s is not on the board after my write", view, other.Task.ID)
		}
	}
	if sel := m.visible; len(sel) == 0 {
		t.Fatal("nothing visible")
	}
}
