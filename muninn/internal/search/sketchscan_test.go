package search_test

import (
	"context"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/embed"
	"github.com/veridit/hug/muninn/internal/search"
	"github.com/veridit/hug/muninn/internal/store"
)

// bkeg94-search: the sketch scan joined units to sketches with one key lookup
// per unit (113-137 ms on 30,000 units). The candidates it yields, and their
// order (which decides ties at the cut-off), must not change.

const scanPipeline = "pipe-test"

// tiedStore holds n active units in two scopes and two kinds, a few inactive,
// some sharing a content hash with another unit, and sketches of only four
// distinct patterns, so almost every distance is tied with many others.
func tiedStore(t *testing.T, n int) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	src, _, _, err := db.Source("native", "/synthetic/m.json")
	if err != nil {
		t.Fatal(err)
	}
	patterns := [][]byte{make([]byte, 12), []byte("aaaaaaaaaaaa"), []byte("abababababab"), []byte("\xff\x00\xff\x00\xff\x00\xff\x00\xff\x00\xff\x00")}
	for i := 0; i < n; i++ {
		hash := fmt.Sprintf("h%05d", i)
		if i%10 == 9 {
			hash = fmt.Sprintf("h%05d", i-5) // shares the content of an earlier unit
		}
		scope, kind := "global", "memory"
		if i%3 == 0 {
			scope = "project:a"
		}
		if i%7 == 0 {
			kind = "section"
		}
		if _, err := db.UpsertUnit(store.Unit{SID: fmt.Sprintf("s%05d", i), Origin: fmt.Sprintf("o%05d", i), SourceID: src, Key: fmt.Sprintf("k%05d", i), ContentHash: hash,
			Kind: kind, Body: "synthetic " + hash, Scope: scope, Active: i%11 != 0, Updated: time.Unix(1e9+int64(i), 0)}); err != nil {
			t.Fatal(err)
		}
		if i%10 != 9 && i%13 != 0 { // some units have no sketch at all
			sk := patterns[i%len(patterns)]
			if err := db.PutEmbedding(hash, scanPipeline, 96, []byte{0}, []byte{0}, sk); err != nil {
				t.Fatal(err)
			}
		}
	}
	return db
}

// oldScan is the scan as it was: one join, a lookup in sketches per unit.
func oldScan(t *testing.T, db *store.DB, qs []byte, o search.Options) [][2]int64 {
	t.Helper()
	where, args := search.ScopeSQL("u.scope", o.Scopes)
	if o.ScopeFor != nil {
		where, args = "1", nil
	}
	rows, err := db.Query(`SELECT u.id, u.source_id, u.scope, u.kind, s.sketch FROM units u JOIN sketches s
	  ON s.content_hash=u.content_hash AND s.pipeline_hash=? WHERE u.active=1 AND (`+where+`)`, append([]any{scanPipeline}, args...)...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out [][2]int64
	for rows.Next() {
		var id, sid int64
		var scope, kind string
		var sk []byte
		if err := rows.Scan(&id, &sid, &scope, &kind, &sk); err != nil {
			t.Fatal(err)
		}
		if o.ScopeFor != nil {
			var ok bool
			if scope, ok = o.ScopeFor(store.Unit{ID: id, SourceID: sid, Scope: scope}); !ok {
				continue
			}
		}
		if !search.Allowed(scope, o.Scopes) || !search.Allowed(kind, o.Kinds) {
			continue
		}
		out = append(out, [2]int64{id, int64(embed.Hamming(qs, sk))})
	}
	return out
}

func TestTheSketchScanYieldsTheSameCandidatesInTheSameOrder(t *testing.T) {
	db := tiedStore(t, 5000)
	s := &search.Searcher{DB: db}
	qs := []byte("abababababaa")
	cases := map[string]search.Options{
		"unrestricted": {},
		"global":       {Scopes: []string{"global"}},
		"project":      {Scopes: []string{"global", "project:a"}},
		"kinds":        {Scopes: []string{"global", "project:a"}, Kinds: []string{"memory"}},
		"scopefor": {Scopes: []string{"global", "project:a"}, ScopeFor: func(u store.Unit) (string, bool) {
			return u.Scope, u.ID%5 != 0
		}},
	}
	for name, o := range cases {
		want := oldScan(t, db, qs, o)
		got, err := search.SketchDistances(s, context.Background(), scanPipeline, qs, o)
		if err != nil {
			t.Fatal(name, err)
		}
		if len(want) < 1000 {
			t.Fatalf("%s: only %d candidates, the test checks little", name, len(want))
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the candidates or their order changed: %d now, %d before", name, len(got), len(want))
		}
	}
}

// The scan must not join per unit, and it must read units and sketches in one
// read transaction: a write between two reads must not pair a unit with the
// sketches of another moment.
func TestTheSketchScanIsTwoReadsInOneTransaction(t *testing.T) {
	db := tiedStore(t, 200)
	s := &search.Searcher{DB: db}
	var mu sync.Mutex
	var stmts []string
	store.StmtTrace = func(q string) { mu.Lock(); stmts = append(stmts, strings.Join(strings.Fields(q), " ")); mu.Unlock() }
	t.Cleanup(func() { store.StmtTrace = nil })
	if _, err := search.SketchDistances(s, context.Background(), scanPipeline, []byte("abababababab"), search.Options{}); err != nil {
		t.Fatal(err)
	}
	store.StmtTrace = nil
	var begin, units, sketches, end = -1, -1, -1, -1
	for i, q := range stmts {
		switch {
		case q == "BEGIN":
			begin = i
		case strings.Contains(q, "FROM units") && strings.Contains(q, "JOIN sketches"):
			t.Errorf("the scan joins units to sketches (one key lookup per unit): %s", q)
		case strings.HasPrefix(q, "SELECT") && strings.Contains(q, "FROM units"):
			units = i
		case strings.HasPrefix(q, "SELECT") && strings.Contains(q, "FROM sketches"):
			sketches = i
		case q == "ROLLBACK" || q == "COMMIT":
			end = i
		}
	}
	if !(begin >= 0 && begin < units && begin < sketches && units < end && sketches < end) {
		t.Errorf("units and sketches are not read between BEGIN and the end of one transaction: begin=%d units=%d sketches=%d end=%d\n%s", begin, units, sketches, end, strings.Join(stmts, "\n"))
	}
}
