---
id: hptg9a
title: "The cli tests take 14 minutes on this Mac: find what costs the time and halve it"
state: "doing"
type: chore
priority: ""
assignee: ["sheep"]
labels: ["land", "cost"]
rank: "zzzzzzzzzzzv"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
doing_since: "2026-12-25T04:06"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
go test ./huginn/internal/cli takes at most half of today's time on this Mac, with every test still there.

## Purpose
On 2026-12-25 one run took 810-850 s (GOMAXPROCS=2, nice 19). Every engineer runs it before a review, I run it on each batch, and the land runs it again, so it is most of the wait in each round and keeps the CPU busy enough to skip the screen tests.

## Principle
Measure first: per test and per git call. Cut repeated setup (git init, commits, builds of hug), never a check. No test loses its assertions; a test that is slow because the command is slow is a finding about hug, noted and filed.

## Details
Look at: go test -json times per test, how many git processes one test starts and what each costs, a template repository copied per test instead of git init + commit, t.Parallel where GOMAXPROCS=2 leaves the CPU idle waiting on git. The same setup is likely in msg, team and tui.

## Depends on

## Acceptance
- [ ] Note: the 20 slowest tests and the share of time spent in git processes, before
- [ ] Two runs before and two after on this Mac in a note, after at most half; the list of tests is the same (go test -list compared)

## Notes


## History
- 2026-12-25T04:06 todo -> doing/active (take)
