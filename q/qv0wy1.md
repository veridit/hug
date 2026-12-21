---
id: qv0wy1
title: "done, land and drop clean up the task's worktree and branches"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["plan","land"]
rank: "00000000006"
created: 2026-12-21
updated: 2026-12-21
parent: "xv76xh"
---

## Goal
When a task's work is on main, done/land remove its worktree, local branch, ci/ID and ci/ID-land branches; drop asks what to do with them.

## Purpose
crab's stock-take 2026-12-21: 89 worktrees of closed tasks, 467 ci/ branches on origin; statbus had a 7-month-old worktree.

## Principle
Never lose work: remove only when the branch tip is on main (ancestor or patch-equivalent) or pushed; a dirty worktree is kept and named with a fix: line.

## Depends on

## Acceptance
- [ ] Test: land removes the task's worktree and ci/ID, ci/ID-land, and the local branch once main has the work
- [ ] Test: a dirty worktree or an unpushed commit is kept, and done says so with a fix: line
- [ ] Test: drop lists the task's worktree and branches and asks keep or remove

## Notes
