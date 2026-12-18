---
id: dn8m1e
title: "CI: macOS shards must not wait 15 minutes for a runner"
state: "doing"
type: feature
priority: "medium"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-18
updated: 2026-12-18
parent: "ezjqqz"
doing_since: "2026-12-18T07:35"
doing_with: "atbme8"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A push's macOS jobs start within a few minutes even when GitHub's macOS arm64 pool is short

## Purpose
2026-12-18, after 7s66md raised macOS to 3 shards: runs 50262466586 (twice), 50271791028, 50277588837 lost macOS shards with 'The job was not acquired by Runner of type hosted even after multiple attempts'; each cost 15 minutes and a manual requeue.

## Principle
Measure first: count no-runner cancels per macOS shard count over a week of runs. Options: fewer macOS shards, macos-15-intel, or macOS only on main/land branches. No retries of test failures.

## Details
Annotation also says 'Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times.' ci.yml matrix lines 37-39 (macos-latest, 3 shards). Tool: /Users/jhf/.jcode/scratch/crab-ci-wait.py requeues only no-runner cancels.

## Depends on

## Acceptance
- [ ] A table of no-runner cancels per run for the last 30 runs, before and after the change
- [ ] 10 consecutive pushes after the change have no macOS job cancelled for want of a runner

## Notes


## History
- 2026-12-18T07:35 todo -> doing/active (take with atbme8)
