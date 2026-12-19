---
id: e8x1vv
title: "TUI: link and unlink tasks from the palette by those words"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
---

## Goal
Typing link or unlink in a task's : palette offers parent (epic) and dependency with the ids to pick, so linking is found without a new key

## Purpose
jhf 2026-12-19 on 6841af (requests 1-3): how do I link tasks, is there l/L, and unlink? Shorten the easy keys; the rest goes to ? and the palette

## Principle
No new single keys for rare actions: the palette names them in plain words and ? lists them; existing set parent and dep add/remove stay

## Details
The task palette has set parent and dep add|remove (palettetree.go:135, 426-449, 573-610); nothing answers 'link'. An id in text is a link already (shown as a link on the page).

## Depends on

## Acceptance
- [ ] Palette test: 'link' in a task offers 'as child of (parent)', 'as its dependency', 'as depending on it'; 'unlink' lists the task's parent and dependencies to remove
- [ ] ? help in a task names ': link / unlink' (golden)
- [ ] jhf links and unlinks two tasks from the palette

## Notes
