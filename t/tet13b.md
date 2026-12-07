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


nautilus 14:36Z interim, windows evidence: probe ci/tet13b-probe, runs 47838936441 (4 shards) + 47841127360 (5 shards, under 2 suite loops): 270 windows runs of TestOneSignalPerWrite with the watcher's raw events traced, 270/270 'PROBE RESULT signals=1', 0 watcher errors, 0 'signal dropped', 0 turnWait-cap hits. Per run (all 270): hold from task file to release med 0.846 s, max 3.240 s (turnWait 5 s); last ref event lands med 32 ms BEFORE release (min -512 ms, max -11 ms: never after it); first signal med 200 ms after the last ref event (one debounce). Every run: file events pend, fire sees turnHeld=true, polls; the ref's 4 events come in the hold; one signal after release. Not seen: a signal during the held turn, a late event after release, two signals. Local repro of the one way I can make 2: turnWait shortened below the hold (300 ms) gives exactly 'gave 2 change signals' (signal sent while held, then one for the ref). So the only 2-signal path in the code is the turnWait cap (5 s) expiring; CI 47832412601's test took 8.61 s (probe max 7.81 s; the test's own floor is ~1.6 s fixed), i.e. setup+hold under heavy load. Next: probe 3 (hammer TryAcquire on a held turn for errors; a forced hold > turnWait to confirm the trace shape), then decide (a)/(b).
## History
- 2026-12-07T15:04 todo -> doing/active (take)
