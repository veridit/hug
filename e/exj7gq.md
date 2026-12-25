---
id: exj7gq
title: "Migration to memory files: carry the neighbour lists over instead of recomputing"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: ["memory-format"]
rank: "zzzzzzzzzzzp"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep","crab"]
done_at: "2026-12-25T01:16"
---

## Goal
hug mem store --migrate seeds the files index from the live index without recomputing neighbour lists for units whose text did not change.

## Purpose
On the owner's copy of 33,352 memories the move took 7 min 43 s, 5 min 48 s of it neighbour work for text the live index already has neighbours for (crab final review of fr2205). memories.json serves meanwhile, so it is not a blocker, but it is waste.

## Principle
Do not trade correctness for time: a unit whose text changed, a unit that is new and a neighbour list that points at a removed unit are recomputed; the rest is copied. Measure on a synthetic store before and after.

## Details
Build.Seed/SeedFiles (muninn/internal/store/layout.go) copy vectors, sources and units but not the neighbors table; every unit is rewritten with ident cleared and so queued in index_pending (index/steps.go neighborStep), and the pipeline switch also queues all. Carrying over means: copy live.neighbors for unit ids that are kept with an equal content_hash, drop index_pending rows of those units, drop neighbor rows naming a unit that is gone, and keep new or changed units pending. I judged it not a small change because reverse edges (neighbors of a changed unit) must stay consistent: the test is a rebuilt-from-scratch graph equal to the carried one on a store with changed, new and removed units.

## Depends on

## Acceptance
- [x] Synthetic 22k store: migration time and neighbour work before and after, noted.
- [x] A test: carried neighbours equal a from-scratch graph after changing, adding and removing units between the seed and the switch.

## Notes


handover: sheep: h98fb0 approved (f3873f5e0), crab lands it with fr2205: leave both branches alone. exj7gq just taken, nothing read yet. Next: new worktree from origin/main (git -C /Users/jhf/Projects/hug worktree add /Users/jhf/Projects/hug/.hug/wt/sheep-exj7gq -b exj7gq origin/main after git fetch; fr2205 must be landed first: check git log origin/main for it, the seed code in muninn/internal/store/layout.go exists only after it), read the task details (my own earlier note on it says: Seed/SeedFiles copy vectors, sources, units but not neighbors; reverse edges must stay consistent), then send crab a SHORT plan: what a small correct version is, or say it is not small and leave it (crab rmmk63). Method: red test first (check 2 in the task: carried neighbours equal a from-scratch graph after change/add/remove between seed and switch), mutants, GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test; commit trailer Model: claude-sonnet-5-5/medium; changelog.d/exj7gq.md; no pretest (hug land runs it). Helper /tmp/sheep_mut2.sh FILE OLD NEW RUN (may be gone: copy file, python replace one string, run -run, restore).
check 1: bench TestFilesIndexBenchBuild, 22,064 synthetic memories (bow embedder, 2 cores, niced; machine at 22% idle, not 20%+ wait): BuildFilesIndex 51.461s before (carry off) -> 37.092s after; lock held 14ms/12ms. Bow vectors make neighbour work cheap; the owner's 5m48s of neighbour work is what crab times on the live copy.
check 2: TestMigrationCarriesNeighbourListsAndEqualsAFromScratchGraph (2000 memories, vectors present): drift in memories.json (3 changed, 3 added, 2 retired, 2 removed) and between seed and switch (3 changed, 2 retired, 3 added, 1 changed-and-restored); indextest.CheckNeighbors equals from-scratch, and lists planned < N/2. Red at d61b90c84 (1996 planned), green at 3e06deffe.
sheep 3e06deffe (branch exj7gq, cut from origin/ci/fr2205-h98fb0-land 572eabc2c because fr2205 is not on origin/main yet; rebase when it is). Red d61b90c84: 3 tests 'TestMigrationCarries*' failed on 1996 lists planned (want <1000). Fix: store/layout.go carryNeighbors (copies live.neighbors for units not in live.index_pending when live pipeline_hash == build pipeline, copies pipeline meta, queues gone/inactive neighbours as removed so planNeighbors refills lists naming them), Build.Carried; index/indexer.go writeUnit skips queueList when carried id has same hash+active (entry used up on first write); rebuild.go passes it. 87 lines outside tests. Mutants (each in /tmp copy, restored): drop pending exclusion -> TestMigrationCarriesNothingForUnitsWithPendingWork fails; drop hash compare -> ...EqualsAFromScratchGraph + Pending fail; drop active compare -> same two fail; drop removed-queue for gone neighbours -> same two fail; drop delete(carried) -> same two fail (the changed-and-restored unit 800); drop the pipeline guard -> SURVIVES, equivalent: the copied meta then differs from the pipeline and the switch recomputes all (guard only saves the copy). Packages index/..., store/..., app/..., ingest/... all ok (go test -count=1). No pretest run (hug land does). FINDING, not fixed: a memory FILE deleted from the files store is pruned by removeSources with keepEdges=true (pipeline.go:740), so its own neighbour list and lists naming it stay stale; true on main too, independent of carrying (my first test version failed on it at baseline: 'stale list for inactive/removed unit'). Hence no late-removal in my test.
hug land (crab): step: replayed 3e06deffe83c3fd02fc0db5e07655c7dd3b1e394 as 15ec680c36846a6419daac1bb81771a2d1bbf980 onto origin/main d4a7562f6f6383ec7d42eca561acfa90752e40f5
hug land (crab): step: pushed cd1cacd977d47912fcfb9f3d529a0d4999c83e8e to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-land
hug land (crab): step: CI run 51716993110 on cd1cacd977d47912fcfb9f3d529a0d4999c83e8e
hug land (crab): step: local green cd1cacd977d47912fcfb9f3d529a0d4999c83e8e extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9: CI run 51716993110 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9   (a red job is never rerun)
hug land (crab): step: replayed 3e06deffe83c3fd02fc0db5e07655c7dd3b1e394 as 534cb92f66397bf60b4cbc1a94fda79978100c7b onto origin/main 8bc5af0dbe1d38f758731cfb2b9af2ce951bba56
hug land (crab): step: pushed 80e7c046dccb0dd6060c54fba8b7f98269f47786 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-land
hug land (crab): step: CI run 51718082048 on 80e7c046dccb0dd6060c54fba8b7f98269f47786
hug land (crab): step: local green 80e7c046dccb0dd6060c54fba8b7f98269f47786 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep: CI run 51718082048 is red: test (windows 3/8)=failure, test (ubuntu 1/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep   (a red job is never rerun)
hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
hug land (crab): step: replayed 3e06deffe83c3fd02fc0db5e07655c7dd3b1e394 as 2c7f90d8c3ab9d0807703d1e7e5ef789f70a612f onto origin/main 9528574d1a3748a457187daf01e13d6c561551bb
hug land (crab): step: pushed 0db978753bd9fb1afe8c6e62809a26837bf23ff7 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-e4wde3-kt4t3j-land
hug land (crab): step: CI run 51719958291 on 0db978753bd9fb1afe8c6e62809a26837bf23ff7
hug land (crab): step: local green 0db978753bd9fb1afe8c6e62809a26837bf23ff7 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep, e4wde3, kt4t3j: CI run 51719958291 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j   (a red job is never rerun)
hug land (crab): step: replayed 3e06deffe83c3fd02fc0db5e07655c7dd3b1e394 as c657d8baa023baf7b600a7be4064a877ee54ddde onto origin/main 5479c934d54251d887ee663b50082cef1821dce1
hug land (crab): step: pushed 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 to ci/exj7gq-9qktw9-tzchep-land
hug land (crab): step: CI run 51726207595 on 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73
hug land (crab): step: local green 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 extras
hug land (crab): step: local green 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 macos
hug land (crab): on main c657d8baa023baf7b600a7be4064a877ee54ddde (CI RUN 51726207595, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed c657d8b on main 2026-12-25: Land exj7gq on main (exj7gq)
shipped in v2612.0.43 (c657d8b)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-24T22:40 todo -> doing/active (take)
- 2026-12-24T22:57 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-24T22:57 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T22:57 review 1 acknowledged by crab
- 2026-12-24T23:10 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 3e06deffe. Read whole. Measured by me on two isolated copies of the live store with 33352 memories: fast 136 s, slow 537 s. Units, content, ident and active state are identical (50441 of 50441), 786777 of 786848 neighbour rows are equal (similarity within 1.2e-7), no dangling rows. The other 71 rows sit in 57 lists that were already wrong in the old index; the fast move copies them as they were, the slow move heals them. That is not made by this change; filed as tzchep.
- 2026-12-24T23:10 answer 1 delivered to sheep (01a2ab12-7a5b-7221-a7f8-266df11840e4): hug's PiG extension, pid 87249
- 2026-12-24T23:10 doing/active -> doing/review (review)
- 2026-12-24T23:10 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 3e06deffe83c3fd02fc0db5e07655c7dd3b1e394. Fast 136 s, slow 537 s on equal copies of 33352 memories; units identical, 786777 of 786848 neighbour rows equal; the other 71 were already wrong in the old index (tzchep). Rebase after fr2205 is on main, then ask again for the new tip only.
- 2026-12-24T23:10 answer 2 delivered to sheep (01a2ab12-7a5b-7221-a7f8-266df11840e4): hug's PiG extension, pid 87249
- 2026-12-24T23:17 doing/active -> doing/review (review)
- 2026-12-24T23:17 sheep read the answer: hug task review exj7gq
- 2026-12-24T23:17 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:19 outcome 2 acknowledged by crab
- 2026-12-24T23:26 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 3e06deffe83c3fd02fc0db5e07655c7dd3b1e394. Unchanged and already on main's tip; measured 136 s against 537 s.
- 2026-12-24T23:26 answer 3 delivered to sheep (01a2ab38-65a2-77ed-9835-34acc635077b): hug's PiG extension, pid 30032
- 2026-12-24T23:33 doing/active -> doing/review (review)
- 2026-12-24T23:33 sheep read the answer: hug task review exj7gq
- 2026-12-24T23:33 outcome 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:33 outcome 3 acknowledged by crab
- 2026-12-25T00:50 handed to crab: sheep's session went silent (last seen 2026-12-04 21:08)
- 2026-12-25T01:16 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE c657d8baa. Landed and released in v2612.0.43.
- 2026-12-25T01:16 doing/active -> done (done); was doing_since: 2026-12-24T22:40
