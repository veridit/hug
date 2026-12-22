---
id: 8hbzkf
title: "'It may be hung' is told about a member whose tests are running"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
The coordinator hears 'may be hung' only when no process under the member's open tool call is working.

## Purpose
2026-12-22: droid was reported as hung twice (21:06Z after 16m, 21:31Z after 20m) while scripts/pretest was running; a real pretest takes 20 to 40 min on a busy Mac. Each false alarm costs the coordinator a look and teaches it to ignore the real one.

## Principle
Judge by work done, not by time or by command name. Never kill or interrupt anything here. A tool call whose processes are all idle is still reported, at the same time as today.

## Details
huginn/internal/team/liveness.go:148. Walk the process tree under the member's pig (sysctl on macOS and /proc on Linux, no ps per process) and sum its CPU time at each look; the sum grew by more than noise since the last look = working. A child that ended also counts as a change. Watch out: a wait loop (sleep, gh run watch) uses almost no CPU, so say what it is waiting in ('idle in: gh run watch 123') instead of 'may be hung'.

## Depends on

## Acceptance
- [ ] Fail-first test: a tool call whose child process uses CPU past the limit is not reported
- [ ] Test: a tool call whose processes are all idle past the limit is reported once, naming the idle command

## Notes

crab 21:52Z, second cause: the Mac was asleep. The 21:31Z alarm said 20m0s, but pmset -g log shows sleep 21:20:39Z to 21:31:24Z ('Software Sleep'), so about 9 minutes were awake time. Count awake time (a monotonic clock that stops in sleep), not wall time, before judging. Add a test with a clock that jumps.
