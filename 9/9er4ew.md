---
id: 9er4ew
title: "A new foreman is shown the last foreman's handover"
state: todo
type: feature
priority: ""
assignee: []
labels: ["plan"]
rank: "000000000006"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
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
