---
id: kwfnsj
title: "IN PROGRESS shows approved work as if the member still did it"
state: "doing"
type: feature
priority: "low"
assignee: ["robin"]
labels: ["tui"]
rank: "zzzzzzzzzzzl"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
doing_since: "2026-12-23T16:21"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["robin"]
---

## Goal
The plan and the TUI say who has an approved task now: approved, crab lands it.

## Purpose
Since njk9m4 a member goes on after an approval and can stand on two rows at once, one of which it no longer works on (puffin's finding, 2026-12-23).

## Principle
Same place, other words: the row keeps its member and tag, the stage cell says landing. Read from the board only: no git call per row, so a task is landing when its newest answer is an approval with a SHA and no land note names it yet.

## Depends on

## Acceptance
- [ ] Test with golden: an approved task that is not landed says landing in IN PROGRESS and in hug task plan
- [ ] Test: hug task ls still makes 2 git calls

## Notes

Rulings: dedicated worktree on origin/main. Approved but not landed is landing in plan and IN PROGRESS, not an active engineer assignment. Board only. Reuse the canonical approval parser. Cover later AMEND, a new review, landed and malformed approvals; keep member and tag. No change to task-page title or Q. Cross-check hhh5fp before rebase. Commit failing tests first, focused tests by name now, GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19. Add changelog.d/kwfnsj.md. Hold full pretest for crab’s go after next batch. Once at end, rebased committed tree, exit recorded. Stop own pid only, never pkill. Push task branch only, no ci/. Ask review, crab lands.


tests first at a53910d30 on branch kwfnsj: TestLandingFromBoard (task) fails 'approved, not landed: Landing = "", want "a4f1e4f41234567"'; TestApprovedTaskSaysLandingInProgress (tui) fails 'approved row does not say landing and keep its member'; TestPlanSaysLandingForApprovedTask (cli) fails 'plan ... 1. ID  doing  Approved work  [robin]'. TestLsWithApprovedTaskStartsTwoGitProcesses passes already (2 git calls, guard). Design: Task.Landing = SHA of newest review answer APPROVE+SHA (land.ApprovedSHA), reset by later AMEND/new review/give-back, empty when a land note in Notes names it (board only, no git); cache schema bump. Files: worktree /Users/jhf/Projects/hug/.hug/wt/robin-kwfnsj
## History
- 2026-12-23T16:21 todo -> doing/active (take)
