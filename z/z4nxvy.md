---
id: z4nxvy
title: "hug upgrade stops on a machine whose memories are files"
state: todo
type: bug
priority: "high"
assignee: []
labels: ["memory"]
rank: "zzzzzzzzzzz8"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
hug upgrade runs to its end on a store of memory files and says what it did.

## Purpose
crab, 2 January 2027, v2701.1.2 on Jørgen's Mac: 'hug mem upgrade failed: this store is memory files now; memories.json is not the store; fix: hug upgrade', and then 'fix: hug mem upgrade', which fails the same way.

## Principle
A fix: line leads out, never in a circle.

## Details
hug upgrade calls hug mem upgrade, which still reads memories.json (moved to files on 26 December, fr2205). Look which other commands 'have not moved to the memory files in this version' and list them. y5vjc9's move of the data folder goes through hug upgrade, so this comes first.

## Depends on

## Acceptance
- [ ] Red test: hug upgrade on a files store ends 0 with nothing to do, and with something pending says it
- [ ] Every hug mem command tried on a files store; the ones that refuse are listed or fixed

## Notes
