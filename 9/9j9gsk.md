---
id: 9j9gsk
title: "TestTmuxGutterFrame takes any screen change for the scroll and can drift"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["plan"]
rank: "000000000009"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T12:08"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
TestTmuxGutterFrame passes on a busy machine too, because it waits for what J does, not for any change.

## Purpose
crab 2026-12-25: failed once in a full tmux run at load 15 to 20, then passed 3 of 3 alone. A failed test costs a whole land.

## Principle
Wait for the state the test needs; no sleeps and no retries.

## Details
huginn/internal/tui/tmux/zq6pwa_tmux_test.go:148-152 sends J until focusRowOf is empty and waits for s != prev. Suspected, not shown: the pulse of the > sign also changes the screen, so one J is sent too many and the page stands one half page lower than the golden. Look for the same wait in the other tmux tests.

## Depends on

## Acceptance
- [ ] The cause is shown, not guessed: a red run on purpose, with the screen it got
- [ ] Test: the full tmux package passes 5 times with a CPU load beside it
- [ ] A note lists the other tmux tests that wait for any change, fixed or with the reason they are safe

## Notes


## History
- 2026-12-25T12:08 todo -> doing/active (take)
