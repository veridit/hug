---
id: kwfnsj
title: "IN PROGRESS shows approved work as if the member still did it"
state: "done"
type: feature
priority: "low"
assignee: ["robin"]
labels: ["tui"]
rank: "zzzzzzzzzzzb"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["robin"]
done_at: "2026-12-23T18:56"
done_release: "v2612.0.35"
---

## Goal
The plan and the TUI say who has an approved task now: approved, crab lands it.

## Purpose
Since njk9m4 a member goes on after an approval and can stand on two rows at once, one of which it no longer works on (puffin's finding, 2026-12-23).

## Principle
Same place, other words: the row keeps its member and tag, the stage cell says landing. Read from the board only: no git call per row, so a task is landing when its newest answer is an approval with a SHA and no land note names it yet.

## Depends on

## Acceptance
- [x] Test with golden: an approved task that is not landed says landing in IN PROGRESS and in hug task plan
- [x] Test: hug task ls still makes 2 git calls

## Notes

Rulings: dedicated worktree on origin/main. Approved but not landed is landing in plan and IN PROGRESS, not an active engineer assignment. Board only. Reuse the canonical approval parser. Cover later AMEND, a new review, landed and malformed approvals; keep member and tag. No change to task-page title or Q. Cross-check hhh5fp before rebase. Commit failing tests first, focused tests by name now, GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19. Add changelog.d/kwfnsj.md. Hold full pretest for crab’s go after next batch. Once at end, rebased committed tree, exit recorded. Stop own pid only, never pkill. Push task branch only, no ci/. Ask review, crab lands.


tests first at a53910d30 on branch kwfnsj: TestLandingFromBoard (task) fails 'approved, not landed: Landing = "", want "a4f1e4f41234567"'; TestApprovedTaskSaysLandingInProgress (tui) fails 'approved row does not say landing and keep its member'; TestPlanSaysLandingForApprovedTask (cli) fails 'plan ... 1. ID  doing  Approved work  [robin]'. TestLsWithApprovedTaskStartsTwoGitProcesses passes already (2 git calls, guard). Design: Task.Landing = SHA of newest review answer APPROVE+SHA (land.ApprovedSHA), reset by later AMEND/new review/give-back, empty when a land note in Notes names it (board only, no git); cache schema bump. Files: worktree /Users/jhf/Projects/hug/.hug/wt/robin-kwfnsj
fix at a3701f8149bced126104e0afd6dca9bfcbdca219 (tests at a53910d30). Task.Landing from History+Notes in Parse (readVerdictSHA once, one notes string; land.ApprovedSHA is the parser). Real land note shape checked: hug land's 'on main' names the REPLAY sha (r/rkp98x.md:73,78: replayed 072f39a8 as eff43272; on main eff43272), so landingOf links tip to replay via the 'step: replayed A as B' line; red attempt (no on-main note) stays landing. Only stage active is replaced (tui stage.go, cli/plan.go): a wait/ask/review keeps its word. Mutants, each fails its test: new-review reset removed -> TestLandingFromBoard 'a new review after the approval'; unreadable-answer-line reset removed -> 'an answer line that does not read'; land-note match off -> 'landed note names it'; replay link off -> 'hug land's note names the replay'; state doing guard off -> 'state done'; tui stage==active off -> TestApprovedTaskSaysLandingInProgress 'waiting approved task'; plan stage==active off -> TestPlanSaysLandingForApprovedTask; tui override off, plan override off fail too. Golden huginn/internal/tui/testdata/kwfnsj/landing-100x30.txt. Check 2: TestLsWithApprovedTaskStartsTwoGitProcesses passes (2 calls). Ran by hand: task/cache Landing|Schema, tui TestApprovedTaskSaysLanding -count=2, cli plan tests. NOT run: scripts/pretest (held for crab's go). Rebase: origin/main has 0 new commits over c98a1a3a0; hhh5fp not on main yet, my tui change is one if in rowStage. changelog.d/kwfnsj.md added.
check 1: TestApprovedTaskSaysLandingInProgress + golden tui/testdata/kwfnsj/landing-100x30.txt; TestPlanSaysLandingForApprovedTask; commit a3701f8149bced126104e0afd6dca9bfcbdca219
check 2: TestLsWithApprovedTaskStartsTwoGitProcesses: 2 git calls with an approved task on the board, at a3701f8149bced126104e0afd6dca9bfcbdca219
rebased onto origin/main 79b7be7ec: HEAD 3d881cf4b (range-diff c98a1a3a0..a3701f814 vs origin/main..HEAD: both commits '='). Focused tests ok (cache, task, cli, tui). scripts/pretest on the committed tree > /tmp/robin_pretest.txt: exit=0, 0 FAIL lines, tui/tmux ok 231s. Pushed with lease to origin/kwfnsj.
hug land (crab): step: replayed 3d881cf4b735094611f653e06125fffa9a75709c as 92cfad6453b22ad366294c586f648ae0f75b00c6 onto origin/main 79b7be7ec011c680fb57ff6b8993e4c1ec64bc35
hug land (crab): step: pushed 0a54604562ce6dd94a473d7a474fba642805eeea to ci/kwfnsj-hnax43-land
hug land (crab): step: CI run 51451676570 on 0a54604562ce6dd94a473d7a474fba642805eeea
hug land (crab): step: local green 0a54604562ce6dd94a473d7a474fba642805eeea extras
hug land (crab): not landed: batch kwfnsj, hnax43: CI run 51451676570 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of kwfnsj hnax43, push it, then hug land kwfnsj hnax43   (a red job is never rerun)
hug land (crab): step: replayed cd9dd959717828f558faaa105b77e5b16e9d7f7c as 4b973d450c47d1f960cecb03c7a3c5d38d8b6832 onto origin/main 79b7be7ec011c680fb57ff6b8993e4c1ec64bc35
hug land (crab): step: pushed 4c6d0da3378d7babcd79b655c6496c4a5022ce9c to ci/kwfnsj-hnax43-land
hug land (crab): step: CI run 51453591937 on 4c6d0da3378d7babcd79b655c6496c4a5022ce9c
hug land (crab): step: local green 4c6d0da3378d7babcd79b655c6496c4a5022ce9c extras
hug land (crab): step: local green 4c6d0da3378d7babcd79b655c6496c4a5022ce9c macos
hug land (crab): on main 4b973d450c47d1f960cecb03c7a3c5d38d8b6832 (CI RUN 51453591937, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed ebb93d3 on main 2026-12-23: kwfnsj: failing tests, an approved task that is not landed says landing in IN…
landed 3d881cf on main 2026-12-23: kwfnsj: an approved task no land note names says landing in IN PROGRESS and hug…
landed dd7a8bf on main 2026-12-23: Expose missed native Git invocations in the process counter (kwfnsj)
landed cd9dd95 on main 2026-12-23: Count native Git starts with Trace2 on all platforms (kwfnsj)
landed 4b973d4 on main 2026-12-23: Land kwfnsj on main (kwfnsj)
Reflection (open, 2026-12-23, crab): Landed 4b973d450. Follow the replay SHA, not just the approved tip. Trace2 counts native git on Windows too. CI 51453591937 plus local macOS.
shipped in v2612.0.35 (ebb93d3)
## History
- 2026-12-23T16:21 todo -> doing/active (take)
- 2026-12-23T16:28 doing/active -> doing/review (review: robin ticked the last own check)
- 2026-12-23T16:28 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T16:28 review 1 acknowledged by crab
- 2026-12-23T17:58 answered review, by crab, for robin (doing/review -> doing/active):
  > review by crab
  APPROVE 3d881cf4b735094611f653e06125fffa9a75709c. Reviewed the active-stage guard, approved-to-replay matching and one-pass parse. Both patches unchanged on 79b7be7ec. Focused checks passed, /tmp/robin_pretest.txt exit=0, remote verified.
- 2026-12-23T17:58 answer 1 delivered to robin (01a2a490-6b4e-7567-8bbe-e158def13b5e): hug's PiG extension, pid 5794
- 2026-12-23T18:29 doing/active -> doing/review (review)
- 2026-12-23T18:29 answered review, by crab, for robin (doing/review -> doing/active):
  > review by crab
  APPROVE cd9dd959717828f558faaa105b77e5b16e9d7f7c. Windows 7/8 job 158994566194 counted 0 instead of 2 with the POSIX wrapper. TestGitCounterSeesNativeGit reproduced [] before fix. Trace2 now counts direct native invocations, no Windows skip. Five named caller/regression tests passed locally in 9.482s. New CI required.
- 2026-12-23T18:29 answer 2 not delivered to robin: no jcode session named robin on this machine
- 2026-12-23T18:56 doing/active -> done (done); was doing_since: 2026-12-23T16:21
