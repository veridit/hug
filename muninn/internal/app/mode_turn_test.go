package app_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/search"
)

func foundBy(t *testing.T, a *app.App, word, key string) bool {
	t.Helper()
	res, err := a.Searcher.Search(context.Background(), word, search.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.Unit.Key == key {
			return true
		}
	}
	return false
}

// crab review 12.1: the mode is guarded per write turn. A pass of many short
// write turns (one per new source) meets the export in the middle of
// IndexFiles: no turn after it may write a file source into the other index.
func TestPassOfManyTurnsMeetsTheExportInTheMiddleOfIndexFiles(t *testing.T) {
	ctx := context.Background()
	a, _ := migratedApp(t)
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	for i := 0; i < 60; i++ {
		id := fmt.Sprintf("mem_bulk_%03d", i)
		if err := fs.Write(ingest.NativeMemory{ID: id, Content: fmt.Sprintf("Synthetic bulk%03d quartz fact", i), Category: "fact", Scope: "global", Active: true, Strength: 1, Created: time.Now(), Updated: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	turns := 0
	index.PassHook = func(stage string) {
		if stage != "step" {
			return
		}
		turns++
		if turns == 3 { // inside IndexFiles, after its first write turns
			if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
				t.Error(err)
			}
		}
	}
	t.Cleanup(func() { index.PassHook = func(string) {} })
	o := a.IndexOptions()
	o.FilesWalk = true
	// One pass, as the process that opened the store as files runs it: it must
	// stop itself; a later pass of the new mode may not be what cleans up.
	if _, err := a.Indexer.Run(ctx, o); !errors.Is(err, index.ErrModeChanged) {
		t.Fatalf("pass across the export: %v", err)
	}
	if turns < 3 { // the third turn is the one the guard stopped
		t.Fatalf("the pass ran %d write turns: the export did not land in the middle of it", turns)
	}
	for _, p := range filesIndexPaths(t) {
		if strings.HasSuffix(p, "memories.json") {
			t.Fatalf("memories.json source in the files index: %s", p)
		}
	}
	if p := indexPathsOf(t, "index-*.db"); hasMD(p) {
		t.Fatalf("memory files in the index of memories.json: %d paths, e.g. %s", len(p), p[len(p)-1])
	}
	if _, err := a.Reindex(ctx); err != nil {
		t.Fatal(err)
	}
	if !foundBy(t, a, "bulk059", "mem_bulk_059") {
		t.Fatal("the open app does not find a memory of the pass after the switch")
	}
}

// The mirror: a pass over memories.json meets the migration in the middle.
func TestPassOfManyTurnsMeetsTheMigrationInTheMiddle(t *testing.T) {
	ctx := context.Background()
	a := legacyApp(t)
	var mems []ingest.NativeMemory
	for i := 0; i < 60; i++ {
		mems = append(mems, ingest.NativeMemory{ID: fmt.Sprintf("mem_bulk_%03d", i), Content: fmt.Sprintf("Synthetic bulk%03d quartz fact", i), Category: "fact", Scope: "global", Active: true, Strength: 1, Created: time.Now(), Updated: time.Now()})
	}
	if err := ingest.SaveNative(app.NativePath(), mems); err != nil {
		t.Fatal(err)
	}
	turns := 0
	index.PassHook = func(stage string) {
		if stage != "step" {
			return
		}
		turns++
		if turns == 2 {
			if _, err := ingest.MigrateToFiles(app.NativePath()); err != nil {
				t.Error(err)
			}
		}
	}
	t.Cleanup(func() { index.PassHook = func(string) {} })
	if _, err := a.Indexer.Run(ctx, a.IndexOptions()); !errors.Is(err, index.ErrModeChanged) {
		t.Fatalf("pass across the migration: %v", err)
	}
	if turns < 2 {
		t.Fatalf("the pass ran %d write turns", turns)
	}
	if p := indexPathsOf(t, "index-*.db"); hasMD(p) {
		t.Fatalf("memory files in the index of memories.json: %d paths, e.g. %s", len(p), p[len(p)-1])
	}
}

// The writes outside a pass (ApplyFiles after a remember) take a switch as
// "the next pass does it": the remember succeeds, nothing lands in the wrong
// index, and the next pass finds the memory.
func TestARememberMeetsTheExportBetweenItsFileAndItsIndexWrite(t *testing.T) {
	ctx := context.Background()
	a, cwd := migratedApp(t)
	b := a.Bound("", cwd)
	fired := false
	index.PassHook = func(stage string) {
		if stage == "step" && !fired {
			fired = true
			if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
				t.Error(err)
			}
		}
	}
	t.Cleanup(func() { index.PassHook = func(string) {} })
	u, _, err := b.Remember(ctx, a, "Synthetic zebrawrite marker between", "fact", "", nil)
	if err != nil {
		t.Fatalf("remember met the export: %v", err)
	}
	if !fired {
		t.Fatal("the hook never ran: the remember wrote no index step")
	}
	for _, p := range filesIndexPaths(t) {
		if strings.HasSuffix(p, "memories.json") {
			t.Fatalf("memories.json source in the files index: %s", p)
		}
	}
	if p := indexPathsOf(t, "index-*.db"); hasMD(p) {
		t.Fatalf("memory files in the index of memories.json: %d paths, e.g. %s", len(p), p[len(p)-1])
	}
	if _, err := a.Reindex(ctx); err != nil {
		t.Fatal(err)
	}
	if !foundBy(t, a, "zebrawrite", u.Key) {
		t.Fatal("the next pass does not find the memory")
	}
}

// crab review 12.2: when --export-json (and --migrate) say done, search knows
// every memory: from another process and from an App open all along.
func TestSearchKnowsEveryMemoryWhenTheExportIsDone(t *testing.T) {
	ctx := context.Background()
	a, cwd := migratedApp(t)
	u, _, err := a.Bound("", cwd).Remember(ctx, a, "Synthetic zebraexported marker written as files", "fact", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.ExportJSON(ctx); err != nil {
		t.Fatal(err)
	}
	if !foundBy(t, a, "zebraexported", u.Key) {
		t.Fatal("the App open all along does not find it")
	}
	other, err := app.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if !foundBy(t, other, "zebraexported", u.Key) {
		t.Fatal("another process does not find it")
	}
}

func TestSearchKnowsEveryMemoryWhenTheMigrationIsDone(t *testing.T) {
	ctx := context.Background()
	a := legacyApp(t)
	var mems []ingest.NativeMemory
	for _, n := range []string{"alpha", "beta", "gamma", "late"} {
		mems = append(mems, ingest.NativeMemory{ID: "mem_fx_" + n, Content: "Synthetic " + n + " quartz fact stays", Category: "fact", Scope: "global", Active: true, Strength: 1, Created: time.Now(), Updated: time.Now()})
	}
	if err := ingest.SaveNative(app.NativePath(), mems); err != nil { // written behind the index
		t.Fatal(err)
	}
	if _, err := a.MigrateToFiles(ctx); err != nil {
		t.Fatal(err)
	}
	if !foundBy(t, a, "late", "mem_fx_late") {
		t.Fatal("the App open all along does not find the memory moved last")
	}
	other, err := app.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if !foundBy(t, other, "late", "mem_fx_late") {
		t.Fatal("another process does not find it")
	}
}

// ApplyFiles, ApplyWritten and ApplyNative write outside a pass: after a
// switch they write nothing and report ErrModeChanged; the callers take it as
// "the next pass does it".
func TestApplyFilesAfterTheExportWritesNothingToTheOtherIndex(t *testing.T) {
	ctx := context.Background()
	a, _ := migratedApp(t)
	if _, err := ingest.ExportJSON(app.NativePath()); err != nil {
		t.Fatal(err)
	}
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(app.NativePath()), "memories")}
	// The file must differ from what the index holds, or the call has nothing
	// to write and nothing to refuse (bkeg94: a built files index keeps its
	// file stats, so an unchanged file is skipped).
	alpha, err := fs.Read("mem_fx_alpha")
	if err != nil {
		t.Fatal(err)
	}
	alpha.Content += " changed after the index was built"
	if err := fs.Write(alpha); err != nil {
		t.Fatal(err)
	}
	if err := a.Indexer.ApplyFiles(ctx, fs, []string{"mem_fx_alpha"}, nil); !errors.Is(err, index.ErrModeChanged) {
		t.Fatalf("ApplyFiles after the export: %v", err)
	}
	if p := indexPathsOf(t, "index-*.db"); hasMD(p) {
		t.Fatalf("memory files in the index of memories.json: %d paths, e.g. %s", len(p), p[len(p)-1])
	}
}

func TestApplyNativeAfterTheMigrationWritesNothingToTheOtherIndex(t *testing.T) {
	ctx := context.Background()
	a := legacyApp(t)
	if _, err := a.MigrateToFiles(context.Background()); err != nil {
		t.Fatal(err)
	}
	before := ingest.FileStat{}
	err := a.Indexer.ApplyNative(ctx, app.NativePath(), before, before, []ingest.NativeMemory{{ID: "mem_fx_alpha", Content: "Synthetic alpha quartz fact stays", Category: "fact", Scope: "global", Active: true, Strength: 1}})
	if !errors.Is(err, index.ErrModeChanged) {
		t.Fatalf("ApplyNative after the migration: %v", err)
	}
	for _, p := range filesIndexPaths(t) {
		if strings.HasSuffix(p, "memories.json") {
			t.Fatalf("memories.json source in the files index: %s", p)
		}
	}
}
