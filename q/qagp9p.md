---
id: qagp9p
title: "hug team warns when a member holds a task with no recent note"
state: todo
type: feature
priority: "normal"
assignee: []
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
---

## Goal
hug team shows each member's idle time and flags one holding a doing task with no recent note, so a fresh session can resume.

## Purpose
Jørgen 2026-12-09 23:13Z, dogfooding the PiG team (epic gegp1a).

## Principle
Built on hug's names, msg, tasks and hug.toml on hug/tasks; same for jcode, PiG and Antigravity.

## Details
Covers handoff and compaction: a member restarts from its task notes. Check whether PiG compacts on its own first.

## Depends on

## Acceptance
- [ ] Test: a member idle past the limit with a doing task is flagged with a fix line
- [ ] crab sees an idle PiG member without asking it

## Notes

crab 00:52: Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z item 6: no 'who is idle' view.
