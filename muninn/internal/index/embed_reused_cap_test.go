package index_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/testutil"
)

// bkeg94: the hook (MaxEmbed > 0) never shows how many vectors were reused, so
// it must not pay a COUNT(DISTINCT) over every unit to compute it; `hug mem
// index` (no cap) still reports it.
func TestACappedPassDoesNotCountReusedVectors(t *testing.T) {
	dir := t.TempDir()
	native := filepath.Join(dir, "native.json")
	now := time.Now().UTC()
	var mems []ingest.NativeMemory
	for i := 0; i < 50; i++ {
		mems = append(mems, ingest.NativeMemory{ID: fmt.Sprintf("m%03d", i), Content: fmt.Sprintf("note %d about topic%d", i, i%7), Active: true, Scope: "global", Created: now, Updated: now})
	}
	ingest.SaveNative(native, mems)
	db, _ := store.Open(filepath.Join(dir, "m.db"))
	defer db.Close()
	ctx := context.Background()
	o := index.Options{NativePath: native}
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Name: "model-a"}}
	if _, err := ix.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	mems = append(mems, ingest.NativeMemory{ID: "late", Content: "a late note", Active: true, Scope: "global", Created: now, Updated: now})
	ingest.SaveNative(native, mems)
	ix.MaxEmbed = 8
	st, err := ix.Run(ctx, o)
	if err != nil {
		t.Fatal(err)
	}
	if st.Embedded != 1 || st.EmbedReused != 0 {
		t.Fatalf("capped pass: embedded=%d reused=%d, want 1 and 0 (not counted under a cap)", st.Embedded, st.EmbedReused)
	}
	mems = append(mems, ingest.NativeMemory{ID: "later", Content: "a later note", Active: true, Scope: "global", Created: now, Updated: now})
	ingest.SaveNative(native, mems)
	ix.MaxEmbed = 0
	st, err = ix.Run(ctx, o)
	if err != nil {
		t.Fatal(err)
	}
	if st.Embedded != 1 || st.EmbedReused != 51 {
		t.Fatalf("uncapped pass: embedded=%d reused=%d, want 1 and 51", st.Embedded, st.EmbedReused)
	}
}
