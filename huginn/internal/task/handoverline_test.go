package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 9er4ew: a handover leaves one History line ("handover by NAME"), the start
// of a foreman leaves another ("handover read by NAME"); the newest handover
// by the coordinator with no read line at or after it is the one to name.

func atTime(t *testing.T, ts string) {
	t.Helper()
	old := Now
	t.Cleanup(func() { Now = old })
	at, err := time.ParseInLocation("2006-01-02T15:04", ts, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	Now = func() time.Time { return at }
}

func newTask(t *testing.T, s *Store, title string) string {
	t.Helper()
	r, err := s.New(NewOptions{Title: title, Goal: "g", Acceptance: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Task.ID
}

func fileOf(t *testing.T, s *Store, id string) string {
	t.Helper()
	var got string
	filepath.WalkDir(s.Root, func(p string, d os.DirEntry, _ error) error {
		if !d.IsDir() && strings.HasSuffix(p, id+".md") {
			b, _ := os.ReadFile(p)
			got = string(b)
		}
		return nil
	})
	if got == "" {
		t.Fatalf("no file for %s", id)
	}
	return got
}

func TestNoteHandoverWritesTheNoteAndOneHistoryLine(t *testing.T) {
	s := &Store{Root: t.TempDir(), DepsMode: "warn"}
	id := newTask(t, s, "one")
	atTime(t, "2026-12-25T10:00")
	if _, err := s.NoteHandover(id, "handover: state X", "crab"); err != nil {
		t.Fatal(err)
	}
	f := fileOf(t, s, id)
	if !strings.Contains(f, "\nhandover: state X\n") || !strings.Contains(f, "\n- 2026-12-25T10:00Z handover by crab\n") {
		t.Errorf("note or History line missing:\n%s", f)
	}
}

func TestMarkHandoverReadWritesItsHistoryLine(t *testing.T) {
	s := &Store{Root: t.TempDir(), DepsMode: "warn"}
	id := newTask(t, s, "one")
	atTime(t, "2026-12-25T10:05")
	if _, err := s.MarkHandoverRead(id, "wren"); err != nil {
		t.Fatal(err)
	}
	if f := fileOf(t, s, id); !strings.Contains(f, "\n- 2026-12-25T10:05Z handover read by wren\n") {
		t.Errorf("read line missing:\n%s", f)
	}
}

func TestUnreadHandover(t *testing.T) {
	s := &Store{Root: t.TempDir(), DepsMode: "warn"}
	a, b := newTask(t, s, "a"), newTask(t, s, "b")
	find := func() string {
		t.Helper()
		id, ok, err := UnreadHandover(s.Root, "crab")
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			return ""
		}
		return id
	}
	if got := find(); got != "" {
		t.Fatalf("no handover yet, got %q", got)
	}
	// An old handover without the History line is not found.
	s.Note(a, "handover: old style")
	if got := find(); got != "" {
		t.Errorf("a note alone is no handover line: %q", got)
	}
	// Another person's handover is not the coordinator's.
	atTime(t, "2026-12-25T09:00")
	s.NoteHandover(b, "handover: wren's", "wren")
	if got := find(); got != "" {
		t.Errorf("wren's handover named: %q", got)
	}
	// (a) the coordinator's is named, on a task in any state.
	atTime(t, "2026-12-25T10:00")
	s.NoteHandover(a, "handover: crab's", "crab")
	s.Transition(a, "done", "")
	if got := find(); got != a {
		t.Errorf("crab's handover on a done task: got %q want %q", got, a)
	}
	// A note after the handover does not silence it.
	atTime(t, "2026-12-25T10:30")
	s.Note(a, "wren: what changed since")
	if got := find(); got != a {
		t.Errorf("a later note silenced the handover: %q", got)
	}
	// A read line (on that task) silences it; a second start is silent.
	atTime(t, "2026-12-25T11:00")
	s.MarkHandoverRead(a, "crab")
	if got := find(); got != "" {
		t.Errorf("read handover named again: %q", got)
	}
	// A new handover, anywhere, is named again.
	atTime(t, "2026-12-25T12:00")
	s.NoteHandover(b, "handover: crab's second", "CRAB")
	if got := find(); got != b {
		t.Errorf("new handover: got %q want %q", got, b)
	}
}

func TestHandoverLinesMergeFromTwoClones(t *testing.T) {
	ours := edit(mergeBase, "- 2026-11-18T05:00 created\n", "- 2026-11-18T05:00 created\n- 2026-11-18T05:20 handover by crab\n")
	theirs := edit(mergeBase, "- 2026-11-18T05:00 created\n", "- 2026-11-18T05:00 created\n- 2026-11-18T05:30 handover read by wren\n")
	got, kept, e := MergeTask("8/8q6v7b.md", []byte(mergeBase), ours, theirs, side)
	if e != nil || len(kept) != 0 {
		t.Fatalf("e=%v kept=%v", e, kept)
	}
	if !strings.Contains(string(got), "05:20 handover by crab\n- 2026-11-18T05:30 handover read by wren\n") {
		t.Errorf("merged:\n%s", got)
	}
}

func TestHandoverLinesLintClean(t *testing.T) {
	s := &Store{Root: t.TempDir(), DepsMode: "warn"}
	id := newTask(t, s, "one")
	atTime(t, "2026-12-25T10:00")
	s.NoteHandover(id, "handover: x", "crab")
	s.MarkHandoverRead(id, "crab")
	before := Lint([]*Document{Parse("x.md", []byte(strings.Replace(fileOf(t, s, id), "\n- 2026-12-25T10:00Z handover by crab", "", 1)))})
	after := Lint([]*Document{Parse("x.md", []byte(fileOf(t, s, id)))})
	if len(after) != len(before) {
		t.Errorf("the two lines add findings: before %v after %v", before, after)
	}
}

// crab's review: stamps have minutes.
func TestUnreadHandoverInTheSameMinute(t *testing.T) {
	s := &Store{Root: t.TempDir(), DepsMode: "warn"}
	a, b := newTask(t, s, "a"), newTask(t, s, "b")
	unread := func() string {
		t.Helper()
		id, _, err := UnreadHandover(s.Root, "crab")
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	atTime(t, "2026-12-25T10:00")
	// Same task: handover, read, handover again, all at 10:00: the last line decides.
	s.NoteHandover(a, "handover: one", "crab")
	s.MarkHandoverRead(a, "wren")
	if got := unread(); got != "" {
		t.Fatalf("read after the handover: %q", got)
	}
	s.NoteHandover(a, "handover: two", "crab")
	if got := unread(); got != a {
		t.Errorf("a handover after the read line with an equal stamp is unread: %q", got)
	}
	s.MarkHandoverRead(a, "wren")
	if got := unread(); got != "" {
		t.Errorf("read again: %q", got)
	}
	// Across tasks: an equal stamp counts as unread, a later one as read.
	s.NoteHandover(b, "handover: three", "crab")
	s.MarkHandoverRead(a, "wren")
	if got := unread(); got != b {
		t.Errorf("a read on another task at the same minute: %q, want %q", got, b)
	}
	atTime(t, "2026-12-25T10:01")
	s.MarkHandoverRead(a, "wren")
	if got := unread(); got != "" {
		t.Errorf("a read on another task one minute later: %q", got)
	}
}
