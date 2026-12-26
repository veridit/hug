---
id: as44eb
title: "Screen tests press keys before the board is read"
state: todo
type: bug
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
---

## Goal
No screen test sends a key before the first board is on the screen.

## Purpose
TestTmuxMarkedRequest failed twice on a loaded CI machine (1w1fd4, run 50531338728; run 51867928189, 2026-12-26 00:09Z): Space marked nothing in 12 s. Cause: on a first start hug tui draws the header with an empty board while it reads the tasks; the test waits for the header only, v! opens an empty lint view, and Space has no row to mark. 1w1fd4 was closed without a cause.

## Principle
The screen is right: there is nothing to mark yet. The tests wait until 'reading the board' is gone. All tests that wait for the header alone, not only this one.

## Depends on

## Acceptance
- [ ] With the first read slowed by 3 s the old test fails as in CI and the new one passes
- [ ] Every tmux test that starts on a cold board waits until it is read

## Notes
