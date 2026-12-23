---
id: rkp98x
title: "Opening the TUI types the terminal's colour answer into a request"
state: todo
type: bug
priority: "high"
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzzzz"
created: 2026-12-23
updated: 2026-12-23
---

## Goal
The TUI never reads the terminal's answer to a colour question as keys.

## Purpose
jhf 2026-12-23 11:52Z, seen many times: on opening the TUI a request line stands open with 'gb:0000/0000/0000\' in it, and R does not reload but types an R.

## Principle
Ask the terminal once, before the TUI reads keys; the theme takes that answer. No filter that guesses which keys are real.

## Details
huginn/internal/tui/render.go newTheme makes its own lipgloss renderer, which asks again (ESC ]11;?) at the first style it draws, while Bubble Tea already reads the keyboard. Both read the answer ESC ]11;rgb:0000/0000/0000 ESC \; what Bubble Tea gets starts at r, the key for a new request. Bubble Tea itself asks once at import, before the program runs (tea_init.go), and lipgloss keeps that answer. Our terminal tests run in tmux, where no question is asked, so they never saw it.

## Depends on

## Acceptance
- [ ] Test: the theme uses the answer lipgloss already has and asks nothing itself (red before the fix)
- [ ] In a pseudo-terminal that answers as iTerm does, hug tui asks once, before it takes the screen, and no request line opens (run in the note, before and after)
- [ ] @jhf: the TUI opens clean every time after release

## Notes

Found (crab 11:57Z), and my first explanation in Details was wrong: the second question is asked in newModelCtx (resize, helpText, sectionText), just before the program starts, not while it reads keys. Reproduced in a pseudo-terminal with the installed v2612.0.31; script /Users/jhf/.jcode/scratch/osc11c.py BIN DIR MODE. MODE normal and typed: clean. focus (a focus event waits in the input), mouse (two mouse moves wait), swapped and late (the cursor report comes before the colour answer): the request line opens with 0000/0000/0000 in it. Cause: termenv reads one answer of at most 25 bytes, and an event in front of it, or another order, makes it give up and leave the answer in the input, where Bubble Tea reads it as keys. Also: EVERY hug command asks, even hug version, because Bubble Tea asks at import (tea_init.go). On a terminal that does not answer, hug version takes 5.0 s.
