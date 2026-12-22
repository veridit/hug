---
id: r1vgmr
title: "pretest and tmux tests gate on CPU idle, not the load average"
state: "doing"
type: feature
priority: "high"
assignee: ["fox"]
labels: ["plan","land"]
rank: "00000000005"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
doing_since: "2026-12-22T07:04"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["fox"]
---

## Goal
scripts/pretest and the tmux test guard wait only when the CPU is actually busy, measured as idle share, not the macOS load average.

## Purpose
2026-12-21 22:56Z: szmfs9's land skipped its pretest at load 172 while the CPU was 45% idle (top). jhf 17:30Z: use a couple of cores freely while he works on statbus.

## Principle
Measure what we care about: free CPU. One shared helper for pretest and the tmux guard. A busy machine still waits, bounded, then says so; never a silent skip.

## Details
Rule today: 5-minute load above 120 waits 3 minutes, then exit 2 (scripts/pretest, huginn/internal/tui/tmux/tmux_test.go). On macOS the load average counts threads waiting on I/O, and stays high on this 10-core machine with syncthing running.

## Depends on

## Acceptance
- [ ] Test: with load 170 and 45% idle, pretest runs; with under 10% idle for the wait span, it waits then exits 2 as today
- [ ] pretest and the tmux guard share one helper (test)

## Notes

crab 11:05Z rulings: branch from origin/main. Idle share from top -l 2 (second sample) or host_statistics via a tiny Go helper; one helper used by scripts/pretest and the tmux guard. Threshold: run when idle >= 20%; under it, wait up to 3 minutes, then exit 2 with a fix: line as today. Make the reading injectable for the test (env HUG_CPU_IDLE or a func var behind an atomic hook, see 354mbd). Linux CI: read /proc/stat. changelog.d/r1vgmr.md. hippo owns land.go (6rb08b): do not touch it.


## History
- 2026-12-22T07:04 todo -> doing/active (take)
