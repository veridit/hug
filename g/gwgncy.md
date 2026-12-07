---
id: gwgncy
title: "Index package tests near go test's 10 min limit under -race"
state: "doing"
type: feature
priority: "high"
assignee: ["gwgncy-engineer"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-07T12:18"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
The index package's tests finish well inside go test's 10 minute timeout under -race on CI and locally, without dropping a check.

## Purpose
bzfx0p CI 47800462771 timed out muninn/internal/index at 600.037s on ubuntu -race after one 36 s test was added; locally under -race it took 586.743s.

## Principle
Keep every check; make slow tests cheaper or split them to their own package, never raise -timeout to hide it.

## Details
CI ubuntu -race 442.258s on d176ab05, then the 600 s timeout on 238b0750; crab cut the new test to a 40-memory store in 1353f490.

## Depends on

## Acceptance
- [ ] go test -race ./muninn/internal/index/ on CI ubuntu reports under 300 s (run id noted)
- [ ] the list of test names and their checks is the same before and after (diff noted)

## Notes


## History
- 2026-12-07T12:18 todo -> doing/active (take)
