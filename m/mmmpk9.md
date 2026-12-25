---
id: mmmpk9
title: "A review verdict restarts a reviewer under hug team run"
state: todo
type: feature
priority: ""
assignee: ["hugr"]
labels: ["cost","tui"]
rank: "zzzzzzzzzzqq"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
---

## Goal
hug task review ID --by NAME with APPROVE, AMEND or BLOCK on the run's board leaves the restart marker, as hug task done does.

## Purpose
Ruled by crab 2026-12-11 00:51Z; finch's snn616 APPROVE (ck3tdk) notes it is not in 229b8f6e, so a reviewer under hug team run never restarts.

## Principle
hug itself leaves the marker on its own recorded fact; same board rule as done.

## Details
For: mechanic. Also finch's survivor B9: a test that hug team run sets HUG_TEAM_BOARD to the git dir, not the cwd.

## Depends on

## Acceptance
- [ ] A test: a verdict on the run's board leaves the marker; elsewhere none
- [ ] A test for B9

## Notes

crab: goes with tykdwy on one branch, for sheep.
