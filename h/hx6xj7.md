---
id: hx6xj7
title: "Screen tests skipped on a busy Mac must not read as passed"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzzzq"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T03:46"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
An engineer who runs the tmux screen tests before a review learns when they were skipped, and how to run them for real.

## Purpose
2026-12-25 07:33Z panda's whole ./huginn/internal/tui/tmux run said ok in 388 s and was reported as green; loadGate had skipped tests on the busy CPU, and four palette screens were stale. go test hides skips without -v. GitHub's Linux job would have caught it, after a red land.

## Principle
A test still fails only for a defect, never for a busy machine; but a skip is not a pass.

## Details
huginn/internal/tui/tmux/tmux_test.go loadGate (r1vgmr, 9zmq16). Idea: an env var or a small script the review rule names, which exits non-zero with 'N screen tests skipped: CPU busy' and the command to retry only those. Check whether the land's local macOS run can skip them the same way and whether test-shards notices.

## Depends on

## Acceptance
- [ ] Test: with the gate giving up, the review command exits non-zero and names the skipped tests; with an idle CPU it is the ordinary run
- [ ] Note: whether the land's macOS shards can skip screen tests unseen; if so, the land says it

## Notes


## History
- 2026-12-25T03:46 todo -> doing/active (take)
