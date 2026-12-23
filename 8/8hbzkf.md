---
id: 8hbzkf
title: "'It may be hung' is told about a member whose tests are running"
state: "doing"
type: feature
priority: ""
assignee: ["goat"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
doing_since: "2026-12-22T20:06"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["goat"]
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

crab rulings: branch from origin/k2kvm6 (9e04f2a18, approved, lands next: it adds Config.Procs and harness/procstart.go next to what you need), merge origin/main once it is in. (1) At each look (once a minute) read the member's process tree once and keep, per process, its CPU time; 'working' = the tree's total grew since the last look by more than 1% of the awake time between them, or a process in it ended or started. Read CPU time as harness/procstart.go reads the start time (kern.proc / proc_pidinfo on macOS, /proc/PID/stat on Linux), through one injected reader. Windows or no reading: today's rule. (2) The silence that counts is time with no work, measured on a clock that stops while the Mac sleeps. Go's monotonic clock does that on macOS; on Linux too (CLOCK_MONOTONIC); say in the note how you checked. A jump of the wall clock between two looks adds at most one look's length. (3) Working: say nothing. Idle for HangGrace: tell once, with what it waits in: the leaf command, cut to 100 characters ('idle for 15m in: sleep 40'). (4) A poll loop looks idle and is worth telling: name the loop's whole command, and add 'fix: hug task wait ID --run CMD' if that command exists; else hug task show ID as today. (5) No kill, no restart here. Tests: busy child, idle child, child that ends, sleep of 20 minutes, no reader. Fail-first, changelog.d/8hbzkf.md, pretest once, ask review; do not wait for CI.


## History
- 2026-12-22T20:06 todo -> doing/active (take)
