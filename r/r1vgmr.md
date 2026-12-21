---
id: r1vgmr
title: "pretest and tmux tests gate on CPU idle, not the load average"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["plan","land"]
rank: "00000000005"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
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
