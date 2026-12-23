---
id: mgph0a
title: "Release gate refuses a land whose macOS jobs are still queued"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
scripts/release accepts a landed commit whose macOS tests passed on this Mac, also while GitHub's own macOS jobs still wait for a runner.

## Purpose
v2612.0.24, 2026-12-23: 658cbd787 was landed by hug land with 15 green jobs and the macOS tests run here, and the release refused it: 'run 51207220095 has 17 jobs, not 18'. GitHub lists test-shards only when the jobs it needs have ended, so with macOS queued the run has one job fewer.

## Principle
Every job is accounted for: green on GitHub, or run here on the same commit. The only job that may be absent is test-shards, and only while a macOS job has not run. Any other wrong count is still refused, naming the missing job.

## Details
scripts/lib-land.sh mac_run_judged compares total with EXPECT_JOBS (18). judgeMac (huginn/internal/land/macos.go) has no count at all and accepted the same run; the shared table huginn/internal/land/testdata/judgemac.tsv has 'still queued' only WITH test-shards listed, a state GitHub does not give. Record the real run's job list as a case. Also: after a land whose macOS tests ran here, hug land cancels the run's macOS jobs that never started: nobody needs them, runners are scarce, and the run then ends. Never cancel when one has run a step. The release's first stderr line (the reason) was lost in crab's log, only 'fix:' was seen: check that both lines reach a caller that merges 2>&1.

## Depends on

## Acceptance
- [ ] Fail-first test (scripts/test-land.sh and the shared table): 17 jobs, macOS queued with no step, test-shards absent, land record there: released
- [ ] Test: any other job absent, or test-shards absent with all macOS jobs green, is refused naming the job
- [ ] Test: hug land cancels the never-started macOS jobs' run after main has moved, and leaves a run alone when one has started

## Notes
