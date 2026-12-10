---
id: tq8m3c
title: "CI runs tests with agent session env vars set"
state: "doing"
type: feature
priority: ""
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-10
updated: 2026-12-10
parent: ""
doing_since: "2026-12-10T13:30"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
CI's test step sets dummy PI_SESSION_ID, JCODE_SESSION_ID and ANTIGRAVITY_CONVERSATION_ID, so every package runs as under an agent.

## Purpose
nce5kz's homeguard kills only show where PI_* is set; CI sets none, so a regression there passes CI.

## Principle
One line in the workflow; no test changes.

## Details
finch's SHOULD on nce5kz be9e8770, 2026-12-10.

## Depends on

## Acceptance
- [ ] ci.yml test step sets the three vars; a CI run is 8/8
- [ ] A mutant that breaks the TestMain env clearing fails in CI

## Notes


## History
- 2026-12-10T13:30 todo -> doing/active (take)
