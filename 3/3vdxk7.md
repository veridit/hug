---
id: 3vdxk7
title: "Members' cli tests fail locally under HUG_TEAM_ROLE and HUG_MODEL"
state: "doing"
type: "bug"
priority: ""
assignee: ["tern2"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
doing_since: "2026-12-20T00:04"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["tern2"]
---

## Goal
go test ./huginn/internal/cli passes inside a hug team run session as it does in CI

## Purpose
wren2 on dm9qqd 2026-12-20: 'Local full cli run had unrelated Model-gate failures from my HUG_MODEL env'. Since 33320s (v2612.0.6) every member session exports HUG_TEAM_ROLE, HUG_MODEL and HUG_EFFORT, and the commit-msg gate and take read them, so tests that commit or take see the member's model

## Principle
Tests own their environment: a test that runs hug or the gate clears the harness variables unless it sets them on purpose

## Details
Likely the commit-msg hook tests (real sh hook reads the process env) and take tests via app().

## Depends on

## Acceptance
- [ ] Test run with HUG_TEAM_ROLE=mechanic HUG_MODEL=claude-sonnet-5-5 HUG_EFFORT=medium exported: go test ./huginn/internal/cli passes (fails first on v2612.0.6)

## Notes

mechanic: tern2. crab rulings: (1) Fail-first: run go test ./huginn/internal/cli with HUG_TEAM_ROLE=mechanic HUG_MODEL=claude-sonnet-5-5 HUG_EFFORT=medium exported (you have them already as a member) on main and list the failing tests in a note. (2) Fix in the tests' shared setup (one place: the app() helper and the hook test's command env), not test by test; a test that wants these sets them itself. (3) Add a guard test that fails if a new cli test runs the gate or take with the caller's HUG_TEAM_ROLE. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


## History
- 2026-12-20T00:04 todo -> doing/active (take)
