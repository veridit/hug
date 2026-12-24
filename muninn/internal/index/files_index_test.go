package index_test

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// countingEmbedder counts the texts it embeds.
type countingEmbedder struct {
	bowEmbedder
	n *atomic.Int64
}

func (c countingEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	c.n.Add(int64(len(texts)))
	return c.bowEmbedder.Embed(ctx, texts)
}

func sha(t *testing.T, p string) [32]byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(b)
}

// fr2205, crab AMEND 4: the index of the memory files is built before the
// marker, so the first recall after the switch finds what it found before
// (not an empty index), embeds nothing for text that did not change, and
// the older hug's index is never written.
func TestFilesIndexBuiltBeforeTheMarkerAnswersAsBefore(t *testing.T) {
	ctx := context.Background()
	// What the store answers today: a rebuild of the v136 store, one visit order.
	ref, refNative := v136Copy(t)
	tmpl := &index.Indexer{Embedder: bowEmbedder{}}
	index.ControlledGraphOrder(tmpl)
	if _, _, err := index.Rebuild(ctx, ref, tmpl, index.Options{NativePath: refNative}); err != nil {
		t.Fatal(err)
	}
	want := probes(t, ref)

	live, native := v136Copy(t)
	dir := filepath.Dir(native)
	oldGen := filepath.Join(dir, live.Generation())
	oldSum, oldPointer := sha(t, oldGen), sha(t, filepath.Join(dir, "index.current"))
	var embedded atomic.Int64
	emb := countingEmbedder{n: &embedded}
	tmpl2 := &index.Indexer{Embedder: emb}
	index.ControlledGraphOrder(tmpl2)
	root := filepath.Join(dir, "memories")
	var built string
	rep, err := ingest.MigrateToFilesWith(native, func() error {
		var err error
		built, _, err = index.BuildFilesIndex(ctx, live, tmpl2, ingest.FileStore{Root: root}, index.Options{NativePath: native})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if built != "files.index-000001.db" {
		t.Errorf("built %q, want files.index-000001.db", built)
	}
	if embedded.Load() != 0 {
		t.Errorf("%d texts embedded for the build, want 0 (the vectors are kept)", embedded.Load())
	}
	if oldSum != sha(t, oldGen) || oldPointer != sha(t, filepath.Join(dir, "index.current")) {
		t.Error("the older hug's index generation or pointer changed")
	}
	live.Close()
	after, err := store.Open(live.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer after.Close()
	if after.Generation() != built {
		t.Fatalf("the migrated store reads %q, want %q", after.Generation(), built)
	}
	var units, sources int
	after.QueryRow(`SELECT count(*) FROM units`).Scan(&units)
	after.QueryRow(`SELECT count(*) FROM sources WHERE kind='native'`).Scan(&sources)
	if units == 0 || sources != rep.Count {
		t.Errorf("%d units, %d native sources, want units>0 and one source per memory file (%d)", units, sources, rep.Count)
	}
	var old int
	after.QueryRow(`SELECT count(*) FROM sources WHERE path LIKE '%memories.json'`).Scan(&old)
	if old != 0 {
		t.Errorf("%d source rows still name memories.json", old)
	}
	got := probes(t, after)
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("probe %d differs right after the switch:\n got: %s\nwant: %s", i+1, got[i], want[i])
		}
	}
	// A pass over the files finds nothing to change and embeds nothing.
	ix := &index.Indexer{DB: after, Embedder: emb}
	st, err := ix.Run(ctx, index.Options{FilesRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	if st.Added+st.Changed+st.Removed != 0 || embedded.Load() != 0 {
		t.Errorf("a pass after the switch: added %d changed %d removed %d, %d embedded; want all 0", st.Added, st.Changed, st.Removed, embedded.Load())
	}
}
