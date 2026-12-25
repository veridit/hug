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
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
review_by: "crab"
review_since: "2026-12-25T00:23"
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
- [x] Test: two tasks approved at the same commit on one branch land together, and both are recorded as landed
- [x] Test: a refused batch sends its sender one message

## Notes


check 1: red 6786daff4 TestLandBatchMissingSecondBranchNamesItAndItsTask (named the first branch); green 44fab7457: resolveBranches (land/resilience.go) names the task's own branch, fetch() names the ref git reports; mutant 'no candidate refusal off' -> that test fails
check 2: TestLandBatchTasksSharingOneBranchLandTogether red 6786daff4 ('no branch X on origin'); green: a task with no branch of its own takes the branch whose tip is its APPROVE SHA, equal tips replay once (land.go attempt); mutants: dup skip off, branch pick off -> that test fails. Resume of a batch with a shared tip is not resumed (starts fresh), not tested
check 3: TestLandRefusedBatchSendsOneMessage red 6786daff4 (3 messages); green: one message naming every task (cli/land.go); mutant per-task message back -> fails
## History
- 2026-12-25T00:04 todo -> doing/active (take)
- 2026-12-25T00:23 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T00:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:23 review 1 acknowledged by crab
