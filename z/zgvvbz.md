---
id: zgvvbz
title: "A task a person creates reaches the coordinator until it is triaged"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["plan","team"]
rank: "000000008"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
---

## Goal
A task a person creates is delivered to the board coordinator like a request, and stays pending until the coordinator acts on it.

## Purpose
jhf 2026-12-21 13:41 local: crab saw 5w34j6 only after jhf added a request to it; a new task sent the coordinator nothing.

## Principle
Reuse the request delivery and receipt (pending, delivered, acknowledged), no second mechanism. Only tasks made by a person, not by agents. Triaged = the coordinator edits, takes, drops, links or resolves it.

## Depends on

## Acceptance
- [ ] Test: hug task new by HUG_USER=jhf delivers one message to the coordinator; an agent's hug task new does not
- [ ] The new task shows a pending receipt until the coordinator acts on it, then acknowledged (test)
- [ ] Jørgen makes a task and the coordinator reacts without a request after release

## Notes
