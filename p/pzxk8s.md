---
id: pzxk8s
title: "TUI: a prompt on a task page shifts its scroll by a row, closing leaves it"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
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
