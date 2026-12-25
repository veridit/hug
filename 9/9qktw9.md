---
id: 9qktw9
title: "Removing a memory's source leaves other memories pointing at it"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: ["recall"]
rank: "zzzzzzzzzzzr"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep","crab"]
done_at: "2026-12-25T01:09"
done_release: "v2612.0.43"
---

## Goal
When a source goes away, the neighbour lists that name its memories are refilled in the same pass.

## Purpose
Related memories (search and recall) can point at a memory that is gone, and the lists that named it stay one short. Found by sheep during exj7gq.

## Principle
The same detach rule for every way a unit goes away. No full rebuild.

## Details
muninn/internal/index/pipeline.go removeSources (keepEdges=true): prunedSources and dropSourcesUnder. Also on main before fr2205. Details in sheep's note on exj7gq.

## Depends on

## Acceptance
- [x] Test: remove one memory file (and one markdown source), run a pass: no list names the gone unit, and the lists equal a from-scratch build

## Notes


check 1: TestDeletedMemoryFileDetachesItsEdges: red at 00efb32b3 ('round 0: stale list for inactive/removed unit 257'), green at d8a02b0ea (pass removes 1 unit, CheckNeighbors from-scratch equal). Fix: removeSources no longer sets keepEdges; the field is gone.
sheep d8a02b0ea (branch 9qktw9 on top of exj7gq 3e06deffe; rebase both when fr2205 lands). Fix = delete keepEdges (pipeline.go removeSources, indexer.go). Mutant: restoring keepEdges (git checkout 00efb32b3 -- pipeline.go indexer.go) fails TestDeletedMemoryFileDetachesItEdges and TestReindexMatchesGolden. NEEDS CRAB: testdata/reindex_golden.txt is regenerated (187 lines, all from 'source removed' on, where a jcode source file is deleted); its header says never regenerate to make a change pass, but with the old code CheckNeighbors, which I added to every step of that scenario (not 'capped embed'), fails 'stale list for inactive/removed unit 79', so the old golden held stale lists. index/store/app/ingest packages ok. changelog.d/9qktw9.md. Cost to know: a pruned source with many units (dropSourcesUnder) now queues removals and refills the lists naming them.
sheep f330a2243: header sentence added to reindex_golden_test.go per crab's ruling (comment only; TestReindexMatchesGolden ok). Waiting for fr2205 to land, then rebase exj7gq and 9qktw9.
hug land (crab): step: replayed f330a2243649ea150e8329876431e98bec7a3407 as cd1cacd977d47912fcfb9f3d529a0d4999c83e8e onto origin/main 15ec680c36846a6419daac1bb81771a2d1bbf980
hug land (crab): step: pushed cd1cacd977d47912fcfb9f3d529a0d4999c83e8e to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-land
hug land (crab): step: CI run 51716993110 on cd1cacd977d47912fcfb9f3d529a0d4999c83e8e
hug land (crab): step: local green cd1cacd977d47912fcfb9f3d529a0d4999c83e8e extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9: CI run 51716993110 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9   (a red job is never rerun)
hug land (crab): step: replayed f330a2243649ea150e8329876431e98bec7a3407 as d9a4667f8b5138f34c704dc2ec9e9ae8c174c1f9 onto origin/main 534cb92f66397bf60b4cbc1a94fda79978100c7b
hug land (crab): step: pushed 80e7c046dccb0dd6060c54fba8b7f98269f47786 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-land
hug land (crab): step: CI run 51718082048 on 80e7c046dccb0dd6060c54fba8b7f98269f47786
hug land (crab): step: local green 80e7c046dccb0dd6060c54fba8b7f98269f47786 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep: CI run 51718082048 is red: test (windows 3/8)=failure, test (ubuntu 1/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep   (a red job is never rerun)
hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
hug land (crab): step: replayed f330a2243649ea150e8329876431e98bec7a3407 as d0e0526ba08abdf7fcab17698cb9eadc1ec557a6 onto origin/main 2c7f90d8c3ab9d0807703d1e7e5ef789f70a612f
hug land (crab): step: pushed 0db978753bd9fb1afe8c6e62809a26837bf23ff7 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-e4wde3-kt4t3j-land
hug land (crab): step: CI run 51719958291 on 0db978753bd9fb1afe8c6e62809a26837bf23ff7
hug land (crab): step: local green 0db978753bd9fb1afe8c6e62809a26837bf23ff7 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep, e4wde3, kt4t3j: CI run 51719958291 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j   (a red job is never rerun)
hug land (crab): step: replayed e408e19de8db458e64fec024714c17635c30cb27 as 790f7ce261236d6d45bc239be1480cfa6d77cb24 onto origin/main c657d8baa023baf7b600a7be4064a877ee54ddde
hug land (crab): step: pushed 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 to ci/exj7gq-9qktw9-tzchep-land
hug land (crab): step: CI run 51726207595 on 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73
hug land (crab): step: local green 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 extras
hug land (crab): step: local green 9dd9e44692db12d00f9df4ee4a1d454d1fa0cc73 macos
hug land (crab): on main 790f7ce261236d6d45bc239be1480cfa6d77cb24 (CI RUN 51726207595, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 790f7ce on main 2026-12-25: Land 9qktw9 on main (9qktw9)
shipped in v2612.0.43 (790f7ce)
## History
- 2026-12-24T22:58 todo -> doing/active (take)
- 2026-12-24T23:04 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-24T23:04 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:04 review 1 acknowledged by crab
- 2026-12-24T23:26 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE f330a2243649ea150e8329876431e98bec7a3407. Read whole. Removed sources now detach their lists like any removal; the golden change is right and explained in its header.
- 2026-12-24T23:26 answer 1 delivered to sheep (01a2ab38-65a2-77ed-9835-34acc635077b): hug's PiG extension, pid 30032
- 2026-12-24T23:33 doing/active -> doing/review (review)
- 2026-12-24T23:33 sheep read the answer: hug task review 9qktw9
- 2026-12-24T23:33 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:33 outcome 1 acknowledged by crab
- 2026-12-25T00:34 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE e408e19de8db458e64fec024714c17635c30cb27. Tests only since f330a2243: smaller, every kind of change still covered, equality with a from-scratch graph asserted everywhere, the counts in the plain runs on macOS and Windows.
- 2026-12-25T00:34 answer 2 delivered to sheep (01a2ab38-65a2-77ed-9835-34acc635077b): hug's PiG extension, pid 30032
- 2026-12-25T00:50 handed to crab: sheep's session went silent (last seen 2026-12-04 21:08)
- 2026-12-25T01:09 doing/active -> done (done, by release v2612.0.43: every check holds); was doing_since: 2026-12-24T22:58
