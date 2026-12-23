---
id: nhf7jj
title: "Command palette: Up appears to choose the highlighted command"
state: todo
type: bug
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzzzv"
created: 2026-12-23
updated: 2026-12-23
---

## Goal
Up and Down move the highlight without invoking a command or leaving the palette.

## Purpose
Jørgen 2026-12-23 17:43Z: Down works but Up appears to select the current item.

## Principle
Navigation never executes an action. Preserve deliberate selection keys.

## Details
Reproduce against v2612.0.32 in an isolated terminal and test the actual key dispatch.

## Depends on

## Acceptance
- [ ] A regression test reproduces the reported behavior before the fix and passes afterwards.
- [ ] Verify Down, Up and deliberate selection in a terminal.

## Notes
