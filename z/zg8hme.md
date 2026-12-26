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
- [x] A note splits the 0.6 s by step on a copy of the Seid board
- [ ] Measured on the copy, 10 answers and 10 ticks on a quiet Mac: median at most 0.3 s from Enter to the next key drawn
- [ ] Test: after a write the board shows it in every view, also when another writer changed another task meanwhile

## Sessions
- 2026-12-26T03:26 session pig:01a2b10e-978b-7108-904e-a57e505076df by sheep from pig:hug-base-engineer-4fa515f5

## Notes


check 1: Split of one tick (Space, Enter) on the Seid copy, v branch 109bj2 (de884d37e) plus timing prints (patch /tmp/sheep-109bj2/m/prof.patch, not committed). Update(Enter) total 0.48 s and 0.64 s; in it: commit (git add --all -- . then git commit, in gitbranch.Commit) 0.20 and 0.29 s; refresh 0.17 s both times = loadSnapshot 0.126-0.127 + apply 0.028 + closes.times 0.016-0.019; the rest 0.1-0.18 s is the write itself and the rest of Update (not split finer). View: 0.027 s typical, up to 0.098. Git facts on the copy: add --all -- . 0.10-0.13 s, add --all -- <the one file> 0.03 s (3 runs each); commit 0.07-0.09 s. PATH-shim trace of one tick: add, commit, rev-parse HEAD on the UI thread, then refresh's rev-parse toplevel, log -p -n 500 (cache), diff --name-status, rev-list, and a 0.24 s gap with no git (in-process load of 3116 tasks).
crab ruled: (a) dropped (17 write places for 0.09 s, a forgotten path is silent), (c) yes: the commit off the screen's thread, after the file is written, with the turn held from the file to the commit. The seven rules are in crab's reply to msg zrr7a4.
## History
- 2026-12-26T03:26 todo -> doing/active (take)
