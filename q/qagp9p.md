---
id: qagp9p
title: "hug team warns when a member holds a task with no recent note"
state: todo
type: feature
priority: "normal"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzpq"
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

crab 03:26, dogfooding evidence: tern's and hugr's PiG sessions ended overnight (pig 83418, 46214 gone; not in msg who) while hugr held 4j46pw and jpt1cq in doing and tern had a land order. My sends to them were filed, not pushed, and I noticed only 50 minutes later by checking msg who by hand. hug team must show a member gone, and a send to a gone member must say so loudly in the receipt.
