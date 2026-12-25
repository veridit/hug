---
id: rz6qtc
title: "Two weak tests of the folded records and the question's blank lines"
state: "doing"
type: chore
priority: ""
assignee: ["sheep"]
labels: ["tui"]
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
budget: "2.00"
doing_since: "2026-12-25T19:03"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["sheep"]
---

## Goal
The page tests of 3jnpdq fail when colour or one of the two folds breaks.

## Purpose
review-hints.py on 3jnpdq, 2026-12-25: TestQuestionPiecesAreOneBlankLineApart runs with NO_COLOR=1, so blank lines in colour codes are covered by one hand-made unit test only; TestSessionsAndReviewsAreFoldedWithACount mixes || and &&, so it passes when only one of the two texts shows. Both true, and the reviewer missed them.

## Principle
Tests only. Each is shown to fail under the mutant it is for.

## Depends on

## Acceptance
- [ ] The page test also runs in colour and fails when trimBlankEnds does not strip colour codes
- [ ] The fold test names the text of its own fold and fails when the other one shows

## Sessions
- 2026-12-25T19:03 session pig:01a2af71-74b9-7765-b592-19a7652d3592 by sheep from pig:hug-base-engineer-975b6a9b

## Notes

crab: base it on origin/main after 3jnpdq is there (landing since 23:01Z). Both hints are in ~/.jcode/scratch/sheep-0kk336/hints/3jnpdq/hints.md. Then hyexyj: first show it on a Windows CI runner (push a branch ci/hyexyj with only the test; one run, at most two).


## History
- 2026-12-25T19:03 todo -> doing/active (take)
