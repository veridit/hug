---
id: 8dmgp2
title: "Board upgrade was applied silently; long-goal lint fires on old tasks"
state: todo
type: bug
priority: "low"
assignee: []
labels: []
rank: "zzzzzzzzzzwa"
created: 2026-12-10
updated: 2026-12-10
parent: "z4azhr"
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
