---
id: apqx10
title: "Progress counts skip struck checks; the task page shows it on ACCEPTANCE"
state: "doing"
type: feature
priority: "high"
assignee: ["hydra"]
labels: ["plan","tui"]
rank: "0000000008"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
doing_since: "2026-12-22T02:54"
doing_with: "5w34j6"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["hydra"]
---

## Goal
Struck checks count nowhere (◑ 2/3, not 2/4), and the task page shows each row cell on its own section heading.

## Purpose
jhf 2026-12-21 13:12 local on cv7nwz: check 1 is struck, so the row should read 2/3 not 2/4; put the summary right of the ACCEPTANCE heading so you see where the row's mark lands, and do the same for other cells if systematic.

## Principle
One count rule (Acceptance.Settled already exists; add one Countable/Progress helper on the task model) used by every counter: TUI rows, task page, hug task ls/show, MCP. A row cell and its section heading show the same text in the same style. No new rows.

## Details
Bug: huginn/internal/tui/progress.go checkCount counts len(t.Acceptance), struck included. 29 range-over-Acceptance sites on main; audit each. Headings: ACCEPTANCE gets the progress cell ('▸ ACCEPTANCE ◑ 2/3 · j/k or [ ] step …'); FILES gets ⎘N; DEPENDENCIES gets its count if rows show one. cv7nwz is the example (4 checks, 1 struck).

## Depends on

## Acceptance
- [ ] Fail-first test: a task with 4 checks, 1 struck, 2 ticked shows ◑ 2/3 on its row, in hug task ls and in MCP task_list
- [ ] A struck check counts nowhere: audit list of every Acceptance counter in the review, each fixed or explained
- [ ] Task page golden: the ACCEPTANCE heading carries the same progress text and colour as the row; FILES carries ⎘N
- [ ] Jørgen sees the row's mark again on the task page heading after release

## Notes

crab: same image (.hug/tasks/2/2xz3cp/paste-1332.png) shows cv7nwz as '● 4' though check 1 is struck: should be '● 3'.

crab 06:54Z rulings for hydra: branch from origin/main. One helper on the task model (Progress/Countable, built on Acceptance.Settled) used by every counter; list every Acceptance range site in the review note, each fixed or explained. Fail-first test for check 1 first (row, hug task ls, MCP task_list). Task-page headings: ACCEPTANCE carries the row's progress text and colour; FILES carries ⎘N. changelog.d/apqx10.md.


## History
- 2026-12-22T02:54 todo -> doing/active (take with 5w34j6)
