---
id: mmmpk9
title: "A review verdict restarts a reviewer under hug team run"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cost","tui"]
rank: "zzzzzzzzzzqq"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
doing_since: "2026-12-25T00:56"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["sheep"]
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


handed over from hugr (no model recorded) to sheep (claude-sonnet-5-5): crab's note on mmmpk9: goes with tykdwy on one branch, for sheep
## History
- 2026-12-25T00:56 todo -> doing/active (take)
