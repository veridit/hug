package cli

import (
	"context"
	"strings"
	"testing"
)

// zg8hme rule 5: a TUI killed between the file and its commit leaves the file
// written and the commit undone; the next hug command that writes commits it
// with its own.
func TestFileWrittenWithoutItsCommitIsCommittedByTheNextWrite(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	s, err := a.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.c.Close() })
	// What the screen does first: the store writes the file, the commit never comes.
	if _, e := s.s.Request(id, "asked from the screen", "jhf"); e != nil {
		t.Fatal(e)
	}
	if st := git(t, s.s.Root, "status", "--porcelain"); !strings.Contains(st, id) {
		t.Fatalf("the written file is not left uncommitted (status %q): this test shows nothing", st)
	}
	execute(t, a, "note", id, "a later write by the CLI")
	if st := strings.TrimSpace(git(t, s.s.Root, "status", "--porcelain")); st != "" {
		t.Fatalf("the next CLI write left the board dirty: %q", st)
	}
	if show := git(t, s.s.Root, "show", "HEAD", "--stat"); !strings.Contains(show, id) {
		t.Fatalf("HEAD does not hold the task's file:\n%s", show)
	}
}
