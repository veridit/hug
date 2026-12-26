---
id: kxyjeh
title: "CI: a slow Windows runner is not a red test"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-26
updated: 2026-12-26
budget: "2.00"
doing_since: "2026-12-26T07:05"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
A runner four to six times slower than usual still finishes green; a test that hangs still ends the job.

## Purpose
Run 51935150106 (ycsy7f), 26 December: windows 6/8 red, 'panic: test timed out after 10m0s' in huginn/gitbranch, 1 s into its running subtest. Nothing hung: gitbranch 145 s -> 600 s, cli 133 -> 563, muninn/internal/project 46 -> 254, huginn/run 32 -> 189, setup-go 22 -> 108 s. huginn/internal/tui takes 382 to 444 s on Windows on a normal day.

## Principle
Only the limits change. No retry, no test skipped, no test made shorter here.

## Details
.github/workflows/ci.yml: go test runs with Go's own 10 minute limit per package; the job has timeout-minutes 30 (3qqbwm; the slowest green shard was 13.1 min).

## Depends on

## Acceptance
- [ ] go test in both lines of the shard step has an explicit -timeout, and the job's limit leaves room for it to print which test hung
- [ ] Note: what else counts on 30 minutes (hug land's own waits, scripts/pretest, repocheck), read and right with the new numbers

## Sessions
- 2026-12-26T07:05 session pig:01a2b199-134b-73cf-bf0e-49593c235afa by sheep from pig:hug-base-engineer-1d940fdc

## Notes


## History
- 2026-12-26T07:05 todo -> doing/active (take)
