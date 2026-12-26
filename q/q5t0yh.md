---
id: q5t0yh
title: "Compaction clears old tool output first and restores the task from hug"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzx"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T23:51"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "8.00"
held_by: ["panda"]
---

## Goal
After a compaction a member still knows its rulings and its task, and an ordinary compaction costs no model call.

## Purpose
zf0eq4's blind comparison, 26 December: clearing old tool output kept 30 of 82 things said only in messages, pig's summary 21 of 82, wrong 2 and 2; better in 6 of 6 sessions. Today hug restores nothing after a compaction.

## Principle
Clearing first, no model call. A summary only when clearing leaves too much. What hug restores comes from the board, never from a summary. Off switch in hug.toml [pig].

## Details
Rule from zf0eq4: older tool results become a stub with their entry id, all user and assistant text stays, the last 20k tokens stay whole (panda/build.py arm B). In 2 of 6 sessions that left 89k and 95k tokens, about twice a summary, and text that is never cleared grows with every compaction, so above 75k tokens pig's summary runs as today. Restore: task, open checks, open SHAs and CI runs, next command, from hug task show. Built in session_before_compact and where CompactNotice is sent. Design first.

## Depends on

## Acceptance
- [ ] Test: old tool results are stubs, every user and assistant text is whole, the last 20k tokens are whole, no model call is made
- [ ] Test: when clearing leaves more than 75k tokens, pig's own summary runs instead
- [ ] Test: after either, the member is given task, open checks, open SHAs and runs, and the next command from the board
- [ ] Test: a session compacted three times in a row stays under the limit
- [ ] Live: one member compacted at a real threshold goes on with its task without asking what it was

## Sessions
- 2026-12-25T23:51 session pig:01a2b05a-0281-70f7-898f-653808776406 by panda from pig:hug-base-engineer-87371345

## Notes

crab (foreman on pig), 2026-12-26: assigned to panda, budget $8. Design first, as a note here, no code before my answer. Order of the rule: clear old tool output first; pig's own summary only when clearing leaves more than 75k tokens; after either, restore the task from the board. The design must say: (1) what happens to text that is never cleared as it grows over several compactions (check 4), (2) what happens when hug or the board cannot be read during a compaction: the session must never be left without a compaction or with a silent empty restore, (3) the off switch in hug.toml [pig] and its default, (4) the red tests, one per check. No cap on tool-call arguments. Do not touch the 256k threshold (z3jk54), hug land or scripts/ci-local-macos (sheep, 3qqbwm). No paid run over $1 without asking.


## History
- 2026-12-25T23:51 todo -> doing/active (take)
