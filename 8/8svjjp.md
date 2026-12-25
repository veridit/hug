---
id: 8svjjp
title: "The board line offers done on an approved task that has not landed"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzh"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T03:55"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
review_by: "crab"
review_since: "2026-12-25T04:15"
---

## Goal
A task in stage landing is never offered hug task done; the one who lands it is told to land it, others hear nothing.

## Purpose
2026-12-25 07:18Z crab's hook line said 'every check of sm4px7 holds ... Close it: hug task done sm4px7'. It was approved and not on main, so done would refuse.

## Principle
Same decision as task.Stage and MemberLanding; no second rule in the hook.

## Details
muninn/internal/recall/boardcue.go, the line 'every check of ID holds'. Stage landing came with ywbp42.

## Depends on

## Acceptance
- [x] Test: with a task in landing, the coordinator hears hug land ID (once), a member hears nothing about done

## Notes


check 1: TestLandingStepNeverOffersDone (huginn/internal/task/step_test.go) red first: 'APPROVE SHA' owner got 'Hand it to crab for review', coordinator-owner got 'Close it: hug task done'; now Kind ship For coordinator, Next 'hug land ID --model MODEL', owner's NextFor 'hug task next'; TestLandingStepIsSaidToTheCoordinatorOnly (recall): crab hears it once, owner nothing. 758bf4e8c8ccc0ea7e13b0ed399405c8450400d8
Tip 758bf4e8c8ccc0ea7e13b0ed399405c8450400d8, branch 8svjjp from origin/main 398333a3c. Cause: StepOf (task/step.go) ignored Landing/Stage landing; an 'APPROVE SHA' answer is no Approval (approvalWords lacks the SHA), so it fell to the done/hand-to-review steps. Fix is in StepOf before the approval branch, one decision, the hook reads the step. Run whole: task, board, muninn/internal/recall, muninn/run, mcp, repocheck ok; cli -run 'Step|Land|Done|Next|Review|Approv|Ship' ok (501s). No pretest. Mutant not run. Not fixed, same symptom other cause: muninn/run/board.go:112 blanks the step of a task whose review was delivered, and recall's fallback (boardcue.go case "", "take") then offers done on any task with all checks ticked.
Mutant: the landing branch in StepOf disabled -> TestLandingStepNeverOffersDone fails.
## History
- 2026-12-25T03:55 todo -> doing/active (take)
- 2026-12-25T04:15 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T04:15 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T04:15 review 1 acknowledged by crab
