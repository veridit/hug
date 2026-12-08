package index_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/testutil"
)

// bzfx0p acceptance 2: a concept graph saved in steps (staged in shadow
// tables, swapped in, unit counts refreshed after) leaves every index table
// as the one-step save did. The reindex golden (written by v0.7.118 before
// t0qap9) runs with a stepBudget so small that every save is staged.
func TestStagedGraphSaveMatchesGolden(t *testing.T) {
	staged := 0
	index.SaveStepDone(func(kind string) error {
		if kind == "swap" {
			staged++
		}
		return nil
	})
	defer index.SaveStepDone(nil)
	defer index.SetStepBudget(time.Nanosecond)()
	got := reindexGoldenScenario(t)
	want, err := os.ReadFile(filepath.Join("testdata", "reindex_golden.txt"))
	if err != nil {
		t.Fatal(err)
	}
	w := strings.ReplaceAll(string(want), "\r\n", "\n")
	if got != w {
		t.Fatalf("a staged save left other results than the golden\nonly staged:\n%s\nonly golden:\n%s", diffLines(got, w), diffLines(w, got))
	}
	if staged == 0 {
		t.Fatal("no save was staged: the test does not judge the staged path")
	}
	t.Logf("BZFX0P %d staged saves, every table equal to the golden", staged)
}

// The same on a store whose save is staged in many steps: a staged save
// and a one-step save of the same file leave equal tables and equal search
// answers. The pass is cold, so the shadows start empty and every staged
// write is one of the save's own rows; copying live rows into the shadows
// is judged by the cut-off test's second pass and the golden. 120 memories
// (about 1,280 concepts) stage in 14 steps at 2 ms without -race and over
// 500 with it (gwgncy; it was 400 memories, 21 and 1,034 steps).
func TestStagedGraphSaveMatchesOneStepSave(t *testing.T) {
	native, _ := communityFixture(t, 120)
	build := func(budget time.Duration) (*store.DB, int) {
		restore := index.SetStepBudget(budget)
		defer restore()
		dir := t.TempDir()
		db, err := store.Open(filepath.Join(dir, "m.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
		index.ControlledGraphOrder(ix)
		steps := 0
		index.SaveStepDone(func(string) error { steps++; return nil })
		defer index.SaveStepDone(nil)
		if _, err := ix.Run(context.Background(), index.Options{NativePath: native}); err != nil {
			t.Fatal(err)
		}
		return db, steps
	}
	one, oneSteps := build(time.Hour)
	staged, stagedSteps := build(2 * time.Millisecond)
	for _, q := range graphDumps {
		if a, b := dumpRows(t, one, q), dumpRows(t, staged, q); a != b {
			t.Fatalf("%s differs\nonly one-step:\n%s\nonly staged:\n%s", q, diffLines(a, b), diffLines(b, a))
		}
	}
	if a, b := searchDump(t, one), searchDump(t, staged); a != b {
		t.Fatalf("search answers differ\none-step:\n%s\nstaged:\n%s", a, b)
	}
	if oneSteps != 0 || stagedSteps < 3 {
		t.Fatalf("staged steps: one-step build %d (want 0), staged build %d (want several)", oneSteps, stagedSteps)
	}
	var n int
	staged.QueryRow(`SELECT count(*) FROM graph_vertex`).Scan(&n)
	t.Logf("BZFX0P %d concepts: staged save in %d steps equals the one-step save", n, stagedSteps)
}

// graphDumps are the concept graph tables and what derives from them, by
// row: the save writes exactly these.
var graphDumps = []string{
	`SELECT concept_id || ' ' || k || ' ' || hex(adj) FROM graph_vertex ORDER BY concept_id`,
	`SELECT community_id || ' ' || sum_tot FROM graph_community ORDER BY community_id`,
	`SELECT concept_id || ' ' || community_id FROM communities ORDER BY concept_id`,
	`SELECT community_id || ' ' || unit_id || ' ' || n FROM unit_communities ORDER BY community_id, unit_id`,
	`SELECT key || ' ' || value FROM index_meta WHERE key='graph_m'`,
	`SELECT count(*) FROM index_deltas`,
	`SELECT count(*) FROM graph_save_units`,
}

// schemaOf is what the store's schema says about the graph tables: each
// table's columns, and the SQL of its indexes and triggers (index_gen).
func schemaOf(t *testing.T, db *store.DB) string {
	t.Helper()
	var out []string
	for _, tb := range []string{"graph_vertex", "graph_community", "communities"} {
		out = append(out, tb+" columns "+dumpRows(t, db, `SELECT group_concat(name || ':' || type || ':' || "notnull" || ':' || pk, ',') FROM pragma_table_info('`+tb+`')`))
		out = append(out, tb+" indexes "+dumpRows(t, db, `SELECT group_concat(name || ':' || "unique" || ':' || origin, ',') FROM pragma_index_list('`+tb+`')`))
		out = append(out, dumpRows(t, db, `SELECT type || ' ' || name || ' ' || sql FROM sqlite_master WHERE tbl_name='`+tb+`' AND type IN ('index','trigger') AND sql IS NOT NULL ORDER BY name`))
	}
	out = append(out, "shadows "+dumpRows(t, db, `SELECT count(*) FROM sqlite_master WHERE name LIKE 'graph_save_%' AND name<>'graph_save_units'`))
	return strings.Join(out, "\n")
}

// crab check (a): after a swap, the graph tables have the columns, indexes
// and triggers they had, the triggers still count writes in index_gen, no
// shadow is left, and a reopened store finds nothing to migrate.
func TestSwapKeepsGraphTableSchema(t *testing.T) {
	// 60 memories (about 720 concepts) do not fit one 1 ms step, so the
	// cold save is staged and swapped once, as at 200 (gwgncy).
	native, db := communityFixture(t, 60)
	before := schemaOf(t, db)
	if !strings.Contains(before, "graph_vertex_gen_i") || !strings.Contains(before, "communities_gen_d") {
		t.Fatalf("the fixture's schema has no index_gen triggers:\n%s", before)
	}
	defer index.SetStepBudget(time.Millisecond)()
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	swaps := 0
	index.SaveStepDone(func(kind string) error {
		if kind == "swap" {
			swaps++
		}
		return nil
	})
	defer index.SaveStepDone(nil)
	if _, err := ix.Run(context.Background(), index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	if swaps != 1 {
		t.Fatalf("%d swaps, want 1", swaps)
	}
	if after := schemaOf(t, db); after != before {
		t.Fatalf("the graph tables' schema changed in the swap\nbefore:\n%s\nafter:\n%s", before, after)
	}
	gen := index.GraphGen(ix)
	if _, err := db.Exec(`UPDATE graph_community SET sum_tot=sum_tot WHERE community_id=(SELECT min(community_id) FROM graph_community)`); err != nil {
		t.Fatal(err)
	}
	if g := index.GraphGen(ix); g != gen+1 {
		t.Fatalf("after the swap a graph write moved index_gen from %d to %d, want %d: the triggers are gone", gen, g, gen+1)
	}
	again, err := store.Open(db.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if after := schemaOf(t, again); after != before {
		t.Fatalf("reopened store's graph schema differs\n%s", after)
	}
	t.Logf("BZFX0P schema of the 3 graph tables equal before and after the swap:\n%s", before)
}

// crab check (b), and mutant (c)'s judge: a save cut off mid-staging (the
// process dies after a staging step) leaves shadows the next pass drops at
// its start; until then, and during staging, every reader sees the graph
// as it was before the save, not a part of the update. A save cut off
// after its swap leaves unit refreshes the next pass finishes. Each ends
// equal to a store built in one go.
func TestStagedSaveCutOffIsFinishedByTheNextPass(t *testing.T) {
	cold := indexedCutOffFixture(t)
	twin, _ := cutOffRun(t, cold, "")
	for _, at := range []string{"stage", "swap", "units"} {
		t.Run(at, func(t *testing.T) {
			cut, _ := cutOffRun(t, cold, at)
			for _, q := range graphDumps {
				if a, b := dumpRows(t, cut, q), dumpRows(t, twin, q); a != b {
					t.Fatalf("%s differs from an uncut twin\nonly cut off:\n%s\nonly uncut:\n%s", q, diffLines(a, b), diffLines(b, a))
				}
			}
		})
	}
	// The twin, and so each cut-off store, against one built in one go.
	freshMatches(t, twin)
}

var errCrash = errors.New("test: the process dies here")

// indexedCutOffFixture is the cut-off test's store, indexed cold once:
// 160 memories (about 1,560 concepts) list about 150 units to refresh
// after the swap, more than one unitChunk (100), so a cut after the first
// units step leaves refreshes; the pass stages in 13 steps at 1 ms without
// -race (gwgncy; it was 300 memories, indexed cold for each of 4 runs).
// It returns the store's file and its native file.
func indexedCutOffFixture(t *testing.T) [2]string {
	native, db := communityFixture(t, 160)
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	index.ControlledGraphOrder(ix)
	if _, err := ix.Run(context.Background(), index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	return [2]string{db.Path, native}
}

// copyIndexed copies an indexed store and its native file into a new
// folder, as one built there would be: the copy's source row names the
// copied native file.
func copyIndexed(t *testing.T, cold [2]string) (string, *store.DB) {
	t.Helper()
	dir := t.TempDir()
	src, err := store.Open(cold[0])
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "m.db")
	err = src.CopyTo(path)
	src.Close()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(cold[1])
	if err != nil {
		t.Fatal(err)
	}
	native := filepath.Join(dir, "native.json")
	if err := os.WriteFile(native, b, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if res, err := db.Exec(`UPDATE sources SET path=? WHERE path=?`, native, cold[1]); err != nil {
		t.Fatal(err)
	} else if n, _ := res.RowsAffected(); n != 1 {
		t.Fatalf("the copied store has %d source rows for %s, want 1", n, cold[1])
	}
	return native, db
}

// cutOffRun copies the indexed fixture, changes a third of its memories,
// and runs a staged pass cut off after a step of kind at ("" never cuts),
// then a second pass. It returns the store.
func cutOffRun(t *testing.T, cold [2]string, at string) (*store.DB, string) {
	ctx := context.Background()
	native, db := copyIndexed(t, cold)
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	index.ControlledGraphOrder(ix)
	mems, err := ingest.LoadNative(native)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(mems); i += 3 {
		mems[i].Content = "changed " + mems[(i+7)%len(mems)].Content
		mems[i].Updated = time.Now().UTC()
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	graphBefore := dumpGraph(t, db)
	// A reader on its own connection, as search and tidy read.
	// A reader of the current index generation, muninn.db attached (1qe1xk).
	rd, closeRd, err := store.ReadOnly(db.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeRd()
	restore := index.SetStepBudget(time.Millisecond)
	seen, stages := 0, 0
	index.SaveStepDone(func(kind string) error {
		if kind == "stage" {
			stages++
			// The first two staging steps are read: a reader's dump is a
			// full scan, too slow under -race for every step.
			if at != "" && stages <= 2 {
				if g := readerGraph(t, rd); g != graphBefore {
					t.Errorf("mid-staging a reader sees a part of the update:\n%s", diffLines(g, graphBefore))
				}
			}
		}
		if at == "" || kind != at {
			return nil
		}
		if seen++; seen == 2 || at != "stage" && seen == 1 {
			return errCrash
		}
		return nil
	})
	_, err = ix.Run(ctx, index.Options{NativePath: native})
	index.SaveStepDone(nil)
	restore()
	if at == "" {
		if err != nil {
			t.Fatal(err)
		}
		if stages < 2 {
			t.Fatalf("the uncut twin staged in %d steps: the test cuts nothing", stages)
		}
	} else if !errors.Is(err, errCrash) {
		t.Fatalf("the pass was not cut off at %s: %v", at, err)
	}
	shadows, units := index.StageLeft(ix)
	switch at {
	case "stage":
		t.Logf("BZFX0P cut off after staging step 2 of %d: shadows left %v, unit refreshes left %v", stages, shadows, units)
		if !shadows {
			t.Fatal("cut off mid-staging but no shadow table is left: the test cut nothing")
		}
		if g := readerGraph(t, rd); g != graphBefore {
			t.Fatalf("after a cut-off staging a reader sees a changed graph:\n%s", diffLines(g, graphBefore))
		}
	case "swap", "units":
		t.Logf("BZFX0P cut off after the %s step: shadows left %v, unit refreshes left %v", at, shadows, units)
		if shadows || !units {
			t.Fatalf("cut off after the swap: shadows %v (want false), unit refreshes %v (want true)", shadows, units)
		}
	}
	// The next pass starts by settling what is left.
	if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	if shadows, units := index.StageLeft(ix); shadows || units {
		t.Fatalf("after the next pass: shadows %v, unit refreshes %v", shadows, units)
	}
	checkUnitCommunities(t, db, 0)
	return db, native
}

// freshMatches checks db's concept graph against a store built in one go
// from db's file, by term. Concepts whose every edge an update removed stay
// as vertices of degree 0, where a fresh build has none: so it was on
// 6f6f7909 before bzfx0p, with no staged save; those lines are left out.
func freshMatches(t *testing.T, db *store.DB) {
	t.Helper()
	var native string
	if err := db.QueryRow(`SELECT path FROM sources LIMIT 1`).Scan(&native); err != nil {
		t.Fatal(err)
	}
	pdb, err := store.Open(filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer pdb.Close()
	pix := &index.Indexer{DB: pdb, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	if _, err := pix.Run(context.Background(), index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	if a, b := liveGraph(t, db), liveGraph(t, pdb); a != b {
		t.Fatalf("concept graph differs from one built in one go\nonly here:\n%s\nonly fresh:\n%s", diffLines(a, b), diffLines(b, a))
	}
}

func liveGraph(t *testing.T, db *store.DB) string {
	var keep []string
	for _, l := range strings.Split(termGraph(t, db), "\n") {
		if strings.HasPrefix(l, "k ") && strings.HasSuffix(l, " 0") {
			continue
		}
		keep = append(keep, l)
	}
	return strings.Join(keep, "\n")
}

// dumpGraph is the graph tables a reader reads, by row.
func dumpGraph(t *testing.T, db *store.DB) string {
	t.Helper()
	var out []string
	for _, q := range graphDumps[:5] {
		out = append(out, dumpRows(t, db, q))
	}
	return strings.Join(out, "\n")
}

func readerGraph(t *testing.T, rd *sql.DB) string {
	t.Helper()
	var out []string
	for _, q := range graphDumps[:5] {
		rows, err := rd.Query(q)
		if err != nil {
			t.Fatal(err)
		}
		var ls []string
		for rows.Next() {
			var s string
			rows.Scan(&s)
			ls = append(ls, s)
		}
		rows.Close()
		out = append(out, strings.Join(ls, "\n"))
	}
	return strings.Join(out, "\n")
}

// crab check (d): a reader that prepared its statement before the swap
// and runs it after gets the saved graph's answer (SQLite re-prepares on
// the schema change), and a reader inside a read transaction across the
// swap keeps the old graph whole until it ends.
func TestReaderAcrossTheSwap(t *testing.T) {
	ctx := context.Background()
	// 60 memories, half of them edited: the save is staged and swapped at
	// 1 ms and changes communities and degrees, which the test checks
	// (gwgncy; it was 300).
	native, db := communityFixture(t, 60)
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	mems, err := ingest.LoadNative(native)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(mems); i += 2 {
		mems[i].Content = "swapped " + mems[(i+5)%len(mems)].Content
		mems[i].Updated = time.Now().UTC()
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	q := `SELECT group_concat(concept_id || ':' || community_id, ',') FROM (SELECT * FROM communities ORDER BY concept_id)`
	qv := `SELECT group_concat(concept_id || ':' || k, ',') FROM (SELECT * FROM graph_vertex ORDER BY concept_id)`
	old := dumpRows(t, db, q) + "|" + dumpRows(t, db, qv)

	// A reader of the current index generation, muninn.db attached (1qe1xk).
	rd, closeRd, err := store.ReadOnly(db.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeRd()
	rd.SetMaxOpenConns(2)
	prepared, err := rd.Prepare(q)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	preparedV, err := rd.Prepare(qv)
	if err != nil {
		t.Fatal(err)
	}
	defer preparedV.Close()
	tx, err := rd.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var inTx string
	if err := tx.QueryRow(q).Scan(&inTx); err != nil { // the read transaction's snapshot starts here
		t.Fatal(err)
	}
	restore := index.SetStepBudget(time.Millisecond)
	swapped := false
	index.SaveStepDone(func(kind string) error {
		if kind == "swap" {
			swapped = true
		}
		return nil
	})
	_, err = ix.Run(ctx, index.Options{NativePath: native})
	index.SaveStepDone(nil)
	restore()
	if err != nil {
		t.Fatal(err)
	}
	if !swapped {
		t.Fatal("the save was not staged and swapped")
	}
	saved := dumpRows(t, db, q) + "|" + dumpRows(t, db, qv)
	if saved == old {
		t.Fatal("the save changed no community or degree: the test judges nothing")
	}
	var a, b string
	if err := tx.QueryRow(q).Scan(&a); err != nil {
		t.Fatalf("read transaction across the swap: %v", err)
	}
	if err := tx.QueryRow(qv).Scan(&b); err != nil {
		t.Fatalf("read transaction across the swap: %v", err)
	}
	if a+"|"+b != old {
		t.Fatal("a read transaction across the swap saw the saved graph, or a mix: its snapshot broke")
	}
	tx.Rollback()
	if err := prepared.QueryRow().Scan(&a); err != nil {
		t.Fatalf("statement prepared before the swap: %v", err)
	}
	if err := preparedV.QueryRow().Scan(&b); err != nil {
		t.Fatalf("statement prepared before the swap: %v", err)
	}
	if a+"|"+b != saved {
		t.Fatal("a statement prepared before the swap answers with the old graph after it")
	}
	t.Logf("BZFX0P prepared statements before the swap answer with the saved graph; a read transaction across it keeps the old one")
}

// crab ruling 2 (2026-12-07): a hug from before t0qap9 writes the graph
// while a save stages: the stage is dropped (never merged) and the update
// computed again; a writer that keeps doing it gets genTries (3) drops,
// then the save is written in one step, logged. Both end equal to a store
// built in one go from the same file.
func TestOldHugDuringStagingDropsTheStage(t *testing.T) {
	for _, writes := range []int{1, 3} {
		t.Run(fmt.Sprintf("%d writes", writes), func(t *testing.T) { oldHugDuringStaging(t, writes, false) })
	}
}

// crab's mutant on bzfx0p (no index_gen check in the swap step itself)
// survived the test above, whose old hug writes after the first staging
// steps, where the next staging step's own check drops the stage. Here the
// old hug writes once in the gap after the last staging step, so only the
// swap step's check stands between its write and a swap of a stale graph.
func TestOldHugJustBeforeTheSwapDropsTheStage(t *testing.T) {
	oldHugDuringStaging(t, 1, true)
}

func oldHugDuringStaging(t *testing.T, writes int, last bool) {
	ctx := context.Background()
	// Without last the old hug writes first in the first staging gap. With
	// last it writes in the gap right before the swap: the staging ops end
	// by listing the save's units in graph_save_units, 256 a write, so the
	// first gap with units listed is the last one when they fit one write
	// (checked below). It was found by counting gaps on an identical store,
	// which failed on windows (main b1c447eb, run 47806952474: 'the old hug
	// wrote 0 times'): a coarse clock lets a 1 ns step run several ops, so
	// the two stores' gap counts differ (gwgncy, crab ruling 13:08Z).
	// At the 1 ns budget a store of 40 memories stages in over 300 steps
	// where the clock is fine. It was 120 for the 1 and 3 write cases, with
	// 988 steps restaged after one write (gwgncy).
	budget := time.Nanosecond
	size := 40
	native, db := oldHugStore(t, size)
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	index.ControlledGraphOrder(ix)
	odb, err := store.Open(db.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer odb.Close()
	oix := &index.Indexer{DB: odb, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	index.ControlledGraphOrder(oix)
	restore := index.SetStepBudget(budget)
	fired := 0
	stagesAfter := 0
	gaps := 0
	index.SaveStepDone(func(kind string) error {
		if kind != "stage" {
			return nil
		}
		gaps++
		if fired == writes {
			stagesAfter++
			return nil
		}
		if last {
			var listed int
			if err := db.QueryRow(`SELECT count(*) FROM graph_save_units`).Scan(&listed); err != nil {
				return err
			}
			if listed == 0 {
				return nil
			}
			if listed >= 256 {
				return fmt.Errorf("%d units listed: one write lists 256, so this gap may not be the last before the swap", listed)
			}
			t.Logf("BZFX0P the old hug writes in staging gap %d, after all %d units are listed: the gap before the swap", gaps, listed)
		}
		// The old hug forgets one memory its way (one transaction: units,
		// graph save, neighbour lists) between two staging steps.
		id := fmt.Sprintf("mem_%05d", 1+2*fired)
		fired++
		f, err := ingest.ForgetManyChanged(native, []string{id})
		if err != nil {
			return err
		}
		return index.OldStyleApply(oix, native, f.Before, f.After, f.Changed)
	})
	logPath := filepath.Join(filepath.Dir(db.Path), "hook.log")
	os.Remove(logPath)
	before := ix.Redos
	_, err = ix.Run(ctx, index.Options{NativePath: native})
	index.SaveStepDone(nil)
	restore()
	if err != nil {
		t.Fatal(err)
	}
	if fired != writes {
		t.Fatalf("the old hug wrote %d times, want %d", fired, writes)
	}
	redos := ix.Redos - before
	log, _ := os.ReadFile(logPath)
	oneStep := strings.Contains(string(log), "concept graph saved in one step")
	t.Logf("BZFX0P %d old-hug writes during staging: %d redos, staged again after them %d steps, one-step save logged %v: %s",
		writes, redos, stagesAfter, oneStep, strings.TrimSpace(string(log)))
	if redos != writes {
		t.Fatalf("the pass computed again %d times after %d old-hug writes, want %d", redos, writes, writes)
	}
	if writes < 3 && (oneStep || stagesAfter == 0) {
		t.Fatalf("after %d drop(s) the save should stage again (staged steps after: %d, one-step logged: %v)", writes, stagesAfter, oneStep)
	}
	if writes == 3 && !oneStep {
		t.Fatalf("after 3 drops the save should be one step and logged; hook.log: %q", log)
	}
	if shadows, units := index.StageLeft(ix); shadows || units {
		t.Fatalf("left behind: shadows %v, unit refreshes %v", shadows, units)
	}
	// The old hug's forgets are in the file; one more pass takes them in.
	if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	checkUnitCommunities(t, db, 0)
	freshMatches(t, db)
}

// oldHugStore is the store oldHugDuringStaging starts from: indexed once,
// then a quarter of its memories edited in the file, so the next pass has
// a graph save big enough to stage.
func oldHugStore(t *testing.T, n int) (string, *store.DB) {
	t.Helper()
	native, db := communityFixture(t, n)
	ix := &index.Indexer{DB: db, Embedder: &testutil.FakeEmbedder{Dim: 64}}
	index.ControlledGraphOrder(ix)
	if _, err := ix.Run(context.Background(), index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	mems, err := ingest.LoadNative(native)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(mems); i += 4 {
		mems[i].Content = "edited " + mems[(i+3)%len(mems)].Content
		mems[i].Updated = time.Now().UTC()
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	return native, db
}
