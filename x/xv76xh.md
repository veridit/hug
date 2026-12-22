---
id: xv76xh
title: "No drift: work in flight stays tied to an open task, and closing cleans up"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["board"]
rank: "zzzzzzzzzzzr"
created: 2026-12-21
updated: 2026-12-21
---

## Goal
Branches, worktrees and half-done tasks never pile up: each belongs to an open task, and closing removes them.

## Purpose
jhf 2026-12-21 17:47 local: statbus's foreman found long-pending tasks, ~30 unmerged branches and old worktrees on taking stock. crab's own stock-take: 113 worktrees (89 of closed tasks), 294 branches on origin plus 467 ci/, 2 doing tasks untouched 26-31 days.

## Principle
General pieces in hug's workflow, not foreman doctrine. Waiting on a person is not stale (jhf 18:18 local): it shows as waiting with its age, never as a finding. Remove only when nothing can be lost.

## Depends on

## Acceptance
- [ ] Children done; a later stock-take on hug and statbus finds no leftovers of closed tasks and no doing task untouched without a stated wait

## Notes
