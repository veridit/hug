---
id: vj1wrm
title: "hug tui says which editor failed and why, not 'exit status 1'"
state: todo
type: feature
priority: ""
assignee: []
labels: ["plan"]
rank: "00000000001u"
created: 2026-12-26
updated: 2026-12-26
budget: "4.00"
---

## Goal
When the editor cannot be opened, hug tui names the command, its own error text and what to do.

## Purpose
Jorgen, 26 December, trying to close a task: his EDITOR is 'subl --wait' and Sublime could not be reached. The page said only 'exit status 1', and Sublime's own line 'Timeout waiting for detached instance to start:' was left on the terminal under hug, so it looked like hug's fault.

## Principle
The task file is untouched when the editor fails, and hug says so. No retry, no other editor chosen for him.

## Details
Seen on a scratch board with v2612.1.3: e, Enter on a task with EDITOR='subl --wait' and Sublime unreachable gives '• exit status 1'. tui.go:1623 m.message = msg.err.Error(); the runs are actions.go:251, marks.go:426 and files.go:199, and hug task edit on the command line. Keep the editor's stderr (a terminal editor must still get the real terminal: tee it, do not take it away) and show its last line. Cause on his Mac: Sublime was started 12 days ago by an agent's shell with TMPDIR=~/.jcode/scratch, so its socket lay there and was deleted; quitting and opening Sublime again is the cure. Nothing in hug to do about that.

## Depends on

## Acceptance
- [ ] Test: an editor that prints an error and exits 1 gives a message with the command, that error, and that the task is unchanged, at 80 columns
- [ ] Test: the same for several marked tasks, for a file, and for hug task edit with a fix: line
- [ ] Test in tmux: vi still gets the terminal and its keys

## Notes
