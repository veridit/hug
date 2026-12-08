---
id: anrxa8
title: "A request for an agent that is not live goes to the coordinator only"
state: "doing"
type: feature
priority: ""
assignee: ["puppy"]
labels: []
rank: "zzzzzzzzzzzt"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-08T02:59"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A request or answer goes to the live agent doing the task; with none live, to the coordinator alone, never both.

## Purpose
Jørgen 2026-12-07 15:31Z on pf2d0r: the relevant agent gets it, and if none, the coordinator gets it. v0.7.118 also re-delivers it to the agent at its next start, so it is handled twice.

## Principle
One recipient per item: whoever gets it owns acting on it. No setting.

## Details
Today (v0.7.118, 5yh7hr): requests and answers go first to the agent doing the task; when it is not live the coordinator gets it now AND the agent gets it again when it next starts. Change: when the coordinator got it, the item is marked delivered and the agent does not get it again; the agent still sees the request and its resolution on the task (hug task show).

## Depends on

## Acceptance
- [ ] with the doing agent live, only that agent gets the item (test)
- [ ] with no live agent, the coordinator gets it once and the agent's next start does not deliver it again (test)
- [ ] the task still shows the request and who got it

## Notes


crab rulings 02:17Z. Q1: B. With both offline, the item waits for both names' next sessions; the first to start takes it, and History makes it no longer owed to the other. This matches Jørgen's 'the relevant agent gets it, and if none, the coordinator': whoever is live first. Test: both start in turn, and only the first gets it (one 'delivered to' line). Q2: fix it in this task, not as a follow-up. The purpose is 'handled twice'; a cue that tells the assignee 'Act on it' after the coordinator got it brings that back. Once the item was delivered to someone else, the assignee's board cue (boardTasksFor) and hug task next (RequestFor) show it as information ('request N on ID went to crab'), with no action and no resolve fix. hug task show still shows it with who got it (check 3). Test both, and add a mutant (e): the assignee is told to act after the coordinator got it.
## History
- 2026-12-08T02:59 todo -> doing/active (take)
