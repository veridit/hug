---
id: yjaqpa
title: "Windows CLI rest shard runs 513 of its 600 s cap"
state: "doing"
type: feature
priority: ""
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-10T14:30"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
The test-windows-cli rest shard finishes well under its 10-minute cap on a slow runner, by more shards or faster tests, never a raised cap.

## Purpose
A slow Windows runner turns CI red with no defect: a9tgz1 a08283d0 run 48532826392 hit 'panic: test timed out after 10m0s'.

## Principle
Jørgen: tests fail for defects, never slowness; no retries, no raised timeouts. Split or speed up; the hang guard stays.

## Details
Main 86a3a5d0 run 48528330003: rest shard 'ok ... huginn/internal/cli 513.521s'. Run 48532826392 job 149104501109: setup-go took 11 min (cache restore 11:12-11:23), then tests timed out at 600.075s; simple tests took 30-70 s (TestLsAskedEmptySaysSo 48.03s, TestDoneWithoutAnswerIsCounted 70.21s). 0n4rnx earlier: 450 of 600 s. ci.yml lines 75-151 hold the shard set-up.

## Depends on

## Acceptance
- [ ] The rest shard's slowest of 3 main runs is under half its cap (run ids)
- [ ] test-windows-cli-shards still proves every test ran in exactly one shard

## Notes


## History
- 2026-12-10T14:30 todo -> doing/active (take)
