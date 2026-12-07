---
id: c38qet
title: "TUI package tests near go test's 10 min limit under -race"
state: "doing"
type: feature
priority: "high"
assignee: ["raven-c38qet"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-07T17:20"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
huginn/internal/tui's tests finish under 300 s on CI ubuntu under -race, with every check kept.

## Purpose
Main CI on cce22289 (run 47837398160) took 585.4 s for the package on ubuntu -race, up from 338.6-442.6 s on earlier runs; tet13b's CI 47848385576 timed out at 600.2 s inside TestTmuxFileViewFillsToTheKeys. Every task touching the TUI risks a red main.

## Principle
Same as gwgncy: find where the time goes first; smaller fixtures where the property holds, shared setup, t.Parallel where tests share nothing, or split the tmux tests into their own package. Never raise -timeout, never skip under -race, never weaken an assertion.

## Details
Slowest passing top-level tests on ubuntu in 47848385576: TestTmuxReload 25.5 s, TestTmuxActionKeepsTheSlot 24.3 s, TestTmuxGolden 21.5 s, TestTmuxActionsKeepTheView 21.1 s, TestTmuxFocusPulse 18.5 s; passed top-level tests sum to 2047 s across the run's three test jobs. Windows (no race) 329.5 s, macOS 198.8 s on cce22289.

## Depends on

## Acceptance
- [ ] before/after table of the 15 slowest tests (local -race) and the test name set unchanged (diff)
- [ ] CI ubuntu -race time for the package under 300 s on two runs
- [ ] three existing TUI mutants (from task notes) still killed

## Notes


## History
- 2026-12-07T17:20 todo -> doing/active (take)
