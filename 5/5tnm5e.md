---
id: 5tnm5e
title: "Write-turn queue test fails on a slow Windows runner, not on a defect"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-09
updated: 2026-12-09
---

## Goal
TestWriteTurnQueueOutlastsPerHolderDeadline fails only when the per-holder rule is broken, never because a runner is slow.

## Purpose
Tests fail for defects, never for slowness (Jørgen). CI 48349536250 (j2ks7d-amend fail-first, windows-latest) failed it on code it does not cover.

## Principle
Prove the rule (the clock runs per holder, the queue outlasts one deadline) with a margin the holder's own work cannot eat, or a controlled clock; no raised timeouts, retries or reruns.

## Details
Failure: turn_test.go:73 'child 1: exit status 1 / turn: memory writes are held by pid 2844 (store.test.exe ...) since 16:37:36 for 1s, far longer than any normal write'. The child sleeps 400 ms inside a 1 s TurnStuckAfter, plus Open, WriteTurn and an INSERT on a Windows runner; a holder that exceeds 1 s makes the waiter give up. muninn/internal/store/turn_test.go:22-90, turn.go:71-82.

## Depends on

## Acceptance
- [ ] The test's pass or fail no longer depends on how fast the runner is: holder work time is not compared against the stuck deadline (code reading in a note)
- [ ] Breaking the per-holder clock (the waiter's deadline counts the whole queue) still fails the test (mutant, go test -overlay, full package)
- [ ] CI 8/8 on the change

## Notes
