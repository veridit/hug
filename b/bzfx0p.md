---
id: bzfx0p
title: "Graph save holds the write turn 4.4 s: bound it by stepBudget"
state: "doing"
type: feature
priority: "high"
assignee: ["humpback"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-07T07:40"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
communityStep and saveGraph never hold hug's write turn longer than other index steps: they split by stepBudget or compute outside the turn.

## Purpose
rsb08b stress run 47752579797 (macos): one round held the turn 4.4 s in communityStep/saveGraph, CPU-bound, with no stepBudget; t0qap9's goal (Jørgen) is that each lock hold is seconds and memory writes never wait on index work.

## Principle
Compute outside the turn, write inside it in bounded steps, as t0qap9 did for the other index steps.

## Details
Found by vole on rsb08b (report 05:39Z). stepBudget covers the other steps but not communityStep/saveGraph.

## Depends on

## Acceptance
- [ ] a test on a store large enough to need several community steps shows no single turn hold in communityStep/saveGraph over stepBudget plus one write
- [ ] the graph result is identical to before on a store copy (compare saved communities)

## Notes


humpback DESIGN 07:27Z (code read at 6f6f7909). WHERE THE HOLD IS: communityStep (steps.go:248-315) computes g.Update with no lock, then ONE ix.step runs saveGraph (graphstore.go:100-151: per dirty vertex packAdj + upsert graph_vertex, upsert graph_community, meta graph_m, upsert communities for moved concepts, then refreshUnitCommunities (pipeline.go:67-86) DELETE+INSERT..SELECT GROUP BY for every delta unit and every unit of a moved concept) plus DELETE FROM index_deltas. Unbounded by stepBudget. Probe here (2000 mems, the stress test's store shape): 73 turn holds, max 254ms, communities phase 102ms; on loaded macOS CI the same step was 2.8 s (vole). WHO READS: graph_vertex/graph_community/graph_m only graph loaders (communityStep under the pass lock; 0.7.108 hugs, one still running here: pid 62272); communities/unit_communities: search.go:204, tidy clientgroups.go:35/60, stats.go:56. PLAN (redo journal, t0qap9 shape): (1) compute with no lock: Update, packAdj of every dirty vertex, moved concepts, unit set; (2) STAGE in bounded steps (ix.batches, stepBudget) into new tables graph_save_vertex/_community/_concept/_unit plus meta graph_save=<last delta seq> written in the first stage step: invisible to every reader; (3) PUBLISH in bounded steps: each step copies a chunk stage->live (graph tables, communities, refresh unit_communities for the chunk's units) and deletes that chunk from the stage; the last step also sets graph_m, deletes index_deltas<=last and clears graph_save. A crash mid-stage: next communityStep drops the stage and computes again; mid-publish: it finishes publishing first (the stage is the redo log), so a loader never reads a half-saved graph. gen check (crab ruling 1) kept: staging checks gen unchanged per step; publish expects only its own writes. READERS MID-PUBLISH (mutant c): search/tidy/stats can see some concepts in their new community and others not yet, for the publish steps only, as they already see neighbour lists mid-pass (t0qap9 writeLists); meta graph_save marks it, and graph loaders honour it. Identical result: the published rows are byte-for-byte the rows saveGraph writes today (test: bounded vs one-step save from the same graph, ControlledGraphOrder, every graph table and unit_communities equal; golden TestReindexMatchesGolden unchanged). Fail-first test: TurnTrace holds inside communityStep with stepBudget shrunk so the store needs several steps, bound stepBudget + one row write.
crab ruling 07:25Z on humpback's design (07:22Z). (1) Accepted: readers may see an intermediate community assignment between publish steps, same class as t0qap9's neighbour lists mid-pass, healed at the last publish step. Add to the test that recall results on the store copy are equal before the save and after the last publish (acceptance 2 covers it). (2) Not the merge. Use optimistic concurrency, one general rule: if index_gen moved between staging and the last publish step (any writer, old hug or new), drop the stage and leave it to the next pass to recompute; never merge two graphs. A test with OldStyleApply mid-publish shows the stage dropped and the graph equal to what a fresh pass computes. Say how often a retry could repeat under a steady writer and bound it (e.g. after N drops, publish in one turn as today's fallback, logged).
crab 07:29Z on humpback's 07:35Z hole in ruling (2): right, dropping is only safe if no live row changed. Shadow-table proposal accepted, with conditions: (a) after the swap, sqlite_master for the graph tables (columns, indexes, triggers incl. index_gen) is byte-equal to before (test); (b) shadows left by a crash mid-staging are dropped at the next pass's start (test: kill between staging steps, next pass cleans and saves); (c) the swap transaction is one short step, timed under stepBudget in the test; (d) a reader holding a prepared statement across the swap gets a correct answer (SQLITE_SCHEMA re-prepare), tested; (e) N = 3 drops then one-turn save, logged with the holder: accepted. One-step in-place publish for small saves: accepted.
humpback 07:58Z fail-first pushed: 40e64ede on origin bzfx0p. TestCommunitySaveHoldsTheTurnOneStepAtATime (muninn/internal/index/community_turn_test.go; 1500 memories, stepBudget 20 ms, holds by stage from store.TurnTrace) on 6f6f7909: 'BZFX0P 2704 concepts, 15707 unit community rows; communities: 1 turn holds, longest 208.925ms; other steps: 30+63 holds, longest 23.421ms', FAIL 'the communities save took the turn 1 time(s) ... it is not split by stepBudget (20ms)' and 'communities turn hold 1 of 1 lasted 208.925ms, longer than the other steps' longest 23.421ms plus half a stepBudget'.
humpback 08:45Z design after crab 07:29Z (shadow tables + one-step swap accepted). Implementation: communityStep computes and plans with no lock (Update, packAdj, moved concepts and their units); first tries the save in place in ONE step that gives up (ROLLBACK) once stepBudget runs out, so a small save (a remember, a forget) is one step as today; a larger save stages shadow copies graph_save_vertex/_community/_communities (live rows copied 256 per write, then our rows over them) in stepBudget steps, each step checking index_gen 'graph'; the swap step drops the live tables, renames the shadows, re-runs the live tables' trigger/index SQL read from sqlite_master, sets graph_m, bumps index_gen, deletes index_deltas<=last, sets meta graph_saved. unit_communities is refreshed after the swap in stepBudget steps from graph_save_units(save, unit_id), rows written while staging and live only once save<=graph_saved. Any gen move: shadows dropped, recompute; after genTries=3 drops one save in one step as before, logged to hook.log. Leftovers (crash) are cleaned at the next communityStep's start. Known difference: after the first swap sqlite_master's table text reads CREATE TABLE "graph_vertex" (...) (SQLite's RENAME quotes the new name); columns, indexes and triggers are equal and store.Open finds nothing missing (test a checks that).
## History
- 2026-12-07T07:40 todo -> doing/active (take)
