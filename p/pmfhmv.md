---
id: pmfhmv
title: "hug task done warns when the task's branch is not on main yet"
state: todo
type: feature
priority: "normal"
assignee: []
labels: ["land"]
rank: "zzzzzzzzzzqa"
created: 2026-12-10
updated: 2026-12-10
---

## Goal
hug task done on a task whose branch has commits not on the default branch says so and asks for landing first, with a fix line.

## Purpose
Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z: heron closed ckv9tc before its branch was on master.

## Principle
Use what git knows (branch recorded at take, merge-base); a warning with a fix, or a separate landed step if the architect finds it simpler.

## Details
Taken tasks record their branch (task_take cwd); boards differ in default branch (main, master).

## Depends on

## Acceptance
- [ ] Test: done on a task whose branch is ahead of main warns and names the branch
- [ ] Test: done after the branch is merged is silent

## Notes
