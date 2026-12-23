---
id: 9rz2we
title: "hug team run stops when all member names were used this month"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
A new member always gets a name: when none is unused, the one that rested longest.

## Purpose
2026-12-23 08:18Z: jtjv0k's member ended at once with 'all 80 member names are in use on this board'. 80 names last a few days with the present pace, and the rule keeps each one 30 days after its last note. From now on every start fails until someone invents a name: the team cannot run itself.

## Principle
A name in use is one whose member is live or that holds an unfinished task: those are never given out. Among the rest, never used in 30 days comes first, then longest unused. No digits, creatures only (jhf). No refusal while one name rests.

## Details
internal/names/names.go Pick, called from huginn/internal/team/live.go near 151 where taken is built (live files and the board's last 30 days). Keep the date of last use instead of a yes or no. Unfinished means todo, doing or in review with that name as assignee. TestRunRefusesWhenEveryNameIsInUse stays, for all names live or holding work; its message then says that. Stopgap until released: --name with a free creature (walrus was used).

## Depends on

## Acceptance
- [ ] Test: with all 80 names used in the last 30 days, a start gets the one unused longest
- [ ] Test: a live member's name and one that holds an unfinished task are never given
- [ ] Test: a name not used in 30 days goes first

## Notes
