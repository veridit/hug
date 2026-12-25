---
id: 1a8gpv
title: "The estimate's projection never locks a task out of its own checks"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cost"]
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
budget: "5.00"
doing_since: "2026-12-25T17:49"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
A task stopped by its projection can still be ticked, noted and sent to review; and the stop names the command that lifts it.

## Purpose
88zt0k 2026-12-25 21:05Z: everything built, 1 of 4 checks ticked, spent $3.28 of $5. The projection (spent x checks / ticked) said $13, so check, note and review were refused. Ticking is what would have corrected it. The coordinator raised the budget to $7 and it was still refused, since the rule wants a budget above the projection.

## Principle
The spent money against the budget stays a hard stop for new work. A projection is a guess: it informs, and never refuses the record of work done. The message to the coordinator gives the amount that lifts it.

## Depends on

## Acceptance
- [ ] Test: with the projection over 1.5x the estimate and spent under the budget, check, note and review by the holder are accepted
- [ ] Test: the stop's fix line names hug task set ID --budget with an amount that lifts it

## Sessions
- 2026-12-25T17:49 session pig:01a2af2e-3f36-77a9-aaba-c540b9086a1e by sheep from pig:hug-base-engineer-44b4ed43

## Notes

crab: small, huginn/internal/cli/budget.go. Design in at most ten lines first, then hug task ask crab. In it: which commands a holder under a stop may still run, for each of the two stops (over budget; projection). My view: the record of work done (check, note, review, ask, wait, give back) passes under both, and only new work (take, plan) is refused; and with fewer than two ticked checks a projection is no evidence and stops nothing. Data: 18 to 25 December, 20 finished tasks spent a median 0.27 (sheep) and 0.72 (panda) of the estimate, none over 1.5x (z64afg check 3).
Red tests first. Touched packages by name, whole cli once at the end, no pretest without crab's go: the Mac is loaded. Then take 0kk336: read its newest design note and do the trial on ten reviews; ask crab before the first model call, with the cost.



## History
- 2026-12-25T17:49 todo -> doing/active (take)
