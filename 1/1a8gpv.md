---
id: 1a8gpv
title: "The estimate's projection never locks a task out of its own checks"
state: todo
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cost"]
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
budget: "5.00"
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

## Notes
