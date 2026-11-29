---
id: t0qap9
title: "No hug holds a memory lock while computing: index work runs outside both locks"
state: "doing"
type: bug
priority: "high"
assignee: ["dolphin"]
labels: []
group: ""
rank: "0000003"
created: 2026-11-25
updated: 2026-11-25
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
parent: "9taa9d"
doing_since: "2026-11-27T15:47"
---

## Goal
Memory writes never wait on index work: compute runs outside the write turn and SQLite lock; each lock hold is seconds.

## Purpose
hedgehog 2026-11-26 on a store copy: a full reindex held the SQLite write lock 297.5 s in one stretch (4m30 of it neighbour lists), and holds hug's write turn the whole pass, so remember, forget and capture wait up to 20 min.

## Principle
Compute without locks, write in short steps. Keep the neighbour lists and topic groups exactly as today (same results); change only when and how they are written. Jørgen 2026-11-26: hold the locks short and fix all the other findings.

## Details
Findings to fix (hedgehog note above): (1) App.Reindex holds the write turn for the whole pass, embed included (app/app.go:164-191); (2) Ollama embed calls run inside the transaction (EmbedDirty); (3) a remember runs a full Reindex after its write (binding.go:778, 839); (4) UpdateNeighbors does per-unit SQL inside the pass (pipeline.go:528-705); (5) Run wraps the whole pass in one BEGIN IMMEDIATE (pipeline.go:203-230). Community detection (DF-Louvain) needs all of a pass's concept deltas at once: compute in memory, then write. Once the index lives in its own database (sibling task under b8mk9s), the full rebuild builds beside and swaps; this task makes the incremental path short-locked in either layout.

## Depends on

## Acceptance
- [ ] ~~On a store copy, a full reindex never holds the write lock longer than 5 s at a time (measured, numbers noted)~~ (not relevant: replaced by check 3, which also covers the write turn, crab, 2026-11-26)
- [ ] ~~A memory write from another process during a full reindex succeeds within 5 s (test)~~ (not relevant: replaced by check 4, crab, 2026-11-26)
- [ ] On a store copy, a full reindex never holds the SQLite write lock or the write turn longer than 5 s at a time (lockprobe, numbers noted)
- [ ] A remember from another process during a full reindex succeeds within 5 s (test)
- [x] No embed call runs inside a write transaction or under the write turn (test)
- [x] A remember no longer runs a full reindex; it indexes only what it wrote (test)
- [ ] Neighbour lists and topic groups after a reindex equal today's on the same store (test)

## Notes


hedgehog: baseline measured on store copy (vrx1ja clone, hug v0.7.116): one write-lock hold 297.5 s (lockprobe n_stretches 1), index 4m57s, neighbors=4m30s. Designing batched commits now.
hedgehog, stopped on crab's word (2026-11-26 07:26Z, Jørgen is reconsidering the design). No code was written or committed. Worktree /Users/jhf/.jcode/scratch/wt-t0qap9 (branch t0qap9, at origin/main 29ced89c v0.7.116) is clean and left as is.

MEASURED (store copy: APFS clone of vrx1ja-store at a new path, so the native source is new: every native unit was added and the old source pruned; hug v0.7.116 hug-base; GOMAXPROCS=4 nice 19; load about 24). Tools: /Users/jhf/.jcode/scratch/t0qap9/run-full.sh BIN TAG and lockprobe.py (tries BEGIN IMMEDIATE with no wait every 50 ms, records the stretches someone else held the lock).
- `hug mem index`: 'sources scanned=1 skipped=0 | units added=22064 changed=0 removed=0 unchanged=0 | embedded=0 reused=38649 | 4m57.198s sources=21.61s communities=5.137s embed=423ms neighbors=4m30.027s', wall 299.797 s.
- lockprobe: one stretch, longest_s 297.499, n_stretches 1 (probe-base.json). The whole pass is one write-lock hold.
- Store sizes: 80,973 active units; qvecs 38,654 rows (about 30 MB, all on the current pipeline_hash); neighbors 1,295,568 rows; graph_vertex 87,210 rows (12 MB adj); concepts and communities 87,210 each; unit_communities 604k; unit_concepts 2.3M.
- Read costs on the copy: every full-table select used by a pass (active vectors, all neighbors, communities) under 0.8 s; DELETE FROM neighbors about 0.68 s.
NOT MEASURED: the CPU vs SQL split inside neighbors=4m30s. No profile was taken. What follows on it is from reading the code, not timing.

WHERE THE ONE TRANSACTION IS: muninn/internal/index/pipeline.go Run (lines 202-242): BEGIN IMMEDIATE, ix.run, COMMIT; store.Open caps the pool at one connection (store.go:297 SetMaxOpenConns(1)), so the BEGIN brackets every statement of the pass. The comment says why: per-statement fsyncs were 92% of cold indexing. Inside it, in order: moveGraph (gob to tables, once), source_recipe reset, IndexJcode/IndexNative/IndexMarkdown (UpsertUnit, setUnitConcepts, SetUnitAnchors per changed unit), prunedSources, BackfillAnchors when anchor_recipe changed (DELETE FROM unit_anchors then re-insert for every active unit, pipeline.go:392-426), applyDeltas (DF-Louvain, saveGraph), EmbedDirty (Ollama calls INSIDE the transaction, embed.BatchSize 32 per call; MaxEmbed caps it, 8 in ensureFresh main.go:288, 1 in capture.go:123), then UpdateNeighbors.

UpdateNeighbors (pipeline.go:528-705), for this run's frontier (22,064 dirty units plus the pruned source's removed units), from the code:
- SQL, per unit: detach loop does one SELECT unit_id FROM neighbors WHERE nbr_id=? and one DELETE ... WHERE unit_id=? OR nbr_id=? for every dirty and removed unit (lines 561-575).
- CPU: topK over all 38.6k vectors for every dirty and refill unit, parallel across cores (lines 599-604).
- SQL, per list: writeList for each recomputed list: SAVEPOINT, DELETE, one multi-row INSERT, RELEASE (lines 739-812).
- SQL then CPU: reads all 1.3M neighbor rows into memory (line 642), then offers every active dirty unit to every other list: about 38.6k lists x 22k offers DotQ, plus a linear slices.IndexFunc per offer (lines 662-696). This is the likely bulk; unverified.
- SQL: writeList again for every changed list.
- pipeline switch (new model or prompt): DELETE FROM neighbors and every active unit becomes dirty (pipeline.go:350-367).

WHO READS THE NEIGHBORS TABLE:
- search.go:584 Searcher.RelatedIn: SELECT nbr_id, sim FROM neighbors WHERE unit_id=? ORDER BY sim DESC (related memories).
- tidy/tidy.go:211 ReadGraph: SELECT unit_id,nbr_id,sim FROM neighbors ORDER BY unit_id,sim DESC,nbr_id, in a tx.
- app/stats.go:57: count for hug mem stats.
- index itself (UpdateNeighbors, above); scopetest/fixture.go:157 inserts rows in tests.

THE WRITE TURN, A SECOND LOCK: App.Reindex (app/app.go:164-191) takes the flock write turn (store/turn.go, <db>.write.lock plus <db>.writer holder JSON) for the whole pass, embed included, then reindexMu, then the SQLite lock. Every memory write flow waits on that turn: RememberPlaced (binding.go:669), forget (memories.go:44 and applyNative :193), rescope, tidy, correction, capture (capture.go:249/578/749), capture_audit. Waiters give up only after TurnStuckAfter = 20 min. So batching SQLite commits alone does not let a remember in: the turn must also be released between batches, or not held for the compute.
Also: remember itself runs a full Reindex after its write (binding.go:778, 839), so a remember on a store with pending work runs the whole pass under its own turn. ensureFresh/NoWait passes skip with ErrBusy instead of queueing (TryWriteTurn, then busy_timeout=0 BEGIN).

OTHER WRITE TRANSACTIONS FOUND:
- store.Open migrations under BEGIN IMMEDIATE (6gtv7a; read-first since v0.7.116, gives up after MigrateWait 5 s with ErrBusy).
- ApplyNative (pipeline.go:121-138), one tx per forget, scoped to that forget's units.
- MoveGraph (graphstore.go:322-344), one tx, once per store.
- capture_batch.go:225 and memories.go:110: txs that only UPDATE units SET active=0 and insert suppressed / capture_reinforcements rows.
- shortids.go:207 sid migration inside Open's tx.
None of these was timed.

STATE OF THE DESIGN WHEN STOPPED (not started in code): per-stage bounded commits; embedding outside any tx; neighbor work resumable through dirty markers; release turn and SQLite lock between batches. Open questions the redesign should settle: DF-Louvain applies all deltas at once, so batching sources changes community results unless deltas are kept until one graph update; per-batch reloads of vectors and neighbors cost under 0.8 s each on this store.
Test patterns to reuse: index/busy_test.go, knn_test.go (bruteNeighbors, neighborChurn), partial_neighbors_test.go, run/concurrent_writes_test.go (runCLI), testutil.FakeEmbedder; speed tests must call timing.Budget(t) (internal/repocheck/timing_test.go).
Checks 1 and 2 are not ticked.
dolphin: reading done, baseline binary bin/hug-main built from b5e4450c; writing the check-7 golden against unchanged code next, then the split of Run (lock-free compute, short turn+tx write batches, persistent pending set for crash-safe resume).
dolphin: check-7 golden committed (8cc05bc9, worktree branch t0qap9, 60/60 stable runs on unchanged code). Now: splitting Run into lock-free compute plus short turn+tx write steps, with a persistent pending set (index_pending, index_deltas) so an interrupted pass resumes.
dolphin: still on it. Design settled after reading (no production code yet): pass lock (in-process mutex + flock) taken before the turn; sources, communities, embed and neighbours each compute outside both locks and write in short turn+tx batches that re-check file stat / an index generation and redo on change; pending dirty units and concept deltas persist in tables so an interrupted pass resumes; remember indexes only its own memories.
dolphin DESIGN (a successor continues from here):
1. Run becomes write steps, each one write turn + one BEGIN IMMEDIATE: sources+communities; embed (jobs read with no lock, embedder called with no lock, each batch's vectors written in a short step); neighbours. Step 3 splits sources and neighbours further: compute from a snapshot outside the locks, write in batches, redo a batch whose source stat changed.
2. Neighbour work in flight lives in a new table index_pending(seq, unit_id), written in the same tx as the change that made it. The neighbour step consumes it, so a pass interrupted between steps finishes in the next one, and the lists equal a one-shot pass (golden 8cc05bc9).
3. Locks: a pass started without the turn takes a pass lock first (process mutex + flock <db>.index.lock; NoWait: try, else ErrBusy), then per step turn -> Indexer.mu (replaces App.reindexMu) -> tx. A pass under a held turn (tidy, correction, forget fallback) skips the pass lock and does no embedding; it marks the embed owed, and App.WriteTurn's release pays it after the turn is dropped.
4. Remember: embed its text once before the turn (the same document text serves the dedupe search as a pre-embedded query and the new unit's vector), then a targeted ApplyNative-style update of what it wrote; a full pass only on ErrNotCurrent.
5. Order: (1) embed out of tx and turn [check 5], (2) targeted remember [6], (3) short sources/neighbour steps [3,4]; golden byte-identical at each commit.
check 5: evidence: TestNoEmbedUnderWriteLocks (muninn/internal/app/embed_locks_test.go, commit 407af658): a probe embedder tries the write-turn flock and a no-wait BEGIN IMMEDIATE on a second connection at every call, across a full pass, a remember, a reinforcing remember, a forget and a pass under a held turn (FreshFor). cmd: GOMAXPROCS=2 nice -n 19 go test -count=1 -run TestNoEmbedUnderWriteLocks -v ./internal/app/ -> 'CHECK5 embed calls=5 under_tx=0 under_turn=0' '--- PASS: TestNoEmbedUnderWriteLocks (0.10s)'. Probe self-test TestLockProbeSeesBothLocks PASS. Mutants: Finish before turn release -> 'CHECK5 embed calls=5 under_tx=0 under_turn=2' FAIL; dedupe embed back under turn -> 'under_turn=1' FAIL. Golden TestReindexMatchesGolden PASS x3 unchanged.
dolphin: step 1 landed on t0qap9 + ci/t0qap9 at 407af658 (check 5 ticked). Run is now write steps (index/steps.go): sources step, one step per embed batch with the embedder unlocked, neighbour step; index_pending queues neighbour work across steps; pass lock = process mutex + flock <db>.index.lock. App.Reindex no longer holds the turn; App.WriteTurn's release runs Indexer.Finish for a pass under a held turn. Remember embeds before the turn (search.Options.Embedded/QueryVector). -race green on app, index, search, store, mcpserver, run. Next: step 2 (check 6), targeted remember.
check 6: evidence: commit c4973240. TestRememberRunsNoIndexPass (muninn/run/remember_passes_test.go): cmd GOMAXPROCS=2 nice -n 19 go test -count=1 -run TestRememberRunsNoIndexPass -v ./run/ -> '--- PASS: TestRememberRunsNoIndexPass (0.26s)': remember, reinforce and a --when remember each ran 0 index passes, a pass after them reports scanned=0 changed=0, search finds the memory, and after an unindexed write one pass runs. TestApplyWrittenMatchesIndexPass (index): targeted index equals a pass on units, concepts, neighbours, graph and search for add, reinforce, add without vector, trigger replace, merge removal -> ok. TestNoEmbedUnderWriteLocks: a remember makes exactly 1 embed call and 0 passes. Mutant (indexWritten -> full Reindex): 'hug mem remember ran 1 index passes, want 0' FAIL.
dolphin: step 2 landed at c4973240 (check 6 ticked): ingest.Written (UpdateNativeChanged / RememberWritten / ReplaceTriggerWritten / MergeSaveChanged) + Indexer.ApplyWritten; App.indexWritten falls back to a pass on ErrNotCurrent. -race green on app, index, ingest, search, store, mcpserver, web, run. Next: step 3 (checks 3, 4): sources compute outside locks with batched writes, neighbour lists in memory then batched writes, child-process remember test, lockprobe measurement.
dolphin STEP 3 DESIGN (refines note 4, so a successor can continue): every derived-index computation (concept graph update, neighbour lists, embedding) runs under the pass lock only, in finish, outside the turn and outside any tx. Writers (a pass's source batches, ApplyWritten for remember/forget, a held-turn Run) write units and queue work in the same tx: index_deltas(seq, unit_id, old, new) for DF-Louvain (applied in seq order, so one Update with all deltas as today) and index_pending for neighbours. finish: communities (read deltas+graph, Update in memory, one short save step that deletes deltas<=L), embed steps, neighbours (read pending/vectors/lists, compute every changed list in memory, write lists in batches, last batch deletes pending<=L); rounds repeat while work is queued, and after letting the pass lock go the pass looks again and retakes it if a writer queued meanwhile. Sources: per file, snapshot units BEFORE parsing, compute changes outside locks, write in batches; each batch re-checks a unit's ident against the snapshot and skips (raced) if another writer changed it; the stat is recorded only if not raced and the file stat is unchanged. A remember whose Before is not the recorded stat (pass mid-flight or an unindexed capture) upserts its own memories without touching the stat (next pass scans), so no full pass.
dolphin: step 3 in code (bba8baa1, f77d975f on worktree branch t0qap9, not pushed yet): sources per file are planned with no lock (UnitHashes read before parse, plan/prepare pure CPU) and written via Indexer.batches (stepBudget 250 ms per step, 5 ms gap without the turn); writePlanned re-checks (id, ident) and skips a unit another writer changed (raced: stat not recorded). Writes queue index_deltas + index_pending in the same tx. finish (pass lock only): communityStep = one DF-Louvain Update over all queued deltas, computed unlocked, saved in one step (redone in-step if meta graph_m moved: old hug wrote the graph); neighborStep = planNeighbors (one read of vectors+lists, all lists computed in memory) then writeLists in batches, last batch deletes pending<=L. drain re-checks queued work after releasing the pass lock. ApplyWritten during a running pass (passRunning) writes its own units and leaves the stat (next pass rescans) instead of ErrNotCurrent. Golden TestReindexMatchesGolden byte-identical: needed pruned-source removals to keep their edges (keepEdges), as main did. Check 4 test TestRememberDuringFullReindexSucceedsWithin5s: 'CHECK4 81 remembers finished during a 11.685s full reindex; slowest 1.239s'. Next: -race, store-copy lockprobe (turn + tx), push.
dolphin: CI on ci/t0qap9 was red for two reasons. (1) Mine, fixed: TestReindexMatchesGolden on Windows read the CRLF checkout ('got "=== cold" want "=== cold\r"', runs 46163782643/46166476642, fixed 3fff9c36), then backslash paths ('got "jcode \\jcode\\global.json" want "jcode /jcode/global.json"', run 46185497723, fixed c77300af). (2) Not mine: TestBigTaskKeys (huginn/internal/tui/1tjq11_test.go:182, e.g. 'tab on a 700 KB task: p50 50.061541ms, want under 50ms') on macOS/Windows; my diff b5e4450c..c77300af touches only muninn/ (24 files), and the same test failed on unrelated ci/hya1st run 45590098804. I'll rerun failed jobs to get a green run on the exact SHA.
dolphin: CI c77300af (run 46188060433): 7/8 green, test (macos-latest) red 3 attempts, only TestBigTaskKeys each time ('tab, Notes open on a 700 KB task: p50 121.612416ms, want under 50ms' on attempt 3). huginn/internal/tui does not import muninn (go list -deps: no muninn) and git diff b5e4450c c77300af -- huginn internal cmd go.mod go.sum is empty. Control run on unchanged main b5e4450c pushed as ci/t0qap9-control (run 46190079005): macOS passed, huginn/internal/tui 121.234s there vs 178.475s on the branch attempt: same code, slower runner. Not mine to fix in this task; asking crab.
dolphin: state at a4da8e9d (pushed t0qap9 + ci/t0qap9). CI run 46192908897: 7/8; test (macos-latest) red on TestBigTaskKeys only ('tab, Notes open on a 700 KB task: p50 111.583834ms, want under 50ms'). Check 4 passed on that macOS job: 'CHECK4 26 remembers finished during a 12.029s full reindex; slowest 376ms' and on Windows (muninn/run ok 77.576s). Earlier Windows run 46191804420 had one remember at 9.9 s (fix pending: diagnostics added in a4da8e9d; that run did not repeat). Check 3 store-copy measurement queued behind loadwait.sh (load 20-30 for 2.5 h; needs <=10 for 2 min); run-full.sh now GOMAXPROCS=2. Waiting on crab for the macOS ruling.
crab rulings 2026-11-28/29 (DMs at 17:16Z and 21:21Z did not reach dolphin's session; resent 00:55Z): (1) older hugs: generation check (b) for BOTH topic groups and neighbour lists, plus a test where an old-style monolithic pass commits inside the compute window; not (a) silent stale lists, not (c) refusing old writers (stored-then-error, like 5kn3n7). (2) CI: 8/8 on the exact SHA is required; TestBigTaskKeys (huginn/internal/tui/1tjq11_test.go:182) is a runner-speed flake (control run b5e4450c passed; branch changes nothing outside muninn/): fix the test to judge p50 against the runner's own baseline, in its own commit. (3) duplicate check during a pass against a partly written index: accepted, tidy catches misses. Check 3 measurement stays queued behind loadwait (load 57 at 00:54Z).
crab ruling 1 (older hugs, an implementation call): generation check (b) for BOTH topic groups and neighbour lists. Not (a): the principle is the same results, and a silently stale neighbour list breaks that unseen. Not (c): the old hugs still running are 0.7.108 servers that cannot reload, and an index write failing after their memory write is 5kn3n7's 'stored, then error'. Done: table index_gen(name, n) with AFTER INSERT/UPDATE/DELETE triggers on neighbors ('neighbors') and graph_vertex, graph_community, communities ('graph'), so any hug's writes bump them. communityStep reads gen before loading the graph and saves only if it is unchanged in its step, else computes again (genTries 3, then deltas stay queued). writeLists checks gen in every step and expects its own writes after; when another writer moved it, every list not yet written is computed again whole from the vectors as stored now (topK) and writing goes on. Trigger cost probed: 300k neighbour rows 0.24 s -> 0.37 s, about 0.43 us per row. Test TestPassRedoesSaveAfterOldHugWrite (index/oldhug_test.go): an old-style monolithic forget (OldStyleApply = v0.7.108 ApplyNative: units, graph save, UpdateNeighbors in one BEGIN IMMEDIATE on a second connection) commits inside the pass's compute window, per stage: 'OLDHUG neighbors: the pass computed again 1 time(s)', 'OLDHUG communities: the pass computed again 1 time(s)', then the store equals a one-go build (units, neighbours, graph by term, brute-force kNN). Mutant (no generation check): 'stale list for inactive/removed unit 8' (neighbors) and 'concept graphs differ' (communities), FAIL.
crab ruling 3 (known, accepted): a remember during a full reindex checks for duplicates against what the index has written so far, so it can miss a near-duplicate the pass has not written yet; tidy catches what it misses.
Mutants (each run on a copy backed up to scratch/t0qap9/mut, restored by cp): 1 Finish before the turn is released: caught, under_turn=2. 2 dedupe embed under the turn: caught, under_turn=1. 3 indexWritten replaced by a full Reindex: caught, 'ran 1 index passes, want 0'. 4 source stat recorded although a unit was raced: SURVIVED. TestPassSkipsUnitWrittenAfterItsPlan cannot see it, since the remember rewrites the file and so changes its stat anyway, and the next pass re-reads the file. Correction: an earlier report said this one was caught; it was not. 5 raced unit written anyway: caught, 'changed=2'. 6 pass holds the write turn throughout: caught, 0 remembers during the pass. 7 TestBigTaskKeys without the memo: caught, 'j on a 700 KB task: p50 1.748224792s, want under 50ms or under 1/10 of the whole-page key (1.593153208s here)'. 8 no generation check (ruling 1): caught, 'stale list for inactive/removed unit 8' and 'concept graphs differ'.
## History
- 2026-11-26T01:59 todo -> doing/active (take)
- 2026-11-26T09:17 doing/active -> todo/ready (give back; was assignee: hedgehog); was doing_since: 2026-11-26T01:59
- 2026-11-27T15:47 todo/ready -> doing/active (take)
