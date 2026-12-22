---
id: w9anr0
title: "Lint flags branches and worktrees that belong to no open task"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["board"]
rank: "zzzzzzzzzzzd"
created: 2026-12-21
updated: 2026-12-21
parent: "xv76xh"
---

## Goal
hug task lint finds branches (local and origin) and worktrees not tied to an open task, and tasks whose branch is merged or gone.

## Purpose
statbus: ~30 unmerged branches and an old db-seed worktree found only by hand; hug: 1 worktree with no task, 4 done-task worktrees with unlanded commits.

## Principle
The task records its branch and worktree at take (branch is already recorded; add the worktree). Read-only finding with a fix: line per item; never deletes on its own.

## Depends on

## Acceptance
- [ ] Test: an orphan branch, an orphan worktree and a task whose branch is gone each give one lint finding with a fix: line
- [ ] Test: a branch of an open task gives none

## Notes
