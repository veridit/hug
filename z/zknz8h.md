---
id: zknz8h
title: "Every take records the taker in held_by, budgeted or not"
state: "doing"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzu"
created: 2026-12-18
updated: 2026-12-18
parent: "ezjqqz"
doing_since: "2026-12-18T07:27"
stage: "review"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
review_by: "finch"
review_since: "2026-12-18T07:54"
---

## Goal
A name that ever held a task is in its held_by, so a budget set later cannot be raised by a past holder

## Purpose
vnn2f6 round-4 S4 probe (otter): X takes with no budget, gives back, jhf sets --budget 90 while todo, X runs 'set ID --budget 500' and gets code 0, because held_by is written only at a budgeted take or a set on a doing task (store.go:419, :746).

## Principle
One rule for 'held': written at take, never inferred from history. Nothing reads held_by as 'is budgeted'; budget presence is its own check.

## Details
crab ruling on vnn2f6 (2026-12-18). Watch: unbudgeted task files gain a held_by line; cache SchemaVersion/fingerprint if the field's write path changes; stoppedTasks must still skip tasks with no budget. Needs a finch review: it changes who may set a budget.

## Depends on

## Acceptance
- [x] Test: X takes with no budget, gives back, a person sets a budget while todo, X's set --budget is refused with a fix: line
- [x] Test: a task with held_by but no budget is never stopped

## Notes


check 1: TestBudgetUnbudgetedTakeRecordsHolder (huginn/internal/cli/budget_heldby_test.go): failed before the fix (code 0, 'budget: 90.00 -> 500.00'), passes after; store.go holdBy at every take
check 2: TestBudgetHeldByWithoutBudgetNeverStops passes; mutant removing the Budget==''&&Estimate=='' skip in stoppedTasks survives: equivalent, budgetReport returns nil with no budget/estimate (budget.go:37)
09ee1137 branch zknz8h-otter, CI 50296588219 18/18 on that headSha. go test ./cli ./task ok. SchemaVersion not bumped: Parse unchanged, only the take write path. CHANGELOG under Unreleased. Open: finch review.
## History
- 2026-12-18T07:27 todo -> doing/active (take)
- 2026-12-18T07:54 doing/active -> doing/review (review: otter ticked the last own check)
- 2026-12-18T07:54 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T07:54 review 1 acknowledged by crab
- 2026-12-18T07:55 handed to crab: otter's session went silent (last seen 2026-12-02 09:16)
