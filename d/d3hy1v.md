---
id: d3hy1v
title: "hug land: a git that succeeded is never read as failed on a loaded Mac"
state: todo
type: bug
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
---

## Goal
hug land takes git's exit as its answer, and a git failure always says why.

## Purpose
Land of wftee6 and 1a8gpv, 2026-12-25 22:41Z: TestLandKeepsWhatWouldLoseWork failed on this Mac with 'git commit ... :' and no reason. land.go runs git through pipes with WaitDelay 2 s: when git's child (maintenance) or a starved goroutine holds a pipe longer, os/exec returns ErrWaitDelay though git exited 0, and gitError drops that error. gitbranch had the same fault, fixed by files instead of pipes (ad62aa); its sibling in land.go was missed. A real land would stop the same way.

## Principle
One way to run git and read its answer, the one gitbranch has. No longer delay, no retry.

## Depends on

## Acceptance
- [ ] Test: with a process holding git's output for 30 s after git exits 0, land's git returns the answer without an error
- [ ] Test: a git that dies with no output gives an error that names its exit or signal

## Notes
