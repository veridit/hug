package index_test

import (
	"context"
	"testing"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// fr2205 C5: the dream pass finds a memory tied to a branch (no condition)
// by the index, so units carry branch and repo.

func branchOf(t *testing.T, db *store.DB, key string) (string, string) {
	t.Helper()
	var b, r string
	if err := db.QueryRow(`SELECT branch, repo FROM units WHERE key=?`, key).Scan(&b, &r); err != nil {
		t.Fatalf("units.branch, units.repo of %s: %v", key, err)
	}
	return b, r
}

func TestUnitsCarryBranchAndRepoOfAFile(t *testing.T) {
	ctx := context.Background()
	db, native, _, fs, ix := filesFixture(t)
	m, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: "synthetic branch-only note", Category: "fact", Scope: "global", Branch: "topic-x", Repo: "/tmp/synthetic-repo"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ix.ApplyFiles(ctx, fs, []string{m.ID}, nil); err != nil {
		t.Fatal(err)
	}
	if b, r := branchOf(t, db, m.ID); b != "topic-x" || r != "/tmp/synthetic-repo" {
		t.Errorf("unit branch %q repo %q, want topic-x and /tmp/synthetic-repo", b, r)
	}
}

// An index that exists before the columns do gets them filled for the
// memories it already holds, not only for new writes.
func TestColumnsAddedToAnExistingIndexAreFilledForOldMemories(t *testing.T) {
	ctx := context.Background()
	db, native, _, fs, ix := filesFixture(t)
	m, _, _, err := ingest.RememberWritten(native, ingest.Remembering{Content: "synthetic old branch-only note", Category: "fact", Scope: "global", Branch: "topic-y", Repo: "/tmp/synthetic-repo"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ix.ApplyFiles(ctx, fs, []string{m.ID}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Run(ctx, index.Options{NativePath: native, FilesRoot: fs.Root}); err != nil { // records the journal position
		t.Fatal(err)
	}
	// What an index of the version before the columns looks like.
	for _, q := range []string{`ALTER TABLE units DROP COLUMN branch`, `ALTER TABLE units DROP COLUMN repo`,
		`DELETE FROM index_meta WHERE key='units_branch'`, `UPDATE units SET ident='before-the-columns'`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	path := db.Path
	db.Close()
	db2, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	ix2 := &index.Indexer{DB: db2, Embedder: bowEmbedder{}}
	if _, err := ix2.Run(ctx, index.Options{NativePath: native, FilesRoot: fs.Root}); err != nil {
		t.Fatal(err)
	}
	if b, r := branchOf(t, db2, m.ID); b != "topic-y" || r != "/tmp/synthetic-repo" {
		t.Errorf("after the columns were added: branch %q repo %q, want topic-y and /tmp/synthetic-repo", b, r)
	}
}
