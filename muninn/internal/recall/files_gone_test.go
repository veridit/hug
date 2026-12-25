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

// The recall before a tool call shows memories too: a gone file is left out
// there as well, before the hit counts toward the limit.
func TestToolRecallLeavesOutAMemoryWhoseFileIsGone(t *testing.T) {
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
		{ID: "mem_0000000000000001", Content: "Edits to huginn/internal/task/questions.go go through hatchling only.", Category: "fact", Type: "rule", Scope: "global", Active: true, Created: now, Updated: now},
		{ID: "mem_0000000000000002", Content: "huginn/internal/task/questions.go is removed by hand.", Category: "fact", Type: "rule", Scope: "global", Active: true, Created: now, Updated: now},
	} {
		if err := fs.Write(m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := (&index.Indexer{DB: db}).Run(ctx, index.Options{FilesRoot: fs.Root}); err != nil {
		t.Fatal(err)
	}
	e := &recall.Engine{DB: db}
	call := func(session string) recall.Response {
		t.Helper()
		r, err := e.ToolRecall(ctx, recall.ToolRequest{Session: session, Tool: "edit", Touched: []string{"/w/hug/huginn/internal/task/questions.go"},
			Root: "/w/hug", Home: "/w", Scopes: []string{"global"}})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := call("s1"); len(r.Hits) != 2 {
		t.Fatalf("both memories must be shown first: the test changes nothing otherwise: %+v", r.Hits)
	}
	p, err := fs.Path("mem_0000000000000002")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	r := call("s2")
	if len(r.Hits) != 1 || strings.Contains(r.Block, "removed by hand") {
		t.Errorf("a memory whose file is gone was shown before a tool call: %+v", r.Hits)
	}
}
