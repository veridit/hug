package index_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
)

// bkeg94: a recall pass stat'ed all 30,000 memory files to find the gone ones
// (115 ms). It prunes the files the journal names; the walk (hug mem index,
// dream) is the net for a file removed by hand or by a sync. Sources that are
// not memory files are still checked on every pass.

func rememberOne(t *testing.T, native, content string) ingest.NativeMemory {
	t.Helper()
	m, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: content, Category: "fact", Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func activeCount(t *testing.T, db interface {
	QueryRow(string, ...any) *sql.Row
}, key string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM units WHERE key=? AND active=1`, key).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// hug mem forget keeps the file and journals it: the next pass deactivates the unit.
func TestAPassFollowsAForgetThroughTheJournal(t *testing.T) {
	ctx := context.Background()
	db, native, root, _, ix := filesFixture(t)
	opts := index.Options{FilesRoot: root}
	m := rememberOne(t, native, "synthetic forgotten through hug")
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if activeCount(t, db, m.ID) != 1 {
		t.Fatalf("the memory is not indexed: the test checks nothing")
	}
	if ok, err := ingest.Forget(native, m.ID); err != nil || !ok {
		t.Fatalf("forget: ok=%v err=%v", ok, err)
	}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if n := activeCount(t, db, m.ID); n != 0 {
		t.Errorf("a memory forgotten through hug is still active after the next pass")
	}
}

// A journal line that names an id whose file is gone prunes it in a pass that
// is not a walk.
func TestAPassPrunesAMemoryFileTheJournalNames(t *testing.T) {
	ctx := context.Background()
	db, native, root, fs, ix := filesFixture(t)
	opts := index.Options{FilesRoot: root}
	m := rememberOne(t, native, "synthetic gone and journalled")
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	path, err := fs.Path(m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := fs.AppendJournal(m.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if n := unitCount(t, db, m.ID); n != 0 {
		t.Errorf("the memory whose file is gone and whose id the journal names is still indexed (%d units)", n)
	}
}

func TestAPassLeavesAMemoryFileRemovedByHandToTheWalk(t *testing.T) {
	ctx := context.Background()
	db, native, root, fs, ix := filesFixture(t)
	opts := index.Options{FilesRoot: root}
	m := rememberOne(t, native, "synthetic removed by hand")
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	path, err := fs.Path(m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if n := unitCount(t, db, m.ID); n != 1 {
		t.Errorf("a pass that was not a walk stat'ed every memory file: %d units left, want 1 (the walk removes it)", n)
	}
	opts.FilesWalk = true
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if n := unitCount(t, db, m.ID); n != 0 {
		t.Errorf("the walk did not remove the memory whose file is gone (%d units)", n)
	}
}

func TestAPassStillPrunesASourceThatIsNotAMemoryFile(t *testing.T) {
	ctx := context.Background()
	db, _, root, _, ix := filesFixture(t)
	notes := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(notes, []byte("# Synthetic heading\n\nsynthetic note body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := index.Options{FilesRoot: root, NotesRoots: []string{notes}}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM sources WHERE kind='markdown'`).Scan(&n)
	if n != 1 {
		t.Fatalf("the notes file is not indexed: the test checks nothing")
	}
	if err := os.Remove(notes); err != nil {
		t.Fatal(err)
	}
	opts.NotesRoots = nil
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	db.QueryRow(`SELECT COUNT(*) FROM sources WHERE kind='markdown'`).Scan(&n)
	if n != 0 {
		t.Errorf("a pass that is not a walk left the source of a removed notes file (%d)", n)
	}
}
