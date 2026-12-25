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
	"github.com/veridit/hug/muninn/internal/testutil"
)

// bkeg94 review: SQL substr counts characters, a Go prefix length counts
// bytes. A store folder with a non-ASCII name (/Users/jørgen) must behave as
// an ASCII one.
func oStore(t *testing.T) (*store.DB, ingest.FileStore, *index.Indexer, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "jørgen")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	fs := ingest.FileStore{Root: filepath.Join(dir, "memories")}
	now := time.Now().UTC()
	for _, id := range []string{"mem_0000000000000001", "mem_0000000000000002"} {
		m := ingest.NativeMemory{ID: id, Content: "Synthetic kiwi rule " + id, Category: "fact", Scope: "global", Active: true, Created: now, Updated: now}
		if err := fs.Write(m); err != nil {
			t.Fatal(err)
		}
	}
	return db, fs, &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{}}, dir
}

func TestAPassInAFolderWithANonASCIINameStillLeavesAFileRemovedByHandToTheWalk(t *testing.T) {
	ctx := context.Background()
	db, fs, ix, _ := oStore(t)
	opts := index.Options{FilesRoot: fs.Root}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	// Indexing wrote a journal line per memory: a second pass consumes them,
	// so that the removal below is the only thing the third pass could see.
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if n := unitCount(t, db, "mem_0000000000000002"); n != 1 {
		t.Fatalf("the memory is not indexed: the test checks nothing")
	}
	p, err := fs.Path("mem_0000000000000002")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Run(ctx, opts); err != nil {
		t.Fatal(err)
	}
	if n := unitCount(t, db, "mem_0000000000000002"); n != 1 {
		t.Errorf("a pass in a folder named jørgen stat'ed every memory file: %d units left, want 1", n)
	}
}

// An index of memories.json drops the memory files an older hug wrote beside it.
func TestDroppingTheMemoryFilesInAFolderWithANonASCIINameLeavesNone(t *testing.T) {
	ctx := context.Background()
	db, fs, ix, dir := oStore(t)
	if _, err := ix.Run(ctx, index.Options{FilesRoot: fs.Root}); err != nil {
		t.Fatal(err)
	}
	var n int
	db.QueryRow(`SELECT count(*) FROM sources`).Scan(&n)
	if n != 2 {
		t.Fatalf("%d sources, want 2: the test checks nothing", n)
	}
	if _, err := ix.Run(ctx, index.Options{NativePath: filepath.Join(dir, "memories.json")}); err != nil {
		t.Fatal(err)
	}
	db.QueryRow(`SELECT count(*) FROM sources`).Scan(&n)
	if n != 0 {
		t.Errorf("%d memory-file sources left after the drop in a folder named jørgen, want 0", n)
	}
}
