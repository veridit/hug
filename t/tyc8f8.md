---
id: tyc8f8
title: "take refuses a task on a finished CI run and names no way out"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzx"
created: 2026-12-26
updated: 2026-12-26
budget: "3.00"
doing_since: "2026-12-26T05:27"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["panda"]
review_since: "2026-12-26T05:38"
review_by: "crab"
---

## Goal
A refused take names a command that ends the wait, and a finished CI run holds nobody

## Purpose
ycsy7f stood ready but could be neither taken nor resumed; sheep had to ask crab

## Principle
The refusal names the command that works. No task is freed on a guess: an unknown run stays a wait

## Details
26 December: ycsy7f was given back while it waited with --ci, which left 'when ci run 51902736534 finished' in Depends on. The run had ended hours before. take: 'blocked ... unknown: CI run N is checked by hug team run, not by a read / fix: hug task show ID'; resume: 'todo/ready -> doing/active is not a move a command makes / fix: hug task take'. A loop. What worked: hug task dep ID --remove 'when ci run N finished'. Look at why hug team run did not end it on a todo task.

## Depends on

## Acceptance
- [x] Test: take of a task held by a condition prints the dep --remove line for that condition as its fix, and the line works
- [x] Test: hug team run ends a CI wait on a todo task when the run has finished, as on a doing one

## Sessions
- 2026-12-26T05:27 session pig:01a2b115-e10b-762f-9d8c-70661dd8449c by panda from pig:hug-base-engineer-2c83667d

## Notes


check 1: take_tyc8f8_test.go TestTakeHeldByAConditionNamesTheDepRemoveLine: take of a task with 'when ci run N finished' exits 3 with 'fix: hug task dep ID --remove 'when ci run N finished'' (red: fix was 'hug task show'), and after running that line take succeeds. store.go unmetFixes, quoted with shq.
check 2: run/ciwake_test.go TestTeamCIHooksEndTheWaitOfAGivenBackTodoTask: after wait --ci 888 and set --state todo, CIWaits finds the task (red: empty; ls --mine skips a given-back task, which has held_by only), another member sees none, CIWake removes the condition and the task stays todo. Mutant without the held_by filter fails it. run/team.go.
panda: built at d43cfc6078d98548ed70f9c3a1013d4c2daeed11 (branch tyc8f8 from 3qpxtb, main merged, pushed). Cause of check 2: CIWaits listed only doing/waiting --mine; a given-back task has no assignee, so nothing ever ended its wait. Now todo tasks are read whole and picked by held_by. Unknown runs stay waits (no guess). Ran run, internal/team, internal/task whole, cli -run Take|Blocked|Wait|Dep|Cond|CI ok. changelog.d/tyc8f8.md. Fix line built with shq, no &&.
## History
- 2026-12-26T05:27 todo -> doing/active (take)
- 2026-12-26T05:38 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-26T05:38 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:38 siblings of held_by at d43cfc6: 74 hits in 16 files, 4 of the files changed here; not changed: huginn/internal/cli/budget.go:106, huginn/internal/task/document.go:257, huginn/internal/task/frontmatter.go:82, huginn/internal/task/reviewwait.go:128, huginn/internal/task/store.go:1217 (+65 more)
- 2026-12-26T05:38 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
