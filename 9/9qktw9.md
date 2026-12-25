---
id: 9qktw9
title: "Removing a memory's source leaves other memories pointing at it"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["recall"]
rank: "zzzzzzzzzzzx"
created: 2026-12-24
updated: 2026-12-24
doing_since: "2026-12-24T22:58"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
review_by: "crab"
review_since: "2026-12-24T23:04"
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
## History
- 2026-12-24T22:58 todo -> doing/active (take)
- 2026-12-24T23:04 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-24T23:04 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:04 review 1 acknowledged by crab
