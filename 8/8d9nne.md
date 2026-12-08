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


## History
- 2026-12-08T10:08 todo -> doing/active (take)
