---
id: w6qzq2
title: "Compact at the end of a piece of work from 150k, not in the middle of the next"
state: todo
type: feature
priority: "medium"
assignee: []
labels: ["team", "cost"]
rank: "zzzzzzzzzzzx"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
---

## Goal
A long conversation is compacted when a piece of work has just ended, once it is over about 150k.

## Purpose
Jørgen, 2 January 2027, chose the mix with this in it: a cut in the middle of work loses more than one between two.

## Principle
hug's own events say that a piece ended: a land, a release, a closed task. The limit of 256k stays the latest.

## Details
After jfhtt5. Measure first on the logs how often such an end comes between 150k and 256k in the foreman's sessions and what the earlier cuts cost in fresh cache writes (survey docs/research/compaction.md, t2vdaz).

## Depends on

- jfhtt5
## Acceptance
- [ ] Note: how often, and the price, from the real logs
- [ ] Test: compacts after a closed task over the lower size, not during one

## Notes
