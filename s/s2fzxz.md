---
id: s2fzxz
title: "hug team fork builds a new base when the recorded base's session is gone"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzy"
created: 2026-12-24
updated: 2026-12-24
doing_since: "2026-12-24T21:43"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
hug team fork builds a new base by itself when the recorded base's pig session is gone, and says so in one line.

## Purpose
finch's review of 2sc95z (S1): a record that matches but whose pig session was deleted can never be repaired: hug execs pig --fork ID, pig fails, hug is gone, and the next run does the same.

## Principle
No --rebuild flag (crab ruling 2sa9b9): hug checks what it records. Smallest change in huginn/internal/team: a current record whose session pig cannot find counts as missing.

## Details
Fixture: fake pig and scratch data dir as huginn/internal/team/team_test.go. How hug knows the session is gone: read how pig stores a session (pig --help, ~/.pig/agent/sessions), no guess; when hug cannot tell (another agent folder) it must not treat the base as gone, and says what it checked.

## Depends on

## Acceptance
- [ ] Test first, red: a current record, its session file deleted: fork builds a new base (one build call), forks it; one line says the old base was gone
- [ ] Test: a record whose session file exists: no build (unchanged)
- [ ] Mutant: the existence check removed or always true: the first test fails

## Notes

panda: filed, not started. Waits for 2sc95z's close; red test first (huginn/internal/team/team_test.go fixture).


## History
- 2026-12-24T21:43 todo -> doing/active (take)
