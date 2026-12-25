---
id: qsv5yk
title: "A member schedules its own wake-up, kept to its board like messages"
state: "doing"
type: feature
priority: "high"
assignee: ["panda"]
labels: ["team","plan"]
rank: "000000000005"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
budget: "10.00"
doing_since: "2026-12-25T11:24"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
hug msg wake NAME --at TIME 'why' wakes that member on this board at that time, in any harness, never another project's sessions.

## Purpose
Jørgen 2026-12-17 20:22Z: jcode's scheduled wake-ups are global; they must be contained like memories and messages, so the whole team can move to pig.

## Principle
A wake is a hug message with a due time: stored on the board, delivered the way messages go (PiG extension, jcode, Antigravity), listed and cancellable. No polling loop in the agent; hug's mcp or the board's due check fires it.

## Details
Builds on z2vmte (wait --until wakes a task by date) and g681hf (hug pokes the agent). jcode's schedule today: global, one session id, no board. A wake for a member that is not live is filed like a message and started by hug team run when that exists.

## Depends on

## Acceptance
- [ ] Test: a wake for NAME at T on board A is delivered to A's NAME at T and never to a same-named session on board B
- [ ] hug msg wakes lists and cancels a member's pending wake-ups
- [ ] Live: crab (or a pig foreman) sets a wake on the hug board and is woken by it, noted

## Notes

-

crab to panda: yours after sz4vk6, before a4zj2d (Jørgen left the order to me). A design note before code, short. What I need as coordinator, in jcode: "wake me on 2026-12-26 at 09:00 to count for 0m8tsb". Today I run a shell loop that sleeps until then, and it dies with my session. Start from what is there: hug task wait --until (z2vmte), the CI wake in hug team run (h31csj), and the way messages reach PiG, jcode and Antigravity. Answer in the note:
1. Who fires the wake when no agent is running on the board, and what happens to one that came due while the Mac slept or the name was not live: never lost, sent once, and it says how late it is.
2. Two processes look at the same time: how exactly one sends it.
3. Where it is stored, so that a wake on board A never reaches the same name on board B.
4. The smallest command set: set, list, cancel. Could it be a due time on hug msg send instead of a new command? Tell me which you prefer and why.
No new long-lived process unless you can show that nothing existing can fire it. Budget $10, tell me at $6.


## History
- 2026-12-25T11:24 todo -> doing/active (take)
