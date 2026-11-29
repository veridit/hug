package index_test

import (
	"context"
	"fmt"
	"math/rand"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/testutil"
)

// t0qap9, crab ruling 1: a hug from before t0qap9 (0.7.108 MCP servers
// that cannot reload) writes the concept graph and the neighbour lists
// itself, in one transaction, while a current pass computes them with no
// lock. The current pass must not overwrite that with what it computed
// from the store as it was before: the store's write generation
// (index_gen, kept by triggers) tells it, and it computes again.
//
// The old hug here is a second Indexer on its own connection running the
// one-transaction update an old pass made (UpdateNeighbors and a graph
// save inside BEGIN IMMEDIATE, ApplyNative-style), committed inside the
// current pass's compute window. Afterwards both indexes equal one built
// from the same file in one go.
func TestPassRedoesSaveAfterOldHugWrite(t *testing.T) {
	for _, stage := range []string{"neighbors", "communities"} {
		t.Run(stage, func(t *testing.T) { oldHugWritesDuring(t, stage) })
	}
}

func oldHugWritesDuring(t *testing.T, stage string) {
	ctx := context.Background()
	dir := t.TempDir()
	native := filepath.Join(dir, "native.json")
	r := rand.New(rand.NewSource(17))
	now := time.Now().UTC()
	var mems []ingest.NativeMemory
	for i := 0; i < 40; i++ {
		mems = append(mems, ingest.NativeMemory{ID: fmt.Sprintf("mem_%03d", i), Content: synthetic(r, i), Active: true, Scope: "global", Created: now, Updated: now})
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	fake := &testutil.FakeEmbedder{Dim: 64}
	open := func(name string) (*store.DB, *index.Indexer) {
		db, err := store.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		ix := &index.Indexer{DB: db, Embedder: fake}
		index.ControlledGraphOrder(ix)
		return db, ix
	}
	tdb, tix := open("t.db")
	if _, err := tix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	// The old hug: its own connection to the same store.
	odb, err := store.Open(filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer odb.Close()
	oix := &index.Indexer{DB: odb, Embedder: fake}
	index.ControlledGraphOrder(oix)

	// The file changes: some text edited, so the pass has neighbour and
	// graph work.
	for _, i := range []int{3, 11, 25} {
		mems[i].Content = synthetic(r, 300+i)
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	// While the pass computes, the old hug forgets mem_007 its way: the
	// unit, its concepts, the graph and the neighbour lists in one
	// transaction, as v0.7.108's ApplyNative did.
	fired := false
	index.AfterCompute(func(s string) {
		if s != stage || fired {
			return
		}
		fired = true
		f, err := ingest.ForgetManyChanged(native, []string{"mem_007"})
		if err != nil {
			t.Error(err)
			return
		}
		if err := index.OldStyleApply(oix, native, f.Before, f.After, f.Changed); err != nil {
			t.Errorf("old-style write: %v", err)
		}
	})
	defer index.AfterCompute(nil)
	before := tix.Redos
	if _, err := tix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	if !fired {
		t.Fatalf("the %s stage never computed", stage)
	}
	if tix.Redos == before {
		t.Fatalf("the pass saved %s over the old hug's write without computing again (Redos %d)", stage, tix.Redos)
	}
	t.Logf("OLDHUG %s: the pass computed again %d time(s) after the old hug's write", stage, tix.Redos-before)
	// One more pass picks up what the old hug's write left (its forget is
	// in the file), then the store equals one built in one go.
	if _, err := tix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	checkNeighbors(t, tdb, 0)
	pdb, pix := open("p.db")
	if _, err := pix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`SELECT u.key || ' ' || u.active || ' ' || u.ident FROM units u ORDER BY u.key`,
		`SELECT u.key || ' ' || v.key || ' ' || printf('%.5f', n.sim) FROM neighbors n JOIN units u ON u.id=n.unit_id JOIN units v ON v.id=n.nbr_id ORDER BY 1`,
	} {
		if ga, gb := dumpRows(t, tdb, q), dumpRows(t, pdb, q); ga != gb {
			t.Fatalf("%s differ\nafter the old hug:\n%s\none pass:\n%s", q, diffLines(ga, gb), diffLines(gb, ga))
		}
	}
	if ga, gb := termGraph(t, tdb), termGraph(t, pdb); ga != gb {
		t.Fatalf("concept graphs differ\nafter the old hug:\n%s\none pass:\n%s", diffLines(ga, gb), diffLines(gb, ga))
	}
}
