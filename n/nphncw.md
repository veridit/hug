---
id: nphncw
title: "hug tsk and hug memory are aliases of hug task and hug mem"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team","memory"]
rank: "zzzzzzzzzzlh"
created: 2026-12-04
updated: 2026-12-04
---

## Goal
Each area answers to a short and a long name: task/tsk, mem/memory, msg/message, in the CLI, help and shell completion.

## Purpose
Jørgen 2026-12-04 22:10Z: 'hug [tsk,task,msg,message,mem] tui do what you would expect'. Today hug tsk is an unknown command; hug memory works.

## Principle
One rule for every area: short and long name, same commands. Help lists the long name with the short one beside it; no alias is hidden.

## Details
Checked 2026-12-04 on v0.7.120: hug tsk --help -> unknown command; hug memory --help -> memory help; hug task tui and hug mem tui exist. msg/message come with btk63z.

## Depends on

## Acceptance
- [ ] hug tsk ls, hug tsk tui and hug task ... behave the same (test)
- [ ] hug help shows task (tsk), mem (memory) and, once built, msg (message) (golden)
- [ ] Shell completion offers both names (test)

## Notes
