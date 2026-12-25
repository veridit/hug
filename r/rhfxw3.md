---
id: rhfxw3
title: "The coordinator can review a waiting task while its member works on another"
state: todo
type: bug
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzv"
created: 2026-12-25
updated: 2026-12-25
---

## Goal
The coordinator approves or amends a finished task that its member has parked, without touching the member's other task.

## Purpose
2026-12-25: panda parked 9j9gsk and 8vw5fy with hug task wait 'for crab's review' and took the next task, as told. hug then refused review and answer (doing/waiting -> doing/review), and refused resume because the member had another task in doing. crab had to park the member's live task for a second to approve the other one, twice in one day.

## Principle
The one-doing-task rule is about who works, not about who reviews. The smallest change: review and answer work from waiting, and a task in review or landing does not count as the member's doing.

## Depends on

## Acceptance
- [ ] Test: a task in waiting whose member works on another is reviewed and approved by the coordinator; the other task's stage does not change
- [ ] Test: an AMEND on it says so to the member and leaves it queued, not active beside the other

## Notes
