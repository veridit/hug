---
id: cdna1t
title: "A fresh pig member started with HUG_USER and --name shows as '-' in hug msg who"
state: "doing"
type: feature
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-11
updated: 2026-12-11
doing_since: "2026-12-11T01:54"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A pig session started with HUG_USER=NAME and --name NAME is reachable as NAME from its first turn, every time.

## Purpose
2026-12-11 00:47Z: fresh hugr (session 01a26270-bb61, runner 58729, live/hugr/58729.json name hugr) and Seid's osprey show '-' in hug msg who; agents/hugr.json still points at the old session 01a2607e. crab's 00:39Z message to hugr never reached him, so the atbme8 AMEND sat. finch, wren, kimi, lynx, started the same way minutes apart, resolve fine.

## Principle
The live run record is the truth for a running session; a stale agents record never hides it. Find the cause before a fix.

## Details
Stale dead-pid records exist for finch too (56914, 66228) and finch resolves, so stale records alone are not the cause. Look at what who reads for a pig name (agents/NAME.json vs live/NAME/PID.json) and when agents/NAME.json is rewritten. 0971dm (wren, 5d6cbfad, in review) touches the same records: check whether it fixes this.

## Depends on

## Acceptance
- [ ] Cause found and noted with the file and line
- [ ] A test: a fresh session of NAME with a stale agents record for NAME resolves to the fresh one
- [ ] Live: hugr reachable after a restart

## Notes


## History
- 2026-12-11T01:54 todo -> doing/active (take)
