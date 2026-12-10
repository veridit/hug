---
id: qyc8aa
title: "hug task next --mine shows a member's queue first, without done noise"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
---

## Goal
A team member's own queue (tasks assigned to them, in rank order) is their to-do list, with nothing done or stale in front of it.

## Purpose
Jørgen 2026-12-10: PiG agents have no to-do tool to organize themselves; the jcode foreman has one, the PiG members only have memory and the task at hand. Queuing todo tasks with --assignee works today, but 'hug task ls --mine' as wren listed done tasks among them, and 'hug task next --mine' led with done 979dpp because of an unread review answer.

## Principle
No new concept: the queue is assignee plus rank on ordinary tasks; steps inside a task are its checks and notes. Done tasks never lead a queue; an unread answer is shown as a line, not as the next task.

## Details
Seen 2026-12-10 10:17Z: crab set 0971dm, p3jy2y, y363q4, je6dqa --assignee wren and moved them in order; HUG_USER=wren hug task ls --mine showed 1kgdex and 979dpp (done) among them; next --mine printed 979dpp with 'answer for wren: crab answered on 979dpp'.

## Depends on

- g681hf
## Acceptance
- [ ] hug task ls --mine lists open tasks only unless --state asks for others, shown by a test
- [ ] hug task next --mine offers the member's top open queued task; unread answers on done tasks show as one line each after it, shown by a test

## Notes
