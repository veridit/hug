---
id: agwrct
title: "ci-shard: kill mutant A5 (package under cli/ dropped)"
state: "doing"
type: feature
priority: "medium"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzk"
created: 2026-12-18
updated: 2026-12-18
parent: "ezjqqz"
doing_since: "2026-12-19T12:50"
doing_with: "a4zj2d"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
---

## Goal
scripts/ci-shard.sh drops exactly huginn/internal/cli from the package list, never a package below it, and a test proves it

## Purpose
finch's mutant A5 (grep -vx to grep -v) survives: a future package under huginn/internal/cli/ would vanish from every shard while test-shards stays green

## Principle
Fail-first test in scripts/test-ci-shard.sh; no change to how shards are cut

## Details
finch 7s66md answer 2, scratch/finch-7s66/mut2.py A5. Kill: the fake go list in test-ci-shard.sh gets a line $CLI/sub and the test expects 'pkg .../cli/sub' in the live list.

## Depends on

## Acceptance
- [ ] test-ci-shard.sh fails with A5 applied and passes without it

## Notes


## History
- 2026-12-19T12:50 todo -> doing/active (take with a4zj2d)
