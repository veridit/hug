package index_test

import (
	"testing"

	"github.com/veridit/hug/muninn/internal/index"
)

// kavntb: building the index again from the same memories, in production
// order (no injected visit order), gives the same concept communities and the
// same search answers. v0.7.136 walked Go map order in the Louvain
// local-moving phase, so each run found another partition (piglet, 1qe1xk).
func TestIndexTwiceSameCommunities(t *testing.T) {
	dir := t.TempDir()
	const communitiesByTerm = `SELECT c.term || ' ' || k.term FROM communities m JOIN concepts c ON c.id=m.concept_id JOIN concepts k ON k.id=m.community_id ORDER BY 1`
	var wantUC, wantCo, wantSearch string
	for run := 0; run < 3; run++ {
		_, db, _ := graphFixture(t, dir, "run"+string(rune('a'+run))+".db", 80)
		uc := dump(t, db, unitCommunitiesBySID)
		co := dump(t, db, communitiesByTerm)
		se := searchDump(t, db)
		if uc == "" || co == "" {
			t.Fatalf("run %d: empty unit_communities or communities: the test compares nothing", run)
		}
		if run == 0 {
			wantUC, wantCo, wantSearch = uc, co, se
			continue
		}
		if uc != wantUC {
			t.Errorf("run %d: unit_communities differ from run 0 (%d vs %d bytes):\n%s", run, len(uc), len(wantUC), diffLines(uc, wantUC))
		}
		if co != wantCo {
			t.Errorf("run %d: communities differ from run 0", run)
		}
		if se != wantSearch {
			t.Errorf("run %d: search answers differ from run 0:\n%s", run, diffLines(se, wantSearch))
		}
	}
}

// kavntb check 3: the default visit order is ascending id. Mutant: visitKeys
// returns map order again (the sort removed): 200 keys are in ascending order
// by chance with probability 1/200!.
func TestDefaultVisitOrderIsAscending(t *testing.T) {
	var ids []int
	for i := 0; i < 200; i++ {
		ids = append(ids, i*7+3)
	}
	got := index.DefaultVisitKeys(ids)
	if len(got) != len(ids) {
		t.Fatalf("visitKeys returned %d keys, want %d", len(got), len(ids))
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] >= got[i] {
			t.Fatalf("default visit order is not ascending at %d: %d then %d (map order)", i, got[i-1], got[i])
		}
	}
}
