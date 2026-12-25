package recall_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/recall"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/testutil"
)

// bkeg94: a recall pass no longer stats every memory file, so a file removed
// by hand stays in the index until the next walk. Recall stats the files of
// the few memories it is about to show and leaves out one that is gone.
func TestRecallLeavesOutAMemoryWhoseFileIsGone(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	fs := ingest.FileStore{Root: filepath.Join(dir, "memories")}
	now := time.Now().UTC()
	for _, m := range []ingest.NativeMemory{
		{ID: "mem_0000000000000001", Content: "Synthetic kiwi rule: kept on disk.", Category: "fact", Scope: "global", Active: true, Created: now, Updated: now},
		{ID: "mem_0000000000000002", Content: "Synthetic kiwi rule: removed by hand.", Category: "fact", Scope: "global", Active: true, Created: now, Updated: now},
	} {
		if err := fs.Write(m); err != nil {
			t.Fatal(err)
		}
	}
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{}}
	if _, err := ix.Run(ctx, index.Options{FilesRoot: fs.Root}); err != nil {
		t.Fatal(err)
	}
	before, err := engine(db, failing{}).Recall(ctx, recall.Request{Message: "kiwi rule"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(before.Block, "kept on disk") || !strings.Contains(before.Block, "removed by hand") {
		t.Fatalf("both memories must be recalled first: the test changes nothing otherwise: %q", before.Block)
	}
	p, err := fs.Path("mem_0000000000000002")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	after, err := engine(db, failing{}).Recall(ctx, recall.Request{Message: "kiwi rule"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(after.Block, "removed by hand") {
		t.Errorf("a memory whose file is gone was recalled: %q", after.Block)
	}
	if !strings.Contains(after.Block, "kept on disk") {
		t.Errorf("the other memory was lost too: %q", after.Block)
	}
}
