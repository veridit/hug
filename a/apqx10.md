---
id: apqx10
title: "Progress counts skip struck checks; the task page shows it on ACCEPTANCE"
state: "done"
type: feature
priority: "high"
assignee: ["hydra"]
labels: ["tui"]
rank: "0000000008"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["hydra"]
done_at: "2026-12-24T17:48"
done_release: "v2612.0.21"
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
- [x] Fail-first test: a task with 4 checks, 1 struck, 2 ticked shows ◑ 2/3 on its row, in hug task ls and in MCP task_list
- [x] A struck check counts nowhere: audit list of every Acceptance counter in the review, each fixed or explained
- [x] Task page golden: the ACCEPTANCE heading carries the same progress text and colour as the row; FILES carries ⎘N
- [x] Jørgen sees the row's mark again on the task page heading after release

## Questions
- 2026-12-22T13:39 question 1 by crab to jhf (check 4, place 2026-12-22T13:39 vhn8rt#1):
  Jørgen sees the row's mark again on the task page heading after release
  answered 2026-12-24T17:48 by jhf:
    answered by ticking check 4

## Notes

crab: same image (.hug/tasks/2/2xz3cp/paste-1332.png) shows cv7nwz as '● 4' though check 1 is struck: should be '● 3'.

crab 06:54Z rulings for hydra: branch from origin/main. One helper on the task model (Progress/Countable, built on Acceptance.Settled) used by every counter; list every Acceptance range site in the review note, each fixed or explained. Fail-first test for check 1 first (row, hug task ls, MCP task_list). Task-page headings: ACCEPTANCE carries the row's progress text and colour; FILES carries ⎘N. changelog.d/apqx10.md.


hydra: paused for 354mbd (crab's order). State: branch apqx10 rebased on origin/main b74184cdf (szmfs9), WIP commit pushed to origin/apqx10 (NOT to ci/: earlier ci/apqx10 run was on pre-rebase 9cd8d54b). Fail-first red: 83c0f841 on ci/apqx10-failfirst run 50994921149. Done: Task.Progress (task/document.go), ls/show/MCP 'progress' field, board, budget, ACCEPTANCE/FILES heading cells (detail.go sectionHeadingCell, files.go fileMark). Mutants M1-M6 each failed a named test (see my run: M1 Progress counts struck -> TestProgressSkipsStruckChecks, TestLsProgressSkipsStruckChecks, TestRowProgressSkipsStruckChecks, TestPageHeadingSkipsStruckChecks, TestListProgressSkipsStruckOverMCP, TestBudgetProjectionSkipsStruckChecks; M2 -> TestLsProgress..; M3 -> TestListProgress..OverMCP; M4/M5 -> TestPageHeadingsCarryTheRowCells; M6 FILES colour -> same, after strengthening). Open: after the szmfs9 rebase the progress text is tight ('◑1/2'), so regenerate goldens (HUG_UPDATE_GOLDEN=1 on tui and tui/tmux, review that only ACCEPTANCE/FILES heading lines change), run tui+tmux, scripts/pretest, push to ci/apqx10, CI 18/18, tick checks 1-3, changelog.d/apqx10.md exists. Audit of Acceptance range sites: counters fixed = tui/progress.go checkCount, cli ls (cli.go), board.go Checks, cli/budget.go; the rest are Settled-based (stale, step, guide, store, afterrelease, autoreview, deduce, busy, board Open), index/bounds uses (tui actions/detail/tui.go cursor clamps, moves, promote, peoplelint, timedwait) or text uses (cache/search, store new, pattern); to be listed in the review request.
check 1: Fail-first 83c0f841 (ci/apqx10-failfirst run 50994921149, red; same three failures locally): cli apqx10_test.go:26 'want 2/3 as field 4 of the ls row, got "qy2gy5 todo feature 2/4 ..."'; tui progress_test.go:113 'checkCount = 2/4, want 2/3'; mcp apqx10_test.go task_list lacks 2/3. Green on fede0304 locally (pretest).
check 2: Audit of every Acceptance range/len site (grep 'range .*\.Acceptance|len(.*\.Acceptance)', 79 lines on main): COUNTERS fixed to Task.Progress: tui/progress.go checkCount, cli/cli.go ls cell (reads reply 'progress'), board/board.go Checks, cli/budget.go. Already struck-aware via Settled(): task/afterrelease.go, autoreview.go, busy.go AllSettled/openChecks, deduce.go, step.go, stale.go allSettled, guide.go, store.go done warnings and unchecked list, board.go Open. Not counters: index/bounds or cursor clamps (tui actions.go, render.go confirm, tui.go, detail.go, waitrow.go, palettetree.go, idstops.go, sort.go 'has checks'), moves.go/stale.go/promote.go/peoplelint.go/timedwait.go/personq.go/afterrelease.go range checks for question numbers (a check number is its position, a struck check keeps its number), text uses (cache/search.go, store.go New, pattern.go), states.go/step.go 'no checks yet' emptiness, piginbox/poke.go list rendering. Nothing else sums ticked/total.
check 3: TestPageHeadingsCarryTheRowCells + golden testdata/apqx10/page-100x30.txt ('▸ ACCEPTANCE ◑1/2 · j/k ...', 'FILES ⎘2'): heading cell text equals the row's, opening colour escape equals the row's progress and the row's dim ⎘N; TestPageHeadingSkipsStruckChecks (4 checks, 1 struck, 2 ticked -> 'ACCEPTANCE ◑2/3'). 35 existing goldens regenerated: git diff of testdata shows only ACCEPTANCE/FILES heading lines changed.
hydra: SHA fede0304fe7880af2be321bec0dcd0c7b17d0d5c (apqx10, ci/apqx10), on origin/main b74184cdf. pretest exit 0 (cli 630s, tui 131s, tmux 157s, all ok). CI run 51014272009: 15 success; 'test (macos 1/3)' and 'test (macos 2/3)' cancelled (runner not acquired, same as 354mbd's runs); not rerun by me. Mutants (each fails a named test): M1 Progress counts struck -> TestProgressSkipsStruckChecks, TestLsProgressSkipsStruckChecks, TestRowProgressSkipsStruckChecks, TestPageHeadingSkipsStruckChecks, TestListProgressSkipsStruckOverMCP, TestBudgetProjectionSkipsStruckChecks; M2 ls ignores progress -> TestLsProgressSkipsStruckChecks; M3 no 'progress' in reply -> TestListProgressSkipsStruckOverMCP; M4 no ACCEPTANCE cell -> TestPageHeadingsCarryTheRowCells, TestPageHeadingSkipsStruckChecks; M5 no FILES cell -> TestPageHeadingsCarryTheRowCells; M6 FILES cell other colour -> TestPageHeadingsCarryTheRowCells. Changelog changelog.d/apqx10.md. New MCP/ls reply field 'progress' (string 'done/total', absent without checks). Not done: DEPENDENCIES heading cell (rows show dependsBar only in waiting rows; not systematic, left out); check 4 is Jørgen's. @crab: review fede0304 and rerun the two macOS jobs.
hug land (crab): not landed: CI run 51053820789 on eb337ec862a2: test (macos 3/3) (and test-shards, downstream of them) was cancelled with 'not acquired by Runner' again after 3 reruns: GitHub capacity, not a defect; main unchanged
fix: hug land apqx10   (GitHub capacity: no runner was free after 3 reruns; check gh run list --workflow ci.yml --status queued, land again when the queue is short)
hug land (crab): on main 3d98406f434354f36ffde7eb94a7523656bc1708 (CI RUN 51082722409 18/18)
crab 15:33Z: on main 3d98406f4 (CI 51082722409 18/18). Check 4 is jhf's after the release.
landed a16e9db on main 2026-12-22: apqx10: tests first: struck checks still count in the row, ls and task_list…
landed 1963a6d on main 2026-12-22: apqx10: struck checks count nowhere; the page headings carry the row cells
landed 46bd888 on main 2026-12-22: apqx10: the FILES cell's colour is the row's
landed 2fae2a6 on main 2026-12-22: apqx10: WIP after rebase onto szmfs9 (tests adjusted to the tight cell; goldens…
landed fede030 on main 2026-12-22: apqx10: goldens and tests on szmfs9's tight cells (◑2/3, ⎘2)
landed 3d98406 on main 2026-12-22: Land apqx10 on main (apqx10)
shipped in v2612.0.21 (a16e9db)
## History
- 2026-12-22T02:54 todo -> doing/active (take with 5w34j6)
- 2026-12-22T05:02 doing/active -> doing/review (review: hydra ticked the last own check)
- 2026-12-22T05:02 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T05:02 review 1 acknowledged by crab
- 2026-12-22T05:03 answered review, by crab, for hydra (doing/review -> doing/active):
  > review by crab
  APPROVE fede0304fe7880af2be321bec0dcd0c7b17d0d5c: one Task.Progress used by every counter, audit complete, ACCEPTANCE/FILES headings carry the row's cells in the row's colour. Golden churn outside apqx10/ is only those two heading lines (checked). Fail-first red 50994921149; mutants named. I reran the two runner-less macOS jobs; landing after z93kec and 5w34j6.
- 2026-12-22T05:03 answer 1 delivered to hydra (01a29c68-4f6c-7403-968d-c4c54c9c15ec): hug's PiG extension, pid 8581
- 2026-12-22T12:50 doing/active -> doing/waiting (wait)
- 2026-12-22T13:39 doing/waiting -> doing/asked (ask); was waiting_asked_by: crab; waiting_on: release v2612.0.21 (on main; then Jørgen's check); waiting_since: 2026-12-22T12:50
- 2026-12-24T17:48 answered asked (check 4), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen sees the row's mark again on the task page heading after release
  answered by ticking check 4
- 2026-12-24T17:48 doing/active -> done (done after jhf ticked check 4 (release v2612.0.21)); was doing_since: 2026-12-22T02:54; doing_with: 5w34j6
- 2026-12-24T17:48 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T17:48 answer 2 acknowledged by crab
