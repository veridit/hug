---
id: pg9hn8
title: "One liveness rule: each doing task is working, live-waiting, or flagged"
state: "doing"
type: feature
priority: "high"
assignee: ["butterfly"]
labels: []
rank: "zzzzzzzzzzzr"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
doing_since: "2026-12-21T00:07"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["butterfly"]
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

crab rulings for the builder: (1) One function classifies a member's doing task each minute in hug team run: working (turn in progress and the pig session log grew in the last 5 min), live wait (each recorded wait checked: CI run not completed per gh, question unanswered, timer not due, review not answered), else stalled since max(last activity, when the last wait resolved). (2) Stalled: reuse xkc80k's poke path and PokeCap (2 per unchanged state), then h31csj's coordinator notice once. Remove the special cases that trust a recorded wait without checking it. (3) A turn whose log has not grown for 15 min tells the coordinator once, naming the running tool and how long (tonight cat sat 20+ min inside a 'wait for load <= 30' loop that printed nothing). Not a poke: the member is busy. (4) No model calls; inject the clock and the gh check in tests, no sleeps. (5) Run ./huginn/internal/team/... ./huginn/run ./internal/repocheck ./internal/env niced, or scripts/pretest once it is on main. Entry as changelog.d/pg9hn8.md. Ask crab for anything outside this.


## History
- 2026-12-21T00:07 todo -> doing/active (take)
