---
id: 6q4fbb
title: "TUI: the mouse wheel scrolls hug, not the terminal behind it"
state: "doing"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzz8"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
doing_since: "2026-12-19T14:06"
doing_with: "a4zj2d"
stage: "asked"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
asked_for: "jhf"
asked_since: "2026-12-19T16:03"
asked_by: "crab"
asked_check: "4"
asked_what: "jhf scrolls in hug tui in his terminal and hug stays put while the view scrolls (live)"
---

## Goal
In hug tui the wheel moves the list cursor or scrolls the detail, file and glance views, as in jcode; it never scrolls the terminal away

## Purpose
jhf 2026-12-19 (screenshot): the wheel scrolls the terminal's scrollback, leaving hug half off screen; jcode handles the wheel itself

## Principle
Capture wheel events only (tea.WithMouseCellMotion), map them to the existing j/k and scroll actions; no click behaviour this round

## Details
tui.go:126 starts the program with tea.WithAltScreen() only, so the terminal owns the wheel. Add the mouse option and handle tea.MouseMsg wheel up/down: list views move the cursor, detail/file/glance scroll the viewport 3 lines. Text selection then needs Option/Shift-drag, as in jcode; say so in ? help.

## Depends on

## Acceptance
- [x] A wheel-down MouseMsg in the list moves the cursor down one, in the detail scrolls the viewport (tests)
- [x] The program is started with mouse reporting on (test on the options)
- [x] ? help names Option-drag (macOS) / Shift-drag to select text (golden)
- [ ] jhf scrolls in hug tui in his terminal and hug stays put while the view scrolls (live)

## Questions
- 2026-12-19T16:03 question 1 by crab to jhf (check 4):
  jhf scrolls in hug tui in his terminal and hug stays put while the view scrolls (live)
- 2026-12-19T16:11 question 2 by crab to jhf (check 4):
  v2612.0.1 is out: restart hug tui (or press R). Does the mouse wheel scroll lists, a task page and a file, without scrolling the terminal away?

## Notes


check 1: crab-6q4fbb b0a6428c: TestWheelMovesTheListCursor (wheel = ↓ then ↑, a click moves nothing) and TestWheelScrollsThePage (offset +1) pass; mutant without the wheel mapping fails both ('wheel down: cursor 1, ↓ gives 0', 'offset 4, want 5')
check 2: TestTUIAsksForTheMouse runs screenOptions() (what hug tui uses) and finds CSI ?1002h; mutant without WithMouseCellMotion fails it
check 3: EVERYWHERE help row 'wheel  moves and scrolls as ↑/↓; select text with Option-drag (macOS) or Shift-drag'; testdata/help/contexts.txt regenerated, diff is only that row (3 widths)
landed 9d1f172 on main 2026-12-19: tui: the mouse wheel moves and scrolls as up/down (6q4fbb)
landed 44da5d5 on main 2026-12-19: tui: tmux help goldens gain the wheel row (6q4fbb)
shipped in v2612.0.1 (9d1f172)
crab: on main 6369db87 (CI 50538516662 18/18), released v2612.0.1 (brew verified, hug version v2612.0.1).
## History
- 2026-12-19T14:06 todo -> doing/active (take with a4zj2d)
- 2026-12-19T16:03 doing/active -> doing/asked (ask)
- 2026-12-19T16:11 asked question 2 of jhf, 2 open (doing/asked -> doing/asked)
