---
id: h31csj
title: "A member that stops to wait for CI is never woken, and nobody hears"
state: "doing"
type: "bug"
priority: ""
assignee: ["lynx"]
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
doing_since: "2026-12-20T09:10"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["lynx"]
---

## Goal
A member waiting on CI or any slow step is woken when it finishes, or the coordinator is told it stopped with its task active

## Purpose
2026-12-20: plover2 ended its turn at 09:40Z with 'Next session: read run 50608783763' on 8dmgp2; CI was green minutes later, but nothing woke it and crab heard nothing until jhf asked at 13:43Z: 4 hours lost. Its session stayed alive, so g3j22b's run-end message never fired

## Principle
Waits are explicit and wake someone: a member either waits with a tool that wakes it (hug task wait ID --on ci RUN, a background wait) or hands back to the coordinator; never a silent idle with the task active

## Details
The member wrote a handover note each time instead of waiting. Candidates: hug task wait with a CI condition that wakes the member's session; or hug team run notices the member's turn ended with its task doing/active and no wait recorded, and tells the coordinator.

## Depends on

## Acceptance
- [ ] Test (fail-first): a member's turn ends with its task doing/active and no wait: the coordinator gets one message naming member and task
- [ ] Test: a member that waits on a CI run with hug task wait is woken when the run completes
- [ ] @crab: the next member that waits on CI is woken without crab's help

## Notes

mechanic: lynx. crab rulings: (1) Cause note first: why plover2 ended its turn (role text, start message, or no tool that waits on CI) with file:line. (2) Both halves: hug task wait ID --on ci RUN (or the existing wait with a CI condition, if one exists) wakes the member's session when the run completes; and hug team run, when the member's pig turn ends idle with its task doing/active and no wait recorded, tells the coordinator once (in-process, as 9dks0z does). Ask crab on the ticket (hug task ask --to crab) if the wake needs a design choice. (3) Fail-first tests per the acceptance; check 3 is crab's. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


## History
- 2026-12-20T09:10 todo -> doing/active (take)
