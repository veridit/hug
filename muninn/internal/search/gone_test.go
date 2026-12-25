package search_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/search"
	"github.com/veridit/hug/muninn/internal/store"
)

// bkeg94 review: memory_search and hug mem search show memories too; a memory
// whose file was removed by hand is left out until the next walk.
func TestDropGoneLeavesOutAMemoryWhoseFileIsGone(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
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
	if _, err := (&index.Indexer{DB: db}).Run(ctx, index.Options{FilesRoot: fs.Root}); err != nil {
		t.Fatal(err)
	}
	s := &search.Searcher{DB: db}
	o := search.DefaultOptions()
	o.Scopes = []string{"global"}
	res, err := s.Search(ctx, "kiwi rule", o)
	if err != nil {
		t.Fatal(err)
	}
	if got := search.DropGone(db, res); len(got) != 2 {
		t.Fatalf("both memories must be found first: the test changes nothing otherwise: %d", len(got))
	}
	p, err := fs.Path("mem_0000000000000002")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	got := search.DropGone(db, res)
	if len(got) != 1 || got[0].Unit.Key != "mem_0000000000000001" {
		t.Errorf("a memory whose file is gone was kept: %d results", len(got))
	}
}
