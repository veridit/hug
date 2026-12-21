---
id: h7c6jz
title: "An empty tag cannot be removed, and lint's fix lines for it are empty"
state: todo
type: "bug"
priority: "low"
assignee: []
labels: ["board","paper-cut","plan"]
rank: "000000000r"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
---

## Goal
A task carrying an empty tag can be cleaned with one command, and lint names that command instead of 'tags add' with no name.

## Purpose
crab 2026-12-21 23:31Z: p277bp carries an empty tag; lint says 'fix: hug task tags add ' and 'or: hug task set p277bp --tag =', and the second is refused with 'fix: hug task set p277bp --tag NAME'.

## Principle
Every fix: line must run. An empty tag is never written; an existing one is dropped by --tag = or by lint's fix.

## Depends on

## Acceptance
- [ ] Fail-first test: a task file with an empty tag; lint's fix line runs and removes it
- [ ] Test: hug task set ID --tag '' and --tag ' ' are refused; nothing writes an empty tag

## Notes
