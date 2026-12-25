---
id: p3jy2y
title: "hug msg send to several names, and to everyone on the board"
state: "doing"
type: feature
priority: "high"
assignee: ["sheep"]
labels: ["team"]
rank: "0000000d"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-25T01:09"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
One hug msg send reaches several named agents (a,b,c) or every live member of the board, one message each, one receipt line each.

## Purpose
Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z: no broadcast; looping sends in a shell fails (2rmfsm).

## Principle
One message per recipient, filed and pushed as a single send; refusals per recipient, never all-or-nothing silently.

## Details
Pairs with 2rmfsm and the team roster (01z2j0: board members).

## Depends on

## Acceptance
- [ ] Test: send a,b,c gives three receipts, one per recipient
- [ ] Test: send to the board reaches each live member once

## Notes

crab 11:13: Jørgen asked 2026-12-10 10:12Z for messaging the whole team. Priority high; wren's msg queue: 0971dm, then p3jy2y, then y363q4 (send to a role, needs the roster 01z2j0), then je6dqa.


## History
- 2026-12-25T01:09 todo -> doing/active (take)
