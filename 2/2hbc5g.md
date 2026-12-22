---
id: 2hbc5g
title: "N prompt says 'in the same epic' instead of a bare epic id"
state: "doing"
type: feature
priority: "low"
assignee: ["giraffe"]
labels: ["plan","tui","paper-cut"]
rank: "000000000i"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
doing_since: "2026-12-22T05:03"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["giraffe"]
---

## Goal
N's prompt on a task in an epic reads 'new task 6841af waits for, in the same epic (z4azhr Bug run…):', so no id needs mapping.

## Purpose
jhf 2026-12-21 13:16 local approving w5bgjj: the prompt 'new task ID waits for (in epic EPIC)' makes you map the epic id to see it is the task's own epic; say it is the same epic.

## Principle
Wording only, on one line: 'the same epic' plus the epic's id and short title, truncated to fit; the overview's 'new task in epic' prompt gets the epic title too.

## Details
huginn/internal/tui/tui.go:1350 (task page N) and :2142 (overview N in an epic).

## Depends on

## Acceptance
- [ ] Golden: N on 6841af's page shows 'new task 6841af waits for, in the same epic (z4azhr …):'
- [ ] Jørgen reads the N prompt without mapping ids after release

## Notes

crab 09:03Z rulings for hydra: branch from origin/main. Prompt reads 'new task ID waits for, in the same epic (EPIC short title…):', truncated to the width; the overview's 'new task in epic' prompt gets the title too. Update hahr3c's prompt-waits golden. changelog.d/2hbc5g.md. Then h7c6jz.


## History
- 2026-12-22T05:03 todo -> doing/active (take)
