---
id: tet13b
title: "Windows: TestOneSignalPerWrite saw 2 change signals for one write"
state: "doing"
type: feature
priority: "high"
assignee: ["tet13b-engineer"]
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-07T15:04"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
hug tui's watcher gives one change signal per write on every OS, or the test names why Windows differs and checks that instead.

## Purpose
First seen CI 47832412601 (ci/gwgncy, 5e4d2fd4), windows: 'watch_test.go:376: one write (task file, then the commit) gave 2 change signals, want 1'. gwgncy touches no huginn code; not in the 20 previous failed runs.

## Principle
A test fails for a defect, not for a slow machine: find whether the watcher debounces too short on Windows (a real double reload) or the test's window is wrong.

## Details
huginn/internal/tui/watch_test.go:376. Rerun requested for 47832412601.

## Depends on

## Acceptance
- [ ] the cause is named from a trace or the watcher's events on windows
- [ ] a fix or test change with 20 windows CI runs passing

## Notes

crab 13:54Z: guppy also saw it only once in 4+ earlier windows logs. Rerun of 47832412601 cancelled because gwgncy moved on to 5419ff3e (CI 47835174203); watch whether it repeats there.


## History
- 2026-12-07T15:04 todo -> doing/active (take)
