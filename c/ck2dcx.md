---
id: ck2dcx
title: "Mouse in a task: click focuses, the wheel moves across sections"
state: todo
type: feature
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzxjh"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
---

## Goal
In hug tui a click focuses what it hits and the wheel scrolls the whole page, sections included, not only the acceptance focus

## Purpose
jhf 2026-12-20 on 6q4fbb: the wheel works but only steps the acceptance focus and never reaches goal, purpose, principle and details; clicking to focus would help

## Principle
An agent proposes the mouse map first (a design note jhf tests), then builds it; keyboard keys keep their meaning

## Details
6q4fbb made the wheel scroll hug. Click targets: a heading, a check, a link, a list row.

## Depends on

## Acceptance
- [ ] design note: what click, double click and wheel do in the list and on a page, for jhf to answer
- [ ] tmux test: wheel scrolls a page through goal, purpose, principle and details
- [ ] tmux test: a click on a check focuses it; a click on a list row selects it
- [ ] @jhf: tries the mouse map and says it feels right

## Notes
