---
id: qsv5yk
title: "A member schedules its own wake-up, kept to its board like messages"
state: todo
type: feature
priority: "high"
assignee: ["panda"]
labels: ["team","plan"]
rank: "000000000005"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
budget: "10.00"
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
