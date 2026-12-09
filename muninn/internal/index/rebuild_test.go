package index_test

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/index/indextest"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/search"
	"github.com/veridit/hug/muninn/internal/shortid"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/tidy"
)

// v136 is the synthetic store v0.7.136 built (run/testdata/v136).
var v136 = filepath.Join("..", "..", "run", "testdata", "v136")

// bowEmbedder is run/indexdb_test.go's fake Ollama in process: the model
// name the v136 vectors were stored under, so they are reused, and a
// bag-of-words vector for each query.
type bowEmbedder struct{}

func (bowEmbedder) Model() string { return "fake-bow" }
func (bowEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i, text := range texts {
		v := make([]float32, 64)
		for _, w := range strings.Fields(strings.ToLower(text)) {
			h := fnv.New32a()
			h.Write([]byte(strings.Trim(w, ".,;:!?\"'()")))
			v[h.Sum32()%64]++
		}
		v[0] += 0.01
		out[i] = v
	}
	return out, nil
}

// v136Copy puts the v136 store in a new folder and opens it there (the
// open moves its index to index-000001.db). It returns the store and its
// native file.
func v136Copy(t *testing.T) (*store.DB, string) {
	t.Helper()
	dir := t.TempDir()
	b, err := os.ReadFile(filepath.Join(v136, "memories.json"))
	if err != nil {
		t.Fatal(err)
	}
	native := filepath.Join(dir, "memories.json")
	if err := os.WriteFile(native, b, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(v136, "muninn.db.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "muninn.db")
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, z); err != nil {
		t.Fatal(err)
	}
	out.Close()
	raw := legacyOpen(t, path)
	if _, err := raw.Exec(`UPDATE sources SET path=? WHERE kind='native'`, native); err != nil {
		t.Fatal(err)
	}
	raw.Close()
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, native
}

// emptyIndex empties the derived tables of db's generation, keeping the
// vectors: what is left is the memory, and the next pass indexes it from
// scratch, as v0.7.136's pass does on emptied tables.
func emptyIndex(t *testing.T, db *store.DB) {
	t.Helper()
	for _, tb := range []string{"neighbors", "unit_concepts", "unit_communities", "concepts", "communities", "unit_anchors",
		"index_pending", "index_deltas", "index_gen", "graph_vertex", "graph_community", "graph_save_units", "units", "sources"} {
		if _, err := db.Exec(`DELETE FROM main.` + tb); err != nil {
			t.Fatal(tb, err)
		}
	}
	if _, err := db.Exec(`DELETE FROM main.index_meta WHERE key IN ('graph_m','graph_moved')`); err != nil {
		t.Fatal(err)
	}
}

// probes are check 3's 15 answers on db: the 7 searches (top 10), related
// memories of the 6 listed ids, the tidy scan and dupes plans.
func probes(t *testing.T, db *store.DB) []string {
	t.Helper()
	ctx := context.Background()
	s := &search.Searcher{DB: db, Embedder: bowEmbedder{}}
	var out []string
	for _, q := range lines(t, filepath.Join(v136, "queries.txt")) {
		o := search.DefaultOptions()
		o.Limit = 10
		rs, err := s.Search(ctx, q, o)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, "search "+q+"\n"+results(rs))
	}
	for _, sid := range lines(t, filepath.Join(v136, "related.txt")) {
		var id int64
		if err := db.QueryRow(`SELECT id FROM units WHERE sid=?`, sid).Scan(&id); err != nil {
			t.Fatalf("related %s: %v", sid, err)
		}
		rs, err := s.RelatedIn(ctx, id, 10, nil)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, "related "+sid+"\n"+results(rs))
	}
	g, err := tidy.ReadGraph(ctx, db.Path)
	if err != nil {
		t.Fatal(err)
	}
	o := tidy.Defaults()
	o.Majority, o.MinSim, o.OwnMax = 4, 0.5, 6
	scan, err := tidy.Scan(g, o, nil)
	if err != nil {
		t.Fatal(err)
	}
	dupes, err := tidy.ScanDuplicates(g, .95, .88)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []tidy.Plan{scan, dupes} {
		b, _ := json.Marshal(p)
		var m map[string]any
		json.Unmarshal(b, &m)
		delete(m, "created")
		delete(m, "database")
		b, _ = json.Marshal(m)
		out = append(out, "tidy "+string(b))
	}
	return out
}

// results names each result by its stable id and text, with its scores.
func results(rs []search.Result) string {
	var b strings.Builder
	for _, r := range rs {
		fmt.Fprintf(&b, "%s %q %s\n", r.Unit.SID, r.Unit.Body, r.Explain())
	}
	return b.String()
}

func lines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// dump is a table's rows in a stable order, named by sid where they name
// a unit (a rebuild keeps unit ids; an index from scratch numbers them
// anew).
func dump(t *testing.T, db *store.DB, q string) string {
	t.Helper()
	rows, err := db.Query(q)
	if err != nil {
		t.Fatal(q, err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var b strings.Builder
	for rows.Next() {
		v := make([]any, len(cols))
		p := make([]any, len(cols))
		for i := range v {
			p[i] = &v[i]
		}
		if err := rows.Scan(p...); err != nil {
			t.Fatal(err)
		}
		for i, x := range v {
			if i > 0 {
				b.WriteByte('|')
			}
			if bs, ok := x.([]byte); ok {
				fmt.Fprintf(&b, "%x", bs)
			} else {
				fmt.Fprint(&b, x)
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

const unitCommunitiesBySID = `SELECT u.sid, cc.term, uc.n FROM unit_communities uc JOIN units u ON u.id=uc.unit_id
  JOIN concepts cc ON cc.id=uc.community_id ORDER BY 1, 2`

// 1qe1xk, crab 22:11Z, arm 1 (equality): with one visit order injected
// into both, `hug mem index --rebuild` builds the index the from-scratch
// pass builds (the code v0.7.136 runs on emptied index tables): check 3's
// 15 probes and unit_communities byte-equal.
func TestRebuildEqualsIndexFromScratch(t *testing.T) {
	ctx := context.Background()
	scratch, native := v136Copy(t)
	emptyIndex(t, scratch)
	ix := &index.Indexer{DB: scratch, Embedder: bowEmbedder{}}
	index.ControlledGraphOrder(ix)
	if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	want := probes(t, scratch)
	wantUC := dump(t, scratch, unitCommunitiesBySID)

	live, native2 := v136Copy(t)
	tmpl := &index.Indexer{Embedder: bowEmbedder{}}
	index.ControlledGraphOrder(tmpl)
	name, _, err := index.Rebuild(ctx, live, tmpl, index.Options{NativePath: native2})
	if err != nil {
		t.Fatal(err)
	}
	if name != "index-000002.db" || live.Generation() != name {
		t.Fatalf("rebuild made %q, the store reads %q: want index-000002.db", name, live.Generation())
	}
	got := probes(t, live)
	same := 0
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("probe %d differs after the rebuild:\n got: %s\nwant: %s", i+1, got[i], want[i])
			continue
		}
		same++
	}
	if gotUC := dump(t, live, unitCommunitiesBySID); gotUC != wantUC {
		t.Errorf("unit_communities after the rebuild differ from the index from scratch (%d vs %d bytes)", len(gotUC), len(wantUC))
	}
	t.Logf("ARM1 one injected visit order: %d of %d probes (7 searches, 6 related, tidy scan and dupes) and unit_communities byte-equal between the rebuild and the index from scratch", same, len(want))
}

// 1qe1xk, crab 22:11Z, arm 2 (production order): three rebuilds, each of a
// fresh copy, keep every memory with its id, sid and text, and build the
// same concepts, unit concepts, graph vertices and full-text index; the
// communities (map order, 4vd1mz) only hold their invariants.
func TestRebuildProductionOrderKeepsMemoriesAndStructure(t *testing.T) {
	ctx := context.Background()
	// The tables the visit order does not touch, from an index built from
	// scratch in production order: each rebuild must build exactly these.
	structure := func(db *store.DB) map[string]string {
		return map[string]string{
			"concepts":      dump(t, db, `SELECT term FROM concepts ORDER BY term`),
			"unit_concepts": dump(t, db, `SELECT u.sid, c.term FROM unit_concepts uc JOIN units u ON u.id=uc.unit_id JOIN concepts c ON c.id=uc.concept_id ORDER BY 1, 2`),
			"graph_vertex":  dump(t, db, `SELECT c.term, v.k FROM graph_vertex v JOIN concepts c ON c.id=v.concept_id ORDER BY 1`),
			"units_fts":     dump(t, db, `SELECT u.sid, f.title, f.body, f.tags FROM units_fts f JOIN units u ON u.id=f.rowid ORDER BY 1`),
		}
	}
	scratch, native := v136Copy(t)
	emptyIndex(t, scratch)
	if _, err := (&index.Indexer{DB: scratch, Embedder: bowEmbedder{}}).Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	first := structure(scratch)
	for k, v := range first {
		if v == "" {
			t.Fatalf("the index from scratch has no %s", k)
		}
	}
	for run := 1; run <= 3; run++ {
		live, native := v136Copy(t)
		before := dump(t, live, `SELECT id, sid, key, body, active FROM units ORDER BY id`)
		tmpl := &index.Indexer{Embedder: bowEmbedder{}}
		if _, _, err := index.Rebuild(ctx, live, tmpl, index.Options{NativePath: native}); err != nil {
			t.Fatal(err)
		}
		if !index.ProductionGraphOrder(&index.Indexer{DB: live}) {
			t.Fatal("the rebuild's store does not load the graph in production order")
		}
		after := dump(t, live, `SELECT id, sid, key, body, active FROM units ORDER BY id`)
		if after != before {
			t.Errorf("run %d: the rebuild changed the units' ids, sids, text or activity", run)
		}
		var units, active int
		live.QueryRow(`SELECT count(*), sum(active) FROM units`).Scan(&units, &active)
		if units != 250 || active != 239 {
			t.Errorf("run %d: %d units, %d active: want 250 and 239", run, units, active)
		}
		got := structure(live)
		for _, k := range []string{"concepts", "unit_concepts", "graph_vertex", "units_fts"} {
			if got[k] != first[k] {
				t.Errorf("run %d: %s differs from the index from scratch (%d vs %d bytes)", run, k, len(got[k]), len(first[k]))
			}
		}
		indextest.CheckUnitCommunities(t, live, run)
		var orphan, missing int
		live.QueryRow(`SELECT count(*) FROM concepts WHERE id NOT IN (SELECT concept_id FROM communities)`).Scan(&missing)
		live.QueryRow(`SELECT count(*) FROM communities WHERE concept_id NOT IN (SELECT id FROM concepts)`).Scan(&orphan)
		if missing != 0 || orphan != 0 {
			t.Errorf("run %d: %d concepts in no community, %d community rows of no concept", run, missing, orphan)
		}
		var sizes []int
		rows, _ := live.Query(`SELECT count(*) FROM communities GROUP BY community_id`)
		for rows.Next() {
			var n int
			rows.Scan(&n)
			sizes = append(sizes, n)
		}
		rows.Close()
		sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
		if len(sizes) == 0 {
			t.Errorf("run %d: no communities", run)
		}
		t.Logf("ARM2 run %d: 250 units, 239 active, ids/sids/text kept; community sizes %v", run, sizes)
	}
}

// legacyOpen opens a v0.7.136 muninn.db as it is, before store.Open moves it.
func legacyOpen(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", store.FileURI(path))
	if err != nil {
		t.Fatal(err)
	}
	return db
}

// crab 23:10Z, mutant a3: a memory written after the build's passes and
// before Finish is in the new generation when Rebuild returns: Finish
// catches the build up under the live write turn, then swaps. Swapping
// first would leave it out of the index in use.
func TestRebuildCatchesUpBeforeTheSwap(t *testing.T) {
	ctx := context.Background()
	live, native := v136Copy(t)
	t.Cleanup(func() { index.BeforeFinish(nil) })
	index.BeforeFinish(func() {
		mems, err := ingest.LoadNative(native)
		if err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC()
		mems = append(mems, ingest.NativeMemory{ID: "late_one", SID: "late01", Content: "zephyr obsidian lantern written before the swap",
			Category: "fact", Scope: "global", Active: true, Strength: 1, Created: now, Updated: now})
		if err := ingest.SaveNative(native, mems); err != nil {
			t.Fatal(err)
		}
	})
	name, _, err := index.Rebuild(ctx, live, &index.Indexer{Embedder: bowEmbedder{}}, index.Options{NativePath: native})
	if err != nil {
		cur, cerr := store.Current(live.Path)
		t.Fatalf("%v (index.current: %q %v; a failed rebuild must leave index-000001.db current)", err, cur, cerr)
	}
	if live.Generation() != name {
		t.Fatalf("the store reads %s after the rebuild, want %s", live.Generation(), name)
	}
	var active int
	if err := live.QueryRow(`SELECT active FROM units WHERE key='late_one'`).Scan(&active); err != nil || active != 1 {
		t.Fatalf("the memory written before Finish is not an active unit of %s (active=%d, %v): the swap came before the catch-up (mutant a3)", name, active, err)
	}
	sid := unitSID(t, live, "late_one")
	t.Logf("CATCHUP late_one has sid %s in %s and in memory_ids", sid, name)
	o := search.DefaultOptions()
	o.Limit = 3
	rs, err := (&search.Searcher{DB: live, Embedder: bowEmbedder{}}).Search(ctx, "zephyr obsidian lantern", o)
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) == 0 || rs[0].Unit.Key != "late_one" {
		t.Fatalf("searching the late memory right after the rebuild: %s", results(rs))
	}
	t.Logf("CATCHUP the memory written before Finish is active and found first in %s right after the rebuild", name)
}

// unitSID is key's short id in the generation db reads, checked against
// memory_ids (muninn.db): the unit has one, and it is its identity's.
func unitSID(t *testing.T, db *store.DB, key string) string {
	t.Helper()
	var sid, origin string
	if err := db.QueryRow(`SELECT COALESCE(sid,''), COALESCE(origin,'') FROM units WHERE key=?`, key).Scan(&sid, &origin); err != nil {
		t.Fatalf("%s is not a unit of %s (%v): the build left its short id to Finish, and Finish never wrote it", key, db.Generation(), err)
	}
	var owner string
	err := db.QueryRow(`SELECT identity FROM mem.memory_ids WHERE sid=?`, sid).Scan(&owner)
	if sid == "" || err != nil || owner != origin {
		t.Fatalf("%s has sid %q (origin %q) in %s, and memory_ids gives that sid to %q (%v): its short id was never allocated", key, sid, origin, db.Generation(), owner, err)
	}
	return sid
}

// crab 23:55Z (land CI 48189018842, remember 3.185 s during a rebuild): a
// build step never holds muninn.db's write lock. Inside every write step of
// the build's passes (index.InStep, after its BEGIN IMMEDIATE), another
// connection takes muninn.db's write lock with busy_timeout 0: it must get
// it at once. Only Finish's catch-up, under the live write turn, may write
// muninn.db; the probe stops at BeforeFinish.
func TestRebuildPassesLeaveMuninnDBWriteLockFree(t *testing.T) {
	ctx := context.Background()
	live, native := v136Copy(t)
	probe, err := sql.Open("sqlite", store.FileURI(live.Path)+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	probe.SetMaxOpenConns(1)
	var steps, blocked int
	var first error
	passes := true
	t.Cleanup(func() { index.InStep(nil); index.BeforeFinish(nil) })
	index.BeforeFinish(func() { passes = false })
	index.InStep(func(db *store.DB) {
		if !passes || db.LockPath() == db.Path {
			return // the catch-up under the live turn, or a live step
		}
		steps++
		if _, err := probe.Exec(`BEGIN IMMEDIATE`); err != nil {
			blocked++
			if first == nil {
				first = err
			}
			return
		}
		if _, err := probe.Exec(`ROLLBACK`); err != nil {
			t.Error(err)
		}
	})
	emptyIndex(t, live) // every unit is written again by the build's passes
	// A memory the live index never saw has no short id yet: the passes
	// must leave it to Finish, which may write muninn.db.
	mems, err := ingest.LoadNative(native)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	mems = append(mems, ingest.NativeMemory{ID: "unseen_one", Content: "quartz heron ledger the live index never saw",
		Category: "fact", Scope: "global", Active: true, Strength: 1, Created: now, Updated: now})
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	if _, _, err := index.Rebuild(ctx, live, &index.Indexer{Embedder: bowEmbedder{}}, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	if steps == 0 {
		t.Fatal("no write step of the build's passes was probed")
	}
	if blocked > 0 {
		t.Fatalf("%d of %d build steps held muninn.db's write lock: BEGIN IMMEDIATE on muninn.db with busy_timeout 0 failed (first: %v)", blocked, steps, first)
	}
	sid := unitSID(t, live, "unseen_one")
	t.Logf("LOCKFREE %d build steps, muninn.db's write lock free in each; unseen_one got sid %s at Finish", steps, sid)
}

// crab 00:48Z, mutant existing: a unit already in the build whose identity
// changes during the rebuild keeps its old short id as an alias. Inside the
// build's first write step (index.InStep) mem_fx_0001 is linked to an
// import, whose identity already has its own sid in memory_ids. The live
// path writes the old sid to unit_aliases; a build pass, which attaches
// muninn.db read-only, must leave the unit to Finish (store.ErrSIDDeferred)
// rather than take the new identity's sid without the alias. After the
// swap, the old sid still resolves to the memory.
func TestRebuildKeepsTheOldSIDOfAnIdentityChange(t *testing.T) {
	ctx := context.Background()
	live, native := v136Copy(t)
	const key, origin = "mem_fx_0001", "engram:sync-linked-0001"
	var oldSID string
	if err := live.QueryRow(`SELECT sid FROM units WHERE key=?`, key).Scan(&oldSID); err != nil || oldSID == "" {
		t.Fatalf("%s has no sid in the live index (%q, %v)", key, oldSID, err)
	}
	// An earlier import gave the identity its short id (memory_ids is in
	// muninn.db), so a build pass can read it without any write.
	newSID := shortid.Full(origin)[:6]
	if _, err := live.Exec(`INSERT INTO mem.memory_ids(sid, identity) VALUES(?, ?)`, newSID, origin); err != nil {
		t.Fatal(err)
	}
	linked := false
	t.Cleanup(func() { index.InStep(nil) })
	index.InStep(func(db *store.DB) {
		if linked || db.LockPath() == db.Path {
			return // done, or a live step
		}
		linked = true
		mems, err := ingest.LoadNative(native)
		if err != nil {
			t.Error(err)
			return
		}
		found := false
		for i := range mems {
			if mems[i].ID == key {
				mems[i].Origin, found = origin, true
			}
		}
		if !found {
			t.Errorf("%s is not in %s", key, native)
			return
		}
		if err := ingest.SaveNative(native, mems); err != nil {
			t.Error(err)
		}
	})
	name, _, err := index.Rebuild(ctx, live, &index.Indexer{Embedder: bowEmbedder{}}, index.Options{NativePath: native})
	if err != nil {
		t.Fatal(err)
	}
	if !linked {
		t.Fatal("no write step of the build's passes ran: the identity never changed during the rebuild")
	}
	if live.Generation() != name {
		t.Fatalf("the store reads %s after the rebuild, want %s", live.Generation(), name)
	}
	var sid, gotOrigin string
	var sourceID int64
	if err := live.QueryRow(`SELECT COALESCE(sid,''), COALESCE(origin,''), source_id FROM units WHERE key=?`, key).Scan(&sid, &gotOrigin, &sourceID); err != nil {
		t.Fatalf("%s is not a unit of %s: %v", key, name, err)
	}
	if gotOrigin != origin || sid != newSID {
		t.Fatalf("%s in %s has origin %q sid %q: want %q and the import's sid %q", key, name, gotOrigin, sid, origin, newSID)
	}
	var n int
	if err := live.QueryRow(`SELECT count(*) FROM mem.unit_aliases WHERE alias=? AND source_id=? AND key=?`, oldSID, sourceID, key).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("unit_aliases has %d rows (%s, %d, %s) after the rebuild, want 1: the build took the new identity's sid %s and never wrote the old one's alias (mutant existing)", n, oldSID, sourceID, key, sid)
	}
	u, err := live.Resolve(oldSID)
	if err != nil || u.Key != key {
		t.Fatalf("resolving the old sid %s after the rebuild: key %q, %v: want %s", oldSID, u.Key, err, key)
	}
	t.Logf("ALIAS %s became %s (origin %s) during the rebuild; in %s the old sid %s is in unit_aliases and resolves to %s", key, sid, origin, name, oldSID, u.Key)
}
