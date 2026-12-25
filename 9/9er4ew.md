---
id: 9er4ew
title: "A new foreman is shown the last foreman's handover"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["plan"]
rank: "000000000006"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
doing_since: "2026-12-25T16:56"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
revised_budget: true
budget: "4.00"
---

## Goal
The first message of hug team run foreman names the task with the newest --handover note by the coordinator, when there is one.

## Purpose
Found 2026-12-25 while handing over: foreman.md says the next foreman reads the handover, but its start message (requests, inbox, plan) never leads to it. For now .hug/team/foreman.md of the hug board names the task by hand.

## Principle
One line in the start message, read from the board. Nothing when there is no handover since the last foreman started. Also here: the refusal while the coordinator is live prints an empty () where the harness should stand.

## Depends on

## Acceptance
- [ ] Test: a handover note by the coordinator is named in the start message; an older one that a foreman has read is not
- [ ] Test: the refusal says which harness the live session is in

## Notes

crab: small. Design in at most ten lines first (when does an older handover count as read; what the start message says), then hug task ask crab. Red tests first. After it is in review, take wftee6 the same way in the same session. Own worktree and task branch; push only that. No pretest without crab's go: a land is running on this Mac. Build and test with GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19.


## History
- 2026-12-25T16:56 todo -> doing/active (take)
