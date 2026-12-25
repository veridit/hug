---
id: bkeg94
title: "The prompt hook takes half a second on a filled store"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["memory"]
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T06:14"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
---

## Goal
The recall hook answers in at most half of today's time on a store of 30,000 memories, with the same recall.

## Purpose
Every prompt of every agent waits for it. Panda measured .49 s wall on 30,001 synthetic memories (5dvty2, 2026-12-25): git is 40 ms of it, about 450 ms is inside hug.

## Principle
Profile before any change. The recalled memories and their order stay the same; no daemon, no cache that can be stale. Never Jørgen's store: synthetic data only.

## Details
Numbers and fixture in the notes of 5dvty2. Not known yet: how much is reading the store, embedding the prompt, searching; and whether it differs between memories.json and one file per memory. Wall was .491 with user+sys .436. Start cost of hug itself is 5479y5.

## Depends on

## Acceptance
- [x] A note splits the hook's time by step on 30,000 synthetic memories, for memories.json and for one file per memory
- [ ] 40 interleaved runs before and after: median at most half
- [x] The same prompts recall the same memories in the same order before and after

## Notes


handover: panda state: bkeg94 taken, nothing changed. Next step (crab ruling 7x1gg6): ONLY a note to crab with the hook's time split by step, for memories.json AND for one file per memory (hug mem store --migrate --yes in the scratch HOME), before any change. Start = phase timers measured in 5dvty2 (filled 30,001 store, memories.json): app.Open 49-61 ms, Bound 18-20, NudgeIfStale 30, ensureFresh/Reindex 42, Recall.Recall ~265 (hookRecallWith minus ensureFresh), Refresh 0.2. Need to split Recall (muninn/internal/recall, search) by step: store read, embed the prompt, search/rank. Fixtures (all mine, scratch only, never Jørgen's store): /tmp/panda-5dvty2/repo (clone of hug + hug/tasks), HOME=/tmp/panda-5dvty2/home holds 30,001 memories (memories.json, indexed once; hug mem index took 7m45, DO NOT rebuild; copy the home before --migrate: cp -R to /tmp/panda-5dvty2/home-files). Hook input: /tmp/panda-5dvty2/in.json; runner /tmp/panda-5dvty2/hook.sh (git count+wall) and ab.pl (40 interleaved A/B: perl ab.pl 40 hook, binaries /tmp/panda-5dvty2-hug = main 7498e8918, -hug2 = 5dvty2 tip). Env needed to run hug in this shell: unset JCODE_SESSION_ID PI_SESSION_ID etc (see run.sh). Temporary timers: add fmt.Fprintln(os.Stderr,...) in muninn/run/main.go hookRecallBoard/hookRecallWith in a NEW worktree from origin/main (git worktree add /Users/jhf/Projects/hug/.hug/wt/panda-bkeg94 -b bkeg94 origin/main), never commit them. 5dvty2 itself is in review with crab (tip f456ef82e, crab lands it).
SPLIT BY STEP (check 1). Hook = `hug mem hook claude` on 30,001 synthetic memories, binary built from origin/main 7498e8918 plus temporary stderr timers (uncommitted, in worktree panda-bkeg94: muninn/internal/search/tp.go, TP() calls in search.go and run/main.go). Medians of 9 runs, ms, same prompt, scratch HOME /tmp/panda-5dvty2/home (memories.json) and home-files (same store after `hug mem store --migrate --yes`, one file per memory, index not rebuilt). CAVEAT: the Mac was busy (top: 11% idle, I did not wait the 3 minutes), so absolute numbers are ~20% above the quiet 0.49 s; the proportions are what counts. Process start (hug version) is 20 ms.

step                                 memories.json   one file each
app.Open                                   64             58
a.Bound (git)                              39             55
NudgeIfStale (git)                         71             68
ensureFresh (reindex check)                43            171
Refresh (binding)                           0.3            20
Search: concept lookups                    16             15
Search: direct hits + communities          75             82   (unit_concepts GROUP BY, unit_communities)
Search: FTS5 / bm25                        45             43
Search: embed the query                    39             53   (call to the local embedder, Ollama on 127.0.0.1)
Search: semantic sketch scan (30k rows)    98            101   (SELECT units JOIN sketches, Hamming per row)
Search: rescore 1024 + final rank + load   13+43          16+51
(files only) gap before Search starts       0             28

Reading: inside hug the Search is ~330 of ~600 (json), and its three big parts are the sketch scan (98), the direct/community SQL (75) and the FTS/bm25 (45). The git-bearing steps (Bound + Nudge) are 110 and were measured as 6 git processes / ~40 ms CPU in 5dvty2; the rest of their time is hug. One file per memory costs MORE, not less: ensureFresh 43 -> 171 (stats 30k files), Refresh 0.3 -> 20, +28 ms before Search; total 964 vs 600 in the same session, so any fix of ensureFresh helps that layout most.
Candidates for the half (not built, no design yet): (1) sketch scan: it reads all 30k sketch blobs from SQLite each prompt; (2) direct+community SQL; (3) ensureFresh/Refresh on files; (4) Bound+Nudge overlap. To reach half of 490 ms we need about 245 ms off; (1)+(2) together are ~170, so (3)+(4) or the FTS also have to move. Not checked: how much of app.Open is SQLite open vs config; whether query embedding is cached by Ollama. Also: the embed step called Jørgen's local Ollama (about 40 short prompts, query embeddings only; nothing written).
check 1: split by step in the note above, both layouts, medians of 9 runs (scripts /tmp/panda-bkeg94-med.sh)
handover: panda state: check 1 ticked, message sent to crab asking which candidate first. Worktree /Users/jhf/Projects/hug/.hug/wt/panda-bkeg94 (branch bkeg94, origin/main 7498e8918) holds only UNCOMMITTED temp timers (muninn/internal/search/tp.go + TP calls); git checkout them away before real work. Scripts: /tmp/panda-bkeg94-med.sh HOME N (median per step), binary /tmp/panda-bkeg94-hug (with timers). Fixtures /tmp/panda-5dvty2/home (json) and home-files (migrated). Next: crab's answer, then red test that pins recall result order (check 3), then the change, then 40 interleaved runs (perl /tmp/panda-5dvty2/ab.pl 40 hook with a clean main binary vs new).
CORRECTION to my note above: "ensureFresh stats 30k files" was a guess from the number; ReindexWalk is not run by recall (app.go:188-194). The real causes are below, each measured with timers inside Indexer.Run (medians of 9, same loaded Mac, ms).

(1) Not a backlog. I ran `hug mem index` on a copy (home-files2): 9m46, "units added=30001 ... neighbors=8m10". Then measured json vs indexed files: files ensureFresh 307-317 (before: 171-240, noise), json 42. Same steady cost, so the index of a migrated store does not get better by indexing. (Side finding, not understood, not checked: after `--migrate` the first hook took 15 s wall (it did the pass), yet `hug mem index` on that same store still said added=30001; I did not look why.)

(2)/(3) Steady, three reads per prompt that json does not have (files, fully indexed):
 a. prunedSources (pipeline.go:~694, `SELECT id,path FROM sources` then os.Stat of each of 30,001 paths): 230 ms. With memories.json there is one source, 0.0 ms. This is the whole difference in ensureFresh (317 = 230 + 80 + ~7).
 b. embedSteps' anti-join (steps.go:493, units LEFT JOIN embeddings WHERE e.content_hash IS NULL) runs on EVERY pass even when nothing was added: 41.5 ms json, 80.1 ms files. Both layouts.
 c. sourceClients (binding.go:664: reads all 30k source rows and calls project.SourceClientRoot per path), run twice per hook (Bound and Refresh): Bound 39 -> 55, Refresh 0.3 -> 20-38. Json has one source.
The 28 ms "gap before Search" in my first table was left-over work of the unindexed copy; it is 0.0 on the indexed one.

Proposed fix, one change each, nothing built yet:
 a. recall's pass prunes only the sources the journal names (a forget/delete is journalled; indexIDs already comment "an id with no file is pruned later"); the full stat stays in hug mem index/dream (the Walk). Needs a test: delete a file through hug mem forget, the hook drops it; delete by hand, the walk drops it, the hook does not. Saves ~230 on files.
 b. skip the anti-join when the pass added/changed no unit and the pipeline is the recorded one (a meta flag `embed_pending` set by the writes that add units, cleared when the anti-join is empty). Saves 40-80 on both.
 c. cache sourceClients per source set: compute only for sources the pass added, or for one pass share the result between Bound and Refresh. Saves ~35-55 on files. This one needs the most care (binding must be the same).
Same recall: none of them touch Search; a test compares hits and order before/after on a fixture. Then the sketch scan (98) and direct/community SQL (75). Tell me if a-c is the order you want, or if (b) with a meta flag is too close to the cache you ruled out ("no cache that can be stale": the flag is stale-safe only if every unit insert sets it; the other option is a cheap `SELECT 1 ... LIMIT 1` on an index).
Your fixture point is right (home-files2 held its sources twice); I deleted it. Re-done at the store's own path (migrate run at /tmp/panda-5dvty2/home itself, the json store kept as home-json-store and swapped back by rename).

STEADY on the clean files store (3 hooks): prunedSources 113-119 ms (not 230), embedSteps ~44, ensureFresh 161-167 (json 42), Refresh/Bound as before. So (a) is worth ~115 ms, not 230; the anti-join is 44 here.

THE 15 s FIRST HOOK, cause found (reproduced 3 times, 13.2 / 16.2 / 18.3 s in "sources: files pass", sys 7.5 s = reading 30k files):
 - hug mem store --migrate builds files.index-000001.db correctly: 30,001 sources, files_journal_gen=none, source_recipe=2, anchor_recipe=1 (sqlite3 immutable on the copy taken right after migrate). It has NO index_meta row units_branch.
 - The first hook's schema step store.go:503 "units_branch" sees `NOT EXISTS(units_branch) AND EXISTS(sources native .md)` and treats the index as one "from before units had branch and repo": it runs `UPDATE sources SET mtime_ns=-1,size=-1` and DELETEs files_journal_gen/off (store.go:504-506). My debug line in indexFilesPass then prints have="" (the journal key is gone though sources=30001), so the pass re-reads all 30,001 files, and writes units_branch=1. From the second hook on it is steady.
 - So a store written by today's hug is mistaken for an old one: nothing sets units_branch when a files index is built (BeginFilesBuild / seedFiles / rebuild), only the backfill does. The same must hold after `hug mem index --rebuild` of a files store (not tested).
 Fix: set units_branch=1 in the index a files build creates; red test: build a files index with BuildFilesIndex, then the schema check must find nothing to do (sources' stats and journal rows still there). I add it as a third commit on bkeg94 unless you say no.

Now doing (a) then (c), one commit each, red first; (b) after: skip the COUNT DISTINCT when MaxEmbed>0 and time the anti-join alone.
handover: state: branch bkeg94 (worktree .hug/wt/panda-bkeg94) has 2 commits on origin/main 7498e8918: 5c469d081 red tests (TestAFilesIndexBuiltByMigrateIsNotTakenForAnOldOne, TestAFilesIndexRebuiltIsNotTakenForAnOldOne in muninn/internal/index/files_units_branch_new_test.go; red lines: 'files_journal_gen was deleted by the schema step', '250 of 250 file sources have their stat forgotten') and 1e6c7ac02 the fix (createIndex in store/layout.go inserts index_meta units_branch=1). Mutant (key renamed) fails both tests; go test ./muninn/internal/store ./muninn/internal/index whole: ok. Not pushed, no review asked, no changelog fragment yet (changelog.d/bkeg94.md, user words: first hook after hug mem store --migrate no longer re-reads every memory file). Other backfill keys in store.go (sketches, qvecs, unit_communities) test table emptiness, no marker, no hole found; createIndex is the only builder; I did not check other creators of a fresh index (layout.go:818, 897 are old-store splits). TODO per crab vmb2av/7fa63d: (a) recall pass prunes only journal-named file sources (prunedSources in index/pipeline.go ~694 stats all sources; keep full stat in walk and for non-file kinds; plus recall stats the files of the few memories it will show and drops a gone one; tests: hug mem forget, delete by hand not shown in next hook, walk removes it), one commit red first; (c) sourceClients (app/binding.go:664) ask only non-native kinds, native=>'!native', unknown id => '!native' never ''; tests two clients + source added between Bound and Refresh; one commit; (b) NO meta flag: skip COUNT(DISTINCT) in embedSteps when MaxEmbed>0, time the anti-join alone, report; then sketch scan and SQL as own step. Check 2: 40 interleaved before/after runs for BOTH layouts (binary before = /tmp/panda-5dvty2-hug is old main; build clean main binary again if needed). Timers patch: /tmp/panda-bkeg94-timers.patch (git apply in a scratch checkout, never commit); scripts /tmp/panda-bkeg94-med.sh HOME N. FIXTURES: json store at /tmp/panda-5dvty2/home-json-store (index paths say .../home/..., so to use it: rm -rf home; mv home-json-store home); files store = /tmp/panda-5dvty2/home after migrate; pristine post-migrate copy home-migrated-pristine-NOT-FOR-USE (restore ONLY by rm home; cp -R to the SAME path home). Never copy a HOME to another path. Run whole packages touched + ./internal/repocheck before review; pretest only on crab GO.
(a) DONE on branch bkeg94, not pushed, no review asked. Commits (on main v2612.0.48 merged): 5c469d081+1e6c7ac02 units_branch; 2f5144300 red tests for (a); c12c8c768 fix: indexFilesPass returns a pruneScope, prunedSources stats non-file sources always and file sources only when the journal names them (walk=all); 7 more: ?? recall: red test commit then f03697a18 recall.sourceKind stats the .md file of a native hit and skips it if gone. Tests: index/files_prune_test.go (TestAPassFollowsAForgetThroughTheJournal, TestAPassPrunesAMemoryFileTheJournalNames, TestAPassLeavesAMemoryFileRemovedByHandToTheWalk, TestAPassStillPrunesASourceThatIsNotAMemoryFile), recall/files_gone_test.go (TestRecallLeavesOutAMemoryWhoseFileIsGone, red line: 'a memory whose file is gone was recalled'). Mutants: dropping the non-file prune query fails TestAPassStillPrunesASourceThatIsNotAMemoryFile ('left the source of a removed notes file (1)'); dropping named fails TestAPassPrunesAMemoryFileTheJournalNames. Two tests changed: index/carry_neighbors_test.go (hand delete now uses FilesWalk) and app/mode_turn_test.go TestApplyFilesAfterTheExportWritesNothingToTheOtherIndex: it passed only because the old units_branch bug forgot file stats; now the file is unchanged and nothing is written, so the test changes alpha first. Whole packages ok: muninn/internal/index, app, recall (store/index earlier). hug mem forget never deletes a file (deactivates, journals); only hand/sync deletes. TODO: (c) sourceClients (app/binding.go:664) red first; (b) embedSteps COUNT DISTINCT skip when MaxEmbed>0 + time anti-join; changelog.d/bkeg94.md; whole packages touched + ./internal/repocheck; 40 interleaved runs both layouts.
handover: state: (a) committed (tip f03697a18 on bkeg94 in .hug/wt/panda-bkeg94, unpushed), details in the note just above. Next: (c) sourceClients in muninn/internal/app/binding.go:664 per crab 7fa63d: native => '!native' without path lookup, unknown id => '!native' never ''; tests two clients + source added between Bound and Refresh; red first, one commit. Then (b), changelog fragment, whole packages (index app recall store run) + ./internal/repocheck, then 40 interleaved runs both layouts (fixtures per the earlier handover; never copy a HOME to another path).
(c) done: 3deb7fa8f red tests (TestBindingDoesNotListEveryNativeSource red: 'grew the SQL from 504 to 1608 bytes'), 513c084dc fix: sourceClients lists only non-native sources + sourceMax snapshot; an id above sourceMax stays hidden until Refresh (fail closed), an unlisted id at or below it is native. SQL uses 'source_id <= max' instead of an IN list of every id. Mutants: dropping the sourceMax check fails TestBindingSourceAddedBetweenBoundAndRefresh ('native source added after Bound was shown before Refresh'); replacing '<= max' by '>= 0' fails it ('SQL shows a source added after Bound'). Known edge: sources.id is INTEGER PRIMARY KEY without AUTOINCREMENT, so if the max-id source is deleted and a new non-native one registered meanwhile it can reuse an id <= max and be read as native until Refresh; only for a concurrent indexer, unit rows go with the source. (b) a0f692fc5 (red test commit before it): COUNT(DISTINCT) skipped when MaxEmbed>0, TestACappedPassDoesNotCountReusedVectors (red: 'capped pass: embedded=1 reused=50'; mutant 'if true' fails it). Whole packages ok: app, recall, run, repocheck; index/store earlier. Next: anti-join timing, changelog, 40 interleaved runs both layouts.
MEASURED at tip 5cdd00238 (unpushed): 40 interleaved hooks, files layout (30,001 one-file memories, Mac 35% idle): A=origin/main 611.1 ms median (p95 879), B=bkeg94 464.4 ms (p95 583): -24%, NOT half. Check 2 stays open: rest is sketch scan (~98), direct/community SQL (~75), FTS (~45), Open/Bound/Nudge (~170). Json layout not run yet (needs a home swap). Check 3 evidence: 5 prompts, hook output A vs B byte-identical (session id stripped): 932b, 1197b, 151b x3. Scripts /tmp/panda-bkeg94-ab.pl; binaries /tmp/panda-bkeg94-A (main) and -B (branch). Anti-join alone not timed. Windows check (crab 9fbsq8): my new tests have no path compares, error-text compares or command-line compares (grep of the diff). Asked crab: sketch scan + SQL next, or review this part first.
check 3: 5 prompts, hook output of origin/main and branch byte-identical (932b, 1197b, 151b x3), see note at 5cdd00238
## History
- 2026-12-25T06:14 todo -> doing/active (take)
