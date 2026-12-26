---
id: q5t0yh
title: "Compaction clears old tool output first and restores the task from hug"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzx"
created: 2026-12-25
updated: 2026-12-25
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

## Notes
