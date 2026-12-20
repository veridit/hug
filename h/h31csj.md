---
id: h31csj
title: "A member that stops to wait for CI is never woken, and nobody hears"
state: todo
type: "bug"
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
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
