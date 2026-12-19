---
id: ztqsn7
title: "Owner check in an all-pig repo reports a gone member"
state: "doing"
type: feature
priority: "medium"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzzl"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
doing_since: "2026-12-19T12:51"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["wren"]
---

## Goal
In a repository whose team runs only under pig (no jcode session there), hug task next still reports an owner who has no live session

## Purpose
finch 03jf9f review: Liveness.Known() is false when no jcode session was read in the repo, so a gone pig member is never reported. The team is moving to pig (3cxk52), so this becomes the normal case.

## Principle
Known means a liveness source was read: a jcode list or the pig runs list. No new source; reuse piginbox.Runs.

## Details
finch's mutant M1 (Known -> Names==nil) survives today. Fix: known when a jcode list or a pig run list was read. Kill M1 with a board with no jcode session, a live run finch, heron without one: heron is reported, finch is not.

## Depends on
- 03jf9f

## Acceptance
- [x] Test: repo with no jcode session, live pig run finch, task owned by heron: next reports heron and not finch
- [ ] Mutant M1 from scratch/finch-03jf9f is killed

## Notes

mechanic: wren. Mutant M1 is /Users/jhf/.jcode/scratch/finch-03jf9f/M1.go (+M1.json for where it goes). Ruling as in details: the owner check counts as known when either a jcode session list or a pig run list was read; no other change. Fail-first test as check 1; show M1 fails it in your note. Machine is shared: niced, GOMAXPROCS=2.


check 1: TestCoordinatorNextAllPigRepoReportsGoneOwner (cli), TestLivenessKnown (task), TestOwnerLivenessPigOnly (harness); fail-first: before the change heron was 'nothing-matches'. SHA 497f3c64
## History
- 2026-12-19T12:51 todo -> doing/active (take)
