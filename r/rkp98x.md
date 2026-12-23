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
