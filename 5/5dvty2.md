---
id: 5dvty2
title: "Cut setup time before prompt recall"
state: "doing"
type: feature
priority: "low"
assignee: ["panda"]
labels: []
rank: "zzzzzzzzzzc"
created: 2026-12-23
updated: 2026-12-23
parent: "ezjqqz"
doing_since: "2026-12-25T05:41"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
---

## Goal
Reduce prompt hook setup time without changing recalled text, project scope or refresh behaviour.

## Purpose
Every prompt pays for opening the app and resolving project state. Separate this from the shell guard, which only pays startup.

## Principle
Measure real hook events and Git processes first. No stale scope cache, no skipped refresh, no recall ranking changes.

## Details
5479y5, phoenix scratch measurements on a busy Mac, empty store: 30 runs, version median 22.8 ms, claude-guard 22.4, claude UserPromptSubmit 132. Instrumented 3 runs suggest app.Open, Bound and NudgeIfStale. Verify subprocess attribution, not inferred from timings. Check populated stores too.

## Depends on

## Acceptance
- [ ] Interleaved matched builds with at least 40 runs each show lower median setup and total time, recording Git invocations, p95 and machine load.
- [ ] Fail-first tests cover fresh and stale projects, worktrees and no repo, preserving hook output, scope and refresh behaviour.

## Notes

crab 2026-12-25: fits with Sheep's finding on hptg9a: 660 cli tests start 63,037 git processes, about 95 each. Sheep takes the test fixtures; this task takes hug itself. Start from a count, per real hook event and for the 10 commands agents run most (task show, next, ls, note, check, take, msg read), of the git processes hug starts and their CPU, on a populated board like this repo's. The table comes first, to me, before any change. No cache that can be stale.


## History
- 2026-12-25T05:41 todo -> doing/active (take)
