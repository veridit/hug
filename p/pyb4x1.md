---
id: pyb4x1
title: "Short ordered up-next list on top of coarse priority"
state: "doing"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzza"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
doing_since: "2026-12-18T07:35"
doing_with: "atbme8"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
The foreman sets the next N tasks in order with one command; next and the board follow it; the rest keeps coarse priority.

## Purpose
Ordering every task is busywork and goes stale; with no order the foreman drifts. Jørgen 2026-12-17 22:33Z.

## Principle
Only the up-next list is numbered. Everything else: priority (critical/high/normal/low) and age. No plan file.

## Details
Proposal: hug task up ID1 ID2 ... replaces the list (cap 10); hug task up --add ID / --drop ID; done tasks leave it. hug task next takes from it first. ls and the TUI show 1..N on top. MCP task_update action up. Source for hug team plan (3m16v3). Today's full order via move/--top stays but is no longer needed.

## Depends on

## Acceptance
- [ ] hug task up A B C, then hug task next returns A; after done A it returns B
- [ ] ls and the TUI show the up-next list numbered on top, then the rest by priority
- [ ] a new task never re-ranks the up-next list

## Notes


## History
- 2026-12-18T07:35 todo -> doing/active (take with atbme8)
