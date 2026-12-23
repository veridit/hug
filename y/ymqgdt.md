---
id: ymqgdt
title: "AGENTS.md names HUGINN_UPDATE_GOLDEN; the tests read HUG_UPDATE_GOLDEN"
state: "doing"
type: "bug"
priority: "low"
assignee: ["crab"]
labels: ["docs","paper-cut","plan"]
rank: "00000005"
created: 2026-12-22
updated: 2026-12-22
parent: "z4azhr"
doing_since: "2026-12-23T01:53"
doing_with: "np32aj"
stage: "active"
model: "claude-opus-5-5"
effort: "high"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
---

## Goal
AGENTS.md and every doc name the golden-update switch the tests actually read: HUG_UPDATE_GOLDEN=1.

## Purpose
crab 2026-12-22 05:18Z: following AGENTS.md (HUGINN_UPDATE_GOLDEN=1) regenerated nothing while rebasing szmfs9; 11 tests read HUG_UPDATE_GOLDEN.

## Principle
One name. A repo guard test fails when a doc names an env var no code reads.

## Depends on

## Acceptance
- [x] AGENTS.md says HUG_UPDATE_GOLDEN=1; a repocheck test fails on HUGINN_UPDATE_GOLDEN anywhere in docs

## Notes

check 1: on main b35468a1a: AGENTS.md:31 says HUG_UPDATE_GOLDEN=1, and internal/env/oldnames_test.go TestNoOldNamesInRepository fails on any HUGINN_*/MUNINN_* name outside the changelogs (since 38ecd7d7c, m1c28r)


check 1: on main b35468a1a: AGENTS.md:31 says HUG_UPDATE_GOLDEN=1; internal/env/oldnames_test.go TestNoOldNamesInRepository fails on any old HUGINN_ or MUNINN_ variable outside the changelogs (since 38ecd7d7c, m1c28r)
## History
- 2026-12-23T01:53 todo -> doing/active (take with np32aj)
