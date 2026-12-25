---
id: ka2ctn
title: "Screen tests send Escape and a key at once, read as Alt+key on a busy Mac"
state: "doing"
type: bug
priority: ""
assignee: ["crab"]
labels: ["land"]
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T04:41"
doing_with: "z64afg"
stage: "review"
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
review_by: "sheep"
review_since: "2026-12-25T04:45"
---

## Goal
No tmux screen test sends a key after Escape before the screen shows that Escape was handled.

## Purpose
2026-12-25: the land of ysct15 and b5xz4c failed on TestTmuxActionKeepsTheSlot/list after 24 minutes, with every Linux and Windows job green. The task page stayed open where the test expected the next one.

## Principle
Wait for what the screen shows, never a fixed pause. No assertion is dropped.

## Details
Cause, proven on main: Escape and Enter arrive in one read, the terminal parser takes them as Alt+Enter, which hug ignores. Sending both in one tmux send-keys fails overview, list and board every time, with the same screen as the land. Same pattern in negate, reload, search, zbdbtm and TestTmuxGolden.

## Depends on

## Acceptance
- [x] Both keys in one send fails TestTmuxActionKeepsTheSlot on main; with the wait the whole tmux package passes
- [x] Every place in huginn/internal/tui/tmux that sends a key right after Escape waits first (list in a note)

## Notes


check 1: both keys in one tmux send-keys on main 8230a5bea: overview, list and board fail at slot_tmux_test.go:144 with the land's screen; with escape() the whole tmux package passes, 224 s, only TestTmuxServerChild skipped (a child helper). 54dbaab69a720e9d07e35cc0d0dc59be241fd1a6
check 2: slot (2), negate, reload, search, zbdbtm, TestTmuxGolden (palette) now wait through escape() in escape_tmux_test.go; every other Escape in the package is followed by a wait or is the last key. 54dbaab69a720e9d07e35cc0d0dc59be241fd1a6
## History
- 2026-12-25T04:41 todo -> doing/active (take with z64afg)
- 2026-12-25T04:45 doing/active -> doing/review (review)
