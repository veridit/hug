package index_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// fr2205 C2: the index follows writes to memory files by the ids a write names
// and by the journal, and a full walk is only the net.

func filesFixture(t *testing.T) (db *store.DB, native, root string, fs ingest.FileStore, ix *index.Indexer) {
	t.Helper()
	ctx := context.Background()
	live, native := v136Copy(t)
	root = filepath.Join(filepath.Dir(native), "memories")
	fs = ingest.FileStore{Root: root}
	tmpl := &index.Indexer{Embedder: bowEmbedder{}}
	index.ControlledGraphOrder(tmpl)
	if _, err := ingest.MigrateToFilesWith(native, func() error {
		_, _, err := index.BuildFilesIndex(ctx, live, tmpl, fs, index.Options{NativePath: native})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	live.Close()
	db, err := store.Open(live.Path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, native, root, fs, &index.Indexer{DB: db, Embedder: bowEmbedder{}}
}

func unitCount(t *testing.T, db *store.DB, key string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM units WHERE key=?`, key).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestApplyFilesIndexesTheNamedFilesAndOnlyThose(t *testing.T) {
	ctx := context.Background()
	db, native, root, fs, ix := filesFixture(t)
	a, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: "synthetic named one", Category: "fact", Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	b, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: "synthetic not named", Category: "fact", Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ix.ApplyFiles(ctx, fs, []string{a.ID}, nil); err != nil {
		t.Fatal(err)
	}
	if unitCount(t, db, a.ID) != 1 {
		t.Errorf("the named memory is not indexed")
	}
	if unitCount(t, db, b.ID) != 0 {
		t.Errorf("a memory nobody named was indexed: a targeted apply read more than its ids")
	}
	var sid string
	db.QueryRow(`SELECT sid FROM units WHERE key=?`, a.ID).Scan(&sid)
	if sid != a.SID {
		t.Errorf("unit sid %q, file sid %q", sid, a.SID)
	}
	_ = root
}

func TestRunReadsOnlyTheFilesTheJournalNamesAndFilesStaleSaysWhenToRun(t *testing.T) {
	ctx := context.Background()
	db, native, root, fs, ix := filesFixture(t)
	opts := index.Options{FilesRoot: root}
	if _, err := ix.Run(ctx, opts); err != nil { // the first pass records the journal position
		t.Fatal(err)
	}
	if stale, err := ix.FilesStale(fs); err != nil || stale {
		t.Fatalf("after a pass: stale=%v err=%v", stale, err)
	}
	m, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: "synthetic via the journal", Category: "fact", Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	if stale, err := ix.FilesStale(fs); err != nil || !stale {
		t.Fatalf("after a write: stale=%v err=%v, want stale", stale, err)
	}
	st, err := ix.Run(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	if unitCount(t, db, m.ID) != 1 {
		t.Errorf("the pass did not index the memory the journal names")
	}
	if st.SourcesScanned != 1 || st.SourcesSkipped != 0 {
		t.Errorf("the pass scanned %d and skipped %d sources, want 1 and 0 (it read only the journal's file)", st.SourcesScanned, st.SourcesSkipped)
	}
	if stale, _ := ix.FilesStale(fs); stale {
		t.Errorf("still stale after the pass")
	}
	// The journal has a generation now: a further write is a longer journal.
	if _, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: "synthetic one more", Category: "fact", Scope: "global"}); err != nil {
		t.Fatal(err)
	}
	if stale, err := ix.FilesStale(fs); err != nil || !stale {
		t.Errorf("a longer journal of the same generation: stale=%v err=%v, want stale", stale, err)
	}
}

func TestRunWalksAllFilesWhenTheJournalIsAnotherOne(t *testing.T) {
	ctx := context.Background()
	db, native, root, fs, ix := filesFixture(t)
	opts := index.Options{FilesRoot: root}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	// A write a kill left without its journal line: only a walk finds it.
	now := time.Now().UTC()
	lost := ingest.NativeMemory{ID: "zzz_00000000000000aa", Content: "synthetic lost line", Scope: "global", Active: true, Created: now, Updated: now}
	if err := fs.Write(lost); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if unitCount(t, db, lost.ID) != 0 {
		t.Fatalf("a journal pass found a file the journal does not name")
	}
	if _, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: "synthetic makes a journal", Category: "fact", Scope: "global"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Run(ctx, opts); err != nil { // consumes it: the journal exists now
		t.Fatal(err)
	}
	if unitCount(t, db, lost.ID) != 0 {
		t.Fatalf("a journal pass found a file the journal does not name")
	}
	if err := os.Remove(filepath.Join(root, ".changes")); err != nil { // a new journal: another generation
		t.Fatal(err)
	}
	if _, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: "synthetic after a new journal", Category: "fact", Scope: "global"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if unitCount(t, db, lost.ID) != 1 {
		t.Errorf("the walk after a journal of another generation did not find the file")
	}
	opts.FilesWalk = true
	st, err := ix.Run(ctx, opts)
	if err != nil || st.SourcesSkipped == 0 {
		t.Errorf("FilesWalk: skipped %d err %v, want a walk over every file", st.SourcesSkipped, err)
	}
}
