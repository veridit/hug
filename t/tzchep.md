---
id: tzchep
title: "57 memories have neighbour lists that miss a closer memory"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["memory"]
rank: "zzzzzzzzzzzy"
created: 2026-12-24
updated: 2026-12-24
doing_since: "2026-12-24T23:21"
doing_with: "h98fb0"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
Every neighbour list in the live index equals the list a from-scratch build gives, also for memories indexed long ago.

## Purpose
A missing neighbour can hide a related memory from recall. The fast move (exj7gq) copies lists as they are, so it would carry these along.

## Principle
Find which path left them (many missing memories date from 2026-11-04/05) before repairing. Repair only the wrong lists, never by a full rebuild on the user's machine. Test on synthetic data; the live store is not touched without Jørgen's yes.

## Details
Measured 2026-12-25 on an isolated copy with 33352 memories: old index vs lists built by the slow move. 71 of 786848 rows in 57 lists differ; the slow move has a closer memory in each. Example: unit 20404 misses 20518 at 0.889 and holds 16307 at 0.727 instead. All 30 missing memories are active in the old index with unchanged content and full lists of their own.

## Depends on

## Acceptance
- [ ] The path that leaves a list without a closer memory is named, with a red test
- [ ] Wrong lists in an existing index are found and refilled without a full rebuild, and indextest.CheckNeighbors passes afterwards

## Notes


handover: sheep: tzchep taken (needed --with h98fb0), worktree .hug/wt/sheep-tzchep branch tzchep from origin/main 572eabc2c, commit 9522a3908 = TestNeighborsFullListsMatchBruteForceUnderChurn (250 memories, K=16, capped passes, 8 seeds): GREEN on main, so the native-source churn paths (add/change/forget/remove, MaxEmbed passes) do not leave wrong lists today. Git log: candidates are pre-fix code of 2026-11-04 (0f7097723 incremental offers, 5b8b4575b gradual model switch/capped hooks) fixed 11-06 (1a12adc83 duplicates, 49f25ba63 converge capped passes). Next: (1) reproduce the old path by running the same test on the tree at 5b8b4575b or 0f7097723 (git worktree add a scratch worktree there, copy the test; if red there and green on 49f25ba63 the path is named: 'capped pass before 49f25ba63'); (2) try other paths still untested for full lists: ApplyNative/ApplyFiles targeted forgets, model switch with gradual embed, markdown/jcode sources, retire-then-revive; (3) item 2 regardless: a repair that finds wrong lists without full rebuild (for each active unit compare its list with brute top-K, refill only the wrong ones, e.g. 'hug mem index --repair-neighbors', queue them in index_pending) with a red test that corrupts a few lists in a synthetic index and expects CheckNeighbors green after. Ask crab for the shape before building the command.
## History
- 2026-12-24T23:21 todo -> doing/active (take with h98fb0)
