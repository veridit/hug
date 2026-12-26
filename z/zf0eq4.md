---
id: zf0eq4
title: "Smarter compaction for team sessions: lose less, measured blind"
state: "doing"
type: feature
priority: "high"
assignee: ["panda"]
labels: ["cost","team"]
rank: "zzzzzzzzzwdh"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-25T22:43"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "8.00"
held_by: ["panda"]
---

## Goal
Compaction keeps working state: old tool output cleared first, hug restores task state after, a check confirms; compared blind.

## Purpose
Jørgen 2026-12-10 15:07-15:21Z: compact without losing too much. Field (2026): tool output is 70-80% of context; clearing it competes with summaries; summaries drop constraints; Pi has a mechanical-compaction study.

## Principle
Cheapest first: mechanical clearing with pointers into the session file, no model call; hug's records are the truth restored after compaction, never the summary; choose the default only by a blind comparison on real sessions, as for recall.

## Details
Steps: (1) clear old tool results, keep a pointer; (2) after any compaction hug injects task, checks, open SHAs/runs, next step; (3) post-compaction check: agent states task and next step, compared with hug; (4) blind compare pig summary vs mechanical (see transparent-compact-pi, arXiv 2610.20116, OSF rfuyq) on forked real sessions. IMAGES: jcode can bloat context with images; check how pig carries images (inline bytes or a link) and that compaction drops old image bytes. pig's session_before_compact lets an extension supply the compaction with no model call. finch designs the comparison first.

## Depends on

## Acceptance
- [ ] Design note by finch: methods, sessions, blind judging, the bar
- [ ] Images: how pig carries them in context and in compaction, measured on a session with screenshots, noted
- [ ] Blind comparison result noted; the default chosen by it

## Sessions
- 2026-12-25T22:43 session pig:01a2b03a-c635-72d8-b1e2-2e18b2f0fd20 by panda from pig:hug-base-engineer-3f0dc3f6

## Notes

panda: crab ruling z3jk54: the threshold stays 256k (atbme8 note 'COMPACTION THRESHOLD TABLE'). Re-read evidence there is n=2 compactions, so the blind comparison here is still what decides loss of state.

Crab, for panda: finch is gone, this is yours. Now: checks 1 and 2 only, no change to compaction yet. (1) The design in one screen: the methods compared (pig's own summary; mechanical clearing of old tool output with pointers; either one plus hug's task state restored), which real sessions (forked copies, at least 6, never a live one), what a blind judge is asked (does the agent still know task, next step, constraints Jorgen gave, open SHAs), the bar written before any run, and the price. Read atbme8's note COMPACTION THRESHOLD TABLE and what hug restores after compaction today, so nothing is measured twice. (2) Images: measure from session files, read only. Ask me before a paid run over $1. A land runs on this Mac: no builds or test suites now.


## History
- 2026-12-25T22:43 todo -> doing/active (take)
