---
id: 2k8hqd
title: "A member that ticks its last own check without review stays active, unseen"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
---

## Goal
When a member has ticked every check that is its own, the coordinator hears it the same way whatever check is left for others

## Purpose
crab 2026-12-20 01:08Z: swift finished cahk58 at 22:5x (checks 1-2 ticked, CI 18/18, check 3 Seid's for crab), stage stayed active, no review request and no message; crab's watcher waited 2.5 h. Earlier the same day heron, tern and kite were announced 'ticked the last own check ... in review by you'

## Principle
Find why this case differs (which check counts as own) and fix the rule, not the member prompt

## Details
cahk58 checks: 1 [x], 2 [x], 3 [ ] 'Seid's coordinator hands a task over with it' (no owner marked). The announcement 'X ticked the last own check of ID' moved the task to review in mmfw71, d3br33, e8x1vv.

## Depends on

## Acceptance
- [ ] Fail-first test: a task whose remaining check names another party (or the coordinator) goes to review when the member ticks its last own check, with the same announcement

## Notes
