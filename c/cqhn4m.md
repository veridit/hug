---
id: cqhn4m
title: "The TUI's editor and hug task edit share one after-edit guard"
state: todo
type: feature
priority: "medium"
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-19
updated: 2026-12-19
parent: "ezjqqz"
---

## Goal
Every editor route, CLI and TUI, runs one after-edit guard that records holders in the same commit

## Purpose
finch's zknz8h round-3 review: tui/actions.go:202-217 and tui/marks.go:409-416 start the editor themselves and call neither editGuard nor RecordEditHolders, so the z64afg budget guard and the held_by rule are open by that route (read, not run). The X1 same-commit test is unpinned (mutant N1 survives).

## Principle
One shared function for 'after an editor closed', used by cli and tui; fail-first tests. No new rules.

## Details
finch files: /Users/jhf/.jcode/scratch/finch-zknz8h/r3/ (finch_r3_test.go.txt has TestFinchX1SameCommit, kills N1). Also seen: a reviewer's worktree command refused because the branch is checked out in the mechanic's worktree; the first message should offer a detached add for reviewers (bz2ae8 follow-up).

## Depends on

## Acceptance
- [ ] Test: TUI e on a task, the editor makes the reader a doing assignee and back: held_by records it, committed (fails before)
- [ ] Test: TUI e changing a budget line as a holder is refused and the file restored
- [ ] TestFinchX1SameCommit added; mutant N1 fails it
- [ ] A reviewer started on a task whose branch is checked out elsewhere gets a detached worktree command

## Notes
