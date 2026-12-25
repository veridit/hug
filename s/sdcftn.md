---
id: sdcftn
title: "A todo task held by an ended member can be taken"
state: todo
type: feature
priority: ""
assignee: []
labels: ["board"]
rank: "zzzzzzzzzzzy"
created: 2026-12-24
updated: 2026-12-24
---

## Goal
hug task take ID --from NAME --reason WHY works on a todo task too, so one command takes it over.

## Purpose
2026-12-25: panda could not take kt4t3j and qdxpch. Without --from the fix said to use --from; with --from it said to leave it out. 8 todo tasks are held by members that ended long ago (wren, finch, hugr).

## Principle
The same rule as for a doing task: the holder must be named and a reason given. No new command. A fix line never sends the reader back to the command that was just refused.

## Details
huginn/internal/task/store.go, the at.From block. Way around until then: hug task set ID --assignee NAME.

## Depends on

## Acceptance
- [ ] Test: take without --from on a todo task held by another is refused, and running its fix line takes the task (red first)
- [ ] Test: take --from with a name that is not the holder is refused and names the holder

## Notes
