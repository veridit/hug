package index_test

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// crab review 2, fr2205: IndexFiles says a damaged file is skipped and its
// units stay. One damaged file, then a memory written after it: the pass must
// index the new memory.
func TestCrabDamagedFileDoesNotStopThePass(t *testing.T) {
	ctx := context.Background()
	live, native := v136Copy(t)
	root := filepath.Join(filepath.Dir(native), "memories")
	fs := ingest.FileStore{Root: root}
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
	defer db.Close()
	ids, err := fs.IDs()
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(ids)
	p, _ := fs.Path(ids[0])
	if err := os.WriteFile(p, nil, 0o600); err != nil { // an empty file, as a power cut leaves it
		t.Fatal(err)
	}
	now := time.Now().UTC()
	const id = "zzz_ffffffffffffffff"
	if err := fs.Write(ingest.NativeMemory{ID: id, Content: "synthetic after the damaged one", Scope: "global", Active: true, Created: now, Updated: now}); err != nil {
		t.Fatal(err)
	}
	ix := &index.Indexer{DB: db, Embedder: bowEmbedder{}}
	_, err = ix.Run(ctx, index.Options{FilesRoot: root, FilesWalk: true}) // fs.Write names no journal line: the walk is the net
	t.Logf("pass: err=%v", err)
	var n int
	db.QueryRow(`SELECT count(*) FROM units WHERE key=?`, id).Scan(&n)
	if n != 1 {
		t.Errorf("the memory written after the damaged file is not indexed")
	}
	db.QueryRow(`SELECT count(*) FROM units WHERE key=?`, ids[0]).Scan(&n)
	if n != 1 {
		t.Errorf("the damaged file's unit is gone, want it kept")
	}
}
