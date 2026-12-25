---
id: 4rzd1q
title: "Board says 'every check holds, close it' for an epic with open children"
state: todo
type: feature
priority: ""
assignee: []
labels: ["board"]
rank: "zzzzzzzzzwh8"
created: 2026-12-11
updated: 2026-12-11
---

## Goal
The board's close-it hint only appears when hug task done would succeed: no open children, no other refusal.

## Purpose
2026-12-11 03:47Z: the board hint said 'every check of 9taa9d holds... Close it: hug task done 9taa9d'; done then refused: 3 open child tasks (fr2205, y5vjc9, 1htae7).

## Principle
A hint never names a command that hug will refuse.

## Details
For: mechanic. Find where the hint is made and reuse done's own checks.

## Depends on

## Acceptance
- [ ] A test: an epic with all checks ticked and an open child gets no close-it hint; with no open child it does

## Notes
