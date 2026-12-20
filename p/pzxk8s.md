---
id: pzxk8s
title: "TUI: a prompt on a task page shifts its scroll by a row, closing leaves it"
state: "doing"
type: "bug"
priority: ""
assignee: ["robin"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
doing_since: "2026-12-19T20:08"
stage: "active"
model: "claude-opus-4-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["robin"]
---

## Goal
Opening and closing any prompt on a task page leaves the page scrolled exactly where it was

## Purpose
tern on d3br33 2026-12-19: tmux showed 39% before a prompt and 42% with it open, and closing it does not shift back

## Principle
The prompt takes its row from the view's height, not from the reader's place

## Details
Found while making Esc return to the page N was pressed on (d3br33 takes the place at the N press to avoid it).

## Depends on

## Acceptance
- [ ] tmux test: on a task page scrolled mid-way, open and Esc a prompt (N, :, /), the scroll percent and first line are unchanged (fail-first)

## Notes

mechanic: robin. crab rulings: (1) Fail-first tmux test as written in the acceptance: a task page scrolled mid-way, open and Esc each of N, : and /; the first line on screen and the scroll percent are unchanged. (2) Find the cause (the prompt row taken from the body's height, viewport resize clamping YOffset, or similar) with file:line in a note before the fix; fix the cause, not by restoring a saved offset after the fact unless the cause note shows that is the design. (3) d3br33 works around it by taking the place at the N press; leave that in. (4) CHANGELOG; GOMAXPROCS=2 nice -n 19.


## History
- 2026-12-19T20:08 todo -> doing/active (take)
