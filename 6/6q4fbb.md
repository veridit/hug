---
id: 6q4fbb
title: "TUI: the mouse wheel scrolls hug, not the terminal behind it"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzxh"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-20T11:48"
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
- [x] jhf scrolls in hug tui in his terminal and hug stays put while the view scrolls (live)

## Questions
- 2026-12-19T16:03 question 1 by crab to jhf (check 4):
  jhf scrolls in hug tui in his terminal and hug stays put while the view scrolls (live)
  answered 2026-12-20T11:45 by jhf:
    It works as advertised. I still think that we can discuss mouse interaction if we should be able to click things to focus on them. And I see that when I scrolled now, I'm scrolling the acceptance focus, but I can't go between major. Pieces like goal, purpose, principle, and details. So, this is, I think someone can have a go at a better mouse interaction. This task is probably closed unless you want to drag it on and expand it. And then you can also expand the task. I'm fine either way. And then I think once an agent has kind of made a sensible this is how mouse interaction can work. You can let me know and I can test it, but I will say that this task did what was advertised.
- 2026-12-19T16:11 question 2 by crab to jhf (check 4):
  v2612.0.1 is out: restart hug tui (or press R). Does the mouse wheel scroll lists, a task page and a file, without scrolling the terminal away?
  withdrawn 2026-12-20T11:48 (doing/asked -> doing/active)

## Notes


check 1: crab-6q4fbb b0a6428c: TestWheelMovesTheListCursor (wheel = ↓ then ↑, a click moves nothing) and TestWheelScrollsThePage (offset +1) pass; mutant without the wheel mapping fails both ('wheel down: cursor 1, ↓ gives 0', 'offset 4, want 5')
check 2: TestTUIAsksForTheMouse runs screenOptions() (what hug tui uses) and finds CSI ?1002h; mutant without WithMouseCellMotion fails it
check 3: EVERYWHERE help row 'wheel  moves and scrolls as ↑/↓; select text with Option-drag (macOS) or Shift-drag'; testdata/help/contexts.txt regenerated, diff is only that row (3 widths)
landed 9d1f172 on main 2026-12-19: tui: the mouse wheel moves and scrolls as up/down (6q4fbb)
landed 44da5d5 on main 2026-12-19: tui: tmux help goldens gain the wheel row (6q4fbb)
shipped in v2612.0.1 (9d1f172)
crab: on main 6369db87 (CI 50538516662 18/18), released v2612.0.1 (brew verified, hug version v2612.0.1).
check 4: jhf 2026-12-20 11:47: 'this task did what was advertised' (wheel scrolls hug, not the terminal)
jhf: closed as advertised; better mouse interaction follows in ck2dcx.
Reflection (open, 2026-12-20, crab): jhf's answer came as answer 1 while a second, duplicate question (2) on the same check stayed open, so done refused; 'fix: hug task resume' withdrew it. Two questions on one check should not both stay open once one is answered.
## History
- 2026-12-19T14:06 todo -> doing/active (take with a4zj2d)
- 2026-12-19T16:03 doing/active -> doing/asked (ask)
- 2026-12-19T16:11 asked question 2 of jhf, 2 open (doing/asked -> doing/asked)
- 2026-12-20T11:45 answered asked (question 1, check 4), by jhf, for crab (doing/asked -> doing/asked):
  > jhf scrolls in hug tui in his terminal and hug stays put while the view scrolls (live)
  It works as advertised. I still think that we can discuss mouse interaction if we should be able to click things to focus on them. And I see that when I scrolled now, I'm scrolling the acceptance focus, but I can't go between major. Pieces like goal, purpose, principle, and details. So, this is, I think someone can have a go at a better mouse interaction. This task is probably closed unless you want to drag it on and expand it. And then you can also expand the task. I'm fine either way. And then I think once an agent has kind of made a sensible this is how mouse interaction can work. You can let me know and I can test it, but I will say that this task did what was advertised.
- 2026-12-20T11:45 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:47 answer 1 acknowledged by crab
- 2026-12-20T11:48 crab read the answer: hug task check 6q4fbb 4 "jhf 2026-12-20 11:47: 'this task did what was advertised' (wheel scrolls hug, not the terminal)"
- 2026-12-20T11:48 doing/asked -> doing/active (resume); was asked_by: crab; asked_check: 4; asked_for: jhf; asked_since: 2026-12-19T16:11; asked_what: v2612.0.1 is out: restart hug tui (or press R). Does the mouse wheel scroll lists, a task page and a file, without scrolling the terminal away?
- 2026-12-20T11:48 doing/active -> done (done); was doing_since: 2026-12-19T14:06; doing_with: a4zj2d
