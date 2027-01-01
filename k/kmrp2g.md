---
id: kmrp2g
title: "One pair of plain words for what a task needs, everywhere"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2027-01-01
updated: 2027-01-01
---

## Goal
The page, the menu, the prompts and hug task show use the same plain words for a link between two tasks.

## Purpose
Jørgen, 1 January, on the prompt 'new task ggy459 waits for, in the same epic (z4azhr Bug run ...)': 'we are using different words waiting for or dependency and dependent. I think we should use a clear and simple language'; the epic's text is too much; and no 'random task number which you don't need to know ahead of time'.

## Principle
The prompt says what the page will show afterwards. 'This task' instead of an id when it is the one on the screen. 'Waits' is kept for a person, a date, a CI run or a review. Old words still work when typed; files and JSON do not change.

## Details
Today: 'waits for' (tui.go openNew), 'Dependencies' and 'needed by' (detail.go), 'dependency' and 'dependent' (link and unlink in palettetree.go, hug task show in cli.go:3163), 'depends on' (waitrow.go:188, the stage), 'new child of ID' (tui.go openNew). The prompt's 'ggy459' is the task on the screen, but reads as the new task's number.

## Depends on

## Acceptance
- [ ] @jhf: chooses the words
- [ ] Test: the page, the stage, link, unlink, dep's menu, the prompts and hug task show use only the chosen words
- [ ] Test: the new-task prompt names no id and fits on one line at 80 columns, with the longest epic title of this board
- [ ] Test: the old words typed after link, unlink and dep still work
- [ ] @jhf: has made a task this way and it reads well

## Notes
