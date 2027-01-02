---
id: anwdff
title: "The TEAM page reads its rows in 0.38 s of processor, every 10 seconds"
state: todo
type: bug
priority: "low"
assignee: []
labels: ["tui", "team"]
rank: "zzzzzzzzzzzn"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
hug tui at rest on TEAM costs about what the list costs.

## Purpose
crab measured 2 January 2027, 210 s at rest, 4 members, same Mac: list 4.1 s, TEAM 12.0 s (evkbvm c51a26b94).

## Principle
Read only what changed.

## Details
sheep's 30 s sample on evkbvm names Config.Rows/teamSource.Members, cache.loadBoard and cli openBoard: the board seems to be opened again for each read though hug tui has it in memory. Look there first.

## Depends on

## Acceptance
- [ ] Measured side by side as above: TEAM within 1.5 times the list

## Notes
