---
id: vw1y3s
title: "TUI: back from a child task returns to the same row in its parent"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-19
updated: 2026-12-19
---

## Goal
Esc/back from a task opened from a parent's CHILDREN, DEPENDENCIES or links puts focus and scroll back on the row it was opened from

## Purpose
jhf 2026-12-19: opening child 0edbym of 3rpv14 and going back lands at the top, so walking the children one by one needs re-scrolling each time

## Principle
The detail stack keeps where you were, not only which task; no new keys

## Details
tui.go back(): detailStack holds only paths; back calls startFocus() and openTop(), which reset detailPane, acceptance/dependency/link/file and the viewport to the top. Push sites: detail.go:487, links.go:64. Fix: push {path, pane, the four indexes, YOffset}; back restores them (clamped if the task changed).

## Depends on

## Acceptance
- [ ] Open a parent, move to child 7, enter, back: focus is on child 7 and the viewport offset is as before (test, fails before)
- [ ] Same for a dependency and a link row (test)
- [ ] If the parent lost rows meanwhile the focus is clamped, no panic (test)

## Notes
