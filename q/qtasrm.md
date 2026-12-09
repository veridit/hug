---
id: qtasrm
title: "Worker gate: start a worker on CPU idle, not the load figure"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzxf"
created: 2026-12-03
updated: 2026-12-03
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T16:00"
---

## Goal
crab starts a hug worker when the machine has CPU to spare, measured so the gate opens on a quiet machine and stays shut on a busy one.

## Purpose
The gate is 'no worker while the 1-minute load is over 10'. It held 24 h (2026-12-02 10:56 to 12-03 12:00), so h8ymea, s7yrr1, 0r39a5 wait. At 12:00 top showed load 45.29 with CPU 70.10% idle on 10 cores: macOS counts threads waiting on I/O in the load, so it reads high when the CPU is free.

## Principle
The machine stays responsive for Jørgen; a worker's own builds and tests stay niced and bounded (GOMAXPROCS=2, -p=2). The gate measures what a worker would compete for.

## Details
Proposal: start when CPU idle averages >= 50% over 2 minutes (top -l samples), and pause heavy test runs while idle is under 30%. Alternative: keep the load gate with a higher limit (e.g. 30). Busiest at 12:00: syspolicyd 50%, a Chrome renderer 39%, the VM 23%, iTerm 20%.

## Depends on

## Acceptance
- [x] Jørgen chooses the gate: CPU idle >= 50% over 2 min, load <= 30, or keep load <= 10

## Questions
- 2026-12-03T12:00 question 1 by crab to jhf (check 1):
  No worker has run for 24 h: the gate is load <= 10, and load sits at 30-50 while the CPU is 70% idle (top, 12:00: load 45.29, 70.10% idle, 10 cores). Change the gate to CPU idle >= 50% over 2 minutes, raise the load limit to 30, or keep load <= 10?
  answered 2026-12-07T16:00 by jhf:
    Raise it to 30, agreed

## Notes


check 1: Jørgen 2026-12-06 18:32Z: build even with some load. Ruling: workers start without the load gate; builds and tests stay niced and bounded (nice -n 19, GOMAXPROCS=2, -p=2); still one worker at a time.
Jørgen 2026-12-07 15:00Z: raise the load limit to 30. Gate from now: crab starts a worker only when the 1-minute load is <= 30 (sysctl vm.loadavg); builds stay niced and bounded, one worker at a time. Replaces the 2026-12-06 no-gate ruling.
Reflection (open, 2026-12-07, crab): nothing: offering three concrete gates with the measured numbers got a pick.
## History
- 2026-12-03T12:00 todo -> doing/active (take with rvb3j5)
- 2026-12-03T12:00 doing/active -> doing/asked (ask)
- 2026-12-07T16:00 answered asked (check 1), by jhf, for crab (doing/asked -> doing/active):
  > No worker has run for 24 h: the gate is load <= 10, and load sits at 30-50 while the CPU is 70% idle (top, 12:00: load 45.29, 70.10% idle, 10 cores). Change the gate to CPU idle >= 50% over 2 minutes, raise the load limit to 30, or keep load <= 10?
  Raise it to 30, agreed
- 2026-12-07T16:00 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T16:00 answer 1 acknowledged by crab
- 2026-12-07T16:00 crab read the answer: hug task note qtasrm "Jørgen 2026-12-07 15:00Z: raise the load limit to 30. Gate from now: crab starts a worker only when the 1-minute load i…"
- 2026-12-07T16:00 doing/active -> done (done); was doing_since: 2026-12-03T12:00; doing_with: rvb3j5
