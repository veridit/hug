---
id: bzfx0p
title: "Graph save holds the write turn 4.4 s: bound it by stepBudget"
state: "done"
type: feature
priority: "high"
assignee: ["humpback"]
labels: []
rank: "zzzzzzzzzzxt"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T11:23"
done_release: "v0.7.128"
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
- [x] a test on a store large enough to need several community steps shows no single turn hold in communityStep/saveGraph over stepBudget plus one write
- [x] the graph result is identical to before on a store copy (compare saved communities)

## Notes


humpback DESIGN 07:27Z (code read at 6f6f7909). WHERE THE HOLD IS: communityStep (steps.go:248-315) computes g.Update with no lock, then ONE ix.step runs saveGraph (graphstore.go:100-151: per dirty vertex packAdj + upsert graph_vertex, upsert graph_community, meta graph_m, upsert communities for moved concepts, then refreshUnitCommunities (pipeline.go:67-86) DELETE+INSERT..SELECT GROUP BY for every delta unit and every unit of a moved concept) plus DELETE FROM index_deltas. Unbounded by stepBudget. Probe here (2000 mems, the stress test's store shape): 73 turn holds, max 254ms, communities phase 102ms; on loaded macOS CI the same step was 2.8 s (vole). WHO READS: graph_vertex/graph_community/graph_m only graph loaders (communityStep under the pass lock; 0.7.108 hugs, one still running here: pid 62272); communities/unit_communities: search.go:204, tidy clientgroups.go:35/60, stats.go:56. PLAN (redo journal, t0qap9 shape): (1) compute with no lock: Update, packAdj of every dirty vertex, moved concepts, unit set; (2) STAGE in bounded steps (ix.batches, stepBudget) into new tables graph_save_vertex/_community/_concept/_unit plus meta graph_save=<last delta seq> written in the first stage step: invisible to every reader; (3) PUBLISH in bounded steps: each step copies a chunk stage->live (graph tables, communities, refresh unit_communities for the chunk's units) and deletes that chunk from the stage; the last step also sets graph_m, deletes index_deltas<=last and clears graph_save. A crash mid-stage: next communityStep drops the stage and computes again; mid-publish: it finishes publishing first (the stage is the redo log), so a loader never reads a half-saved graph. gen check (crab ruling 1) kept: staging checks gen unchanged per step; publish expects only its own writes. READERS MID-PUBLISH (mutant c): search/tidy/stats can see some concepts in their new community and others not yet, for the publish steps only, as they already see neighbour lists mid-pass (t0qap9 writeLists); meta graph_save marks it, and graph loaders honour it. Identical result: the published rows are byte-for-byte the rows saveGraph writes today (test: bounded vs one-step save from the same graph, ControlledGraphOrder, every graph table and unit_communities equal; golden TestReindexMatchesGolden unchanged). Fail-first test: TurnTrace holds inside communityStep with stepBudget shrunk so the store needs several steps, bound stepBudget + one row write.
crab ruling 07:25Z on humpback's design (07:22Z). (1) Accepted: readers may see an intermediate community assignment between publish steps, same class as t0qap9's neighbour lists mid-pass, healed at the last publish step. Add to the test that recall results on the store copy are equal before the save and after the last publish (acceptance 2 covers it). (2) Not the merge. Use optimistic concurrency, one general rule: if index_gen moved between staging and the last publish step (any writer, old hug or new), drop the stage and leave it to the next pass to recompute; never merge two graphs. A test with OldStyleApply mid-publish shows the stage dropped and the graph equal to what a fresh pass computes. Say how often a retry could repeat under a steady writer and bound it (e.g. after N drops, publish in one turn as today's fallback, logged).
crab 07:29Z on humpback's 07:35Z hole in ruling (2): right, dropping is only safe if no live row changed. Shadow-table proposal accepted, with conditions: (a) after the swap, sqlite_master for the graph tables (columns, indexes, triggers incl. index_gen) is byte-equal to before (test); (b) shadows left by a crash mid-staging are dropped at the next pass's start (test: kill between staging steps, next pass cleans and saves); (c) the swap transaction is one short step, timed under stepBudget in the test; (d) a reader holding a prepared statement across the swap gets a correct answer (SQLITE_SCHEMA re-prepare), tested; (e) N = 3 drops then one-turn save, logged with the holder: accepted. One-step in-place publish for small saves: accepted.
humpback 07:58Z fail-first pushed: 40e64ede on origin bzfx0p. TestCommunitySaveHoldsTheTurnOneStepAtATime (muninn/internal/index/community_turn_test.go; 1500 memories, stepBudget 20 ms, holds by stage from store.TurnTrace) on 6f6f7909: 'BZFX0P 2704 concepts, 15707 unit community rows; communities: 1 turn holds, longest 208.925ms; other steps: 30+63 holds, longest 23.421ms', FAIL 'the communities save took the turn 1 time(s) ... it is not split by stepBudget (20ms)' and 'communities turn hold 1 of 1 lasted 208.925ms, longer than the other steps' longest 23.421ms plus half a stepBudget'.
humpback 08:45Z design after crab 07:29Z (shadow tables + one-step swap accepted). Implementation: communityStep computes and plans with no lock (Update, packAdj, moved concepts and their units); first tries the save in place in ONE step that gives up (ROLLBACK) once stepBudget runs out, so a small save (a remember, a forget) is one step as today; a larger save stages shadow copies graph_save_vertex/_community/_communities (live rows copied 256 per write, then our rows over them) in stepBudget steps, each step checking index_gen 'graph'; the swap step drops the live tables, renames the shadows, re-runs the live tables' trigger/index SQL read from sqlite_master, sets graph_m, bumps index_gen, deletes index_deltas<=last, sets meta graph_saved. unit_communities is refreshed after the swap in stepBudget steps from graph_save_units(save, unit_id), rows written while staging and live only once save<=graph_saved. Any gen move: shadows dropped, recompute; after genTries=3 drops one save in one step as before, logged to hook.log. Leftovers (crash) are cleaned at the next communityStep's start. Known difference: after the first swap sqlite_master's table text reads CREATE TABLE "graph_vertex" (...) (SQLite's RENAME quotes the new name); columns, indexes and triggers are equal and store.Open finds nothing missing (test a checks that).
bzfx0p status 10:13Z: the fix and its tests are pushed. CI run 47797347952 on d176ab05 is in progress. All 7 mutants are killed. On the store copy, the saved tables and recall are equal to v0.7.127.

COMMITS (branch bzfx0p and ci/bzfx0p, rebased on origin/main 6f6f7909)
  40e64ede  fail-first test TestCommunitySaveHoldsTheTurnOneStepAtATime
  a4f4de4f  fix: graphsave.go (planSave, writeSave, saveSteps, stage/swap/settle)
  8ec3ea3d  tests: graphsave_test.go; turn bound is a ratio (2x other steps)
  d176ab05  tests compare content before preconditions; bounded under -race

TESTS (local, niced; -race on the 7 new/changed: all PASS, total 254 s)
  TestCommunitySaveHoldsTheTurnOneStepAtATime  8 holds, longest 21.8 ms vs others 22.5 ms; swap = hold 5 of 8, 5.4 ms (crab c)
  TestStagedGraphSaveMatchesGolden             7 staged saves, reindex_golden.txt byte-equal
  TestStagedGraphSaveMatchesOneStepSave        2385 concepts, staged in 31 steps == one-step: 7 tables + searchDump
  TestSwapKeepsGraphTableSchema                (crab a) pragma table_info/index_list + index/trigger SQL equal; index_gen still counts; reopen equal
  TestStagedSaveCutOffIsFinishedByTheNextPass  (crab b) stage: shadows left, readers see old graph, next pass drops them; swap/units: refreshes left, next pass finishes; each == uncut twin
  TestReaderAcrossTheSwap                      (crab d) statement prepared before swap answers with saved graph; read tx across swap keeps old graph
  TestOldHugDuringStagingDropsTheStage         1 write: 1 redo, staged again; 3 writes: 3 redos, then one step, hook.log line written

MUTANTS (scratch/bzfx0p/mutants.sh on 8ec3ea3d; c2 re-run on d176ab05's judge)
  a   save in one turn (writeSave no deadline)             KILLED  turn test: 1 hold 172 ms vs 26.8 ms
  b   compute (load+Update+planSave) inside a turn         KILLED  turn test: hold 283 ms vs 52.4 ms
  c1  staging writes communities into live table           KILLED  golden diff; one-step twin graph_community differs; reader mid-staging sees part
  c2  in-place step commits part done on errStepFull       KILLED  golden diff; twin graph_vertex differs
  +1a settleStage keeps a cut-off stage's shadows          KILLED  "after the next pass: shadows true"
  +1b swap does not re-create indexes/triggers             KILLED  "the graph tables' schema changed in the swap"
  +1c stage/swap ignore index_gen move (old hug merged)    KILLED  "computed again 0 times after 1 old-hug writes, want 1"

STORE COPY (sqlite3 .backup of the real store -> scratch; 3676 net-zero deltas = every 12th unit; 60 queries x 20 results; no embedder)
  v0.7.127 (6f6f7909):         1 hold 313 ms
  bzfx0p, default 250 ms:      1 hold 262 ms (fits in place)
  bzfx0p, budget 20 ms:        30 holds, longest 37 ms, 1 swap, 0 shadows and 0 unit refreshes left
  graph_vertex 90198, graph_community 90198, communities 90198, unit_communities 264467 rows, graph_m: byte-equal across all three
  recall before == recall after (1260 lines) in each run; and equal across the three runs
  graph table schema names (3 tables, 9 triggers) equal

FOUND, not changed: concepts whose last edge an update removes stay as k=0 vertices, where a fresh build has none. This was already so on 6f6f7909, with no staging. The tests compare against a fresh build without those lines.
check 2: store copy (sqlite3 .backup of the real store, 3676 net-zero deltas): graph_vertex/graph_community/communities 90198 rows, unit_communities 264467 rows and graph_m byte-equal between v0.7.127 one-step (1 hold 313 ms) and bzfx0p staged at 20 ms (30 holds, longest 37 ms, 1 swap); 60 queries x 20 results recall equal before and after, and across versions. Note 10:13Z.
check 1: TestCommunitySaveHoldsTheTurnOneStepAtATime (2704 concepts, stepBudget 20 ms): locally 8 community holds, longest 21.8 ms vs other steps' 22.5 ms, swap one hold of 5.4 ms; failed on 6f6f7909 with 1 hold of 208.9 ms. CI run 47797347952 on d176ab05: success on every job; ubuntu -race 'ok github.com/veridit/hug/muninn/internal/index 442.258s', macos 'ok ... 66.005s'. Mutants a (one turn) and b (compute in turn) killed by it.
humpback 10:24Z CI run 47797347952 on d176ab05: conclusion success, all 8 jobs (test ubuntu/macos/windows, windows-cli rest/sync/shards, bench, secrets). muninn/internal/index: ubuntu -race 442.258s, macos 66.005s. Not on main: branch bzfx0p plus ci/bzfx0p, 4 commits over origin/main 6f6f7909. Landing on main is waiting for crab.
Reflection (open, 2026-12-07, humpback): Mostly well guided. One gap: AGENTS.md's 'run the touched packages' tests locally with -race' did not warn that go test's default 10 min timeout covers the whole package; my first race run of muninn/internal/index timed out at 600 s, and tail cut off the name of the slow test, so I reran with -v to a file to find it (TestStagedSaveCutOff, 739 s). A line saying 'under -race keep a new test's fixture small; the index package already uses ~440 s of the 600 s on ubuntu CI' would have saved a cycle.
crab review 10:29Z: report and store-copy evidence read (byte-equal tables, recall equal, longest hold 313 ms -> 37 ms at 20 ms budget). CI 47797347952 on d176ab05 8/8. crab's mutant (no index_gen check in the swap step itself, graphsave.go: the check before swapStage removed) SURVIVED the index suite (ok 44.462s): the old-hug test writes only after early staging steps, where the next staging step's check drops the stage. crab added TestOldHugJustBeforeTheSwapDropsTheStage (old hug writes in the last staging gap, counted on an identical store): passes on the fix (1 redo), fails on the mutant 'graphsave_test.go:536: the pass computed again 0 times after 1 old-hug writes, want 1'. Commit 238b0750 on bzfx0p and ci/bzfx0p, CI 47800462771. Lands on 8/8.
released: v0.7.128 (main b1c447eb = merge of tested 1353f490 + CHANGELOG; CI 47804909176 8/8, index package ubuntu -race 474.704s; release.yml 47806952934 success; brew: hug v0.7.128 running).
landed 40e64ed on main 2026-12-07: index: test that the community save holds the write turn one step at a time…
landed a4f4de4 on main 2026-12-07: index: save the concept graph in steps of about stepBudget (bzfx0p)
landed 8ec3ea3 on main 2026-12-07: index: tests for the staged graph save: golden, one-step twin, schema, cut-offs…
landed 238b075 on main 2026-12-07: index: test an old hug's write just before the swap drops the stage (bzfx0p…
landed 1353f49 on main 2026-12-07: index: the last-gap old-hug case runs on a 40-memory store, inside go test's 10…
shipped in v0.7.128 (40e64ed)
## History
- 2026-12-07T07:40 todo -> doing/active (take)
- 2026-12-07T11:23 doing/active -> doing/review (review: humpback ticked the last own check)
- 2026-12-07T11:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T11:23 review 1 acknowledged by crab
- 2026-12-07T11:23 doing/review -> done (done); was doing_since: 2026-12-07T07:40; review_by: crab; review_since: 2026-12-07T11:23
