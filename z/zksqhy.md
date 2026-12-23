---
id: zksqhy
title: "A sender can see which of its messages nobody read"
state: todo
type: feature
priority: "low"
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
hug msg sent lists my messages: read, delivered or still unread, and to whom.

## Purpose
ibis found it (az7zxy, 2026-12-23): a message to a member whose session ended is filed, and the sender is told NAME sees it later. When the name has gone to a new member it never will, and no command shows the sender that it is still unread.

## Principle
Read from the receipts that exist; no new state. The oldest unread ones first.

## Depends on

## Acceptance
- [ ] Test: hug msg sent shows a read, a delivered and an unread message with their state
- [ ] Test: a message whose addressee's name went to a new member says that nobody will read it, with fix: send it to the task's holder

## Notes
