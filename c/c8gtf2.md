---
id: c8gtf2
title: "A follow-up task can point at its origin without blocking it"
state: todo
type: feature
priority: ""
assignee: []
labels: ["board"]
rank: "zzzzzzzzzw9h"
created: 2026-12-10
updated: 2026-12-10
---

## Goal
hug task new --from ID records where a task came from; the origin can close while the follow-up stays open.

## Purpose
Today the only link is --parent, which refuses the parent's done while a child is open; crab unlinked tq8m3c from nce5kz to close it.

## Principle
One field, shown in show and ls; no new states. Parent stays for real epics.

## Details
2026-12-10: tq8m3c (finch's SHOULD on nce5kz) set --parent nce5kz, then removed so nce5kz could close. hcasbj stays doing because child y61j85 is open; that one is a real epic.

## Depends on

## Acceptance
- [ ] Test: --from links a task; the origin's done succeeds with the follow-up open; show lists both directions

## Notes
