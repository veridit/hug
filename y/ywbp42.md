---
id: ywbp42
title: "An approved task keeps waking its engineer until it lands"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzzz"
created: 2026-12-24
updated: 2026-12-24
doing_since: "2026-12-24T23:34"
stage: "active"
model: "claude-sonnet-5-5"
branch: "ywbp42"
worktree: "/Users/jhf/Projects/hug/.hug/wt/sheep-tzchep"
held_by: ["sheep"]
---

## Goal
After a reviewer's APPROVE, the task shows that it is approved and waits for the land, and hug does not wake its engineer to go on with it.

## Purpose
2026-12-25: exj7gq, 9qktw9 and tzchep were approved and waiting for crab's land. Their stage went back to active, so sheep was woken as if work was left, and asked for a review of all three again only to stop the wake-ups. Each round costs model calls for the engineer and the coordinator, and fills the reviewer's list with reviews already given.

## Principle
The approval already exists as the review answer (land.ApprovedSHA). Derive the stage from it; no new field to keep in step. A new commit on the branch after the approval, or a comment that asks for a change, makes the task active again.

## Depends on

## Acceptance
- [ ] Test: an APPROVE on the branch's tip shows the task as approved, waiting for the land, and its engineer gets no wake-up for it
- [ ] Test: a new tip after the approval, or a review answer that asks for changes, makes it active again
- [ ] In hug tui an approved task is not in the reviewer's list of open reviews

## Notes

Related and done: p6t4r8, njk9m4, kwfnsj, xkc80k. So the approved state exists in parts; find first why it did not hold for exj7gq, 9qktw9 and tzchep.


## History
- 2026-12-24T23:34 todo -> doing/active (take)
