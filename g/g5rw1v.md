---
id: g5rw1v
title: "Land fails when an artifact download is retried"
state: todo
type: feature
priority: ""
assignee: []
labels: ["land"]
rank: "zzzzzzzzzzzz"
created: 2026-12-24
updated: 2026-12-24
---

## Goal
A shard download that times out and is retried succeeds, so a green land is not lost at its last step.

## Purpose
2026-12-25, land of fr2205 and h98fb0: everything was green, the first gh run download timed out after 20s on a poor network, and the retry failed with 'openat ran-windows-4.txt: file exists'. Nothing landed.

## Principle
Each try starts with an empty folder. A download gets a limit that fits a poor network. Other gh calls keep theirs.

## Details
huginn/internal/land/macos.go localShards makes one temp folder and e.gh (resilience.go) retries into it; the 20s limit is ghrun.Output's.

## Depends on

## Acceptance
- [ ] Test: the first download writes a file and times out, the second succeeds, and the land goes on (red first)
- [ ] Test: a download that takes over 20s but under its own limit is not cut

## Notes
