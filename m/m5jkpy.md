---
id: m5jkpy
title: "An epic shows an epic badge with its children's progress"
state: todo
type: feature
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzx08"
created: 2026-12-19
updated: 2026-12-19
parent: "3p2eks"
---

## Goal
A task with children shows [epic 9/9] (children done/all) beside its type in the TUI header, list rows, and hug task ls/show

## Purpose
jhf 2026-12-19: 3rpv14 shows only [feature]; nothing says it is an epic until you scroll to CHILDREN

## Principle
Derived from the parent links (task.IsEpic), never a stored tag, so it cannot drift; type stays what the work is

## Details
Model recap: type = what (feature/bug/chore/spike/docs, one); state; priority; tags = free labels (display/filter/group, plus hug-kept 'plan'); epic = a task with >=1 child via parent: (three levels epic/task/check). group = folder. TUI already has an epic filter (e).

## Depends on

## Acceptance
- [ ] TUI detail header of an epic shows [epic N/M] after the type; a task without children shows none (golden)
- [ ] TUI list and overview rows and hug task ls mark an epic with epic N/M (test)
- [ ] hug task show prints 'epic: N/M children done' (test)

## Notes

crab: epic becomes a derived system tag (3p2eks): the badge is how a system tag draws; [epic 9/9] keeps the progress count.
