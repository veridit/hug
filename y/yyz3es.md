---
id: yyz3es
title: "hug land names the wrong branch when one is missing"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["land"]
rank: "zzzzzzzzzzzx"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T00:04"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
hug land names the branch that is missing, and lands tasks that share one branch together.

## Purpose
2026-12-25: a batch of ten was refused with 'no branch g5rw1v on origin', but g5rw1v was there.

## Principle
The coordinator gets one message for a batch, not one per task. A task's branch is the one its approved commit is on.

## Details
The missing branches were 23hnb9, 5cmkj5 and qdxpch, whose work is on e4wde3 and kt4t3j. Ten tasks each got the same wrong message. huginn/internal/land/resilience.go fetch: branches[0] is printed whichever ref is missing. cli/land.go landTask: a recorded branch of main becomes the task id.

## Depends on

## Acceptance
- [x] Test: a batch where the second branch is missing names the second branch and its task (red first)
- [ ] Test: two tasks approved at the same commit on one branch land together, and both are recorded as landed
- [ ] Test: a refused batch sends its sender one message

## Notes


check 1: red 6786daff4 TestLandBatchMissingSecondBranchNamesItAndItsTask (named the first branch); green 44fab7457: resolveBranches (land/resilience.go) names the task's own branch, fetch() names the ref git reports; mutant 'no candidate refusal off' -> that test fails
## History
- 2026-12-25T00:04 todo -> doing/active (take)
