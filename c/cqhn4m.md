---
id: cqhn4m
title: "The TUI's editor and hug task edit share one after-edit guard"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: ["cost","tui"]
rank: "zzzzzzzzzwy"
created: 2026-12-19
updated: 2026-12-19
parent: "ezjqqz"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["otter","crab"]
done_at: "2026-12-25T02:10"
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

- tykdwy
## Acceptance
- [x] Test: TUI e on a task, the editor makes the reader a doing assignee and back: held_by records it, committed (fails before)
- [x] Test: TUI e changing a budget line as a holder is refused and the file restored
- [x] TestFinchX1SameCommit added; mutant N1 fails it
- [x] done when task:tykdwy is done (A reviewer started on a task whose branch is checked out elsewhere gets a detached worktree command)

## Notes

mechanic: otter, checks 1-3 this round. Ruling: move what cli's hug task edit does after the editor closes (editGuard + RecordEditHolders + commit) into one exported function in internal/task (or cli, wherever both can import without a cycle), and call it from tui/actions.go and tui/marks.go too; no new rules. Copy TestFinchX1SameCommit from /Users/jhf/.jcode/scratch/finch-zknz8h/r3/finch_r3_test.go.txt; show N1 fails it in your note. Check 4 (reviewer detached worktree) stays open for a later round. First check there is no existing shared after-edit function (mmxyx6 was a duplicate).


check 1: TestTUIEditRecordsHolderInTheEditsCommit (cli/tui_edit_test.go): hug tui, e, editor makes tester a doing assignee; held_by in the file, task checkout clean, held_by in the last commit. Mutant: drop AfterEdit in cli/hooks.go -> FAIL. SHA ecfad095, CI 50524309148 18/18
check 2: TestTUIEditRefusedForHolderRestoresFile: tester (holder) adds budget via e: file restored byte-equal, checkout clean. Same mutant -> FAIL. ecfad095, CI 18/18
check 3: TestBudgetEditHolderIsInTheEditsCommit (budget_heldby_test.go) = finch's X1. Mutant N1 (RecordEditHolders after the commit in cli edit) -> FAIL (TestBudgetEditHolderIsInTheEditsCommit, 0.91s). ecfad095
otter handover: checks 1-3 done on ecfad095 (branch cqhn4m, ci/cqhn4m), CI 50524309148 18/18 (first run 50523090718 failed TestEveryHUGNameIsKnown: HUG_TEST_EDIT_LOG not in internal/env; fixed in ecfad095, run not rerun). Design: no new rule. cli.afterEdit (budget.go) = Invalidate, read edited file, editGuard (restore original on refusal), RecordEditHolders; hug task edit calls it (cli.go), the TUI gets it as Options.AfterEdit (hooks.go), run in editorMsg for each task the editor opened (editedTask: task+bytes, kept by runEditor/editMarked in actions.go/marks.go) inside the turn before Commit; a refusal replaces the 'editor closed' message. Also: tui tests TestEditRunsAfterEditHookBeforeCommit, TestEditAfterEditRefusalIsShown, TestEditMarkedRunsAfterEditHookForEach (mutant: drop edited: in editMarked -> FAIL; hook call removed -> first two FAIL). Local: go test ./huginn/internal/tui ./huginn/internal/cli ok. CHANGELOG under new '## Unreleased'. Notes for the reviewer: (1) the TUI reads $VISUAL from the process env, not App.Env, so cli/tui_edit_test.go t.Setenv's it; (2) the e2e test needs a 300ms start sleep as tuipalette_test does, and writes a \x00 byte until the edit is done, because the exec'd editor's stdin is the test's pipe and hug waits for a read of it to fail (not a TUI bug, no change to tui behaviour); (3) the new test helper env HUG_TEST_EDIT_LOG is registered in internal/env. Check 4 (reviewer detached worktree) open, not touched. Next: review by finch / crab landing.
crab review ecfad095: AMEND (1) one turn over AfterEdit + Commit in tui editorMsg (now two holds, comment says one); (2) guard's before parsed from the original bytes, not m.all (stale if the file changed since load). Rest approved.
otter round 2 (crab's AMEND ne2xkt): a958161d on cqhn4m + ci/cqhn4m, CI 50529465020 18/18 (headSha checked). (1) tui.go editorMsg: one m.hold() over AfterEdit and Commit; test TestEditRunsAfterEditHookBeforeCommit now has Turn and pins [turn, after, commit, release]; mutant release+re-hold before Commit -> FAIL (calls [turn after release turn commit release]). (2) asOpened (actions.go) parses before from the bytes read when the editor opened, used by runEditor and editMarked; TestEditHookGetsTheTaskAsOnDisk (file made doing on disk after load, before e); mutant 'parse ignored' -> FAIL (hook got todo). Also fixed a defect in my e2e test found by full runs at load 40: it polled git status, which takes the index lock and failed the TUI's commit (7 of 80 runs of TestTUIEdit failed, status 'M ' staged, uncommitted); now --no-optional-locks: 80 of 80 pass (-count=40, 2 tests). Local tui+cli ok. Open: check 4.
crab review a958161d: APPROVE. One hold now covers AfterEdit and Commit (sequence test + re-hold mutant); before parsed from the opened bytes (asOpened, disk-change test + mutant); --no-optional-locks fix in the e2e poll. crab lands after the v2612.0.1 release (CHANGELOG).
crab: on main 675fb4f9 (land CI 50532612379 18/18). Check 4 promoted to its own task.
landed 16ab96e on main 2026-12-19: The TUI's e runs hug task edit's after-edit guard (cqhn4m)
landed f7869dc on main 2026-12-19: Register HUG_TEST_EDIT_LOG in the env table (cqhn4m)
landed 1ebcda8 on main 2026-12-19: TUI edit: one turn over guard and commit; guard judges the file as opened…
shipped in v2612.0.1 (16ab96e)
handed on after v2612.0.1: check 4 open, crab's active work
crab 20:45: still open; closes with tykdwy (per the 12-20 plan), which waits behind the bug run.
crab 2026-12-23: its own code is done; check 4 waits on tykdwy, which nobody has taken yet.
crab 2026-12-24: unchanged. Its own code is done, check 4 waits on tykdwy, which is todo.
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-19T12:50 todo -> doing/active (take)
- 2026-12-19T15:54 handed to crab: otter's session went silent (last seen 2026-12-12 15:13)
- 2026-12-21T18:22 doing/active -> doing/waiting (wait)
- 2026-12-25T02:10 doing/waiting -> done (done); was doing_since: 2026-12-19T12:50; waiting_asked_by: crab; waiting_on: check 4: done when tykdwy is done (detached worktree command for reviewers); waiting_since: 2026-12-21T18:22
