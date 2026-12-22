---
id: k2kvm6
title: "hug team ls counts a dead member as live when its pid was reused"
state: todo
type: bug
priority: "medium"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzz"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
A member is live only while its recorded pid is still that member's hug team run; every reader of the live files uses that one rule.

## Purpose
2026-12-22 17:10Z: hug team ls said 3 live (fox, griffin, swan); griffin's run from 2026-12-21 is gone and its pid 26244 now belongs to a macOS commerce process

## Principle
One identity check, shared: the one hug team stop already makes (stop.go memberPig: the pid is a hug team run of that NAME). Never trust a bare pid. Read the process list once per listing, not once per member.

## Details
live.go liveMembers uses pidAlive only. Readers: hug team ls, the picker of a free member name, hug team stop's list, message delivery and liveness lint (check each). A live file that fails the check is stale: remove it. Windows has no ps: keep its current rule and say so.

## Depends on

## Acceptance
- [ ] Fail-first test: a live file whose pid is alive but is another process is not listed, and its file is removed
- [ ] Test: a real member's run is still listed, also when its pig has ended
- [ ] Every reader of the live files goes through the shared check (list in the note)

## Notes
