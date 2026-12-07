package index_test

import (
	"testing"

	"github.com/veridit/hug/muninn/internal/index/indextest"
	"github.com/veridit/hug/muninn/internal/store"
)

// The from-scratch checks live in indextest, shared with the neighbour
// churn tests (muninn/internal/index/neighbors, gwgncy).

func checkNeighbors(t *testing.T, db *store.DB, round int) { indextest.CheckNeighbors(t, db, round) }

func checkUnitCommunities(t *testing.T, db *store.DB, round int) {
	indextest.CheckUnitCommunities(t, db, round)
}
