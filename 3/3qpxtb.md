---
id: 3qpxtb
title: "An approval cannot be withdrawn: answer on a landing task names no way"
state: todo
type: bug
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzy"
created: 2026-12-26
updated: 2026-12-26
budget: "4.00"
---

## Goal
A reviewer who finds a fault after approving takes the approval back in one command

## Purpose
On 26 December crab's AMEND on gjkmzc was refused while it stood in landing, and the holder waited for a text that never came

## Principle
An answer that opens with AMEND from the reviewer who approved puts the task back with the holder and stops a land that has not pushed to main. Anyone else is told the way

## Details
Seen: hug task answer gjkmzc 'AMEND ...' on doing/landing: 'asks nobody: no open question on gjkmzc, its stage is not design, asked or review / fix: hug task show gjkmzc'. What worked: hug task review gjkmzc --by crab, then the answer again. The smallest step is a fix line that says just that. hug land re-reads the approval before it pushes?: check that it stops when it was withdrawn during the run.

## Depends on

## Acceptance
- [ ] Test: answer 'AMEND ...' on a landing task by its reviewer is written and the task is active again, or the refusal's fix line is a command that leads there
- [ ] Test: hug land does not push to main when the approval was withdrawn while CI ran

## Notes
