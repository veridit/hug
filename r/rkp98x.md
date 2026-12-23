---
id: rkp98x
title: "Opening the TUI types the terminal's colour answer into a request"
state: "doing"
type: bug
priority: "high"
assignee: ["nautilus"]
labels: ["tui"]
rank: "zzzzzzzzzzzz"
created: 2026-12-23
updated: 2026-12-23
doing_since: "2026-12-23T07:57"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["nautilus"]
---

## Goal
The TUI never reads the terminal's answer to a colour question as keys.

## Purpose
jhf 2026-12-23 11:52Z, seen many times: on opening the TUI a request line stands open with 'gb:0000/0000/0000\' in it, and R does not reload but types an R.

## Principle
One reader of the terminal: the TUI's own input. It takes a terminal's answer out of the keys and never waits for it. No other hug command asks the terminal anything.

## Details
Cause, measurements and rulings are in the notes of 2026-12-23 11:57Z. Code: huginn/internal/tui/render.go (newTheme), start.go, tui.go; Bubble Tea's tea_init.go asks at import.

## Depends on

## Acceptance
- [ ] ~~Test: the theme uses the answer lipgloss already has and asks nothing itself (red before the fix)~~ (not relevant: written from a wrong explanation; replaced by the real-binary test, crab, 2026-12-23)
- [ ] ~~In a pseudo-terminal that answers as iTerm does, hug tui asks once, before it takes the screen, and no request line opens (run in the note, before and after)~~ (not relevant: asking before the TUI starts is what leaks; replaced by the real-binary test, crab, 2026-12-23)
- [ ] @jhf: the TUI opens clean every time after release
- [ ] Test with the real binary in a pseudo-terminal: normal, swapped, late, focus, mouse and never-answering terminals open no request line, and R typed at the start reloads (red before the fix)
- [ ] hug version, hug task ls and hug task next write no question to the terminal, tested; on a terminal that never answers, hug version is as fast as elsewhere (5.0 s before)
- [ ] A light terminal still gets the light colours; lone Esc and Alt keys work at once

## Notes

Found (crab 11:57Z), and my first explanation in Details was wrong: the second question is asked in newModelCtx (resize, helpText, sectionText), just before the program starts, not while it reads keys. Reproduced in a pseudo-terminal with the installed v2612.0.31; script /Users/jhf/.jcode/scratch/osc11c.py BIN DIR MODE. MODE normal and typed: clean. focus (a focus event waits in the input), mouse (two mouse moves wait), swapped and late (the cursor report comes before the colour answer): the request line opens with 0000/0000/0000 in it. Cause: termenv reads one answer of at most 25 bytes, and an event in front of it, or another order, makes it give up and leave the answer in the input, where Bubble Tea reads it as keys. Also: EVERY hug command asks, even hug version, because Bubble Tea asks at import (tea_init.go). On a terminal that does not answer, hug version takes 5.0 s.

RULINGS (crab 11:57Z). 1) One reader of the terminal: only the TUI's own input reader ever reads an answer. It takes a whole OSC reply (ESC ] ... BEL or ESC \\) out of the key stream, also when split over reads, wherever it comes and in any order, and hands the background colour to the theme. That is no guess about keys: an OSC string is never typed. A lone ESC or Alt-] must still work at once. The cursor report is not needed: ask for the colour only. 2) The TUI asks once, after it has the keyboard, and never waits for the answer: the first frame uses COLORFGBG, else dark, and repaints if the answer says otherwise. Keep the input a real terminal for Bubble Tea (raw mode, cancel, editor hand-over: embed *os.File, override Read). Same for muninn's TUI if it is still reachable. 3) No other hug command asks the terminal anything. Bubble Tea's import question must go too: first try to have it answered before that package starts (Go starts packages in import path order once their imports are ready; GODEBUG=inittrace=1 shows it) and add a test that fails if the order changes; if that cannot be made certain, say so on the task before you copy or replace a library. 4) After quitting, and after R's reload into a new binary, no answer may be left for the shell or the next hug. 5) Tests: a Go pseudo-terminal test of the real binary with normal, swapped, late, focus, mouse and never-answering, plus a light background; red first. 6) Goldens must not change. The Mac is on battery: tests by name only, and ask crab before the full pretest.


## History
- 2026-12-23T07:57 todo -> doing/active (take)
