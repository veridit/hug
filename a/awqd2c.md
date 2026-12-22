---
id: awqd2c
title: "scripts/release counts a job that passed on this Mac"
state: todo
type: feature
priority: "medium"
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-22
updated: 2026-12-22
---

## Goal
scripts/release accepts a commit when every CI job passed on GitHub or on this Mac, on that same commit.

## Purpose
jhf 2026-12-22 17:38Z: 'You may release a job passes here or there. It passes deterministically.' v2612.0.21 needed a hand-written gate (scratch/crab-release-gate.sh) because GitHub had no macOS runner for two jobs.

## Principle
A shortcut in waiting, never in testing. The evidence is what hug task land recorded, never a flag that says 'trust me'. A job that ran and failed stops the release.

## Details
Split from p9eehn at wolf's request (q9yvr2). p9eehn records in the land note a line a script can read: 'macOS tests ran on HOST on SHA (jobs: ...) ok'. ci_green in scripts/lib-land.sh reads it for the jobs that never got a runner (0 steps, or still queued). The one-off gate's jq rule is a worked example. Local evidence must cover all a macOS job does: go vet, the shard's tests, third_party/reflow, the pure-Go build.

## Depends on
- p9eehn

## Acceptance
- [ ] Test (scripts/test-land.sh), failing first: a commit whose macOS jobs had no runner and whose land recorded them passing here is released
- [ ] Test: no record, a record for another commit, or a job that ran and failed is refused, naming the job, with a fix: line

## Notes
