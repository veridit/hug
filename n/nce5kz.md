---
id: nce5kz
title: "muninn/run tests fail when go test runs inside a PiG agent's shell"
state: todo
type: feature
priority: ""
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-10
updated: 2026-12-10
---

## Goal
Tests that run hug set the harness variables they need instead of inheriting the caller's PI_*, JCODE_* or ANTIGRAVITY_*.

## Purpose
finch 2026-12-10 05:50Z: in a PiG agent's shell 3 tests fail (TestAgyHookDeliversAcknowledgesAndCatchesUp, TestStepOverATasksLife, TestStepChangesAskedIsNoApproval: 'hug task [take ...]: exit 1', 'this hug command runs with PI_SESSION_ID=...'); with PI_* unset the package passes. Agents run the tests, so a test that fails for the caller's environment is a false red.

## Principle
Tests own their environment: each test that runs hug sets the harness variables it needs and clears the rest (t.Setenv). No skip when PI_* is set.

## Details
Found by finch while reviewing jpt1cq on main 808f5257. Check the other packages that run hug as a subprocess for the same leak.

## Depends on

## Acceptance
- [ ] go test ./muninn/run passes with PI_SESSION_ID and PI_* set as in a PiG shell (shown by a test or a CI job that sets them)
- [ ] the same holds for JCODE_* and ANTIGRAVITY_* set, for every package that runs hug as a subprocess

## Notes
