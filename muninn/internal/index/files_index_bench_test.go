package index_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// HUG_BENCH=1: the time and the disk of the files index on 22,064
// synthetic memories (fr2205). Not a test of behaviour.
func TestFilesIndexBenchBuild(t *testing.T) {
	if os.Getenv("HUG_BENCH") == "" {
		t.Skip("HUG_BENCH=1 runs it")
	}
	ctx := context.Background()
	dir := t.TempDir()
	native := filepath.Join(dir, "memories.json")
	var mems []ingest.NativeMemory
	now := time.Now().UTC()
	for i := 0; i < 22064; i++ {
		mems = append(mems, ingest.NativeMemory{ID: fmt.Sprintf("mem_%016x", i), Active: true, Scope: "bench", Category: "fact",
			Content: fmt.Sprintf("synthetic memory %d about topic%d and subject%d with some words w%d w%d", i, i%97, i%331, i%1013, i%517),
			Created: now, Updated: now})
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	live, err := store.Open(filepath.Join(dir, "muninn.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	ix := &index.Indexer{DB: live, Embedder: bowEmbedder{}}
	t0 := time.Now()
	if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	t.Logf("live index of %d memories: %v", len(mems), time.Since(t0).Round(time.Millisecond))
	tmpl := &index.Indexer{Embedder: bowEmbedder{}}
	var build time.Duration
	rep, err := ingest.MigrateToFilesWith(native, func() error {
		t1 := time.Now()
		_, _, err := index.BuildFilesIndex(ctx, live, tmpl, ingest.FileStore{Root: filepath.Join(dir, "memories")}, index.Options{NativePath: native})
		build = time.Since(t1)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	size := func(p string) int64 { fi, _ := os.Stat(p); return fi.Size() }
	t.Logf("BuildFilesIndex %v; lock held %v; files.index-000001.db %d MB; live %s %d MB", build.Round(time.Millisecond), rep.LockHeld,
		size(filepath.Join(dir, "files.index-000001.db"))>>20, live.Generation(), size(filepath.Join(dir, live.Generation()))>>20)
}
