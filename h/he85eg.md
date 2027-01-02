---
id: he85eg
title: "hug's data folder keeps within limits: undo copies, old index, logs"
state: todo
type: bug
priority: "high"
assignee: []
labels: ["memory"]
rank: "zzzzzzzzzzzw"
created: 2027-01-02
updated: 2027-01-02
---

## Goal
hug's folder stays about as large as the memories and their index need, on any machine, without anyone tidying.

## Purpose
Jørgen, 2 January 2027: 'I wonder ... if we ensure we don't grow things forever.' We don't: 3.4 GB, of which about 2.4 GB is copies, an unused index and empty space.

## Principle
Everything hug writes has a limit when it is written. Nothing of the person's goes without a word; a memory is never at stake.

## Details
Jørgen in chat, 2 January 2027: "And there is a tidy dir - I wonder what it contains and if we ensure we don't grow things forever."
MEASURED by crab on his Mac, ~/Library/Application Support/muninn, 3.4 GB. Nothing in the code removes old things here (grep for prune, retention, rotate: only the activity histogram, 8 weeks, and Antigravity's turn markers, a week):
- tidy/ 1.3 GB: undo copies. Each dream, dedupe or rescope that changes something writes the WHOLE memory store, up to three times (files.json 39 MB + receipt.json 39 MB + memories.json 29 MB for 2 retired memories on 22 December). 17 apply, 10 rescope, 24 plans; the oldest 6 November.
- muninn.db 1,047 MB: 569 MB of it is free pages that are never given back; of the rest about 270 MB capture_seen and 113 MB capture_backlog with their indexes, 70 MB capture_runs.
- index-000001.db 489 MB: the index from before memory files (26 December). index.current names it, no process has it open; hug now uses files.index-000001.db.
- memories.json.bak-* 45 MB; hook.log 9 MB since 4 November, never cut.
WANTED: a limit for each thing that grows, in one table, and one place that applies it (the dream pass is the natural one: once a day, when quiet). An undo copy holds only what it changes, not the whole store. Look also at live places that grow: the log of the PiG extension, team bases (pig sessions), ~/.pig sessions (not hug's: never touched, only said).
HIS DATA: what is already there is removed only after his yes (check 4), with the list shown first. Do undo copies from before the memory files (26 December) still work at all? Find out and say it in the list.

## Depends on

## Acceptance
- [ ] Table in the docs: each file and folder hug writes, what limits it; a test fails for a new one without a limit
- [ ] Test: an undo copy holds only the changed memories, and undo restores them
- [ ] Test: old undo copies, an index no longer named, and old log lines go at the daily pass; the newest undo copies stay; free pages are given back
- [ ] @jhf: has seen the list of what goes on his Mac and said yes

## Notes
