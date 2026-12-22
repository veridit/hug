---
id: hnax43
title: "Test cleanup in huginn/board can find .git not empty"
state: todo
type: bug
priority: "medium"
assignee: []
labels: ["land"]
rank: "zzzzzzzzzzzp"
created: 2026-12-22
updated: 2026-12-22
parent: "z4azhr"
---

## Goal
Temporary git repositories in tests are always removable: no git process outlives the test that started it.

## Purpose
2026-12-22 local macOS run of e36db35e3: TestUpgradeWorkUnbornMemoryCheckout/relative-gitdir passed its checks, then failed in cleanup: 'unlinkat .../001/.git: directory not empty'. 30 repeats after it passed; the batch did not touch huginn/board

## Principle
Find what still writes in .git, then stop it for every test repository through one helper. No retry of the cleanup, no sleep.

## Details
Suspect, not proven: git's detached automatic maintenance after commit or worktree add (gc.auto, maintenance.auto, maintenance.autoDetach). Look at the git helper in huginn/board tests and at the other packages' own git helpers.

## Depends on

## Acceptance
- [ ] The writer is named with evidence (GIT_TRACE2 or a forced slow maintenance run) in the note
- [ ] Fail-first test or stress run shows the failure before and not after
- [ ] Every test package that makes git repositories uses the same setting (list in the note)

## Notes
