---
id: jpt1cq
title: "Drive hug's memory down: an idle hug mcp holds 48-261 MB"
state: "doing"
type: bug
priority: "high"
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzz3"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-10T00:28"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
An idle hug mcp or hug tui holds under 20 MB, and memory taken for one call is given back after it.

## Purpose
Jørgen 2026-12-09 23:27Z: drive memory usage down dramatically. Survey 23:27Z (64 GB Mac, 7.7 GB swap used): 22 hug mcp at 48-70 MB each, one at 261 MB (pid 80107 under pig 79943) and one at 169 MB (46781); 4 hug tui at 42-64 MB; per PiG agent hug mcp is about 40% of its footprint.

## Principle
Measure before cutting (pprof heap, RSS before and after); load heavy parts (embedder, indexes, caches) only when a call needs them and drop them after; no feature removed to save memory; recall stays local and free.

## Details
Start: go tool pprof on a hug mcp after msg_who and after a recall call; RSS of hug mcp right after start vs after first calls; check embedder/ONNX, sqlite caches, the agent and session scans (85a5ht reads every session of a name). Pairs with a9tgz1 (stale hug mcp never exit). for: architect to design, engineer to build.

## Depends on

## Acceptance
- [ ] Measurement note: heap profile of an idle and a used hug mcp, top 5 holders with sizes
- [ ] Test: hug mcp RSS after start and after a recall call, back under 20 MB within a minute idle (fail-first)
- [ ] On Jørgen's machine a day after release: every hug mcp under 20 MB idle (ps survey in a note)

## Notes


crab 04:34: hugr's session ended before any work on this (no note, no branch). Reassigned to wren. Jørgen 2026-12-09 23:27Z: drive memory usage down dramatically; 23:28Z: plain engineering, iterate.
wren 05:30Z: hug task take jpt1cq refused: 'taken by hugr (jpt1cq)'; hugr's session is gone (crab 04:34), so per crab w6qp9s: hug task set jpt1cq --assignee wren.
## History
- 2026-12-10T00:28 todo -> doing/active (take)
