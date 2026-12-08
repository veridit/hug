// Package indextest holds the index's from-scratch checks, shared by the
// index package's tests and the neighbour churn tests in
// muninn/internal/index/neighbors (gwgncy: those run in a package of their
// own, so each package keeps well inside go test's 10 minutes under -race).
// Test code only: nothing outside tests imports it.
package indextest

import (
	"fmt"
	"math"
	"sort"
	"testing"

	"github.com/veridit/hug/muninn/internal/embed"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/store"
)

// BruteNeighbors recomputes every active unit's top-K neighbour sims from scratch.
func BruteNeighbors(t testing.TB, db *store.DB) map[int64][]float32 {
	t.Helper()
	rows, err := db.Query(`SELECT u.id, e.qvec FROM units u JOIN embeddings e
	  ON e.content_hash=u.content_hash AND e.pipeline_hash=(SELECT value FROM index_meta WHERE key='pipeline_hash')
	  WHERE u.active=1`)
	if err != nil {
		t.Fatal(err)
	}
	type v struct {
		id int64
		q  []byte
	}
	var vs []v
	for rows.Next() {
		var x v
		rows.Scan(&x.id, &x.q)
		vs = append(vs, x)
	}
	rows.Close()
	out := map[int64][]float32{}
	for _, a := range vs {
		var sims []float32
		for _, b := range vs {
			if a.id != b.id {
				sims = append(sims, embed.DotQ(a.q, b.q))
			}
		}
		sort.Slice(sims, func(i, j int) bool { return sims[i] > sims[j] })
		if len(sims) > index.NeighborK {
			sims = sims[:index.NeighborK]
		}
		out[a.id] = sims
	}
	return out
}

// StoredNeighbors is each unit's stored neighbour sims, sorted, and its edges.
func StoredNeighbors(t testing.TB, db *store.DB) (map[int64][]float32, map[int64]map[int64]float32) {
	t.Helper()
	rows, err := db.Query(`SELECT unit_id, nbr_id, sim FROM neighbors`)
	if err != nil {
		t.Fatal(err)
	}
	sims := map[int64][]float32{}
	edges := map[int64]map[int64]float32{}
	for rows.Next() {
		var u, n int64
		var s float64
		rows.Scan(&u, &n, &s)
		sims[u] = append(sims[u], float32(s))
		if edges[u] == nil {
			edges[u] = map[int64]float32{}
		}
		edges[u][n] = float32(s)
	}
	rows.Close()
	for u := range sims {
		sort.Slice(sims[u], func(i, j int) bool { return sims[u][i] > sims[u][j] })
	}
	return sims, edges
}

// CheckNeighbors asserts the incrementally maintained graph equals a
// from-scratch recomputation: same top-K similarity multiset per unit, every
// stored edge points at an active unit, and every stored sim is current.
func CheckNeighbors(t testing.TB, db *store.DB, round int) {
	t.Helper()
	want := BruteNeighbors(t, db)
	got, edges := StoredNeighbors(t, db)
	active := map[int64]bool{}
	for id := range want {
		active[id] = true
	}
	for u := range got {
		if !active[u] {
			t.Fatalf("round %d: stale list for inactive/removed unit %d", round, u)
		}
	}
	var qv = map[int64][]byte{}
	rows, _ := db.Query(`SELECT u.id, e.qvec FROM units u JOIN embeddings e ON e.content_hash=u.content_hash`)
	for rows.Next() {
		var id int64
		var q []byte
		rows.Scan(&id, &q)
		qv[id] = q
	}
	rows.Close()
	for u, ns := range edges {
		for n, s := range ns {
			if !active[n] {
				t.Fatalf("round %d: unit %d keeps neighbour %d which is not active", round, u, n)
			}
			if cur := embed.DotQ(qv[u], qv[n]); math.Abs(float64(cur-s)) > 1e-4 {
				t.Fatalf("round %d: stale sim %d->%d stored %.4f current %.4f", round, u, n, s, cur)
			}
		}
	}
	for u, w := range want {
		g := got[u]
		if len(g) != len(w) {
			t.Fatalf("round %d: unit %d has %d neighbours, want %d\n got %v\nwant %v\nedges %v", round, u, len(g), len(w), g, w, edges[u])
		}
		for i := range w {
			if math.Abs(float64(g[i]-w[i])) > 1e-4 {
				t.Fatalf("round %d: unit %d neighbour %d sim %.4f, want %.4f\n got %v\nwant %v", round, u, i, g[i], w[i], g, w)
			}
		}
	}
}

// CheckUnitCommunities asserts the incrementally maintained per-unit community
// counts equal a from-scratch recomputation.
func CheckUnitCommunities(t testing.TB, db *store.DB, round int) {
	t.Helper()
	dump := func(q string) string {
		rows, err := db.Query(q)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var s string
		for rows.Next() {
			var c, u, n int64
			rows.Scan(&c, &u, &n)
			s += fmt.Sprintf("%d/%d=%d ", c, u, n)
		}
		return s
	}
	want := dump(`SELECT c.community_id, uc.unit_id, COUNT(*) FROM unit_concepts uc
	  JOIN communities c ON c.concept_id=uc.concept_id GROUP BY 1, 2 ORDER BY 1, 2`)
	got := dump(`SELECT community_id, unit_id, n FROM unit_communities ORDER BY 1, 2`)
	if got != want {
		t.Fatalf("round %d: unit_communities drifted\n got %s\nwant %s", round, got, want)
	}
}
