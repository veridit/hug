---
id: yd8wd1
title: "Esc from a file or a dependency comes back inside the list"
state: todo
type: bug
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2027-01-01
updated: 2027-01-01
---

## Goal
After Space on a file or Enter on a dependency, Esc brings back the page with j and k moving between the same rows as before.

## Purpose
Jørgen, 1 January: 'if I'm navigating a list of assets and I press space to view it and I press escape to go back then the mode has changed and I can no longer jump between assets by using J and K now, the scroll instead of jumping down and up.'

## Principle
Coming back is as if one had not left: the same row, the same keys.

## Details
place.go: detailPlace keeps the row and the scroll, not m.entered; restorePlace calls startFocus, which sets it false. Reproduced in v2701.0.1 with files and with dependencies.

## Depends on

## Acceptance
- [ ] Test: files list entered, Space, Esc, j: the mark is on the next file; the page has not scrolled
- [ ] Test: the same with Enter on a dependency; a list not entered comes back not entered
- [ ] Tried in hug tui

## Notes
