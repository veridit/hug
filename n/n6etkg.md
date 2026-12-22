---
id: n6etkg
title: "Overview: the reason line hangs from its row's tree mark, not under the id"
state: todo
type: feature
priority: "medium"
assignee: []
labels: ["tui","paper-cut","plan"]
rank: "00000006"
created: 2026-12-22
updated: 2026-12-22
parent: "z4azhr"
---

## Goal
The line under a focused waiting row sits in the title column's tree, and the epic and tag lines run through it unbroken.

## Purpose
jhf 2026-12-22 16:52Z, 2qbtmw's row in WAITING: '└─ waiting on release' starts under the id and cuts the │ lines of its epic and #tag, though it belongs to that row

## Principle
One tree, one alignment rule: sub-information is one level below its row. The marks of the levels above continue (│, or blank after └). No extra row, same words and colours.

## Details
Code: waitrow.go noteRow (indent = rowHead, '└─ '), called from render.go in three places; the row's marks come from group.go tree/treeCols. Wanted:
> 2qbtmw   │ ├ plan · Overview: the first ├/└ gro…
           │ │ └ waiting on release v2612.0.21 …
  apqx10   │ ├ plan · Progress counts skip …
A last child (└) leaves blank below itself: '│   └ waiting on …'. A row with no tree mark: '└ ' at the title column. Narrow widths: the reason is cut first, 'since' stays right.

## Depends on

## Acceptance
- [ ] Fail-first golden: a focused waiting row inside epic and #tag shows │ │ └ reason, every │ above and below meeting it
- [ ] Goldens: a last child (└), a row directly under an epic, and a row with no tree mark
- [ ] Test: at 80 and 180 columns the reason line fits one row and 'since' stays at the right edge
- [ ] Jørgen sees the reason line follow the tree after release

## Notes

crab: also add vdfa5h's attached test (vdfa5h_test.txt) as huginn/internal/tui/vdfa5h_test.go in this branch and tick vdfa5h check 2.
