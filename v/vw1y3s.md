---
id: vw1y3s
title: "TUI: back from a child task returns to the same row in its parent"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzx0i"
created: 2026-12-19
updated: 2026-12-19
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
parent: "z4azhr"
done_at: "2026-12-19T14:30"
done_release: "v2612.0.1"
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
- [x] Open a parent, move to child 7, enter, back: focus is on child 7 and the viewport offset is as before (test, fails before)
- [x] Same for a dependency and a link row (test)
- [x] If the parent lost rows meanwhile the focus is clamped, no panic (test)

## Notes


check 1: crab-vw1y3s 40394e53: TestBackFromChildKeepsTheChildFocused (Epic, height 11, second child, YOffset>0) failed before ('back: pane 1 idAt 0, want pane 5 idAt 1'), passes after; tui package ok 83.8s
check 2: TestBackFromDependencyAndLinkKeepsFocus failed before ('the dependency: back on pane 1 ... want pane 2'), passes after
check 3: TestBackClampsWhenTheParentLostTheRow: child unparented + reload while open; back opens the epic fresh (checks, offset 0); mutant 'no fallback' fails it ('focus on pane 5 idAt 1, a stop the page no longer has')
crab: on main f64346ea (land CI 50529082225 18/18).
landed a26699f on main 2026-12-19: tui: Esc back returns to the row the task was opened from (vw1y3s)
shipped in v2612.0.1 (a26699f)
## History
- 2026-12-19T13:53 todo -> doing/active (take with a4zj2d)
- 2026-12-19T14:30 doing/active -> done (done); was doing_since: 2026-12-19T13:53; doing_with: a4zj2d
