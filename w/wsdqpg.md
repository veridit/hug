---
id: wsdqpg
title: "One entry per line in the maps every command change touches"
state: todo
type: feature
priority: ""
assignee: ["panda"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
budget: "3.00"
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

## Notes
