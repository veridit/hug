---
id: 0rcmpy
title: "tmux tests: replace fixed sleeps by waits for the state"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzu"
created: 2026-12-25
updated: 2026-12-25
---

## Goal
The tmux tests wait for what they need on screen, never a fixed sleep, so a busy machine cannot make a frame stale.

## Purpose
9j9gsk (crab): the J loops had 300 ms sleeps and any-change waits; the same family is still in other files.

## Principle
Wait for the state the test needs; no sleeps and no retries; one fix at a time, each with a test that fails on the old wait where it can.

## Details
Fixed sleeps left (from panda's list on 9j9gsk): q3sh69_tmux_test.go:213, qcq3tm_tmux_test.go:159, reload_tmux_test.go:117,146,168, tmux_refresh_test.go:151, yp3c09_tmux_test.go:144, zhvkmj_tmux_test.go:116, zbdbtm_tmux_test.go:115. Helper to reuse: scrolledFrom/scrollWait in huginn/internal/tui/tmux/scrollwait_test.go. Safe as they are: escape_tmux_test.go:38, zbdbtm tabTo at :111.

## Depends on

## Acceptance
- [ ] No time.Sleep of 100 ms or more is left in huginn/internal/tui/tmux/*_test.go outside the polling helpers

## Notes
