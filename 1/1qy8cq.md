---
id: 1qy8cq
title: "One CI wake clears a second recorded --ci wait still pending"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
A member with two recorded CI waits on one task is woken for each run, and stays waiting until every recorded run has ended.

## Purpose
2026-12-20: lion recorded --ci 50657927320 and --ci 50659098543 on xkc80k. The first wake at 17:49 resumed the task; run 2 ended 18:01 green and nothing woke lion: 3 h 20 min idle.

## Principle
A wake resolves only the run it names. Test first with a fake gh and two waits.

## Details
lion: not yet verified in the CIWake code (msg xkwgv5). Waits line on xkc80k shows both runs as unknown.

## Depends on

## Acceptance
- [ ] Test (fail-first): two --ci waits on one task, run 1 ends: one wake naming run 1, task still waiting on run 2; run 2 ends: a second wake
- [ ] Test: the idle notice to the coordinator still fires when a member is idle with no live wait

## Notes
