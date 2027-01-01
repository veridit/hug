---
id: m31gkd
title: "An open editor does not wipe what others wrote to the task meanwhile"
state: "doing"
type: bug
priority: "high"
assignee: ["badger"]
labels: []
rank: "000000000001"
created: 2026-12-31
updated: 2026-12-31
budget: "6.00"
doing_since: "2027-01-01T18:56"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["badger"]
---

## Goal
What others write to a task while it is open in an editor is still there after the editor saves.

## Purpose
Found 31 December while answering Jorgen's question 'Could flock help for one task editor at the time?'. On v2701.0.0: hug task edit X open for 12 s, another hug task note X meanwhile answered rc 0 in 0.2 s, then the editor saved: the edit is in the file, the note is gone, 'no findings', rc 0. The note is left only in git's history (its own commit).

## Principle
Nobody waits for an open editor, and nobody's text is lost in silence. flock for the short moment of the save, as every write has now; never held while an editor is open.

## Details
cli.go: edit is left out of the writers that hold the board turn, rightly, or an editor left open would stop the whole board. hug tui's e opens the editor the same way (actions.go runEditor keeps the original bytes); not tried there. On close, under the turn: the file as it was opened is the base, the committed file is theirs, the editor's is ours; merge by section, so a note and an edited Goal both stay. A true collision (same lines of one section) keeps the committed file, saves the edit beside it and names both, with a fix: line. afterEdit's refusal writes the original bytes back (budget.go) and would drop a meanwhile note too. A second flock, one per task, held by hug while its editor runs, is useful only as a sign: 'open in an editor by jhf since 21:40'; the system drops it if the process dies. It warns and never refuses. hf0zrp's --save uses the same merge. An editor may itself warn that the file changed; that is not relied on.

## Depends on

## Acceptance
- [ ] Test: hug task edit X open, a note, a tick and an answer on X by others, then save: all three and the edit are in the file
- [ ] Test: the same with e in hug tui
- [ ] Test: the same lines changed by both: the committed text stays, the edit is kept in a named file, and the reply says so
- [ ] Test: a refused edit puts back the task as it is committed now, not as it was opened
- [ ] Test: while an editor is open no other write on the board waits for it

## Sessions
- 2027-01-01T18:56 session pig:01a2d264-d818-70c8-80fe-7d94e3983e7b by badger from pig:hug-base-engineer-3c04af4b

## Notes

crab: if Jorgen says yes to the drafts in hf0zrp, this is their first step: hug task edit and e in hug tui open a draft and merge on close with MergeTask (huginn/internal/task/merge.go, which the sync already uses), not a new merge. Without drafts the same merge is used with the bytes as opened for base.


## History
- 2027-01-01T18:56 todo -> doing/active (take)
