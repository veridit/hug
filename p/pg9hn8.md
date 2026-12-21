---
id: pg9hn8
title: "One liveness rule: each doing task is working, live-waiting, or flagged"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzr"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
Each minute hug team run sees each doing task as working, live-waiting or stalled; stalled is poked, then told to the coordinator.

## Purpose
2026-12-20: lion sat 3 h 20 min, its wait dead (run ended, wake failed) yet it suppressed every poke and notice. Pieces exist (h31csj idle notice, xkc80k turn-end poke, CI wake, tm86js restart) but each trusts a recorded wait without checking it.

## Principle
A wait counts only while hug can see it pending. Signals hug already has, no model calls. One rule replaces the special cases.

## Details
Working: a turn in progress whose session log grew in the last 5 min. Live wait: CI run not completed, question unanswered, timer not due. Stalled since max(last activity, the moment the wait resolved). A tool running 15 min with no output is a hang: coordinator. Pig exited: tm86js.

## Depends on

- 1qy8cq
## Acceptance
- [ ] Test: a CI wait whose run completed 5 min ago with no turn since is stalled and poked, though the wait is still recorded
- [ ] Test: a turn whose log has not grown for 15 min tells the coordinator, naming the running tool
- [ ] Test: a live CI wait (run in progress) is never poked

## Notes

crab 01:30: from 1qy8cq: the dead-wait idle notice (a wait whose run ended but whose wake failed) is this task's, not 1qy8cq's. 1qy8cq now tells the coordinator once on a failed wake.
