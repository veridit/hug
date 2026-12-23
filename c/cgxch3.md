---
id: cgxch3
title: "hug task leave ID 'where it stands' hands a task back in one command"
state: todo
type: feature
priority: ""
assignee: []
labels: ["board"]
rank: "zzzzzzzzzzmj"
created: 2026-12-08
updated: 2026-12-08
---

## Goal
An agent that stops before done runs one command: the task returns to todo with no owner and a note on where it stands.

## Purpose
Jørgen 2026-12-08 (xja4ss Q3, yes): today it takes set --state todo plus a note, and agents often skip the note, so the next agent starts blind.

## Principle
Refused without the text. Says nothing about why: giving up, a session ending and being moved elsewhere are all the same act.

## Details
Name (crab ruling 2026-12-08, on Jørgen's 'it is more of a giving up?'): the command is hug task leave, because the agent leaves the task, whatever the reason; 'give back' was ours, not the agent's view. giveup is an alias, so an agent that thinks 'I give up' finds it. Help, take's refusal text (help.go:35, 'give it back (hug task set ID --state todo, with a note)') and next: lines name hug task leave. MCP: task_update action leave. Parking a task that waits stays hug task wait.

## Depends on

## Acceptance
- [ ] hug task leave ID 'text' on your doing task sets todo, clears the assignee and adds the text as a note, in one commit (test)
- [ ] hug task leave without text is refused with a fix: line; on a task you do not hold it is refused naming the holder (test)
- [ ] hug task giveup works the same; take's refusal and help name hug task leave (test pins the wording)
- [ ] MCP task_update action leave does the same (test)

## Notes
