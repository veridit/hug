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
	"github.com/veridit/hug/muninn/internal/tidy"
)

// migratedFiles migrates the v136 fixture to files with the files index built
// before the marker; returns the reopened db, the file store and sorted ids.
func migratedFiles(t *testing.T) (*store.DB, ingest.FileStore, []string) {
	t.Helper()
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
	t.Cleanup(func() { db.Close() })
	ids, err := fs.IDs()
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(ids)
	return db, fs, ids
}

func countKey(db *store.DB, key string) int {
	var n int
	db.QueryRow(`SELECT count(*) FROM units WHERE key=?`, key).Scan(&n)
	return n
}

// A file that disappears between the id walk and its stat is skipped too:
// the pass finishes, names it, and the memory written after it is indexed.
func TestFilesPassSkipsAFileGoneAfterTheWalkAndNamesIt(t *testing.T) {
	ctx := context.Background()
	db, fs, ids := migratedFiles(t)
	gone, _ := fs.Path(ids[0])
	damaged, _ := fs.Path(ids[1])
	if err := os.WriteFile(damaged, []byte("not a memory"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	const id = "zzz_eeeeeeeeeeeeeeee"
	if err := fs.Write(ingest.NativeMemory{ID: id, Content: "synthetic after both", Scope: "global", Active: true, Created: now, Updated: now}); err != nil {
		t.Fatal(err)
	}
	// ids[0] vanishes after IDs() listed it: the hook runs inside the pass.
	index.SetAfterWalk(func() { os.Remove(gone) })
	defer index.SetAfterWalk(nil)
	ix := &index.Indexer{DB: db, Embedder: bowEmbedder{}}
	st, err := ix.Run(ctx, index.Options{FilesRoot: fs.Root, FilesWalk: true})
	if err != nil {
		t.Fatalf("pass: %v", err)
	}
	if countKey(db, id) != 1 {
		t.Errorf("the memory written after the damaged and the vanished file is not indexed")
	}
	if countKey(db, ids[1]) != 1 {
		t.Errorf("the damaged file's unit is gone, want it kept")
	}
	if len(st.Damaged) != 2 {
		t.Errorf("Stats.Damaged = %v, want the damaged and the vanished path named", st.Damaged)
	}
}

// ReadGraph (tidy scan) reads the files for Strength: one damaged file does
// not stop it, the memory keeps the default strength.
func TestReadGraphSkipsADamagedFile(t *testing.T) {
	db, fs, ids := migratedFiles(t)
	p, _ := fs.Path(ids[0])
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	g, err := tidy.ReadGraph(context.Background(), db.Path)
	if err != nil {
		t.Fatalf("ReadGraph: %v", err)
	}
	if len(g.Units) == 0 {
		t.Fatal("no units")
	}
}
