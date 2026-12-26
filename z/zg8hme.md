---
id: zg8hme
title: "hug tui: the screen is back in 0.3 s after a write on a big board"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["tui","plan"]
rank: "00000000001v"
created: 2026-12-26
updated: 2026-12-26
budget: "4.00"
doing_since: "2026-12-26T03:26"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
On the Seid board (3,100 tasks) the next key is drawn within 0.3 s after an answer, a tick or a request.

## Purpose
Jorgen on 26 December: 'It feels like the tui freezes', and 'I think 300ms is a target for human interaction.' 109bj2 brought it from 12 s to 0.6 s.

## Principle
Profile first, then change what the profile names. What was written is still shown at once and right; no stale board after a write.

## Details
sheep measured after 109bj2 part 2, on a copy of the Seid board: request 0.60-0.64 s, tick 0.57-0.66 s. Believed, not profiled: the refresh on the UI thread (tui.go refresh: closes.times and loadSnapshot of 3,116 tasks), beside the write's own git add and commit (about 0.2 and 0.1 s in crab's trace of 26 December). One way: read again only the task that was written, as RefreshWritten does for the CLI (44w1ev step 8).

## Depends on

## Acceptance
- [ ] A note splits the 0.6 s by step on a copy of the Seid board
- [ ] Measured on the copy, 10 answers and 10 ticks on a quiet Mac: median at most 0.3 s from Enter to the next key drawn
- [ ] Test: after a write the board shows it in every view, also when another writer changed another task meanwhile

## Sessions
- 2026-12-26T03:26 session pig:01a2b10e-978b-7108-904e-a57e505076df by sheep from pig:hug-base-engineer-4fa515f5

## Notes


## History
- 2026-12-26T03:26 todo -> doing/active (take)
