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
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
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
- [ ] Test: remove one memory file (and one markdown source), run a pass: no list names the gone unit, and the lists equal a from-scratch build

## Notes


## History
- 2026-12-24T22:58 todo -> doing/active (take)
