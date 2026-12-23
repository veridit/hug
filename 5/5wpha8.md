---
id: 5wpha8
title: "Compact a team session when it goes idle while the cache is warm"
state: todo
type: feature
priority: "high"
assignee: ["hugr"]
labels: ["cost","land"]
rank: "zzzzzzzzzzq1"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
---

## Goal
When a member's run ends waiting (CI, review, message) with context over a floor (start 80k), hug compacts it while the cache is warm.

## Purpose
Jørgen 14:33Z go. Compacting while warm costs ~$0.50 at 500k on Opus; resuming then reads ~40k instead of the whole context, cold or warm.

## Principle
Same extension and settings as atbme8 (floor adjustable per model and member, 0 never). Log each with before/after tokens and the gap until the next call, so the floor is tuned from data.

## Details
Data 2026-12-10: wren 48 gaps over 5 min, 45 still warm after; finch 4 cold calls at ~700k cost $14 of $70. Idle = agent_end with the session waiting (hug task wait, CI run pending, or no queued input).

## Depends on

## Acceptance
- [ ] Test: agent_end while waiting and over the floor compacts once; under the floor or not waiting does not
- [ ] A day of logs: each idle compaction's cost vs the saving on the calls after it, noted

## Notes
