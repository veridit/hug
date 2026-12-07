package index

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Saving the concept graph in bounded steps (bzfx0p). A DF-Louvain update
// is computed with no lock (communityStep); writing it back used to be one
// write step of any length: rsb08b stress run 47752579797 held the write
// turn 2.8 s in it while a remember waited 4.4 s. Now:
//
//   - A save that fits in one stepBudget is written in place in one step,
//     as before (a remember's or a forget's few concepts).
//   - A larger save is staged: shadow copies of the three graph tables
//     (graph_vertex, graph_community, communities) are filled in stepBudget
//     steps, the live rows first and the update's rows over them, and one
//     short step swaps them in (DROP live, RENAME shadow, the live table's
//     indexes and triggers made again from their stored SQL) with graph_m
//     and the applied deltas. Until that step every reader and every graph
//     loader sees the graph as it was; after it, the whole update.
//   - unit_communities (per-unit counts by community, derived from
//     unit_concepts and communities) is refreshed after the swap in
//     stepBudget steps from graph_save_units. Recomputing a unit's rows is
//     idempotent, so a crash only leaves refreshes for the next step.
//
// Another writer of the graph (a hug from before t0qap9) is seen by
// index_gen 'graph', checked in every step: the stage is dropped and the
// update computed again from the graph as stored then (crab 2026-12-07,
// bzfx0p). Never two graphs merged. After genTries drops the save is
// computed and written in one step, as before t0qap9, and logged.

// graphTables are the live concept graph tables, their shadows and keys.
var graphTables = []struct{ live, shadow, key string }{
	{"graph_vertex", "graph_save_vertex", "concept_id"},
	{"graph_community", "graph_save_community", "community_id"},
	{"communities", "graph_save_communities", "concept_id"},
}

// graphSave is one computed update's rows, ready to write.
type graphSave struct {
	vertices []savedVertex // degree or adjacency changed, by id
	comms    []savedComm   // community total changed, by id
	concepts []savedComm   // concept moved community (or is new), by id
	m        string        // meta graph_m
	units    []int64       // units whose community counts are refreshed
}

type savedVertex struct {
	id  int
	k   float64
	adj []byte
}

type savedComm struct {
	id int
	v  float64 // sum_tot, or the community id of a concept
}

// planSave packs an update's writes: what saveGraph wrote, in its order.
// Pure CPU plus reads of unit_concepts: no lock.
func (ix *Indexer) planSave(g *Graph, units map[int64]bool) (*graphSave, error) {
	if g.err != nil {
		return nil, g.err
	}
	s := &graphSave{m: strconv.FormatFloat(g.M, 'g', -1, 64)}
	for _, v := range sortedKeys(g.dirty) {
		blob, err := packAdj(g.Adj[v])
		if err != nil {
			return nil, fmt.Errorf("concept %d: %w", v, err)
		}
		s.vertices = append(s.vertices, savedVertex{v, g.K[v], blob})
	}
	for _, c := range sortedKeys(g.SumTot) {
		if old, ok := g.sumTot0[c]; ok && old == g.SumTot[c] {
			continue
		}
		s.comms = append(s.comms, savedComm{c, g.SumTot[c]})
	}
	var moved []string
	for _, v := range sortedKeys(g.dirty) { // a move or a new vertex marks it dirty
		if old, ok := g.comm0[v]; ok && old == g.Community[v] {
			continue
		}
		s.concepts = append(s.concepts, savedComm{v, float64(g.Community[v])})
		moved = append(moved, strconv.Itoa(v))
	}
	all := make(map[int64]bool, len(units))
	for u := range units {
		all[u] = true
	}
	for start := 0; start < len(moved); start += 500 {
		rows, err := ix.DB.Query(`SELECT DISTINCT unit_id FROM unit_concepts WHERE concept_id IN (` +
			strings.Join(moved[start:min(start+500, len(moved))], ",") + `)`)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var u int64
			rows.Scan(&u)
			all[u] = true
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	for u := range all {
		s.units = append(s.units, u)
	}
	slices.Sort(s.units)
	return s, nil
}

// unitChunk is how many units one refresh write covers.
const unitChunk = 100

// errStepFull ends a write that did not fit in its step: the step rolls
// back and the save is staged instead.
var errStepFull = errors.New("index: the save does not fit in one step")

// writeSave writes s into the live tables, inside the caller's step. With
// a non-zero deadline it gives up with errStepFull once a write ends after
// it, so the step holds the turn about stepBudget plus one write.
func (ix *Indexer) writeSave(s *graphSave, deadline time.Time) error {
	full := func() bool { return !deadline.IsZero() && time.Now().After(deadline) }
	for _, v := range s.vertices {
		end := beginWrite()
		err := ix.putVertex("graph_vertex", v)
		end()
		if err != nil {
			return err
		}
		if full() {
			return errStepFull
		}
	}
	for _, c := range s.comms {
		end := beginWrite()
		err := ix.putComm("graph_community", c)
		end()
		if err != nil {
			return err
		}
		if full() {
			return errStepFull
		}
	}
	if err := ix.DB.SetMeta("graph_m", s.m); err != nil {
		return err
	}
	for _, c := range s.concepts {
		end := beginWrite()
		err := ix.putConcept("communities", c)
		end()
		if err != nil {
			return err
		}
		if full() {
			return errStepFull
		}
	}
	for start := 0; start < len(s.units); start += unitChunk {
		end := beginWrite()
		err := ix.refreshUnits(s.units[start:min(start+unitChunk, len(s.units))])
		end()
		if err != nil {
			return err
		}
		if start+unitChunk < len(s.units) && full() {
			return errStepFull
		}
	}
	return nil
}

func (ix *Indexer) putVertex(table string, v savedVertex) error {
	_, err := ix.DB.Exec(`INSERT INTO `+table+`(concept_id, k, adj) VALUES(?,?,?)
	  ON CONFLICT(concept_id) DO UPDATE SET k=excluded.k, adj=excluded.adj`, v.id, v.k, v.adj)
	return err
}

func (ix *Indexer) putComm(table string, c savedComm) error {
	_, err := ix.DB.Exec(`INSERT INTO `+table+`(community_id, sum_tot) VALUES(?,?)
	  ON CONFLICT(community_id) DO UPDATE SET sum_tot=excluded.sum_tot`, c.id, c.v)
	return err
}

func (ix *Indexer) putConcept(table string, c savedComm) error {
	_, err := ix.DB.Exec(`INSERT INTO `+table+`(concept_id, community_id) VALUES(?,?)
	  ON CONFLICT(concept_id) DO UPDATE SET community_id=excluded.community_id`, c.id, int(c.v))
	return err
}

func (ix *Indexer) refreshUnits(ids []int64) error {
	m := make(map[int64]bool, len(ids))
	for _, u := range ids {
		m[u] = true
	}
	return ix.refreshUnitCommunities(m)
}

// saveStepDone, when set (tests), runs after each committed step of a
// staged save ("stage", "swap", "units"), with the turn let go: another
// writer's or reader's moment. An error cuts the save off there, as a
// crash would.
var saveStepDone func(kind string) error

// saveWrite, when set (tests), is called as each write of a concept graph
// save begins (one row of writeSave or one staging op, the swap, one chunk
// of unit refreshes); the func it returns, as that write ends. A step
// checks its stepBudget only between writes, so the test can judge each
// turn hold by its own writes' times (gwgncy).
var saveWrite func() (end func())

func beginWrite() func() {
	if saveWrite == nil {
		return func() {}
	}
	return saveWrite()
}

// saveSteps writes s and deletes the deltas up to last: in place in one
// step when it fits, else staged and swapped. gen is the graph's write
// generation read before the graph was loaded. It reports moved when
// another writer changed the graph first: nothing of s was written then.
func (ix *Indexer) saveSteps(ctx context.Context, s *graphSave, gen, last int64) (moved bool, err error) {
	clearDeltas := func() error {
		_, err := ix.DB.Exec(`DELETE FROM index_deltas WHERE seq<=?`, last)
		return err
	}
	err = ix.step(ctx, func() error {
		if ix.indexGen("graph") != gen {
			moved = true
			return nil
		}
		if err := ix.writeSave(s, time.Now().Add(stepBudget)); err != nil {
			return err
		}
		return clearDeltas()
	})
	if moved || !errors.Is(err, errStepFull) {
		return moved, err
	}
	// Too big for one step: stage it.
	ops := ix.stageOps(s)
	i := 0
	for i < len(ops) {
		if err := ix.step(ctx, func() error {
			if ix.indexGen("graph") != gen {
				moved = true
				return ix.dropStage()
			}
			t := time.Now()
			for i < len(ops) {
				end := beginWrite()
				done, err := ops[i]()
				end()
				if err != nil {
					return err
				}
				if done {
					i++
				}
				if i < len(ops) && time.Since(t) > stepBudget {
					return nil
				}
			}
			return nil
		}); err != nil || moved {
			return moved, err
		}
		if err := ix.saveGap(ctx, "stage"); err != nil {
			return false, err
		}
	}
	if err := ix.step(ctx, func() error {
		if ix.indexGen("graph") != gen {
			moved = true
			return ix.dropStage()
		}
		end := beginWrite()
		err := ix.swapStage()
		end()
		if err != nil {
			return err
		}
		if err := ix.DB.SetMeta("graph_m", s.m); err != nil {
			return err
		}
		return clearDeltas()
	}); err != nil || moved {
		return moved, err
	}
	if err := ix.saveGap(ctx, "swap"); err != nil {
		return false, err
	}
	return false, ix.refreshSavedUnits(ctx)
}

// saveGap lets the turn go between two steps of a staged save.
func (ix *Indexer) saveGap(ctx context.Context, kind string) error {
	if saveStepDone != nil {
		if err := saveStepDone(kind); err != nil {
			return err
		}
	}
	if !ix.DB.HasTurn(ctx) {
		time.Sleep(stepGap)
	}
	return nil
}

// stageOps are a staged save's writes, in order: make the shadows, copy
// the live rows into them, write s's rows over them, and list the units
// to refresh after the swap. An op reports done when it has no more to do.
func (ix *Indexer) stageOps(s *graphSave) []func() (bool, error) {
	once := func(f func() error) func() (bool, error) {
		return func() (bool, error) { return true, f() }
	}
	ops := []func() (bool, error){once(ix.makeStage)}
	for _, t := range graphTables {
		t := t
		after := int64(-1 << 62)
		ops = append(ops, func() (bool, error) {
			res, err := ix.DB.Exec(`INSERT INTO `+t.shadow+` SELECT * FROM `+t.live+
				` WHERE `+t.key+`>? ORDER BY `+t.key+` LIMIT 256`, after)
			if err != nil {
				return false, err
			}
			if n, _ := res.RowsAffected(); n < 256 {
				return true, nil
			}
			return false, ix.DB.QueryRow(`SELECT max(` + t.key + `) FROM ` + t.shadow).Scan(&after)
		})
	}
	for _, v := range s.vertices {
		v := v
		ops = append(ops, once(func() error { return ix.putVertex("graph_save_vertex", v) }))
	}
	for _, c := range s.comms {
		c := c
		ops = append(ops, once(func() error { return ix.putComm("graph_save_community", c) }))
	}
	for _, c := range s.concepts {
		c := c
		ops = append(ops, once(func() error { return ix.putConcept("graph_save_communities", c) }))
	}
	for start := 0; start < len(s.units); start += 256 {
		ids := s.units[start:min(start+256, len(s.units))]
		ops = append(ops, once(func() error {
			var sb strings.Builder
			for i, u := range ids {
				if i > 0 {
					sb.WriteByte(',')
				}
				fmt.Fprintf(&sb, "(%d)", u)
			}
			_, err := ix.DB.Exec(`INSERT OR IGNORE INTO graph_save_units(unit_id) VALUES ` + sb.String())
			return err
		}))
	}
	return ops
}

// makeStage creates empty shadows with the live tables' columns.
func (ix *Indexer) makeStage() error {
	if err := ix.dropStage(); err != nil {
		return err
	}
	for _, t := range graphTables {
		var def string
		if err := ix.DB.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name=?`, t.live).Scan(&def); err != nil {
			return fmt.Errorf("graph table %s: %w", t.live, err)
		}
		i := strings.IndexByte(def, '(')
		if i < 0 {
			return fmt.Errorf("graph table %s: no columns in %q", t.live, def)
		}
		if _, err := ix.DB.Exec(`CREATE TABLE ` + t.shadow + ` ` + def[i:]); err != nil {
			return err
		}
	}
	return nil
}

// dropStage drops the shadows and the units listed for them.
func (ix *Indexer) dropStage() error {
	for _, t := range graphTables {
		if _, err := ix.DB.Exec(`DROP TABLE IF EXISTS ` + t.shadow); err != nil {
			return err
		}
	}
	_, err := ix.DB.Exec(`DELETE FROM graph_save_units`)
	return err
}

// swapStage puts the shadows in place of the live tables, inside the
// caller's step: each live table's indexes and triggers (index_gen) are
// read, the table dropped, the shadow renamed to its name, and the
// indexes and triggers made again from the same SQL. The graph's write
// generation moves, as any write of the graph moves it.
func (ix *Indexer) swapStage() error {
	for _, t := range graphTables {
		rows, err := ix.DB.Query(`SELECT sql FROM sqlite_master WHERE tbl_name=? AND type IN ('index','trigger') AND sql IS NOT NULL ORDER BY type, name`, t.live)
		if err != nil {
			return err
		}
		var defs []string
		for rows.Next() {
			var d string
			rows.Scan(&d)
			defs = append(defs, d)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, q := range append([]string{`DROP TABLE ` + t.live, `ALTER TABLE ` + t.shadow + ` RENAME TO ` + t.live}, defs...) {
			if _, err := ix.DB.Exec(q); err != nil {
				return fmt.Errorf("swap %s: %s: %w", t.live, q, err)
			}
		}
	}
	_, err := ix.DB.Exec(`INSERT INTO index_gen(name, n) VALUES('graph', 1) ON CONFLICT(name) DO UPDATE SET n=n+1`)
	return err
}

// stageLeft reports shadows a staged save left (it was cut off before its
// swap) and units listed for a refresh not yet done. A read, no lock.
func (ix *Indexer) stageLeft() (shadows, units bool) {
	var n int
	ix.DB.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('graph_save_vertex','graph_save_community','graph_save_communities')`).Scan(&n)
	var one int
	return n > 0, ix.DB.QueryRow(`SELECT 1 FROM graph_save_units LIMIT 1`).Scan(&one) == nil
}

// refreshSavedUnits refreshes the community counts of the units a swapped
// save listed, in stepBudget steps, each deleting what it did.
func (ix *Indexer) refreshSavedUnits(ctx context.Context) error {
	for {
		done := false
		if err := ix.step(ctx, func() error {
			t := time.Now()
			for {
				end := beginWrite()
				n, err := ix.refreshListedUnits()
				end()
				if err != nil {
					return err
				}
				if n == 0 {
					done = true
					return nil
				}
				if time.Since(t) > stepBudget {
					return nil
				}
			}
		}); err != nil {
			return err
		}
		if err := ix.saveGap(ctx, "units"); err != nil || done {
			return err
		}
	}
}

// refreshListedUnits refreshes the first unitChunk units listed in
// graph_save_units and deletes them from the list, inside the caller's
// step. It reports how many it did.
func (ix *Indexer) refreshListedUnits() (int, error) {
	rows, err := ix.DB.Query(`SELECT unit_id FROM graph_save_units ORDER BY unit_id LIMIT ?`, unitChunk)
	if err != nil {
		return 0, err
	}
	var ids []int64
	for rows.Next() {
		var u int64
		rows.Scan(&u)
		ids = append(ids, u)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(ids) == 0 {
		return 0, err
	}
	if err := ix.refreshUnits(ids); err != nil {
		return 0, err
	}
	_, err = ix.DB.Exec(`DELETE FROM graph_save_units WHERE unit_id<=?`, ids[len(ids)-1])
	return len(ids), err
}

// saveInOneStep is the save after genTries drops: the graph is loaded,
// updated and written in one step, under the turn, so no other writer
// can move it meanwhile. It is logged: it holds the turn as long as the
// whole update takes, which bzfx0p otherwise avoids.
func (ix *Indexer) saveInOneStep(ctx context.Context, deltas []UnitDelta, units map[int64]bool, last int64) error {
	t0 := time.Now()
	var loads int
	err := ix.step(ctx, func() error {
		g, err := ix.loadGraph()
		if err != nil {
			return err
		}
		g.Update(deltas)
		loads = g.Loads
		s, err := ix.planSave(g, units)
		if err != nil {
			return err
		}
		if err := ix.dropStage(); err != nil {
			return err
		}
		if err := ix.writeSave(s, time.Time{}); err != nil {
			return err
		}
		_, err = ix.DB.Exec(`DELETE FROM index_deltas WHERE seq<=?`, last)
		return err
	})
	ix.mu.Lock()
	ix.GraphLoads += loads
	ix.mu.Unlock()
	if err == nil {
		ix.hookLog(fmt.Sprintf("concept graph saved in one step after another writer changed it %d times during a staged save: %d deltas, held the write turn %.1f s (bzfx0p)",
			genTries, len(deltas), time.Since(t0).Seconds()))
	}
	return err
}

// hookLog appends a line to hook.log beside the database.
func (ix *Indexer) hookLog(msg string) {
	if ix.DB.Path == "" {
		return
	}
	if f, err := os.OpenFile(filepath.Join(filepath.Dir(ix.DB.Path), "hook.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), msg)
		f.Close()
	}
}

// settleStage finishes what an earlier save left, before a new one loads
// the graph: shadows of a staged save cut off before its swap are dropped
// (the live graph never saw them, and its deltas are still queued), and a
// swapped save's unit refreshes are done.
func (ix *Indexer) settleStage(ctx context.Context) error {
	shadows, units := ix.stageLeft()
	if shadows {
		return ix.step(ctx, ix.dropStage)
	}
	if units {
		return ix.refreshSavedUnits(ctx)
	}
	return nil
}
