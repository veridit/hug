---
id: njk9m4
title: "An approved member cannot take its next task until the land is done"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
A member whose work is approved goes straight on: hug task next and take work at once.

## Purpose
p6t4r8 tells an approved member that nothing is left and sends it to hug task next, but take still counts the approved task as the member's one active task and refuses, and hug task done refuses because it is not landed. walrus stopped there on 2026-12-23 09:34Z with an empty hour ahead; ibis got past it only by parking the task with hug task wait. Every member meets this at every approval.

## Principle
One rule decides who does what after an approval: MemberLanding (p6t4r8). Where it names a coordinator, the task is no longer the member's active work, everywhere: take, next, the refusals, and what the member is shown. The assignee stays, so messages, cost and an AMEND still reach the member. No new state is written.

## Details
huginn/internal/task/busy.go decides busy; landed_done.go has MemberLanding. An AMEND after the approval, or a red land that comes back, makes it the member's active work again: then it has two, so say which comes first (the older) instead of refusing its own work. Check that the plan and the TUI's IN PROGRESS say who has it now (approved: crab lands it).

## Depends on

## Acceptance
- [ ] Test: after a delivered APPROVE with a SHA, the member's hug task take of another task succeeds with no --with and no wait
- [ ] Test: hug task next offers that member a new task, not the approved one
- [ ] Test: an AMEND after it makes the task the member's active work again, and names it first

## Notes
