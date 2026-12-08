---
id: kefy0g
title: "Test: a search walk never stops on an epic's line or a tag heading"
state: "doing"
type: feature
priority: ""
assignee: ["kefy0g-engineer"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-08T08:33"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A TUI test fails when the search walk stops on an epic's line or a tag heading, killing the s7yrr1 walk-skip mutant.

## Purpose
crab 19:08Z: mutant 'if false && !m.stop(p, r)' at huginn/internal/tui/search.go:241 survives the whole tui package on main b0d578d6 (go test, 263.963s ok). Its test TestSearchWalkSkipsStandInWhenGrouped (14269798) was rewritten by 0r39a5 (groups become tags) to press k from the only match, which clamp passes anyway.

## Principle
Test the property, not one path: n/p and j/k across at least two matches with an epic's line and a tag heading between them, in overview and board.

## Details
Walk: search.go:231-260; stop: group.go:259 (!isHead(r)). Fixture: rocketBoard / epicBoard in s7yrr1_test.go:165. Seen by hatchling on c38qet and confirmed on main.

## Depends on

## Acceptance
- [ ] a new test walks between two matches across an epic's line and a tag heading in overview and board
- [ ] the mutant at search.go:241 fails it; unmutated passes

## Notes


## History
- 2026-12-08T08:33 todo -> doing/active (take)
