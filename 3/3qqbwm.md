---
id: 3qqbwm
title: "Land runs only the macOS shards GitHub has not started"
state: todo
type: feature
priority: ""
assignee: []
labels: ["land", "cost"]
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
---

## Goal
The local macOS run takes, before each shard, the next one whose GitHub job has not started a step, and leaves the rest to GitHub.

## Purpose
Measured in dn8m1e: with no GitHub machine a land waits about 12 min for its own sequential 3-shard run (25-27 min from push, against 12 for the other jobs).

## Principle
Same proof, earlier: every unit still runs on the exact commit on some macOS. Ask before each shard; a started GitHub shard is left to GitHub; when none is left, wait and ask again until every macOS job ended green or is covered here. No fixed wait, no retries.

## Details
Code: huginn/internal/land/macos.go (macDecide, judgeMac, downloadShards, localShards), local.go:261 (startMac), scripts/ci-local-macos (loop over shards 1..3). Test-shards' checks need ran-macos-K.txt and all-macos.txt for every K: fetch shard-macos-K artifacts of GitHub jobs that succeeded. Evidence: dn8m1e note and message tcntyy (run 51872126598: only shard 1 was queued, 2 and 3 had finished green on GitHub).

## Depends on

## Acceptance
- [ ] Test: fake run with 2 green jobs and 1 queued: the local command gets shard 1 only
- [ ] Test: a GitHub job that started and was cancelled with no step gets its shard run here
- [ ] Test: land started again after a red run does not count a shard from an older SHA
- [ ] Test: a GitHub-green shard whose artifact is missing stops the land (mutant killed)
- [ ] Test: when no shard is left, the local run waits and asks again until every macOS job ended green or is covered
- [ ] @crab: review; ./internal/... and the touched packages green

## Notes
