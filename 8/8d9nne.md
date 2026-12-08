---
id: 8d9nne
title: "Flake: TestWriteEndsInterruptedSyncRebase sees a worktree git no longer knows"
state: "doing"
type: feature
priority: ""
assignee: ["8d9nne-engineer"]
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-08T10:08"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
TestWriteEndsInterruptedSyncRebase passes every run, or names the defect in sync/worktree handling that makes it fail.

## Purpose
CI 47851686041 attempt 1 (ci/tet13b, 183b6208, ubuntu -race): rebase_recover_test.go:23 '[sync]: open: .../two/.hug/tasks is not a working checkout of hug/tasks (git no longer knows it as a worktree)'; attempt 2 passed. Outside tet13b's diff.

## Principle
A test fails for a defect, not for a slow machine: find what removed or unregistered the worktree (a concurrent prune, a parallel test sharing state, a real race in sync) before changing the test.

## Details
huginn/internal/cli/rebase_recover_test.go:23. Seen once so far. Check whether a git worktree prune or another test's cleanup can unregister clone two's .hug/tasks while the test runs.

## Depends on

## Acceptance
- [ ] cause named from logs or a local repro (stress with -count and -race)
- [ ] fix or test change; 20 runs of the package's -race test pass

## Notes


CAUSE (real defect in hug, not test isolation): Open races the end of a background pass's git rebase. Log: CI 47851686041 a1 line 728, rebase_recover_test.go:23 is execute(t, b, "sync") right after clones()+a's push, so b's background pass (nudged by b's init/sync) is fetching+rebasing b's board. Code: gitbranch.go:465 symbolic-ref fails while git rebase has HEAD detached; gitbranch.go:466 r.rebasing() then reads rebase-merge/head-name (gitbranch.go:591-602) AFTER the rebase ended (git reattaches HEAD, then removes rebase-merge: probed with a reference-transaction hook on git 2.54, rebase-merge present for every detached moment). Both checks fail on two different instants, so Open returns 'not a working checkout ... (git no longer knows it as a worktree)' with a fix that moves the board away. No prune involved: no 'worktree prune'/gc call in gitbranch or cli (grep), and clones() isolates HOME-free config per repo. Repro: new huginn/gitbranch/open_race_test.go TestOpenWhileARebaseEnds (a git shim ends a stopped rebase right after symbolic-ref) FAILS on 2c2fbe0a with the CI message verbatim. Stress of the original test: 60/60 single-test -race runs passed locally (window too narrow on macOS). Proposed fix: before declaring the checkout stale, wait on hug's own rebase lock (hug-rebase.lock, held by startRebase across git rebase, rebase_recover.go:32-51) and re-read HEAD; only then rebasing()/stale. Awaiting crab's ruling before changing production code.
## History
- 2026-12-08T10:08 todo -> doing/active (take)
