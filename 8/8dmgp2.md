---
id: 8dmgp2
title: "Board upgrade was applied silently; long-goal lint fires on old tasks"
state: "doing"
type: bug
priority: "low"
assignee: ["plover2"]
labels: []
rank: "zzzzzzzzzzwa"
created: 2026-12-10
updated: 2026-12-10
parent: "z4azhr"
doing_since: "2026-12-20T03:46"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["plover2"]
---

## Goal
A board upgrade is announced to the board's people, and the long-goal lint does not nag about tasks written before the limit.

## Purpose
Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z: someone applied the board upgrade silently; the long-goal lint fires on many old tickets.

## Principle
Tell, don't surprise; lints apply to new writes, old tasks are fixed when touched.

## Details
Find which upgrade and who applied it on the Seid board (hug/tasks log); check the lint's trigger.

## Depends on

## Acceptance
- [ ] Cause note for both, with the Seid board's evidence
- [ ] Test: an old task with a long goal is not linted until edited

## Notes

mechanic: plover2. crab rulings: (1) The Seid board is read-only for you: git -C <seid repo> log hug/tasks and hug task lint there with no writes, no takes, no notes on that board. Seid belongs to orangutan. (2) Cause note first, with commit ids and dates: which upgrade (hug.toml format/version change) landed and who wrote it, and why nobody was told; and why goal-too-long lint shows on old tasks. (3) Fixes: lint goal-too-long only for a goal written or changed after the limit existed (or only when the task is touched), fail-first test; an upgrade that rewrites the board says so to the board's people (hug msg to the coordinator or a line in hug task next), fail-first test. If either needs a design choice, ask crab on the ticket. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


## History
- 2026-12-20T03:46 todo -> doing/active (take)
