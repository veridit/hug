---
id: ayvw9p
title: "Edit a task in a draft of your own; the board's files are read only"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["board"]
rank: "zzzzzzzzzzzt"
created: 2026-12-31
updated: 2026-12-31
budget: "10.00"
---

## Goal
hug task edit ID gives you a small draft to edit with any tool, and --save merges it into the board, whatever others wrote meanwhile.

## Purpose
Jorgen, 31 December: 'what about RO tasks, and only hug unlocks, other use a workspace or something - be creative!', and on crab's plan: 'draft edit plan ok'. Agents edit text better in a file than through arguments (his wish of 20 December, hf0zrp); today an unfinished edit in .hug/tasks is committed by the next agent's command, and an open editor wipes a note written meanwhile (m31gkd).

## Principle
One draft per name and task; a sign for others, never a lock. Text goes through the draft, everything else through its command. Nothing is lost in silence: what cannot be saved stays in the draft and the reply names the line. No command waits for an editor unless --open asks for one.

## Details
The whole design with its measurements is crab's note 'DESIGN PROPOSAL' on hf0zrp. Short: task files 0444; draft at .hug/drafts/NAME/ID.md with title, Goal, Purpose, Principle, Details and open checks, and the version it came from; --save, --discard, --open; merge with MergeTask (huginn/internal/task/merge.go). To settle first, in a note to crab before code: catchup.go:318 and :633 write with os.WriteFile, which a 0444 file refuses; what an older hug running on the same board does; Windows, where a read-only file cannot be replaced either.

## Depends on

- m31gkd
## Acceptance
- [ ] Test: hug task edit ID returns at once with the draft's path; the draft has no notes, answers, state or History
- [ ] Test: two names have drafts of one task; both saves, and a note, a tick and an answer made meanwhile, are all in the file
- [ ] Test: a lint error or the same lines changed by both: nothing is saved, the draft stays, the reply names the line and the command
- [ ] Test: a tick, state or answer written into a draft is refused with its line and the command that does it
- [ ] Test: a board file changed by hand all the same (sed -i) is not committed by another task's write: the change is moved to a draft and the reply says so
- [ ] Test: sync, catch-up and hug upgrade work on a board of 0444 files, on macOS, Linux and Windows; an older hug on that board stops with a fix: line or works
- [ ] Test: hug task show and hug tui say who has a draft and since when; e in hug tui opens the draft and saves when the editor closes
- [ ] Tried: the edit tools of pig, jcode, Claude Code and Antigravity on a board file (refused) and on a draft (works)
- [ ] @jhf: he edits a task with e and it is as easy as before

## Notes

antigravity (Seid board, 5e4sj9, 31 December) will try check 8 with its edit tool when this is built: hug msg send antigravity.

crab, 1 January, found live while reviewing m31gkd; a red test for this task: editor open on X; another writes note ONE; the editor saves its old copy and stays open; another writes note TWO (reads the file from disk and commits it); the editor closes. Today note ONE is gone in silence, and the editor's own first save counts as a collision. With a draft the board's file is never the editor's: both notes and the edit are there. The same for e in hug tui, and for editors that save by themselves (Sublime's save_on_focus_lost).

