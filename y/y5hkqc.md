---
id: y5hkqc
title: "Task page: the epic sits above the title, not in the meta line"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
---

## Goal
A task page shows its epic on a line above the task's title, so it reads as containing the task, and drops epic: from the meta line

## Purpose
jhf 2026-12-20 on d3br33 (request 2): epic:z4azhr comes after the branch (main) in the meta line, though the epic is above the task

## Principle
Same order as the crumbs (overview › epic › task); one place for the epic; no new keys

## Details
Meta line today: [doing] [asked] [bug] [high] assigned:crab · model · main  epic:z4azhr. Proposed: a dim line 'epic z4azhr  Bug run…' directly above the title, opened with Enter like any link.

## Depends on

## Acceptance
- [ ] golden 100x30: a task in an epic shows 'epic ID title' above its title, and no epic: in the meta line
- [ ] a task without an epic shows no epic line (golden)
- [ ] @jhf: the epic's place reads right on a task page

## Notes
