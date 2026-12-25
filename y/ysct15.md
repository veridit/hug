---
id: ysct15
title: "Palette: say what › does, ? for help, ids match anywhere"
state: todo
type: "bug"
priority: ""
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzxi"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
---

## Goal
The palette names its keys in plain words, opens help with ?, and finds a task by any part of its id

## Purpose
jhf 2026-12-20 on e8x1vv (requests 1-2): '› opens a level' is unclear, F1 is hard to press in a terminal, and '74ct' found nothing though hd74ct exists

## Principle
Words a first-time user reads without help; ? never appears in ids or palette words, so it can be help in the palette; prefix matches rank before infix matches

## Details
render.go:964 'no choices: Esc goes up a level; F1 shows help'; render.go:1055/1058 footer '› opens a level' (a row ending in › has more choices); palette.go:365 id match is HasPrefix.

## Depends on

## Acceptance
- [ ] footer reads like 'a row with › has more choices: Enter shows them' and the no-choices line names ? (golden)
- [ ] ? in the palette opens help; F1 still works (test)
- [ ] '74ct' offers hd74ct; a prefix match is listed first (test)
- [ ] @jhf: link dependency 74ct finds hd74ct, and ? shows help

## Notes
