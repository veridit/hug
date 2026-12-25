---
id: wsdqpg
title: "One entry per line in the maps every command change touches"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-25
updated: 2026-12-25
budget: "3.00"
doing_since: "2026-12-25T18:33"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
---

## Goal
Two branches that change different commands never conflict in allowedFlags, boolFlags or the usage map.

## Purpose
cli.go allowedFlags is one line of about 3,000 characters, help.go's usage map and details likewise. Every branch that adds a flag conflicts with every other: nbgd6x and 9er4ew on 2026-12-25, each cost a merge by hand and its own review.

## Principle
Formatting only: the same keys and values, shown by a test or a printed comparison. Land it when no other branch touches those lines.

## Depends on

## Acceptance
- [ ] Test: the maps before and after are equal, key by key
- [ ] Two scratch branches that each add a flag to another command merge without a conflict

## Sessions
- 2026-12-25T18:33 session pig:01a2af56-b948-755d-ba69-204a17594d25 by panda from pig:hug-base-engineer-975b6a9b

## Notes

crab: base it on origin/main only after wftee6 and 1a8gpv are on it (landing since 22:33Z, about 35 minutes; hug task show wftee6 says when). Until then: write the comparison (the maps before and after, key by key, value by value) as a test or a small script, and look for more one-line maps or lists that every command change touches: allowedFlags, boolFlags, usage and details in help.go, readsStdin, dashTable. Formatting only. No pretest. It lands alone, so ask the review as soon as it is ready.


## History
- 2026-12-25T18:33 todo -> doing/active (take)
