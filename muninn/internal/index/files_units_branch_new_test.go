package index_test

import (
	"context"
	"testing"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/store"
)

// bkeg94: an index that today's hug builds for memory files is not an index
// "from before units had branch and repo". The schema step for those
// (units_branch) forgets every file's stat and the journal position, so the
// first recall after `hug mem store --migrate` read all 30,000 files (13-18 s
// in a hook). A build sets the marker; a real old index still gets the step
// (TestColumnsAddedToAnExistingIndexAreFilledForOldMemories).

// assertNothingForgotten opens the store again (the schema steps run at open)
// and says what the step would have changed.
func assertNothingForgotten(t *testing.T, path string) {
	t.Helper()
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if got := db.GetMeta("units_branch"); got != "1" {
		t.Errorf("index_meta units_branch = %q, want 1: a built index is marked as current", got)
	}
	if got := db.GetMeta("files_journal_gen"); got == "" {
		t.Errorf("files_journal_gen was deleted by the schema step: the first pass walks every memory file")
	}
	var n, forgotten int
	db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(mtime_ns=-1), 0) FROM sources WHERE kind='native'`).Scan(&n, &forgotten)
	if n == 0 {
		t.Fatalf("the files index has no sources: the test checks nothing")
	}
	if forgotten != 0 {
		t.Errorf("%d of %d file sources have their stat forgotten: the first pass reads every file again", forgotten, n)
	}
}

func TestAFilesIndexBuiltByMigrateIsNotTakenForAnOldOne(t *testing.T) {
	db, _, _, _, _ := filesFixture(t) // migrate: BuildFilesIndex
	assertNothingForgotten(t, db.Path)
}

func TestAFilesIndexRebuiltIsNotTakenForAnOldOne(t *testing.T) {
	db, native, root, _, _ := filesFixture(t)
	tmpl := &index.Indexer{Embedder: bowEmbedder{}}
	index.ControlledGraphOrder(tmpl)
	if _, _, err := index.Rebuild(context.Background(), db, tmpl, index.Options{NativePath: native, FilesRoot: root}); err != nil {
		t.Fatal(err)
	}
	assertNothingForgotten(t, db.Path)
}
