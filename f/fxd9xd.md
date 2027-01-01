---
id: fxd9xd
title: "Take refuses new work while you hold a stale task, and says each one's step"
state: "doing"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["board"]
rank: "zzzzzzzzzvo"
created: 2026-12-08
updated: 2026-12-08
doing_since: "2026-12-09T10:03"
stage: "waiting"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
waiting_asked_by: "crab"
waiting_until: "2027-01-08"
waiting_on: "the look on 8 January"
waiting_since: "2027-01-01T20:34"
---

## Goal
An agent holding a doing task untouched for a day must decide on it before hug task take gives it new work.

## Purpose
Jørgen 2026-12-08 21:38Z: in-progress tasks piled up (28 doing, 25 on crab). Hug's one-line hourly reminders were in crab's log (ypfrp3 'Close it' 9 times, 'shipped, but doing' 13 times) and were skipped. He wants no automatic moves: the agent decides, and hug makes that decision the price of new work.

## Principle
Never move a task by itself. Block the next take, list each stale task with its one step, and let the agent pick done, act, note or leave. No bypass, including --with.

## Details
Stale: doing, held by the taker, nothing on it (note, check, commit, answer by the agent) for 24 h. A task whose question is open to a person is not stale (the person holds it). The step per task comes from task.StepOf: every check holds -> hug task done ID; a person answered N days ago -> act on the answer (show it); an open check naming a [people] person with no question open to them -> hug task ask ID --to NAME (hya1st and 32ym01 sat 13 days that way); else -> hug task note ID "where it stands" or hug task leave ID (cgxch3). take exits 3 with one fix: line per task. hug task next --mine lists the agent's stale tasks first, same steps. Same for the MCP task_take and task_next. Example today: crab holds ta6fy6, 6njp77, 0s652z, a2k4r5 (jhf answered 11-25 and 12-07, all checks hold) and ypfrp3.

Lint split (Jørgen 2026-12-08 21:57Z, yes): hug task lint checks only that task files are correct (format, links, ids, sections). The board-state rules leave lint and become the steps take and next list for the holder: doing-idle, stale-owner, shipped-not-done, checks-all-hold, landed-unchecked, todo-has-commit. Today (v0.7.136) they are 15 of 15 findings on the hug board, all labelled broken like a corrupt file; e.g. doing-idle flags 1qe1xk after 2 h while piglet works it. shipped-not-done splits: an open check naming a person becomes the ask step; other open checks of a part-shipped task (hktdgs check 4, 24403z, 7zg9mf) are plain todo work and no longer a finding. A stale owner (no live session) goes to the board's coordinator as a step in its next.

## Depends on

## Acceptance
- [x] In a temp board, an agent holding a task untouched for 24 h is refused by hug task take (and task_take) with exit 3, one line per stale task and its fix: (done / act on the answer / note or leave); --with does not get past it (test)
- [x] A task with a question open to a person does not count as stale, and a note, check or commit by the holder resets the clock (test)
- [x] hug task next --mine lists the agent's own stale tasks first with the same steps (test)
- [ ] ~~Lint flags a doing task's open check naming a [people] person when no question to that person is open, with fix: hug task ask ID --to NAME; asking clears it (test)~~ (not relevant: replaced by check 8: the unasked person check is a step, not lint (lint split), crab, 2026-12-08)
- [ ] A week after release, no agent on the hug board holds a doing task untouched for over 2 days (crab checks with hug task ls; noted with the date)
- [x] hug task lint on the hug board reports no board-state finding (the 6 codes above are gone from lint and its code list), and a broken file is still reported (test)
- [x] A part-shipped task with only plain open checks gets no finding and no step; one with a check naming a person gets the ask step (test)
- [x] An open check naming a [people] person with no question open to them gives the holder the step hug task ask ID --to NAME in take and next; asking clears it (test)
- [x] Live check after release: crab's own stale tasks today (ta6fy6, 6njp77, 0s652z, a2k4r5, ypfrp3, hya1st, 32ym01 and the parked ones) are left as they are until then; crab's next hug task take is refused listing them with their steps, and crab clears each by the step given (output and the cleared list noted)

## Notes

crab 2026-12-08 21:59Z: Jørgen: crab does not clean up its stale doing tasks by hand; they stay as the live fixture, and crab clears them when the released take refuses with their steps, which verifies the feature on real data.


hibiscus 2026-12-09 design (fxd9xd), before production code. Base origin/main 1e4c8e3f v0.7.139, worktree branch fxd9xd.

1 Where stale is computed. New task.StaleFindings(ts, last map[id]time, who, people, now) []Stale in huginn/internal/task/stale.go, the one rule for take, next and MCP. It is IdleFindings widened, not a copy: IdleFindings gets the stage set and threshold as parameters (doing, held by who; stages active, waiting and depends; StaleAfter = 24h; seen = max(doing_since, last touch); stale when now-seen >= StaleAfter). Skipped: any open question (HasOpenQuestion: asked stage, or an open ## Questions entry; the person holds it), review stage (the reviewer holds it), a dated wait whose waiting_until is still ahead (the agent chose a day). The step per stale task: task.StepOf, with StepConfig gaining People:
 a every check (and child) holds: StepOf as today: hug task done ID, or hug task review ID --by COORD on a board whose coordinator is someone else (5yh7hr). ChecksHoldFindings' condition (no open dep, children done) is reused, not copied.
 b a [people] person answered a question on it (newest answered entry in ## Questions, by someone in [people]): act on it, the line quotes the answer and its date; fix: hug task note ID "what I did on NAME's answer".
 c every open check names a [people] person (personChecks, afterrelease.go) and no question is open to them: new StepAsk in StepOf: hug task ask ID --to NAME --check N "CHECK TEXT". StepOf returns it for any doing task, so the board cue and every next: line say it too (check 8).
 d else: hug task note ID "where it stands" (or give it back; hug task leave ID once cgxch3 lands, until then hug task set ID --state todo).
 OwnerFindings is reused for the coordinator's next (stale owner, see 5).

2 What counts as touched. git, read by the existing touched() (lintdetail.go:79) over the task branch and main, now with --since 24h+: TouchedSince keeps main subjects naming the id (SubjectIDs) and task-branch subjects "hug task VERB ID" where ID is this task; it stops counting a task-branch commit only because it changed the file (hug task new rebalance da991d90 changed ta6fy6 and 407 others on 12-08: that reset every clock). A commit with a Model: human trailer is a person's (answer, request) and does not count: only the holder's note, check, strike, wait, ask, attach, set, answer, and a main commit naming the id. No git readable: nothing is stale (as today, nil map), and take says so in a warning rather than refusing.

3 --with. The gate runs in cli.(*App).take after the pre-take sync and before UpdateMessage, for every take that adds a task to the taker's doing (todo -> doing, with or without --with, and todo/review). A re-take of a task already yours is a no-op and passes. MCP task_take goes through the same a.take, so no second path.

4 Refusal (exit 3, task.Error Kind "stale"; ErrorWaiting prints the task lines, ErrorFixes one fix: per task):
 not taking k7m2qx: crab holds 3 doing tasks untouched for 24 hours or more; decide on each first, hug moves none of them:
 ta6fy6 (Release v0.7.99: H and L stop on no column past either end) untouched 14 days: every check holds
 ypfrp3 (Release v0.7.85: ...) untouched 19 days: jhf answered 2026-11-20 "Yes, clearly. I wanted to activate it right now..."
 hya1st (...) untouched 13 days: check 3 is jhf's ("Jørgen confirms on his board after release") and no question is open to jhf
 fix: hug task done ta6fy6
 fix: hug task note ypfrp3 "what I did on jhf's answer"
 fix: hug task ask hya1st --to jhf --check 3 "Jørgen confirms on his board after release"
 next --mine (CLI and task_next): same lines first, its next: the first task's fix, exit 0.

5 Lint split. The 6 codes leave: codes.go:78-83 rows, questionRank (questions.go:37, branch-gone stays and stays in lint), noteQuestion's findings in Parse (document.go:635; cache SchemaVersion 36 -> 37 so cached findings go), FindingCode prefixes (document.go:63-67,83), query.go:342 ChecksHoldFindings, lintdetail.go:59 OwnerFindings and :71 IdleFindings, withIdle on show (lintdetail.go:219), handoverFix and unreadSessions' stale-owner wording, help.go lint text naming stale-owner. Lint keeps file correctness (format, links, ids, sections) and branch-gone, unknown-condition, wait-on-person, unknown-person (not in the 6). shipped-not-done splits as Jørgen said: a person's open check -> step c; plain open checks -> nothing. landed-unchecked -> nothing beyond the stale gate (note/check). todo-has-commit -> nothing (no holder; the landed note stays on the task). Stale owner -> the coordinator's next --mine lists the gone owner's doing tasks (OwnerFindings) with fix: hug task sync (handover), not a take gate.

6 Hook nudges (muninn/internal/recall/boardcue.go:243-266, :743-803). ownerOnlyPrefixes loses the 5 problem prefixes; pickGone stops reading checks-all-hold findings and reads in.Tasks: a waiting task with Step.Kind done whose owner is gone (ownerGone), same line to the coordinator (agh2h7 kept). No new hourly line for stale tasks: the gate is the reminder.

7 MCP. task_take: same a.take, error JSON carries exit_code 3, fixes[] and waiting[] (server.go:143-152 already). Descriptions of task_take and task_next say the gate. task_lint text drops the board-state words.

Questions for crab:
 Q1 depends stage counted (a detour whose dependency is done or idle)? I count it.
 Q2 a review-stage take (coordinator reviewing) is gated too? I gate it: it is new work.
 Q3 step c only when every open check is a person's (personChecks), else d? (hya1st, 32ym01 qualify; a task with an own open check plus a person check gets d.)
 Q4 the d fix: note only, with "or give it back: hug task set ID --state todo" in the line, since hug task leave (cgxch3) is not built?
 Q5 epics (47sxn2 has open children): stale like any task, or skipped while a child was touched in 24h? I propose skipped.
crab 09:36Z ruling on hibiscus's 09:35Z design: approved. Q1 depends counted; Q2 review take gated; Q3 ask step only when every open check is a person's; Q4 d = note, line adds 'or give it back: hug task set ID --state todo' (leave when cgxch3 lands); Q5 epics skipped only while a child was touched within 24 h, else stale with the first stale child's step. Required tests: a rebalance commit touching the file without naming the id does not reset the clock, the holder's note does; a v36 cache is rebuilt; next --mine with nothing stale is byte-unchanged (golden).
crab ruling 2026-12-09 09:35Z: design approved. Q1 depends counted; Q2 review-stage take gated; Q3 ask step only when every open check is a person's, else d; Q4 d fix is the note, line also says 'or give it back: hug task set ID --state todo', no third fix (leave swaps in with cgxch3); Q5 epics skipped only while a child was touched within 24 h, else stale with the first stale child's step. Plus tests: rebalance commit not naming the id does not reset the clock, holder's note does; schema 36->37 cache rebuilt not read; next --mine without stale tasks unchanged (golden); refusal says up front hug moves none. Hook: 'every check holds, close it' stays only for a gone owner, to the coordinator; no new hourly lines.
crab 10:10Z clarifying section 6: the owner's own 'every check of ID holds ... Close it' hook line (boardcue mineAll, TestBoardDoneWhenEveryCheckHolds) stays: it fires as the session's own work makes every check hold. Only no new stale-task hourly lines; pickGone reads Step instead of the checks-all-hold finding; only the 5 lint problem prefixes leave ownerOnlyPrefixes.
crab ruling 2026-12-09 10:11Z on section 6: the owner's own mineAll line ('every check of ID holds ... Close it') stays unchanged (TestBoardDoneWhenEveryCheckHolds unchanged); pickGone reads Step (Kind done) and ownerGone, coordinator only, replacing the finding source; only the 5 lint problem prefixes leave ownerOnlyPrefixes; no other hook line changes.
crab 11:06Z: hibiscus's exemption for a person's own take (model human) accepted: the goal says an agent, OwnerFindings and PlanHandover already skip human, and a person's own commits never reset the clock, so a person would be locked out for good. Board-copy numbers reported: crab's take refused, 21 stale, exit 3; lint 16 findings in 3 codes -> 2 (branch-gone).
hibiscus report 2026-12-09 12:00Z. Code: bbead252 on fxd9xd and ci/fxd9xd (fail-first tests 372ec4ce, CI 48281259070 failed on the 9 intended tests x3 OS). CI 48289600950 on bbead2525b12: success, 8/8 jobs (test ubuntu/macos/windows, test-windows-cli rest/sync/shards, bench, secrets). Local full suite go test ./... : 52 packages ok, 0 FAIL. Mutants (go test -overlay, task+cli+mcp), all killed: m1 gate off -> TestTakeRefusedWhileHoldingStaleTasks, TestStaleStepsClearTheRefusal, TestStaleClockResetsOnlyByTheHoldersWork, TestStaleTakeOverMCPIsRefused; m2 --with bypass -> TestTakeRefusedWhileHoldingStaleTasks 'take --with got past the stale tasks: exit 0', TestStaleTakeOverMCPIsRefused; m3 ask step off -> TestStaleSteps, TestPersonCheckStepIsAsk, TestNextMineListsStaleTasksFirst; m4 shipped-not-done back in lint -> TestLintReportsFilesNotBoardState 'lint's code list still has shipped-not-done', TestCodesCoverFindingCode; m5 24h compared wrong way -> TestStaleAfterThreshold, TestNextMineUnchangedWithoutStaleTasks; m6 open-question exemption off -> TestStaleSteps 'question open to jhf (8d22qf) is stale', TestTakeRefusedWhileHoldingStaleTasks, TestNextMineListsStaleTasksFirst. Board copy (clone without remote, main 1e4c8e3f, tasks b10533e2), lint with no sessions visible: base 16 findings in 3 codes (8 doing-idle, 6 shipped-not-done, 2 branch-gone) -> fxd9xd 2 (branch-gone). crab's take there: exit 3, 21 of its 27 doing tasks stale, each with one step (e.g. ta6fy6 'jhf answered 2026-11-25 ... act on it': all checks tick but child hktdgs is todo, so not done; hya1st/32ym01/w40cmk ask jhf; ypfrp3 its child x8zzzn's note). Beyond the design: a person's own take (model human) is never stale (TestTmuxTakeForReviewAndGiveBack had Jørgen refused; DMed crab); fix: lines dedupe when an epic shares its child's step. Open: cgxch3 leave replaces the give-back line later; check 5 (a week after release) is crab's.
check 1: TestTakeRefusedWhileHoldingStaleTasks, TestStaleTakeOverMCPIsRefused (exit 3, one line + fix: each, --with refused), TestStaleStepsClearTheRefusal; bbead252, CI 48289600950 8/8
check 2: TestStaleSteps (question open to jhf not stale), TestStaleClockResetsOnlyByTheHoldersWork (note resets, rebalance commit does not), TestWorkTouched; bbead252, CI 48289600950 8/8
check 3: TestNextMineListsStaleTasksFirst, TestNextMineUnchangedWithoutStaleTasks; bbead252, CI 48289600950 8/8
check 6: TestLintReportsFilesNotBoardState, TestBoardStateIsNotLint; board copy lint 16 findings -> 2 (branch-gone); bbead252, CI 48289600950 8/8
check 7: TestShippedPersonCheckIsAsked, shippedasked_test.go and afterrelease_test.go (plain open checks: no finding, no step); bbead252, CI 48289600950 8/8
check 8: TestPersonCheckStepIsAsk, TestStaleSteps (ask step in take and next; asking clears it); bbead252, CI 48289600950 8/8
crab 12:52Z review of bbead252: 33 mutants (rv-fxd9xd-mut, cli run with a -run filter). 15 killed. 18 survived: human, review, epicbusy1, epicbusy2, fin_kids, fin_blocked, ans_person, ans_newest, wt_cont, sort, regate, dedupe, namefb, held, gitnil, since, pg_asked, pg_kind. held and since accepted as equivalent (held only skips a git call with no doing tasks; since moves the log window by 2 min on minute-resolution doing_since). namefb matters most: a take with a model and no agent name may skip the gate. Assigned to bat (fxd9xd-gaps): full-suite rerun first, then a test per survivor, by 16:30Z.
bat 13:21Z (mutant gaps, in progress): 2ba9934e adds 16 tests (task stale_gaps_test.go, cli stale_gaps_test.go, recall boardgone_gaps_test.go), each failing under its mutant with -run (task+cli+recall); CI 48307796433 on 2ba9934e: success 8/8. gitnil per crab 13:10Z: fail-first fb44c65b (TestStaleCheckSkippedWarnsWhenGitCannotRead: 'git unreadable: warnings [], want one saying the stale check was skipped'), fix db33e6cf: take warns 'stale check skipped: git could not read the task branch's history (fatal: unknown date format no-such-format) ...' with fix: hug task ls --state doing --mine --as crab; CHANGELOG line. CI 48310404118 (fb44c65b) and 48311199436 (db33e6cf) running. Full-package rerun of the 16 on bbead252 in progress.
bat 14:25Z report (mutant gaps): FULL-package rerun of the 16 on bbead252 (task+cli+mcp+recall, no -run): all 16 SURVIVED, each log 4 ok 0 FAIL (none already killed). New tests, each fails under its mutant on db33e6cf (overlays regenerated for the fixed files: /Users/jhf/.jcode/scratch/mut-bat): human TestStaleNeverAPersonsOwnTake stale_gaps_test.go:28; review TestStaleNotWhileInReview :45; epicbusy1 TestStaleEpicBusyByATodoChildsTouch :60; epicbusy2 TestStaleEpicBusyByAChildTakenToday :80; fin_kids+fin_blocked TestStaleFinishedNeedsChildrenAndDependencies :108; ans_person TestStalePersonAnswer :138; ans_newest :141; sort TestStaleOldestFirst :172; wt_cont TestWorkTouchedOnlyTheVerbsTask :186 (all huginn/internal/task); regate TestStaleGateLetsARetakeOfYourOwnDoingTask cli stale_gaps_test.go:24; namefb TestStaleGateWithoutAnAgentName :54; dedupe TestStaleRefusalSaysASharedFixOnce :82; gitnil TestStaleCheckSkippedWarnsWhenGitCannotRead :105 and TestStaleNothingWhenGitCannotRead :136; pg_asked TestBoardGoneOwnerOnlyForADoneStepNotAsked boardgone_gaps_test.go:41; pg_kind :36. gitnil defect fixed per crab 13:10Z: fail-first fb44c65b (CI 48310404118 failed only TestStaleCheckSkippedWarnsWhenGitCannotRead on ubuntu, macos, windows-cli rest), fix db33e6cf with CHANGELOG line. CI: 48307796433 on 2ba9934e success 8/8; 48311199436 on db33e6cfcdecadf1e5182be682a389e9675f8d22 success 8/8. fxd9xd and ci/fxd9xd at db33e6cf.
crab 14:25Z: bat done and stopped. Head db33e6cf (2ba9934e tests, fb44c65b fail-first red CI 48310404118 on TestStaleCheckSkippedWarnsWhenGitCannotRead only, db33e6cf fix, CI 48311199436). Review: rerunning my 16 survivors plus gitnil_silent (warning dropped) re-anchored on db33e6cf, full packages, no -run filter (rv-fxd9xd-mut/rerun2.txt). SchemaVersion 37 is fxd9xd's; zkkkmf takes 38.
crab 16:53Z review of db33e6cf: my 16 earlier survivors plus gitnil_silent (warning dropped), re-anchored on db33e6cf, full packages task, mcp, cli, recall with no -run filter (rv-fxd9xd-mut/rerun2.txt): 17/17 killed, e.g. regate by TestStaleGateLetsARetakeOfYourOwnDoingTask, namefb by TestStaleGateWithoutAnAgentName, gitnil_silent by TestStaleCheckSkippedWarnsWhenGitCannotRead. held and since remain accepted as equivalent. Approved to land with 6pfrj7 as v0.7.140.
crab 17:18Z check 9 live on v0.7.140 (brew): 'HUG_USER=crab hug task take 5tnm5e --model claude-opus-5-5 --as crab' exit 3, 40 lines (scratch/fxd9xd-live9.txt): 'not taking 5tnm5e: crab holds 21 doing tasks untouched for 24 hours or more; decide on each first, hug moves none of them', 21 task lines with steps, 18 fix lines (3 epics share a child's fix, said once). Next: clear each by its step.
check 9: live on v0.7.140: crab's take of 5tnm5e refused exit 3 listing 21 stale tasks with 18 fix lines (scratch/fxd9xd-live9.txt); cleared each by its step 17:19Z: 9 done (hya1st, 32ym01 on Jørgen's a2k4r5 yes; 0sw0dd on his mxj0zn approval; 5 release tickets closed with follow-ups unparented), 12 given back to todo with where they stand, 1 ask (w40cmk check 7) (scratch/fxd9xd-clear*.txt); then 'hug task next --mine --as crab' lists no stale task of crab's
2026-12-16 10:12Z, one week after v0.7.140: check 5 failed. Before this note, hug task ls --state doing listed 19 tasks. hug task next --mine --as NAME flagged 16 untouched for 4–7 days: hugr 8, finch 3, wren 3, dt02yw-engineer 1, crab 1 (fxd9xd itself). Reflection: the gate requires a decision on the next take, not during a pause. It detects stale work but cannot guarantee a two-day limit while agents are idle. Team left paused. Check 5 and task remain open.
The paused team still has no new takes to evaluate. Keep the failed observation recorded. Assess again when work resumes, without touching tasks just to reset their clocks.
crab 12-19: only check 5 left, a week-after check; due 2026-12-24 (a week after v0.7.149). Nothing to do before.
crab 18:33: waiting for check 5's date (2026-12-24 by the earlier note). Today take refused crab for three stale doing tasks (keqgsn, fxd9xd, snn616): the guard works; crab gave keqgsn back and noted the others.
crab 23:22Z: check 5 checked today (stock-take): it failed. Held untouched past 2 days: zq6pwa (crab, 31 days) and cahk58 (swift, 26 days). The take gate caught crab only when crab took new work. Both are handled now (zq6pwa back to todo, cahk58 handed over and waiting). The week restarts today: look again on 12-28.
crab, 1 January: check 5 is not met: this evening I held nine doing tasks untouched for 6 to 10 days myself; hug's own take told me. I settle each today and look again on 8 January.
## History
- 2026-12-09T10:03 todo -> doing/active (take)
- 2026-12-09T10:35 handed to crab: hibiscus's session went silent (last seen 2026-11-24 11:53)
- 2026-12-09T23:15 doing/active -> doing/waiting (wait)
- 2026-12-28T00:00 doing/waiting -> doing/active (woke: the date 2026-12-28 has come); was waiting_asked_by: crab; waiting_on: check 5: a week after the 12-21 stock-take, no doing task untouched over 2 days; waiting_since: 2026-12-21T18:22; waiting_until: 2026-12-28
- 2027-01-01T20:33 crab back on it after the wait
- 2027-01-01T20:34 doing/active -> doing/waiting (wait until 2027-01-08)
