// Package neighbors holds the index's neighbour-list churn tests, apart
// from the index package's own (gwgncy): 22 seeded runs of 25 rounds each,
// about 150 s under -race on CI ubuntu, against go test's 10 minutes per
// package. They use the index's public API and indextest's checks.
package neighbors

import (
	"context"
	"fmt"
	"math/rand"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/index/indextest"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/testutil"
)

var (
	synthetic            = testutil.Synthetic
	checkNeighbors       = indextest.CheckNeighbors
	checkUnitCommunities = indextest.CheckUnitCommunities
	storedNeighbors      = indextest.StoredNeighbors
)

// The seeds share nothing (each its own store, files and Indexer; no
// package hook or budget is set), so they run in parallel (gwgncy).
func TestNeighborsMatchBruteForceUnderChurn(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 8; seed++ {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) { t.Parallel(); neighborChurn(t, seed, 0) })
	}
}

// Hooks index with a small MaxEmbed, so a unit can be re-offered to a list
// that already holds it. 2026-11-06 this produced duplicate (unit,nbr) rows
// and a UNIQUE failure that broke recall on the live DB.
func TestNeighborsPartialPassesNoDuplicateEdges(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 8; seed++ {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) { t.Parallel(); neighborChurn(t, seed, 1+int(seed)%3) })
	}
}

func neighborChurn(t *testing.T, seed int64, maxEmbed int) { neighborChurnN(t, seed, maxEmbed, 40, 25) }

func neighborChurnN(t *testing.T, seed int64, maxEmbed, size, rounds int) {
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	native := filepath.Join(dir, "native.json")
	r := rand.New(rand.NewSource(seed))
	now := time.Now().UTC()
	var mems []ingest.NativeMemory
	for i := 0; i < size; i++ {
		mems = append(mems, ingest.NativeMemory{ID: fmt.Sprintf("mem_%03d", i), Content: synthetic(r, i), Active: true, Scope: "global", Created: now, Updated: now})
	}
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	ctx := context.Background()
	save := func() {
		time.Sleep(5 * time.Millisecond) // distinct mtime
		if err := ingest.SaveNative(native, mems); err != nil {
			t.Fatal(err)
		}
	}
	save()
	if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	checkNeighbors(t, db, 0)
	next := len(mems)
	for round := 1; round <= rounds; round++ {
		for k := 0; k < 1+r.Intn(4); k++ {
			switch op := r.Intn(4); {
			case op == 0 && len(mems) > size/2: // remove
				i := r.Intn(len(mems))
				mems = append(mems[:i], mems[i+1:]...)
			case op == 1: // change text
				i := r.Intn(len(mems))
				mems[i].Content = synthetic(r, 1000+round*10+k)
			case op == 2: // forget / revive
				i := r.Intn(len(mems))
				mems[i].Active = !mems[i].Active
			default: // add
				mems = append(mems, ingest.NativeMemory{ID: fmt.Sprintf("mem_%03d", next), Content: synthetic(r, next), Active: true, Scope: "global", Created: now, Updated: now})
				next++
			}
		}
		save()
		if maxEmbed > 0 {
			// Several capped passes, as consecutive hook runs would do.
			ix.MaxEmbed = maxEmbed
			for p := 0; p < 1+r.Intn(3); p++ {
				if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
					t.Fatalf("round %d partial pass %d: %v", round, p, err)
				}
				var dups int
				if err := db.QueryRow(`SELECT count(*) FROM (SELECT unit_id, nbr_id FROM neighbors GROUP BY 1,2 HAVING count(*) > 1)`).Scan(&dups); err != nil || dups != 0 {
					t.Fatalf("round %d partial pass %d: %d duplicate edges (%v)", round, p, dups, err)
				}
			}
			// Completing the remaining vectors must converge exactly, not merely
			// avoid duplicate-edge crashes during capped observer passes.
			ix.MaxEmbed = 0
		}
		if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
			t.Fatal(err)
		}
		checkNeighbors(t, db, round)
		checkUnitCommunities(t, db, round)
	}
}

// tzchep: lists that are full (a store far larger than K), under the same
// churn and capped passes: the 40-memory runs hold every list at 40% of the
// store, so a missed closer neighbour hides there. 60 memories and 3 rounds
// of seed 1 (capped at 1 embedding per pass) are already red at 5b8b4575b
// ('round 1: unit 33 neighbour 9 sim 0.4103, want 0.4151'); on CI under -race the
// 250-memory, 25-round form took 90 s a seed.
func TestNeighborsFullListsMatchBruteForceUnderChurn(t *testing.T) {
	t.Parallel()
	neighborChurnN(t, 1, 1, 60, 3)
}
