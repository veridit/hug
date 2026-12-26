package index

import (
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// ControlledGraphOrder injects the same synthetic schedule for strict result
// comparisons. This wrapper exists only in test builds, not the public API.
func ControlledGraphOrder(ix *Indexer) { ix.graphVisitOrder = sort.Ints }

// ProductionGraphOrder checks the actual graph loaded by this indexer, not
// merely a newly constructed Graph's defaults.
func ProductionGraphOrder(ix *Indexer) bool {
	g, err := ix.loadGraph()
	return err == nil && ix.graphVisitOrder == nil && g.visitOrder == nil
}

func TestGraphVisitOrderIsPerInstance(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "graph.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	plain := &Indexer{DB: db}
	controlled := &Indexer{DB: db}
	calls := 0
	controlled.graphVisitOrder = func(ids []int) { calls++; sort.Ints(ids) }
	for _, ix := range []*Indexer{plain, controlled, plain} {
		g, err := ix.loadGraph()
		if err != nil {
			t.Fatal(err)
		}
		g.Update([]UnitDelta{{New: []int{1, 2, 3, 4}}})
		if ix == plain {
			if g.visitOrder != nil || g.defaultVisits == 0 {
				t.Fatalf("production nil path not exercised: nil=%v default visits=%d", g.visitOrder == nil, g.defaultVisits)
			}
		} else if calls == 0 || g.defaultVisits != 0 {
			t.Fatalf("controlled schedule unused or leaked: calls=%d default visits=%d", calls, g.defaultVisits)
		}
	}
}

// GraphEdges is the persisted concept graph's edge weights, degrees and
// total weight, for tests that compare two indexes (4vd1mz).
func GraphEdges(db *store.DB) (map[int]map[int]float64, map[int]float64, float64, error) {
	g, err := (&Indexer{DB: db}).loadGraph()
	if err != nil {
		return nil, nil, 0, err
	}
	if err := g.loadAll(); err != nil {
		return nil, nil, 0, err
	}
	return g.Adj, g.K, g.M, nil
}

// GraphCommunities is the stored graph's communities and their totals.
func GraphCommunities(db *store.DB) (map[int]int, map[int]float64, error) {
	g, err := (&Indexer{DB: db}).loadGraph()
	if err != nil {
		return nil, nil, err
	}
	return g.Community, g.SumTot, nil
}

// LegacyGraph is the gob graph_state held before 4vd1mz, for the move test.
type LegacyGraph = legacyGraph

// PackAdj and UnpackAdj are the adjacency codec.
var PackAdj, UnpackAdj = packAdj, unpackAdj

// AfterPlan sets the hook that runs between a source file's plan and its
// writes (nil clears it).
func AfterPlan(f func(path string)) { afterPlan = f }

// AfterCompute sets the hook that runs between a derived-index stage's
// unlocked compute and its save (nil clears it).
func AfterCompute(f func(stage string)) { afterCompute = f }

// BeforeFinish sets the hook Rebuild runs after its passes, before it takes
// the live write turn to catch up and swap (nil clears it).
func BeforeFinish(f func()) { beforeFinish = f }

// InStep sets the hook that runs inside each write step, after its BEGIN
// IMMEDIATE (nil clears it).
func InStep(f func(db *store.DB)) { inStep = f }

// SetStepBudget sets stepBudget for a test and returns the restore.
func SetStepBudget(d time.Duration) func() {
	old := stepBudget
	stepBudget = d
	return func() { stepBudget = old }
}

// StageBegins sets the hook that runs when a derived-index stage begins
// (nil clears it).
func StageBegins(f func(stage string)) { stageBegins = f }

// SaveStepDone sets the hook that runs after each committed step of a
// staged concept graph save ("stage", "swap", "units"); nil clears it.
func SaveStepDone(f func(kind string) error) { saveStepDone = f }

// SaveWrite sets the hook around each write of a concept graph save
// (nil clears it).
func SaveWrite(f func() (end func())) { saveWrite = f }

// StageLeft reports leftover shadow tables and unit refreshes of a staged save.
func StageLeft(ix *Indexer) (shadows, units bool) { return ix.stageLeft() }

// GraphGen is the concept graph's write generation (index_gen).
func GraphGen(ix *Indexer) int64 { return ix.indexGen("graph") }

// NeighborsGen is the neighbour lists' write generation (index_gen).
func NeighborsGen(ix *Indexer) int64 { return ix.indexGen("neighbors") }

// OldStyleApply is a targeted forget as a hug from before t0qap9 wrote it
// (v0.7.108 ApplyNative): in one transaction on ix's own connection, the
// changed units, then the concept graph updated and saved, then the
// neighbour lists updated, all directly, with no queue and no generation
// check. The tests use it as the old hug that writes during a current
// pass's compute window (crab ruling 1).
func OldStyleApply(ix *Indexer, path string, before, after ingest.FileStat, changed []ingest.NativeMemory) error {
	if _, err := ix.DB.Exec(`BEGIN IMMEDIATE`); err != nil {
		return err
	}
	err := func() error {
		var id int64
		if err := ix.DB.QueryRow(`SELECT id FROM sources WHERE kind='native' AND path=?`, path).Scan(&id); err != nil {
			return err
		}
		var deltas []UnitDelta
		var dirty []int64
		units := map[int64]bool{}
		var st Stats
		for _, m := range changed {
			w := prepare(nativeCandidate(m))
			var uid int64
			var ident string
			if err := ix.DB.QueryRow(`SELECT id, ident FROM units WHERE source_id=? AND key=?`, id, m.ID).Scan(&uid, &ident); err != nil {
				return err
			}
			w.had, w.oldID, w.oldIdent, w.noQueue = true, uid, ident, true
			old, err := ix.unitConcepts(uid)
			if err != nil {
				return err
			}
			if _, err := ix.writeUnit(id, w, &st); err != nil {
				return err
			}
			cur, err := ix.unitConcepts(uid)
			if err != nil {
				return err
			}
			if !m.Active {
				cur = nil
			}
			deltas = append(deltas, UnitDelta{Old: old, New: cur})
			dirty = append(dirty, uid)
			units[uid] = true
		}
		g, err := ix.loadGraph()
		if err != nil {
			return err
		}
		g.Update(deltas)
		if err := ix.saveGraph(g, units); err != nil {
			return err
		}
		if err := ix.UpdateNeighbors(dirty, nil); err != nil {
			return err
		}
		return ix.DB.SetSourceStat(id, after.Mtime, after.Size)
	}()
	if err != nil {
		ix.DB.Exec(`ROLLBACK`)
		return err
	}
	_, err = ix.DB.Exec(`COMMIT`)
	return err
}

// SetAfterWalk sets the hook between IndexFiles' listing and its stats.
func SetAfterWalk(f func()) { afterWalk = f }

// SetBeforeFinish sets the hook that runs after a build's passes and before
// its switch (exj7gq tests change files there).
func SetBeforeFinish(f func()) { beforeFinish = f }

// SetPlannedLists sets the hook that sees how many neighbour lists each
// neighbour step plans (the work the carried lists save).
func SetPlannedLists(f func(n int)) { plannedLists = f }

// DefaultVisitKeys is visitKeys on a graph with no injected schedule: the
// order production walks the frontier and the candidate communities in.
func DefaultVisitKeys(ids []int) []int {
	m := make(map[int]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}
	return visitKeys(&Graph{}, m)
}
