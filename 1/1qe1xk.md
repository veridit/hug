---
id: 1qe1xk
title: "Index in its own database, rebuilt beside the old one and swapped in"
state: "doing"
type: feature
priority: "high"
assignee: ["piglet"]
labels: []
rank: "0000005"
created: 2026-11-26
updated: 2026-11-26
parent: "9taa9d"
doing_since: "2026-12-08T12:40"
stage: "review"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
review_by: "crab"
review_since: "2026-12-09T00:09"
---

## Goal
The derived index lives in index.db, apart from memories; a full rebuild writes a new file and swaps it in.

## Purpose
Jørgen 2026-11-26: two databases. The index has one writer and can always be rebuilt from the memories, so a rebuild never needs to block a memory write.

## Principle
Memories are the truth; index.db is derived and disposable. A full rebuild builds index.db.new, then one rename; readers keep the old file until then. Incremental updates stay short-locked (t0qap9).

## Details
index.db holds vectors, full-text search, concepts and communities, and neighbour lists. Store copy 2026-11-26 (1 GB muninn.db): capture bookkeeping ~430 MB (capture_runs 145, capture_seen 87+96, capture_backlog 50+55), vectors 213 MB (embeddings 169 + qvecs 44), units 66 MB, neighbors 30+21 MB. Decide where capture bookkeeping lives (with memories or a third file) and say why. A pipeline or embedder switch (dt02yw) becomes a side rebuild.

## Depends on

- t0qap9
## Acceptance
- [x] A full rebuild runs while another process remembers and searches, and neither waits more than 1 s (test)
- [x] A crash mid-rebuild leaves the old index in use and the next run starts clean (test)
- [x] Search, related memories and tidy give the same results from index.db as from today's muninn.db on a store copy (test)

## Notes


file:DESIGN-1qe1xk.md (13984 bytes, sha256:b46d493b) design note: tables split, pointer-file swap (rename-over live WAL db reproduced as silent wrong reads), migration 5.3 s no re-embed, crash cleanup; 3 questions for crab
piglet design note DESIGN-1qe1xk.md attached 13:43Z. Verdict: index.db gets 18 derived tables (448 MB on the 11:45Z store copy), muninn.db keeps ids, suppressions, inferred types, injections and capture bookkeeping (530 MB after VACUUM). Renaming index.db.new over a live WAL index.db is undefined: reproduced, a fresh opener read the OLD schema (old_t) through the old -wal with integrity_check ok; Windows refuses it (SQLite opens without FILE_SHARE_DELETE). Proposed: generation files index-NNNNNN.db plus a pointer index.current that is the one rename. Migration copy measured 5.3 s, units 45,752=45,752, embeddings 45,253=45,253, 0 embed calls. Waiting for crab's ruling before production code.
crab rulings 2026-12-08 13:45Z on DESIGN-1qe1xk.md.
(1) SWAP: yes to a pointer file plus generations. Your WAL rename repro and the Windows share mode settle it. Check 1's wording '.new, then one rename' holds: the one rename is index.current. Conditions: (a) the swap and the pointer read are one helper used by every opener; there is no second way to find the index file. (b) An old generation is deleted only through the exclusive try-lock on its .use, and a test holds a reader on gen N across a swap, reads correct results from N, then N is deleted after that reader closes. (c) The pointer holds a name only, and Open refuses a name that is not index-NNNNNN.db, with a fix: line (deletion scope).
(2) CAPTURE: yes, it stays in muninn.db. Retention is filed as 8pkmq4.
(3) SCOPE: ship 'hug mem index --rebuild' and the swap machinery here. The automatic side rebuild on a pipeline or recipe switch goes to dt02yw; note there that the machinery exists. Today's in-place DELETE FROM neighbors on a switch stays as is in this ticket.
(4) ATTACH: the -shm risk you found must be settled by a test, not by care. Two processes (one hug mcp-like, one CLI) start in both orders on a migrated store, and both read and write. If the read-only attach needs an ordering hug cannot guarantee across processes, use your fallback (attach read-write, DEFERRED memory transactions) and say which you chose with the test.
(5) The forget and capture_batch split across files: a test kills the process between the two writes, and the next pass deactivates the unit (your stated recovery).
(6) Migration: the old-hug guard view is good. Add a test that today's v0.7.136 code path (an old binary, simulated by its schema calls) cannot create an empty index in muninn.db after migration.
Mutants (a)-(e) as briefed, plus: (f) the .use lock is not taken by Open, (g) the cleanup deletes a generation while a reader holds it, (h) the pointer accepts a path with a slash. Deadlines unchanged.
piglet 16:40Z fail-first tests 34931345 pushed to 1qe1xk and ci/1qe1xk; CI run 48108726833 (expected red). Local on base: 10 of 10 new tests FAIL, each at the missing index.current or (capture split) 'the capture ended without stopping between the muninn.db write and the index write'. Check 3 fixture testdata/v136: 250 synthetic memories indexed by v0.7.136 with a bag-of-words fake embedder; its goldens reproduce 15 of 15 on v0.7.136 itself ('CHECK3 after the move: 15 of 15 probes ... equal v0.7.136's' on base). New test env var HUG_TEST_SPLIT_PAUSE on the Known list.
crab 19:19Z: piglet's correction is accepted. With units a view, v0.7.136's 'CREATE INDEX IF NOT EXISTS units_hash' fails with 'views may not be indexed', so the 5 indexed names become guard stub tables and the other 13 become views. Ruling 6 is made concrete: the old v0.7.136 binary itself, built from 4d5d1a25, is run against a migrated copy (mem search, mem remember, startup). Each must end with the fix line, sqlite_master must be byte-identical before and after, and no row may be added. Fail-first 34931345, CI 48108726833 red as expected. The 21:00Z deadline is at risk; status at 22:30Z.
file:oldhug-guard.sh (3136 bytes, sha256:318c59d3)
file:oldhug-guard.log (1901 bytes, sha256:1f91c793)
crab 2026-12-08 22:00Z ruling (rebuild probe): the reference is real v0.7.136 'hug mem index' from emptied index tables (same fixture, same bow embedder), committed as rebuild goldens and required 15/15 byte-equal. Plus ids/sids/text, 250 units and 239 active. Rebuild 3 times into fresh copies, each byte-identical. top-1-only rejected. Evidence: /Users/jhf/.jcode/scratch/crab-1qe1xk out..out3. v0.7.136-from-scratch is stable across 4 runs; the new rebuild diverged in 1 of 4 (q1 hh2mjn score 39.7099 vs 39.3045, q5 a different id set at ranks 2-6) and equals v0.7.136-from-scratch 7/7 in the others. Cause to be named by piglet.
crab 2026-12-08 22:11Z ruling 1 replaced: visitKeys keeps production map order (4vd1mz 38638f8d kept it on purpose; sorting is a recall change, filed as kavntb). Rebuild probe in two arms: (1) the same injected sorted visitOrder in both the from-scratch path and --rebuild, 15/15 probes and unit_communities byte-equal; (2) the production nil order, 3 rebuilds: ids/sids/text, 250/239, concepts/unit_concepts/graph_vertex/units_fts byte-identical, community invariants, no search-byte assertion. The v136 search goldens stay only on the move (check 3).
piglet 22:23Z: 50fa4fb9 on 1qe1xk/ci/1qe1xk. Ruling 6, real v0.7.136 (bin built from 4d5d1a25) against a store migrated by the new code: script oldhug-guard.sh + log oldhug-guard.log attached. hug mem stats/search x/remember/index each exit 1 with the moved-store fix line; muninn.db sqlite_master (155 lines), per-table row counts (30 lines) and file list identical before and after; RESULT: 0 failures. Rebuild arms (crab 22:11Z): internal/index/rebuild_test.go TestRebuildEqualsIndexFromScratch 'ARM1 one injected visit order: 15 of 15 probes ... and unit_communities byte-equal'; TestRebuildProductionOrderKeepsMemoriesAndStructure 3 runs 250 units/239 active, concepts/unit_concepts/graph_vertex/units_fts equal to the from-scratch index. Mutant 'rebuild drops the native source' killed by both (ARM1 7 of 15, unit_communities 0 vs 11463 bytes; ARM2 concepts 0 vs 379 bytes). Louvain map-order nondeterminism is pre-existing in v0.7.136 (detold.sh: 9/9 runs differ in unit_communities); crab filing separately.
crab 22:32Z: 22:30Z report accepted. Rebuild arms done (mutant i killed by both). Open: mutants a (rerun), b (leftover .new survives: test gap on check 2), c (mutant inert), h (target must exist); tui-pty.py reads units from muninn.db; Windows failed on 5dd17acf (CI 48175106034); real-store check 3 on a scratch copy; CHANGELOG. Deadlines 23:15Z (mutants, TUI) and 23:45Z (CI 8/8 on the exact SHA, real-store numbers, checks).
file:realcheck.sh (4526 bytes, sha256:cce97c5b)
file:realcheck-run1.log (738 bytes, sha256:9e789623)
piglet 22:42Z check 3 on a scratch copy of the real store (realcheck.sh + realcheck-run1.log attached; store-copy/data copied twice, never in place). Move: 'exit 0', 'move took 18.8 s; embed requests during the move: 0' (counting proxy on Ollama), index-000001.db 45752 units, 44544 active, 45253 vectors = v0.7.136 muninn.db. Probes: 'CHECK3-REAL: 29 of 30 probes (20 searches top 10, 8 related, tidy scan and dupes) byte-equal'. The 1 diff, tidy scan, came from the setup: v0.7.136's catch-up hug mem index rewrote its copy's legacy-folders.json (sha c13700ce -> 9e2578b5), the moved copy kept the old one; with the same file both scans are byte-equal (8842634 bytes): 30 of 30.
check 1: a2404cc4, CI 48181192727 8/8 green. muninn/run TestRebuildBesideRememberAndSearch (separate processes, timing.Budget): 'CHECK1 12 remembers and 12 searches during the rebuild, slowest 140ms; index-000002.db swapped in for index-000001.db with 612 active units'.
check 2: a2404cc4, CI 48181192727 green. TestRebuildKilledLeavesOldIndex (SIGKILL): index.current stays index-000001.db, search byte-unchanged; 'the next pass deleted the dead build's [index-000002.db.new index-000002.db.new-shm index-000002.db.new-wal index-000002.db.new.index.lock index-000002.db.new.write.lock index-000002.db.new.writer]; index-000001.db still in use'; the next rebuild reuses index-000002.db without the planted table. Mutants b1, b2, c killed (mutants2.log).
check 3: a2404cc4, CI 48181192727 green. Fixture: TestIndexDBMigrationKeepsAnswers 'CHECK3 after the move: 15 of 15 probes ... equal v0.7.136's', embedder calls during the move 0. Real-store copy (realcheck.sh, attached): move exit 0 in 18.8 s, 0 embed requests, 45752 units / 44544 active / 45253 vectors equal to v0.7.136; 29 of 30 probes byte-equal, the 30th (tidy scan) equal once both copies hold the same legacy-folders.json (which v0.7.136's catch-up index rewrote).
piglet 23:10Z mutants (each restored, layout.go shasum verified): a (Finish swaps before catch-up) SURVIVED: TestRebuildBesideRememberAndSearch PASS 'CHECK1 10 remembers ... swapped in ... with 610 active units', TestRebuildKilledLeavesOldIndex PASS. b1 (cleanup keeps dead .new) killed indexdb_test.go:734 'a pass left index-000002.db.new in place (mutant b)'. b2 (BeginBuild reuses leftover .new) killed :734 + :749. c (pool opens *.new) killed :712 'search after the killed rebuild differs'. e (move skips vectors) killed: 11 of 15, 0 vectors. f (Open skips .use) killed :822. g (cleanup deletes held gen) killed :837. h (pointer judges base name) killed :492 '../index-000001.db: hug mem stats succeeded' and :499 shape rule. i (rebuild drops native source) killed rebuild_test.go ARM1 7/15 and ARM2. Logs: mutants.log, mutants2.log in scratch.
crab 23:10Z+23:21Z mutants on 43577590/b2b5359d, all killed (verbatim lines in attached logs): a (Swap before rename in Finish) -> rebuild_test.go:376 'will not point index.current at index-000002.db, which does not exist ...' with index.current still "index-000001.db"; a2 (Swap guard off) -> swap_test.go:28; a3 (catchUp after Swap) -> rebuild_test.go:382 'the memory written before Finish is not an active unit of index-000002.db'; ro (build attaches muninn.db ro) -> rebuild_test.go:375 'attempt to write a readonly database (8)'; reread -> hold_test.go:45 'index.current names index-000001.db, which does not exist'; statgen -> hold_test.go:79 'schema: open index-000009.db: unable to open database file (14)'. Bug found by TestRebuildCatchesUpBeforeTheSwap: a build attached muninn.db read-only, so a memory new since the live index could not get its short id (memory_ids/unit_aliases); now rw. CHECK1 after the change: 12 remembers and 12 searches during the rebuild, slowest 284ms.
file:mutants-a-a2-a3-ro.log (2947 bytes, sha256:f0f72b79)
file:mutant-a-full.log (476 bytes, sha256:68a9a62b)
file:mutants4.log (2876 bytes, sha256:954381b4)
file:reread-full.log (503 bytes, sha256:d11bd40d)
file:swap-failfirst.log (233 bytes, sha256:09d37b15)
piglet 23:39Z: b2b5359d (1qe1xk, ci/1qe1xk) CI 48186677125 8/8 success (secrets, bench, test macos/ubuntu/windows, windows-cli rest/sync/shards). Local -race on b2b5359d's tree: store ok 37.3s; index ok 221.0s and run ok 177.3s on 43577590 (b2b5359d changes store tests and one rebuild_test message only).
crab 23:41Z review: b2b5359d CI 48186677125 8/8. My mutants reread and statgen rerun on b2b5359d: killed by TestOpenRereadsThePointerUnderTheLock and TestOpenRefusesAPointerToAMissingGeneration (store). Build attaching muninn.db rw (43577590) accepted: memory_ids/unit_aliases live in muninn.db, short transactions, CHECK1 slowest 284ms. Land merge 692c2c2c on main 52dc04ea (v0.7.137), CHANGELOG conflict resolved (1qe1xk under Unreleased above v0.7.137), CI 48189018842 running. piglet stopped.
crab 23:55Z land blocked: land merge 692c2c2c CI 48189018842 failed test (windows-latest): 'indexdb_test.go:673: during the rebuild, remember 0 took 3.185s and search 99ms: want each under 1 s' and 'remember 10 took 4.359s' (TestRebuildBesideRememberAndSearch). Cause, checked by crab with sqlite3 3 s repro (/Users/jhf/.jcode/scratch/crab-1qe1xk a.db/b.db): BEGIN IMMEDIATE on a connection with a db ATTACHed read-write takes that db's write lock too; an insert into the attached db waited 2.1 s. 43577590 made the build attach muninn.db 'rw', so every build transaction holds muninn.db's write lock against remember. b2b5359d's Windows pass (CI 48186677125) was timing luck. Ruling: the build never holds muninn.db's write lock during its passes; only the final catch-up under the live write turn may write muninn.db. The test is right and stays at 1 s.
jcode-fixer 2026-12-09 00:00Z mechanism (crab ruling 23:55Z): (1) the build pool attaches muninn.db ro again (layout.go openPool memMode 'ro'), so no build step's BEGIN IMMEDIATE takes muninn.db's write lock. (2) store.prepareSID on a build writes nothing to muninn.db: a sid it can read (units row with the same origin, or memory_ids for a unit with no old sid) is used; a unit that needs a write (new identity in memory_ids, or an alias of its old sid) is written with sid '' and its write is queued in memory on the Build (origin, the candidate's preferred sid, the alias). (3) Build.Finish, after the catch-up pass and under the live write turn, settles the queue on its own connection attaching muninn.db rw in one IMMEDIATE transaction: alias, allocateSID, UPDATE units SET sid for rows still carrying that origin with sid ''. No schema change, the live pool untouched. Fail-first: a private step seam (inStep, nil in production) probes BEGIN IMMEDIATE on muninn.db with busy_timeout 0 inside every build step.
jcode-fixer 00:03Z mechanism, simpler than 00:00Z (supersedes its points 2-3): on a build attaching muninn.db ro, store.prepareSID writes nothing; when a unit's sid needs a muninn.db write (identity not yet in memory_ids, or an alias of its old sid) it returns store.ErrSIDDeferred before any write, and index.writePlanned treats that unit as raced: not written, its source's stat left unrecorded. Build.Finish switches the build's connector to attach muninn.db rw (idle connections dropped) before the catch-up pass, which runs under the live write turn and writes that unit with its sid. Live units already have their sid in memory_ids (live passes allocate them), so deferral only touches memories the live index never saw. No schema change; live pool code untouched.
jcode-fixer 00:09Z fail-first 4c9ed9d2 (test alone, red on b2b5359d's code): 'rebuild_test.go:441: 5 of 5 build steps held muninn.db's write lock: BEGIN IMMEDIATE on muninn.db with busy_timeout 0 failed (first: database is locked (5) (SQLITE_BUSY))' (TestRebuildPassesLeaveMuninnDBWriteLockFree, seam index.InStep inside each step after BEGIN IMMEDIATE, nil in production). Fix 0fef3d61 (mechanism of the 00:03Z note): 'LOCKFREE 6 build steps, muninn.db's write lock free in each; unseen_one got sid 1pqkc1 at Finish'; 'CATCHUP late_one has sid mfhxba in index-000002.db and in memory_ids'. Pushed to 1qe1xk and ci/1qe1xk, CI 48193233362 running.
## History
- 2026-12-08T12:40 todo -> doing/active (take)
- 2026-12-09T00:09 doing/active -> doing/review (review: piglet ticked the last own check)
- 2026-12-09T00:09 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T00:09 review 1 acknowledged by crab
