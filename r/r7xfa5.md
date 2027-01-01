---
id: r7xfa5
title: "Set a task's spending limit from hug tui, and by answering yes"
state: todo
type: feature
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzzzm"
created: 2026-12-31
updated: 2026-12-31
---

## Goal
Jorgen sets or raises a task's limit in hug tui, and a yes to a question about the limit sets it.

## Purpose
Jorgen, 31 December: he wants to set a limit without typing the command. He had answered yes to 'May this cost up to 15 dollars in total?' in hug tui, and still had to run hug task set bkeg94 --budget 15 himself.

## Principle
Only a person's own answer or key press raises it: nobody raises the limit of a task they hold or have held stays as it is. The amount is in the question he sees, so he knows what yes does.

## Details
hug tui has no way to set a limit today (nothing in palette.go or actions.go). crab read his words 'from the CLI too' as hug tui, since he had just used the command line; said to him in chat. Proposed: an action 'limit' on an open task, showing spent and limit, with a box for the new amount; and hug task ask ID --budget 15 --to jhf, where his yes sets it in the same commit as the answer, and any other answer sets nothing.

## Depends on

## Acceptance
- [ ] Tmux test: the action on a task sets 15, the page shows the new limit, and Esc changes nothing
- [ ] Test: a person's yes to a question with an amount sets it; another answer, or an agent's, does not
- [ ] Test: budgetSetGuard still refuses a holder, also through the new question
- [ ] @jhf: he raises a limit from hug tui

## Notes
