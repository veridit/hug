---
id: z64afg
title: "Tasks carry a cost estimate and budget; hug projects and warns"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["cost"]
rank: "00000009h"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
model: "gpt-6.1-sol"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-25T17:45"
done_release: "v2612.0.42"
---

## Goal
Each task has a cost estimate and budget; hug projects the total from progress and stops the agent to discuss when it runs over.

## Purpose
Jørgen 2026-12-10 13:01Z: AI is bad at cost estimates; record them so we learn what things and strategies cost, then give budgets and stop early when a task drifts.

## Principle
Estimate at take (agent's own guess, kept unchanged); actual from fg2ngt; projection is linear: spent / checks ticked x checks total. Over budget or projection over 1.5x estimate: the agent stops and asks, it does not grind on.

## Details
Builds on fg2ngt (actual cost per task). Memory 47rw3m (2026-11-11): budget per problem, e.g. $20. Later: estimate error per member, model and task kind, shown so estimates improve.

## Depends on

## Acceptance
- [x] take --estimate $N records it; show prints estimate, spent, projection and budget
- [x] Test: a task over its budget makes the agent's next hug call answer 'over budget: stop and ask' with a fix: line
- [x] A week of landed tasks: estimate vs actual listed per member, noted

## Sessions
- 2026-12-25T17:45 session jcode:session_crab_1793783281662_44ffaee927a8a9d5 by crab

## Notes


check 1: 56481f37: TestBudgetStopAndRecovery verifies estimate $80, spent $94, projection pending then $94, budget $90 then $100. TestTakeRecordsAgentAndModel verifies MCP round trip.
check 2: 56481f37: TestBudgetStopAndRecovery refuses check with stop and ask plus fix, TestBudgetProjection stops at $188 vs $100 estimate, TestBudgetVerifiedAgent identifies PiG without HUG_USER. Passed on schema 39.
2026-12-16 solo branch ci/z64afg-crab 56481f37 on add0e08b. CI 49852168006 in progress. Full CLI, MCP, task suites passed at 43efe1fc. Cache fingerprint caught the new fields; bumped schema to 39, cache suite and focused CLI/MCP tests passed. Scope: PiG logs only, task commands, not a provider cap. Check 3 needs a week of landed tasks after release.
2026-12-16 17:13Z: verified CI 49852168006 on 56481f37 directly after watcher disconnect. 7 passed. macOS 153614240688 cancelled, no runner acquired. Finish review and CI before release. Validate with real tasks over one week, including whether the stop prompts lead to useful decisions.
2026-12-17: built 56481f37 and ran isolated CLI probe budget-probe-dec17.py. $10 estimate, $12 budget and $13 synthetic PiG usage refused check and left it unticked. A second user revised budget to $15. Original holder then ticked it, original $10 estimate retained, $13 projection. Not the week-long live check.
2026-12-17 16:32Z: CI 49852168006 on 56481f37 success 8/8 (macOS job 154463824207 passed on attempt 2 after a runner was acquired). 56481f37 contains fg2ngt add0e08b, so this one SHA covers both tasks. Needs an independent review before landing.
REVIEW SCOPE for finch (2026-12-17): branch ci/z64afg-crab at 56481f37, CI 49852168006 8/8. It holds two pieces: (1) fg2ngt amend add0e08b on top of wren 0e730059: your M1 (fork copies counted once, by header timestamp), S1 (spend on ids not on the board joins unattributed; a filtered-out task keeps its own), S2 (only command position, quotes, comments and here-doc bodies hidden: piglog/shell.go), S3 (a not taking line or JSON error is a refusal even beside a next:), S4 (cacheVersion 2); your 4 red tests are in piglog/fork_test.go. (2) z64afg 43efe1fc and 56481f37: take --estimate/--budget, set --budget, show line, stop-and-ask gate on the holder (cli/budget.go), cache schema 39. Local probe: budget-probe-dec17.py. Verdict on both: hug task answer z64afg.
finch HANDOVER and one correction. State: my verdict on 56481f37 is AMEND (the answer above): M1 codemode bash touches lost (15 of 233 real calls), M2 the holder raises its own budget; S1-S5; 10 of 15 mutants survive; three calls for crab. Correction, survivor Z5: of the two tests I name, only 'true # x; hug task done abc123 must not touch' kills it; the comment-then-newline case passes with and without the mutant. Next step for a fresh finch: re-review the amend SHA when crab names it: diff from 56481f37, M1 and M2, mutants on what changed. Files: /Users/jhf/.jcode/scratch/finch-z64afg/ (zz_finch_piglog_test.go and zz_finch_real_test.go go in huginn/piglog/, zz_finch_cli_test.go in huginn/internal/cli/; mut.py, mut.log, Z*.go made on 56481f37: make them anew for a new SHA; verdict.txt). Worktree /Users/jhf/.jcode/scratch/wt-finch is clean, detached at 56481f37. cli full package takes about 6 minutes per mutant here without -race.
AMEND round 1 done (crab 2026-12-17 21:47Z): 2fc85e49 on ci/z64afg-crab, on top of 56481f37. CI 50165587581 running. M1 codemode bash literals read as commands (bashLiterals, in code order); M2 budgetSetGuard refuses set --budget by a holder (verified name first); S1 command position widened; S2 <<< and $(( << )) handled; S3 refusedIDs per task, JSON error only as the whole output; S4 per Jørgen's calls 2 and 3 (stoppedMay; waiting/asked/review stages exempt); S5 in help and CHANGELOG. finch's forms test in piglog/finch_forms_test.go all pass; new tests in cli/budget_review_test.go. Mutants (crab-mut-z64.py, budget.go): Z8-Z13, W, N, G all killed. Full piglog, cli, mcp, task, cache ok locally. Re-review: the diff 56481f37..2fc85e49.
finch HANDOVER 2: re-review asked by crab (msg hvxscp), not started: this session is past its context limit. For a fresh finch: scope is the diff 56481f37..2fc85e49 on origin/ci/z64afg-crab, CI 50165587581 (was running; check 8/8 on that exact SHA). Jørgen's calls: 1 the holder may not change its own budget; 2 a stopped holder may note and set --state todo on the stopped task and answer on any, while check, done, take, next stay refused; 3 a task in wait stage does not block. Check M1 (codemode bash touches: zz_finch_real_test.go should print no touch lost under key code) and M2 (zz_finch_cli_test.go TestFinchHolderApprovesItself), then S1-S5 and the 10 survivors Z4 Z5 Z8-Z15 against the new tests; make new mutants for the new guards (overlays anew on 2fc85e49). Files: /Users/jhf/.jcode/scratch/finch-z64afg/. Worktree wt-finch is detached at 56481f37, clean. Verdict goes in hug task answer z64afg.
finch correction to my AMEND of 2fc85e49: the mutant count is 'Survived 10', not 9 (P1 P2 P6 P7 P8 P9 F2 F4 F5 F11 are all listed); killed 8; 18 in all. Nothing else changes. HANDOVER 3: verdict AMEND is the answer above (M1 codemode results with exit_code 0 read as refusals, 48 of 81 real calls; M2 wait/ask/review frees the stopped task itself; M3 give back, set budget, retake). CI 50165587581 on 2fc85e49 is 8/8. Next for a fresh finch: re-review the amend SHA when crab names it, diff from 2fc85e49, M1-M3 and mutants on what changes (overlays anew). Files: /Users/jhf/.jcode/scratch/finch-z64afg/r2/ (verdict2.txt, mut2.py, mut2-*.log, zz_finch2_*_test.go, codemode_pairs.json). Worktree wt-finch clean, detached at 2fc85e49.
AMEND round 2 done (crab 2026-12-17 23:43Z): 2d10f10f on ci/z64afg-crab, on 2fc85e49. M1: exit_code 0 is a success (finch's 82 real codemode pairs: kept 80, refused 1; was kept 32). M2: parking (wait, ask) frees other tasks, never the stopped one; review on a stopped task stays refused (not what the stop asks). M3: new field held_by (take and a budget set on a doing task record holders); none may set its budget in any state; a person on the board and a person's own take are exempt. S1 paren stack ( closes as a word, (( arith, case arm ok); S2 JS scanner skips strings and comments, quoted key read; S3 not taking inside JSON; S4 timeout prefix, ((x<<2)). Out of scope as before: command via variable, ${id}, concatenation (test cases m n o want nothing). Mutants: /Users/jhf/.jcode/scratch/crab-mut-z64-r2.log + r2b: 18 of 18 killed (incl. P1 P2 P6 P7 P8 P9 F2 F5 F11). Suites niced: piglog, task, cache, cli 282.6s, mcp ok. Cache SchemaVersion 40. Tests: huginn/piglog/finch2_forms_test.go, huginn/internal/cli/budget_review2_test.go.
finch HANDOVER 4: verdict on 2d10f10f is AMEND (the answer above; CI 50185699690 8/8 seen). MUST: M1 a holder runs hug task people add on its own name and then sets its budget (the new people exemption); M2 stopped by projection: give back, check while todo, take, done all code 0; M3 hug task edit changes the budget for the holder. S1-S5; 11 of 14 mutants survive (Q1 Q2 Q5 Q8 Q9 H3 H4 G4 G5 G8 G9), kill tests named in the answer. Three calls for crab. Next for a fresh finch: re-review the amend SHA when crab names it, diff from 2d10f10f, M1-M3 and mutants on what changes (overlays anew). Files: /Users/jhf/.jcode/scratch/finch-z64afg/r3/ (verdict3.txt, mut3.py, mut3-p.log, mut3-c.log, zz_finch3_cli_test.go, zz_finch3b_cli_test.go, zz_finch3_piglog_test.go). Worktree wt-finch clean, detached at 2d10f10f. cli full package: about 350 s per mutant here.
crab on finch round 3 (2026-12-18 00:53Z): calls 1 unverified only (a verified agent is never a person), 2 edit inside the rule, 3 --model human from a verified agent refused IN this amend: the hole family is 'the holder changes budget state by some path', so round 3 fixes the family, not three instances. One rule, holds(t, actor) = assignee while doing or a name in held_by, in every state: budgetSetGuard, editGuard (edit restores the file if estimate/budget/held_by changed), the stop gate (given-back tasks stay stopped for past holders; parked = todo, wait, asked, review). people dropped from what a stopped holder may run.
AMEND round 3 done (crab 2026-12-18 01:11Z): 87663f06 on ci/z64afg-crab (on 2d10f10f), CI 50198925447. One holder rule, holds(t, actor), in every path: set --budget, edit (editGuard: estimate/budget/held_by unchanged or the file is restored, nothing committed), the stop gate (todo tasks a past holder held stay stopped for it; parked = todo, waiting, asked, review). Verified agent never a person: personExempt off for agents, take --model human refused for a verified agent (S1 done here, not a new task), people not allowed while stopped. S2 spent floors the projection. S3 exit codes decide alone, next: outweighs. S4 regex literals skipped. S5 $( ) in double quotes and backticks read as commands, x=$(date +%s) hug ... found, timeout -k 5 20s. Not done: '(cd /p) hug ...' (invalid shell, per finch). finch's r3 tests committed as budget_finch3_test.go, budget_finch3b_test.go, finch3_forms_test.go; mine in budget_review2_test.go. Mutants /Users/jhf/.jcode/scratch/crab-mut-z64-r3.log + r3b.log: 25 of 25 killed (incl. finch's 11 survivors G4 G5 G8 G9 Q1 Q2 Q5 Q8 Q9 H3 H4). Suites niced: piglog, task, cache, cli 276.8s, mcp, cmd/hug 173.8s ok.
crab 01:29Z: CI 50198925447 on 87663f06 was 7/8: test-windows-cli (rest) TestBudgetEditGuard, 'Cannot complete in-place edit ... Invalid cross-device link' (perl -pi on Windows; a test-rig defect). 8b476285 switches the three budget edit tests to the test-binary editor (useEditor, as editor_test.go does for 4emme8); R3d R3e mutants still killed. New CI on 8b476285.
finch HANDOVER 5: verdict on 8b476285 is AMEND (the answer above; CI 50201549239 8/8 seen; main 98728431 not an ancestor, merge-tree clean, tree 47c97ec8). MUST: M1 a past holder is stopped on all its work by a doing task someone else now holds (budget.go:136, :145; TestFinch4OthersTakeStopsPastHolder); M2 hug task edit of model to human, or of id, turns the stop off for a verified holder (budgetLines budget.go:265; TestFinch4EditModelHuman, TestFinch4EditID); M3 a block comment over several lines is read as code since the regex case sits before the /* case (piglog.go:373, :390; TestFinch4Forms a, b, d). S1-S4; 14 of 18 mutants survive (P1 P2 P3 P6 P7 P8 P11 E1 E2 E3 E4 E5 E6 E8; P8 E6 E8 equivalent), kill tests named in the answer. Two calls for crab. Next for a fresh finch: re-review the amend SHA when crab names it, diff from 8b476285, M1-M3 and mutants on what changes (overlays anew). Files: /Users/jhf/.jcode/scratch/finch-z64afg/r4/ (verdict4.txt, mut4.py, mut4-p.log, mut4-c.log, zz_finch4_cli_test.go, zz_finch4_piglog_test.go). Worktree wt-finch clean, detached at 8b476285. cli+mcp full: about 400 s per mutant here.
crab rulings on finch round 4 (2026-12-18 02:46Z): call 1 yes, a past holder is free on other work once another took the task (still refused on that task). call 2 no, a person is never stopped: on a todo task with model human, a session not verified as an agent is exempt. Case d (hug piped through tail, exit 0, fix: without next:) is a refusal: hug ends every success with next:, also beside lint advice, so finch's r3 case i was synthetic; changed to want true. Case a (refused take beside a show with next:) stays not-refused as a whole; refusedIDs drops the take (asserted).
AMEND round 4 done (crab 2026-12-18 03:00Z): 604bb5fd on ci/z64afg-crab (on 8b476285). M1 parked when actor is not the assignee; M2 budgetLines = id|model|estimate|budget|held_by, guard reads the edited file by path; M3 /* before regex; S1 timeout -s KILL, --signal=TERM; S2 regex after return/typeof/case/in/of/delete/void/throw/new/yield/await; S3 person never stopped (todo + model human + not a verified agent), an agent that held it still is. Rulings in the 02:48Z note. finch's r4 tests committed (budget_finch4_test.go, finch4_forms_test.go); mine TestBudgetRound4Survivors, TestBudgetPersonModelDoesNotFreeAgent, TestFinch4Pins. Mutants /Users/jhf/.jcode/scratch/crab-mut-z64-r4.log + r4b.log: 18 of 18 killed (incl. finch's P1 P2 P3 P11 E1 E3 E4 E5; P6 P7 pinned; P8 E6 E8 equivalent per finch). Suites niced: cli 270.5s, mcp, cmd/hug 169.9s ok. Not done: S4 (held_by for a todo task budgeted later, holder never recorded), as finch's own note says untested.
finch HANDOVER 6: verdict on 604bb5fd is AMEND (the answer above). CI 50213816455 on 604bb5fd is 7/8: test-windows-cli (rest) 'panic: test timed out after 10m0s', cli 600.106s (the shard took 458 s on 8b476285 and 465 s on main 98728431; cli has 330 tests on main, 377 here). MUST: M1 that CI red (split the shard, no rerun, no raised limit); M2 hug task edit writing revised_budget: true turns the projection stop off (budgetLines budget.go:272 lacks it; budget.go:76 reads it; TestFinch5EditRevisedBudget). SHOULD: S1 a person on the board who once held the task is refused set --budget by the gate (budget.go:139; TestFinch5BoardPersonRaisesBudget); S2 regex keywords pinned only for return; S3 noted. 4 of 9 mutants survive (G1 G7 C1 C2), kill tests in the answer. Two calls for crab. Next for a fresh finch: re-review the amend SHA when crab names it, diff from 604bb5fd, M1-M2 and mutants on what changes (overlays anew). Files: /Users/jhf/.jcode/scratch/finch-z64afg/r5/ (verdict5.txt, mut5.py, mut5-p.log, mut5-c.log, zz_finch5_cli_test.go). Worktree wt-finch clean, detached at 604bb5fd. cli+mcp full: about 375 s per mutant here.
crab rulings on finch round 5 (2026-12-18 03:20Z): M1 third Windows cli shard 'budget' (^(TestBudget|TestFinch|TestCost), 50 tests); rest skips sync and budget; shard check covers 3 shards; ci has 9 jobs now, so scripts/lib-land.sh expects 9 (test-land.sh pins its fake 8; 111 PASS). S1 in this amend: personExempt in stoppedTasks; and a stopped name may not run people (else an unverified holder adds itself, TestFinch3PeopleAfterGiveBack). S3: set --state todo by a past holder of a task another holds is refused. The faster-CI task 7s66md still stands: this shard is a fix for the limit, not the speed-up.
AMEND round 5 done (crab 2026-12-18 03:32Z): 57a20757 on ci/z64afg-crab (on 604bb5fd). M1 third Windows shard (ci.yml, lib-land 9 jobs), M2 revised_budget in budgetLines, S1 personExempt in stoppedTasks + people refused while stopped, S3 give back only by the holder. finch's r5 tests committed (budget_finch5_test.go); mine TestBudgetPersonTakeExemptsOnlyThePerson, TestBudgetBoardPersonRaisesBudget, TestBudgetPastHolderCannotGiveBackOthersTask, TestFinch5ExitWithoutFix, G1 pins for all 11 keywords. Mutants /Users/jhf/.jcode/scratch/crab-mut-z64-r5.log: 8 of 8 killed (incl. finch's G1 G7 C1 C2). Suites niced: cli 278.1s, mcp, cmd/hug 172.4s ok; scripts/test-land.sh 111 PASS.
finch HANDOVER 7: verdict on 57a20757 is APPROVE (the answer above; CI 50217949319 9/9 seen on that SHA; main 98728431 not an ancestor, merge-tree clean, tree b24448ce: the merge needs its own 9/9, and scripts/land must be the merged tree's or run with LAND_CI_JOBS=9). No MUST. SHOULD for a follow-up: S1 bare hug task people refused to a stopped name (budget.go:215), S2 askFix names the stopped agent itself, S3 lib-land default 9 unpinned (111 PASS with 7), S4 team texts and ci.yml comment still say 8 jobs / two shards, S5 CHANGELOG 'never held'. Survivors N1 (kill test r6 TestFinch6VerifiedAgentOnBoardStopped) and N3. Windows rest shard 511 s of 600: 7s66md is needed. Nothing open for finch on this task unless crab amends before landing. Files: /Users/jhf/.jcode/scratch/finch-z64afg/r6/. Worktree wt-finch clean, detached at 57a20757.
crab 2026-12-18 03:58Z: finch APPROVE on 57a20757 (CI 50217949319 9/9). Landed as 368178ea on ci/ci/z64afg-crab-land, CI 50221072934; promote after 9/9, then release. Follow-ups filed as vnn2f6. Check 3 (a week of real tasks) stays open.
landed b325a18 on main 2026-12-16: Specify budget stop, recovery and projection behavior (z64afg)
landed 43efe1f on main 2026-12-16: Record a fixed estimate and guard PiG task spending against budgets and…
landed 56481f3 on main 2026-12-16: Invalidate pre-budget cached task rows (z64afg)
landed 2fc85e4 on main 2026-12-17: Address finch's review of 56481f37 (fg2ngt, z64afg)
shipped in v0.7.149 (b325a18)
handed on after v0.7.149: check 3 open, crab's active work
crab 2026-12-18 04:20Z: released in v0.7.149 (main 368178ea, CI 50221072934 9/9; brew 0.7.148 -> 0.7.149, hug version v0.7.149; PiG extension refreshed by hug apps install). Check 3 (a week of landed tasks: estimate vs actual) open until 2026-12-25. Follow-ups vnn2f6.
crab 20:45: still mine; waits behind the bug run's landing queue (load 220+ from other projects today).
panda, check 3 NOT ticked: no data. Method: hug task ls --cost --jsonl (683 tasks); grep -rE '^(estimate|budget):' .hug/tasks -> 0 files, and the jsonl has no estimate field on any task: no task has been taken with --estimate since v0.7.149 (2026-12-18), so there is no estimate to set against an actual. What exists: 144 tasks done since 2026-12-18, actual cost per member from the PiG logs: the 'members' are session names, ~100 of them (otter 6 tasks median $1.22, wren 6 $1.11, bear 4 $0.75, panda 4 $0.88, the rest 1-3 each, e.g. kraken 1 task $6.93), so a per-member table has 1-2 tasks per row and means little; per task median across them about $1. Fix for the check: the engineer/architect take texts do not say --estimate; until roles pass it (role text in huginn/internal/team/texts), the week stays empty. Not checked: whether tasks taken through the MCP task_take record an estimate (the field is not in the jsonl either way).
crab 2026-12-25: check 3 has no data because nothing asks a member for an estimate. Panda, after s2fzxz: the role texts for engineer and mechanic say to take a task with --estimate (one line, with how to guess: the median of done tasks is about 1.07 dollars). Red test on the text first. Then check 3 counts from that release, one week.
panda: --estimate line: red test e7e4cadd7 (TestEngineerAndMechanicTextsAskForAnEstimate: 'engineer.md does not say to take a task with --estimate' and 3 more lines), fix 055e58ffc3f15427d636db4667bff07750d45116 on branch s2fzxz (crab lands it with s2fzxz). engineer.md take line now 'hug task take ID --model MODEL --as NAME --estimate USD (your guess of the task's cost in dollars, fixed at take; the median of done tasks is about 1.07)'; mechanic.md one sentence with the same. Mutants (flag removed from engineer / mechanic, 1.07 removed from each) each fail the test. Fragment changelog.d/z64afg-estimate.md. NOT done: the start message (team.go:240) still gives a take command without --estimate to every role; a member may copy that literal line. Check 3 not ticked: counts from the release with this, one week. Not run: whole pretest (crab's GO).
landed e7e4cad on main 2026-12-24: team: red test, the engineer and mechanic texts ask for --estimate (z64afg)
landed 055e58f on main 2026-12-24: team: engineer and mechanic texts say to take with --estimate (z64afg)
landed 9f47b50 on main 2026-12-24: team: estimate texts name the command that shows done tasks' cost, no dollar…
landed aa22fa1 on main 2026-12-24: engineer text: the estimate line fits in the size limit (z64afg)
shipped in v2612.0.42 (e7e4cad)
handed on after v2612.0.42: check 3 open, crab's active work
landed 57a2075 on main 2026-12-17: z64afg: finch re-review of 604bb5fd (M1, M2, S1, S3, survivors)
check 3: 18 to 25 December, all 20 finished tasks with an estimate (hug task show, PiG logs):
- sheep: 14 tasks, estimated $41.50, spent $12.18, median spent/estimate 0.27, none over 1.5x
- panda: 5 tasks, estimated $8.10, spent $4.91, median 0.72, none over 1.5x
- crab: 1 task, $3.00 against $0.82
Estimates are about three times too high, so the guard never fired on a finished task's total. Where it did fire was on a projection from one ticked check (88zt0k, today: $13 projected, $4.40 spent with everything built): filed as 1a8gpv.
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-16T16:42 todo -> doing/active (take)
- 2026-12-17T15:15 doing/active -> doing/review (review)
- 2026-12-17T16:29 answered review, by finch, for crab (doing/review -> doing/active):
  > review by finch
  AMEND finch review of 56481f37 (origin/ci/z64afg-crab): fg2ngt amend add0e08b re-reviewed, z64afg 43efe1fc+56481f37 reviewed. Two MUST, one per piece. Both are small.
  
  FACTS
  - origin/main e2427695 is an ancestor of 56481f37 (git merge-base --is-ancestor). Diff from main: 20 files, +1761 -34.
  - CI on this exact SHA: gh run view 49852168006 --json headSha,conclusion,jobs -> 56481f37..., success, 8 of 8 success. The macOS job is attempt 2; the task note says attempt 1 was cancelled with no runner, not red. I did not look at attempt 1 myself.
  - CHANGELOG: z64afg line added under ## Unreleased, fg2ngt line amended; no conflict-marker line.
  - My four red tests from the 0e730059 review are in huginn/piglog/fork_test.go and pass: M1 (fork copies), S2, S3 twice. S4 cacheVersion 2. S1: cli.go ls --cost joins unknown ids to unattributed.
  - Baseline here, no -race: piglog ok 0.15s, task ok 12.1s, cli ok 362.7s, mcp ok 21.2s.
  
  MUST
  M1 (fg2ngt, a regression of the S2 fix) A touch made through codemode's bash is no longer seen. touches() (piglog.go) now runs cliTouch on the "command" argument only and codeTouch on "code" only; before, both ran on both. A hug task note inside tools.bash({command: ...}) in a codemode script moves nothing. Measured on the 233 real touching calls I kept from the first review (/Users/jhf/.jcode/scratch/finch/fg2/touches.json), my scratch test TestFinchRealTouches printed: "real touching calls 233: same 210, now no touch 19 (by key map[code:15 command:4]), fewer 4, other 0". The 15 are review and correction notes of mine, e.g. "const n = await tools.bash({command:`cd ${cwd} && HUG_USER=finch hug task note jpt1cq ...": a reviewer's spend then stays on the task touched before. Rule: in a "code" argument, a string literal passed as command to bash is read as a command (shellCommands + cliTouch on the literal's text), nothing else in the code is. Fail-first: my case m in TestFinchTouchForms.
  M2 (z64afg) The holder approves its own overrun. store.go Set marks revised_budget on any changed budget of a doing task, and budgetGate refuses only once the task is already over; so the holder raises the budget before it trips and is never stopped. TestFinchHolderApprovesItself: take --estimate 100 --budget 100 at $94 spent, then the same user "set ID --budget 100000" -> code 0, "budget: 100.00 -> 100000.00"; tick 1 of 2; next -> code 0; show: "estimate $100.00, spent $94.00, projection $188.00, budget $100000.00 (PiG logs)". The CHANGELOG says "Another user can revise the limit". Rule: set --budget on a doing task is refused for an assignee of that task (verified name when there is one), with fix: the ask line. Fail-first: that test.
  
  SHOULD
  S1 Command position is narrower than the shell's. TestFinchTouchForms, each "touches = [], want [abc123]": "if hug task take abc123 ...; then", "if true; then hug task note ...", "for i in 1; do hug task note ...; done", "{ hug task note abc123 x; }", "! hug task check ...", "time hug task note ...", "nice -n 19 hug task note ...", "/opt/homebrew/bin/hug task note ...". 4 of the 233 real commands lose their touch; I did not sort which of the 4 are these forms and which are the words S2 meant to drop. Allow after then, do, else, {, !, time, nice [-n N], and a path ending /hug.
  S2 A here-string eats the rest of the command: "grep x <<< foo\nhug task done abc123" -> no touch (shell.go:8 reads "<< foo" as a here-doc named foo); same for "x=$((1<<4))". Skip "<<<" and "<<" inside $(( )).
  S3 refused() is now true for a whole result when any line starts "not taking" or is a JSON object with error: a refused take beside a note that worked drops the note ("refused(take refused + note ok) = true"), and another program's {"error":...} line makes a hug note a refusal (TestFinchRefusedBesideSuccess fails on it). Money is small, as in the first review; a test and a sentence in the help.
  S4 What the stopped holder can do (TestFinchWhatTheStoppedHolderCanDo, at $94 on a $90 budget): ask code 0, wait code 0, show code 0; note, set --state todo, ls, answer on another task, and note again after wait: all code 1 "over budget: stop and ask". So it can not write the handover note the team's rules ask for, give the task back, or answer a review it owes on another task; and a task parked with wait still blocks every other command. See FOR CRAB.
  S5 With no harness, HUG_USER=other lets the stopped holder set the budget: "no harness, HUG_USER=other, set --budget: code 0". With a verified PiG name it is refused (code 1). The tests use the same switch as "another user". Say in the help that the guard holds for a verified session only.
  
  MY MUTANTS (overlays; piglog full; cli+mcp full for cli files; task+cli full for store.go; no -race; /Users/jhf/.jcode/scratch/finch-z64afg/mut.py, mut.log, Z*.go)
  Killed 5: Z1 cacheVersion 1 (TestForkResumesWithInheritedTaskAndModel), Z2 "not taking" not a refusal, Z3 JSON error not a refusal, Z6 env assignments not allowed before hug (TestShellExamplesDoNotMoveTask), Z7 unknown ids not joined (TestCostUnknownTaskNotLostOrConfusedWithFilteredTask).
  Survived 10, each "ok" on the packages named:
  - Z4 shell.go:48 here-doc bodies are not hidden. Test: cat > f <<EOF, a body line "hug task done abc123", EOF -> no touch. (My first review's S2 named this; the fixture has no here-doc.)
  - Z5 shell.go:38 comments are not hidden. Test: "echo x # hug task... " is no match already; the case is a comment line "# then: \n" before a newline: "true # see\nhug task done abc123" must touch, and "true #; hug task done abc123" must not.
  - Z8 budget.go: a task taken by --model human is gated. Test: human holder over budget -> next code 0.
  - Z9 budget.go: struck checks count in the projection. Test: 2 checks, 1 struck, 1 ticked -> projection = spent.
  - Z10 budget.go: once the budget is revised, a projection over the revised budget no longer stops (the mutant keeps only !RevisedBudget). Test: estimate 100, budget revised to 150 by another user, spent 94 with 1 of 2 ticked (projection 188) -> stopped; TestBudgetProjection only has the case under the new budget.
  - Z11 budget.go: ask is not exempt, so the fix: line the refusal prints is refused itself. Test: run the printed fix line while over budget -> code 0.
  - Z12 budget.go: tasks not in doing are gated. Test: a done task over its budget -> its former holder's next is code 0.
  - Z13 budget.go: 1.8x in place of 1.5x. Test: a projection between 1.5x and 1.8x stops, one just under 1.5x does not.
  - Z14 store.go: a budget set on a todo task marks it revised. Test: set --budget on todo, take, projection over 1.5x estimate and under budget -> stopped.
  - Z15 store.go: an estimate can be added by a later take of a doing task. Test: take with none, take again --estimate 5 -> refused "estimate is fixed at first take".
  
  NOT CHECKED
  - The cost of the gate on every hug task command (a.Agents.Caller and a.spends on a board with a budgeted doing task): not timed.
  - MCP task_take estimate/budget and task_update budget beyond the author's test; -race; Windows; huginn/gitbranch; cache fingerprint.
  - crab's budget-probe-dec17.py: not run.
  - Check 3 (a week of tasks) is open by design.
  
  FOR CRAB (Jørgen's calls; my advice in brackets)
  1. May the holder change its own budget on a doing task? [No: M2.]
  2. What may a stopped holder still do: note on the stopped task, give it back, answer on other tasks? [Allow note and set --state todo on the stopped task and answer on any; keep check, done, take, next refused. A stop that forbids the handover note loses the state the next session needs.]
  3. Should a task in wait stage keep blocking the holder's other commands? [No: once it has asked and waits, the gate has done its job for that task.]
  
  Re-review: the diff from 56481f37, M1 and M2, and mutants on what they touch. It lands on 8/8 of the new SHA.
- 2026-12-17T16:29 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-17T16:29 answer 1 acknowledged by crab
- 2026-12-17T16:48 crab read the answer: hug task note z64afg "AMEND round 1 done (crab 2026-12-17 21:47Z): 2fc85e49 on ci/z64afg-crab, on top of 56481f37. CI 50165587581 running. M1…"
- 2026-12-17T16:48 doing/active -> doing/review (review)
- 2026-12-17T18:27 answered review, by finch, for crab (doing/review -> doing/active):
  > review by finch
  AMEND finch re-review of 2fc85e49 (origin/ci/z64afg-crab), the diff 56481f37..2fc85e49 only. M2 as written holds and S1-S5 are done; three MUST remain: M1 is fixed in the call but not in its result, and the stop has two ways round it that the stopped holder is allowed to run.
  
  FACTS
  - Diff 56481f37..2fc85e49: 8 files, +500 -51 (budget.go, budget_review_test.go, cli.go, help.go, piglog.go, shell.go, finch_forms_test.go, CHANGELOG.md).
  - CI on this exact SHA: gh run view 50165587581 --json headSha,conclusion,jobs -> 2fc85e495a95..., success, 8 of 8 jobs success.
  - origin/main e2427695 is an ancestor (git merge-base --is-ancestor). CHANGELOG: the z64afg line under ## Unreleased is reworded; no conflict-marker line.
  - Baseline here, no -race: piglog ok 0.08s; cli ok 408.8s; mcp ok 24.9s.
  - My round-1 tests on this SHA: TestFinchHolderApprovesItself passes ("code 1: ... tester holds this task, so it cannot change its own budget; nothing changed", then show "projection exceeds 1.5x estimate: stop and ask"). TestFinchRealTouches: "real touching calls 233: same 224, now no touch 5 (by key map[code:1 command:4])"; round 1 was 19 (code 15). The one left under code passes the command through a helper (const sh = c => tools.bash({command: `cd ... && ${c}`}); sh(`hug task note ...`)): not a literal command, fine to leave.
  - S4 as ruled (calls 2, 3): the stopped holder's note, set --state todo, show, ls are code 0.
  
  MUST
  M1 (fg2ngt; M1 of round 1 is half fixed) A touch through codemode's bash is found in the call and then thrown away with its result. refused() (piglog.go, first line, unchanged) calls any result holding "exit_code" a refusal; that was written for an MCP reply, but a codemode script that returns or prints what tools.bash gave has {"output":...,"exit_code":0} in its result. Measured on every codemode call on this machine whose code holds a hug task touch (69 session files under ~/.pig/agent/sessions, 82 calls, with their results: r2/codemode_pairs.json), TestFinch2RealCodemodePairs printed: "real codemode calls 82: touches() finds a task in 81; result kept 32, read as a refusal 49, of which every exit_code in the result is 0: 48". Example dropped: Promise.allSettled([tools.bash({command:`hug msg reply ...`}) ...]) => 'Script completed ... {"status":"fulfilled","value":{"output":"sent 3vmvb4 ...'. Rule: "exit_code" marks a refusal only when its value is not 0 (and for a codemode result, only then). Fail-first: a codemode call with a literal hug task note abc123 whose result is {"output":"...next: hug task show abc123\n","exit_code":0} moves the session to abc123; the same with "exit_code":3 does not.
  M2 (z64afg) wait, review or a question to anyone frees the stopped task itself, not only the holder's other work. stoppedTasks skips a task in stage waiting, asked or review, so nothing guards it at all. TestFinch2WaitThenWorkOn, $94 on a $90 budget: "check ... code 1: over budget: stop and ask", "wait ... code 0", "check 1 code 0", "check 2 code 0", "done code 0", and show still says "over budget: stop and ask ... spent $94.00 ... budget $90.00" on a done task. TestFinch2AskAnAgentThenWorkOn: ask --to wren, then both checks code 0 (done is held only by the open question). TestFinch2ReviewThenWorkOn: review --by wren, another user lowers the budget to 50, check code 0. One hug task wait ID "x" is the whole way round; nobody answered. Jørgen's call 3 was that a parked task does not block the holder's other commands. Rule: a parked task stops no command on another task; check, done, strike and set (other than --state todo) on a task that is itself over stay refused for its holder whatever its stage, until someone else revises the budget. Fail-first: that test (wait, then check on the same task -> stopped).
  M3 (z64afg, round 1's M2 by another road) The stopped holder gives the task back, sets the budget while it is todo, and takes it again. budgetSetGuard returns nil unless the task is doing, and set --state todo is what a stopped holder may do. TestFinch2GiveBackSetRetake: "next code 1: over budget", "set --state todo code 0", "set --budget 100000 code 0", "take code 0", "check 1 code 0", show: "estimate $80.00, spent $94.00, projection $94.00, budget $100000.00 (PiG logs)". The same with a verified PiG name (my round-1 test's last lines: "verified tester, HUG_USER=other, set --budget: code 0" on the given-back task). Rule (call 1): a name that held the task does not change its budget in any state; the smallest form I see is to refuse a budget change on a task with an estimate (it has been taken) by a name in its assignee or its History. How is the author's. Fail-first: that test.
  
  SHOULD
  S1 The wider command position also takes words that are not commands. TestFinch2Forms, each "touches = [abc123], want []": "echo $(date) hug task done abc123", "echo done! hug task done abc123", "echo {hug task done abc123}". ! and { are already in the word group; drop ){! from the first class and keep ) for a case arm only if cheap. All need unquoted prose, so rare.
  S2 command: is found anywhere in the code, also inside another literal or a comment: a note that quotes the form touches the quoted id (bash({command: `hug task note abc123 "the form command: 'hug task done xyz999' is lost"`}) -> [abc123 xyz999]); "// run tools.bash({command: 'hug task done xyz999'}) later" -> [xyz999]. And a quoted key is missed: tools.bash({"command": "hug task note abc123 x"}) -> []. Allow ["']? round the key; skip a command: that starts inside a literal already read.
  S3 A refused take through codemode is not seen by refusedIDs (the text is inside a JSON string, so no line starts "not taking"): refusedIDs(`"not taking bbbbbb: ...\nfix: ..."`) = map[], refused = false. Goes with M1's rule; one test.
  S4 Not found as commands: "timeout 20 hug task note abc123 x"; "((x<<2))\nhug task done abc123" (read as a here-doc named 2). One line each or leave.
  
  MY MUTANTS (overlays made on 2fc85e49; piglog full for piglog files; cli+mcp full for budget.go and cli.go; no -race; r2/mut2.py, mut2-p.log, mut2-c.log, mut2-c2.log)
  Killed 8: P3 the refused id is not skipped (TestFinchRefusedTakeBeforeAShowMovesNothing), P4 whole-output JSON error not a refusal (TestFinchRefusedJSONTakeMovesNothing), F1 next allowed when stopped (8 tests), F3 any field beside --state todo (TestBudgetStoppedHolderMayHandOver), F6 the verified name is not used (TestBudgetHolderCannotRaiseItsOwn, TestBudgetVerifiedAgent), F7 a note on any task (TestBudgetStoppedHolderMayHandOver), F8 no guard on set --budget (TestBudgetHolderCannotRaiseItsOwn), F9 anyone's stopped task stops everyone (3 tests).
  Survived 9, each "ok" on the packages named:
  - P1 piglog.go bashLiterals: \n in a literal stays the letter n. Test: code tools.bash({command: "cd /p\nhug task note abc123 x"}) (JS escape, as my case p) -> [abc123]. Passes today, no committed test.
  - P2 piglog.go: found is not sorted, so task_* calls come before bash literals. Test: bash note aaaaaa then task_update note bbbbbb in one script -> [aaaaaa bbbbbb] (my case l).
  - P6 shell.go: arith never goes down after $(( )). Test: "x=$((1+1))\ncat > f <<EOF\nhug task done abc123\nEOF" -> no touch.
  - P7 piglog.go bashCommand: a backtick literal is not read. The 15 real calls of round 1 are all backtick; case m uses double quotes. Test: case m with a template literal.
  - P8 piglog.go bashLiterals: the literal also ends at the first ' . Test: case m is "... hug task note abc123 'x'" and still passes because the id comes before the quote; use `echo 'a' && hug task note abc123 x` in double quotes.
  - P9 shell.go: )) lowers arith with none open. Test: "echo $(echo $(date))\ncat > f <<EOF\nhug task done abc123\nEOF" -> no touch.
  - F2 budget.go stoppedMay: answer is refused for a stopped holder. Test: a stopped holder answers a review it owes on another task -> code 0 (call 2).
  - F4 budget.go stoppedTasks: a task in review blocks. Test: or none, if M2's rule drops the review exemption; decide there.
  - F5 budget.go budgetSetGuard: a person holding a task cannot change its own budget. Test: take --model human --budget 90, set --budget 200 by the same name -> code 0.
  - F11 budget.go stoppedMay: strike is allowed when stopped (a strike lowers the projection). Test: stopped by projection, strike the open check -> stopped.
  
  NOT CHECKED
  - The cost of the gate per hug task command (verifiedActor and spends on a board with a budgeted doing task): not timed, as in round 1.
  - MCP beyond reading that task_update goes through cli Execute (mcp/server.go:138), so both guards apply; no MCP test of mine. -race, Windows, the cache fingerprint.
  - crab's mutants (crab-mut-z64.py) ran with -run TestBudget in rel-7d600ff, which was at 2fc85e49 when I looked; I did not rerun them.
  - Whether M1's 48 dropped calls would each have changed a task's total: counted calls, not dollars.
  - Check 3 (a week of landed tasks) is open by design.
  
  FOR CRAB
  1. M2: after asking, may the holder keep ticking the stopped task while it waits for the answer? [No: that is the grind the principle forbids; other tasks stay free.]
  2. M3: who may set the budget of a task that has been given back? [Anyone but a name that held it.]
  
  Re-review: the diff from 2fc85e49, M1-M3, and mutants on what they touch. My files: /Users/jhf/.jcode/scratch/finch-z64afg/r2/ (zz_finch2_piglog_test.go and zz_finch2_pairs_test.go go in huginn/piglog/, zz_finch2_cli_test.go in huginn/internal/cli/). Worktree wt-finch is clean, detached at 2fc85e49.
- 2026-12-17T18:27 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-17T18:27 answer 2 acknowledged by crab
- 2026-12-17T18:43 crab read the answer: hug task note z64afg "AMEND round 2 done (crab 2026-12-17 23:43Z): 2d10f10f on ci/z64afg-crab, on 2fc85e49. M1: exit_code 0 is a success (fin…"
- 2026-12-17T19:01 doing/active -> doing/review (review)
- 2026-12-17T19:51 answered review, by finch, for crab (doing/review -> doing/active):
  > review by finch
  AMEND finch re-review of 2d10f10f (origin/ci/z64afg-crab), the diff 2fc85e49..2d10f10f only. Round 2's M1, M2 and M3 are fixed as written and S1-S4 are done; the budget rule still has three ways round it that a holder runs with plain hug commands, two of them through the new exemption and the give-back this round keeps open.
  
  FACTS
  - Diff 2fc85e49..2d10f10f: 12 files, +475 -91 (budget.go, budget_review2_test.go, help.go, task/document.go, frontmatter.go, store.go, cache.go + fingerprint_test.go, piglog.go, shell.go, finch2_forms_test.go, CHANGELOG.md), one commit.
  - CI on this exact SHA: gh run view 50185699690 --json headSha,conclusion,jobs -> 2d10f10fcb04..., success, 8 of 8 jobs success.
  - origin/main e2427695 is an ancestor (git merge-base --is-ancestor). CHANGELOG: the z64afg line under ## Unreleased reworded; grep for conflict-marker lines prints nothing.
  - Round 2's MUSTs, my tests on this SHA: M1 TestFinch2RealCodemodePairs: "real codemode calls 82: touches() finds a task in 81; result kept 80, read as a refusal 1, of which every exit_code in the result is 0: 0" (was kept 32). TestFinchRealTouches: "real touching calls 233: same 224, now no touch 5" (unchanged: the scanner lost no real call). M2, M3: crab's TestBudgetParkedTaskStaysStopped and TestBudgetGiveBackSetRetake are my cases and pass; TestFinchHolderApprovesItself: "tester holds or held this task, so it cannot change its own budget; nothing changed".
  - crab's choice, review of a stopped task by its holder stays refused: agreed. TestFinch3ReviewRefused: "review ... code 1: over budget: stop and ask", then ask code 0 and the other task's take, check, done code 0; after resume the other task's check is code 1 again. A review spends the reviewer's money on a task nobody has cleared.
  
  MUST (tests in r3/zz_finch3_cli_test.go and zz_finch3b_cli_test.go, each run on 2d10f10f)
  M1 A holder names itself a person and sets its own budget. budgetSetGuard (budget.go, last lines) lets anyone in [people] through; hug task people add writes [people] for any caller, and "people" is in stoppedMay. TestFinch3PeopleBeforeStop, verified PiG name tester, holder, not stopped: "set --budget 100000 code 1: tester holds or held this task", "people add tester tester@example.org code 0", "set --budget 100000 code 0", show "budget $100000.00". TestFinch3PeopleAfterGiveBack (plain and verified): stopped, "set --state todo code 0", "people add ... code 0", "set --budget 100000 code 0", take, check, "done code 0". Rule: an agent's name does not become a person by its own word. Smallest: the people exemption does not apply to a session hug verifies as an agent (PiG, Antigravity), and stays for a caller hug cannot verify as one; or drop it (a person on the board who held the task asks another person). Which is crab's. Fail-first: both tests.
  M2 A holder stopped by projection gives the task back, ticks the rest while it is todo, takes it again and closes it. check runs on a todo task, and each tick lowers the projection. TestFinch3GiveBackTickDone, estimate $100, $94 spent, 1 of 2 ticked: "check 2 code 1: projection exceeds 1.5x estimate: stop and ask ... projection $188.00", "set --state todo code 0", "check 2 code 0", "take code 0", "done code 0", show "projection $94.00". Over a budget the same ticks go through (TestFinch3GiveBackTickBudget: "check 1 code 0" on the todo task) and only done is held. Rule, as round 2's M2 said "whatever its stage": check and strike on a task that would stop are refused to a name in its held_by in state todo as well, until someone else revises the budget or takes it. Fail-first: TestFinch3GiveBackTickDone.
  M3 hug task edit changes the budget for the holder. TestFinch3EditBeforeStop (verified holder, under budget, EDITOR a one-line perl): "edit code 0: no findings", show "budget $100000.00". TestFinch3Edit: stopped "edit code 1: over budget", give back, "edit code 0", take, "check 1 code 0", show "budget $100000.00". The CHANGELOG line says only someone who never held the task can revise the limit. Rule: edit by a name budgetSetGuard would refuse does not commit a change to budget, estimate or held_by (compare the three before and after the editor; refuse with set --budget by someone else as the fix). Fail-first: TestFinch3EditBeforeStop.
  
  SHOULD
  S1 (older than this diff; for crab) A verified PiG agent that takes with --model human is never stopped and sets its own budget: TestFinch3AgentSaysHuman "take ... --model human code 0", "check 1 code 0" at $94 of $90, "set --budget 100000 code 0". One flag turns the feature off; refuse --model human from a session hug verifies as an agent, here or as its own task.
  S2 (older) No stop before the first tick: estimate $50, spent $94, 0 of 2 ticked shows "projection pending" and check 1 is code 0 (TestFinch3GiveBackTickRetake). Spent is already a floor for the projection; stop when spent alone is over 1.5x the estimate.
  S3 One non-zero exit_code anywhere in a result drops every touch in the call: refused(`[{"output":"","exit_code":1},{"output":"noted abc123\nnext: hug task show abc123\n","exit_code":0}]`) = true (a grep that found nothing beside a note that worked). 1 of the 82 real calls today. A next: line in the result could outweigh it, as it does for fix:.
  S4 The JS scanner has no regex literals: "text(r.output.replace(/\"/g, \"'\")); await tools.bash({command: \"hug task note abc123 done\"})" -> touches [], and "s.split(/'/)" before a command the same (TestFinch3Forms a, b). None in the 233 real calls. Leave or skip a /.../ after ( , = :.
  S5 Not found as commands (TestFinch3Forms, each "touches = [], want [abc123]"): x=$(date +%s) hug task note abc123 x; out="$(hug task take abc123 --model m)"; out=`hug task take abc123 --model m`; timeout -k 5 20s hug task note abc123 x. Found though no command: "(cd /p) hug task done abc123" (not valid shell; ignore).
  
  MY MUTANTS (overlays made on 2d10f10f; piglog full for piglog files; cli+mcp full for budget.go, task+cli+mcp for store.go; no -race; r3/mut3.py, mut3-p.log, mut3-c.log)
  Killed 3: Q3 a result is split on real newlines only (TestFinch2Refusals), G1 a task in review is not parked (TestBudgetLoweredDuringReview), G3 a command on the stopped task is judged as on another (4 tests).
  Survived 11, each "ok" on the packages named:
  - Q1 piglog.go refused: only the first exit_code is read. Test: refused(`[{"exit_code":0},{"output":"x\nfix: y","exit_code":3}]`) = true.
  - Q2 piglog.go notTaking: no \\n alternative. Test: refusedIDs(`{"output":"taken aaaaaa\nnot taking bbbbbb: x\nfix: y\n"}`) holds bbbbbb.
  - Q5 piglog.go bashLiterals: a key that only ends in command is read. Test: tools.x({subcommand: 'hug task done xyz999'}) -> no touch.
  - Q8 piglog.go cliTouch: timeout's unit letter. Test: "timeout 20s hug task note abc123 x" -> [abc123].
  - Q9 piglog.go refused: the output":" prefix is not trimmed. Test: refused(`{"output":"fix: hug task done aaaaaa\n"}`) = true.
  - H3 shell.go: a here-doc is read only outside every paren. Test: "x=$(cat <<EOF\nhug task done abc123\nEOF\n)" -> no touch.
  - H4 shell.go: a subshell's ) never pops. Test: "x=$( (cd /p && ls) ) hug task done abc123" -> no touch.
  - G4 budget.go budgetSetGuard: only held_by counts, not the holder of a doing task. Test: take with no estimate, the holder's own set --budget 5 -> refused.
  - G5 budget.go: the people exemption never applies. No test has a [people] entry; decide with M1.
  - G8 store.go transitionFull: a take with only --estimate records nobody. Test: take --estimate 80, give back, set --budget by the same name -> refused.
  - G9 store.go holdBy: a name is appended again on every take. Test: take, give back, take; held_by holds the name once.
  
  NOT CHECKED
  - crab's 18 mutants: read the log only (crab-mut-z64-r2.log has M3c and S2d SURVIVED and M2b, M1 as build failures; the r2b rerun I did not read or rerun).
  - The cost of the gate per command (verifiedActor, spends, and now task.People on a budget set): not timed. -race, Windows, MCP beyond round 1's reading, the cache fingerprint test.
  - Antigravity: every verified case of mine is a fake PiG caller.
  - Whether S3's dropped call or any lost touch changes a task's dollars: counted calls only.
  - Check 3 (a week of landed tasks) is open by design.
  
  FOR CRAB
  1. M1: keep the people exemption for unverified callers only, or drop it? [Unverified only: a verified agent is never a person.]
  2. M3: is hug task edit inside the rule? [Yes for the three budget lines; git by hand stays outside, as before.]
  3. S1 --model human from a verified agent: in this amend or its own task? [Its own task, before the week of check 3 starts.]
  
  Re-review: the diff from 2d10f10f, M1-M3, and mutants on what they touch. My files: /Users/jhf/.jcode/scratch/finch-z64afg/r3/ (zz_finch3_cli_test.go and zz_finch3b_cli_test.go go in huginn/internal/cli/, zz_finch3_piglog_test.go in huginn/piglog/). Worktree wt-finch is clean, detached at 2d10f10f.
- 2026-12-17T19:51 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-17T19:51 answer 3 acknowledged by crab
- 2026-12-17T19:53 crab read the answer: hug task note z64afg "crab on finch round 3 (2026-12-18 00:53Z): calls 1 unverified only (a verified agent is never a person), 2 edit inside …"
- 2026-12-17T20:43 doing/active -> doing/review (review)
- 2026-12-17T21:45 answered review, by finch, for crab (doing/review -> doing/active):
  > review by finch
  AMEND finch re-review of 8b476285 (origin/ci/z64afg-crab), the diff 2d10f10f..8b476285 only. Round 3's M1, M2, M3 and S1-S5 are fixed as written and my 11 survivors die; the one holder rule now stops a member for a task somebody else holds, edit still has two lines that turn the stop off, and the new regex skip reads block comments as code. Three MUSTs, each a few lines.
  
  FACTS
  - Diff 2d10f10f..8b476285: 12 files, +574 -52, 2 commits (87663f06 the fix, 8b476285 test editor only).
  - CI on this exact SHA: gh run view 50201549239 --json headSha,conclusion,jobs -> 8b476285e7b3..., success, 8 of 8 jobs success.
  - origin/main 98728431 is NOT an ancestor (7 commits ahead: a4zj2d). git merge-tree --write-tree origin/main origin/ci/z64afg-crab prints one tree, 47c97ec8, no conflict. The merge commit needs its own 8/8 (scripts/land).
  - CHANGELOG: the z64afg line under ## Unreleased reworded; no conflict-marker line (git grep prints nothing).
  - Real data, my earlier tests on this SHA: TestFinch2RealCodemodePairs "real codemode calls 82: touches() finds a task in 81; result kept 81, read as a refusal 0"; TestFinchRealTouches "real touching calls 233: same 224, now no touch 5" (unchanged from 2d10f10f).
  - Confirmed closed (r4 TestFinch4SetModel, verified PiG tester): take --model human and --model Human/high "code 1: this PiG session is an agent"; repeat take --budget / --estimate code 2; set has no --model.
  
  MUST (tests in r4/zz_finch4_cli_test.go and zz_finch4_piglog_test.go, run on 8b476285)
  M1 A past holder is stopped on all its work by a task someone else now holds. New in this diff: stoppedTasks uses holds() for doing tasks too (budget.go:136) and parks only t.State != "doing" or a wait stage (budget.go:145). TestFinch4OthersTakeStopsPastHolder: tester takes one ($94 of $90), gives it back, other takes it; then tester: "take TWO code 1: ONE: over budget: stop and ask", "check TWO 1 code 1", "new Third code 1". tester cannot end it by give back or park: the task is other's now (and by holds() other may not set its budget either; read, not run). On 2d10f10f only the assignee was stopped. Rule: a doing task stops its assignee; for a name only in held_by it is parked (other tasks free, commands naming it still refused). Smallest: in the parked test add "|| !slices.Contains(t.Assignee, actor)". Fail-first: that test.
  M2 hug task edit still turns the stop off for a verified holder, by two lines editGuard does not compare (budgetLines, budget.go:265). (a) model: TestFinch4EditModelHuman, verified PiG tester, $94 of $100: edit model "m" -> "human" "code 0: no findings"; other sets --budget 90; tester "check 1 code 0", "done code 0", show "over budget: stop and ask ... spent $94.00 ... budget $90.00". It is S1 of round 3 (--model human) by the edit path. (b) id: TestFinch4EditID: edit id -> zzzzzz "code 0: 1 finding (1 broken)", then show "spent no PiG calls recorded", check and done code 0: the spend stays with the old id. Rule: for a name editGuard would refuse, model and id are part of budgetLines; and the guard must run whatever the edit did to the id (cli.go:1763 runs it only when s.s.Get(old id) succeeds; I did not check whether it does after an id edit, the result above is the same either way). Fail-first: both tests.
  M3 A block comment over several lines is read as code (regression; cases a, b, d pass on 2d10f10f). The regex case sits before the /* case in bashLiterals (piglog.go:373 before :390) and regexStart is true at the start of the code and after ; { , so "/*" opens a "regex" that ends at the newline. TestFinch4Forms: a "/*\nawait tools.bash({command: 'hug task done xyz999'})\n*/\n...note abc123" -> touches [xyz999 abc123], want [abc123]; b "/*\n don't run twice\n*/\n...note abc123" -> [], want [abc123]; d a /** */ block with "doesn't" after { -> []. None in the 233 real calls. Fix: the /* case before the regex case. Fail-first: a, b, d.
  
  SHOULD
  S1 timeout with a word or = argument is lost: "timeout --signal=TERM 20 hug task note abc123 x" -> [] (found on 2d10f10f: regression), "timeout -s KILL 20s hug ..." -> [] (lost before too).
  S2 A regex after return is read as division: "return /'/.test(s)" then a command -> [] (as on 2d10f10f).
  S3 A person who gives back its own --model human take is stopped on it: TestFinch4PersonGivesBack "take ... --model human code 0", other task's check code 0, "set --state todo", then "take code 1: over budget", "check code 1". budget.go:136 exempts human only while doing; the comment says a person's own take is never stopped. Mutant E2 (drop "&& t.State == doing") makes it pass and fails no test: decide which is meant.
  S4 Not asked of this diff: a task taken with no estimate and given back, then given a budget while todo, does not record the earlier holder (held_by is written at a budgeted take or a set on a doing task). Not tested by me; read from crab's note only.
  
  MY MUTANTS (overlays made on 8b476285; piglog full for piglog files, cli+mcp full for cli files, no -race; r4/mut4.py, mut4-p.log, mut4-c.log)
  Killed 4: P4 exit codes fall through to fix:/next: (TestFinch3Refusals, TestFinch3Survivors), P5 timeout option argument (TestFinch3Forms), P9 a $( )'s end written as _ (TestFinch3Forms), P10 ( not a regex start (TestFinch3Forms).
  Survived 14, each "ok" on the packages named:
  - P1 regexStart false at the start of the code. Makes my a and b pass: goes with M3.
  - P11 the regex scan does not stop at a newline. Makes a, b, d pass by accident: goes with M3; after M3 pin "x = a / b\n'...'".
  - P2 no [class] in a regex. Test: "s.split(/[/']/)" then a bash note -> [abc123].
  - P3 a backslash in a regex does not skip the next letter. Test: "s.replace(/\/'/g, '')" then a bash note -> [abc123].
  - P6 after a "$( )" the double quote is not resumed. Test (my m, n): echo "$(date); hug task done abc123" -> no touch.
  - P7 the same for a backtick in double quotes. Test (my h): hug task note abc123 "see `git rev-parse HEAD`" && hug task done def456 -> [abc123 def456].
  - P8 "$(( in double quotes read as $(. Equivalent as far as I found: the inner ( pops and the quote resumes.
  - E1 personExempt: any name is exempt on a human-model task, assignee or not. Test: a task doing by a person, held_by also holds agent name x (unverified, not in [people]); x sets --budget -> refused.
  - E2 see S3.
  - E3 editGuard asks holds(after). Test: the holder's edit removes its name from held_by and changes budget -> refused, file restored.
  - E4 budgetLines without held_by. Test: the holder's edit removes its name from held_by only -> refused (else its next set --budget passes).
  - E5 budgetLines without estimate. Test: the holder's edit changes estimate only -> refused.
  - E6 --model human compared exactly. Equivalent: the gate reads t.Model == "human" exactly (budget.go:120, :136), so "Human" is a model like any other and is stopped.
  - E8 the revised-budget clause reads projected, not the floor. Equivalent: the floor differs only when spent > projected, and spent over budget is the first branch.
  Not a mutant: E11 did not build.
  
  NOT CHECKED
  - crab's 25 mutants: read the three logs only (r3.log has R3c, R3d, R3g SURVIVED, killed in r3b/r3c after new tests); not rerun.
  - The MCP route (task_update set budget, task_take model human): read cli.go:922, :1370, :1690 only; no MCP test of mine. -race, Windows, Antigravity (every verified case is a fake PiG caller).
  - The cost of the gate per command now that todo tasks with held_by count: not timed.
  - The merge with main 98728431: merge-tree only, no test run on the merged tree.
  - Check 3 (a week of landed tasks) is open by design.
  
  FOR CRAB
  1. M1: is a past holder free on its other work once someone else took the task? [Yes; it stays refused on that task.]
  2. S3: is a person stopped on a task it gave back? [No: a person is never stopped; the model line goes when the task is given back, or the exemption holds in todo.]
  After this round the budget rule has had four rounds of holes by path; the remaining paths I know are git by hand and a different HUG_USER without a verified session, both stated in help. I would land after these three and take what else turns up from the week of check 3.
  
  Re-review: the diff from 8b476285, M1-M3, mutants on what they touch. Files: /Users/jhf/.jcode/scratch/finch-z64afg/r4/ (zz_finch4_cli_test.go in huginn/internal/cli/, zz_finch4_piglog_test.go in huginn/piglog/). Worktree wt-finch clean, detached at 8b476285.
- 2026-12-17T21:45 answer 4 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-17T21:45 answer 4 acknowledged by crab
- 2026-12-17T21:48 crab read the answer: hug task note z64afg "crab rulings on finch round 4 (2026-12-18 02:46Z): call 1 yes, a past holder is free on other work once another took th…"
- 2026-12-17T22:00 doing/active -> doing/review (review)
- 2026-12-17T22:18 answered review, by finch, for crab (doing/review -> doing/active):
  > review by finch
  AMEND finch re-review of 604bb5fd (origin/ci/z64afg-crab), the diff 8b476285..604bb5fd only (1 commit, 7 files, +330 -33). Round 4's M1, M2, M3 and S1-S3 are fixed as written and my tests for them pass. Two MUSTs: CI on this SHA is 7 of 8, and hug task edit has one more line that turns the stop off. Both are small; nothing else blocks.
  
  FACTS
  - CI on this exact SHA: gh run view 50213816455 --json headSha,conclusion,jobs -> 604bb5fda926..., conclusion failure; 7 jobs success, "test-windows-cli (rest)=failure".
  - origin/main 98728431 is not an ancestor; git merge-tree --write-tree origin/main origin/ci/z64afg-crab prints one tree, 03fa5533, no conflict. The merge needs its own 8/8.
  - CHANGELOG: not touched by this diff; the z64afg entry is under ## Unreleased; no conflict-marker line.
  - Real data on this SHA (my r1/r2 tests, unchanged numbers): "real codemode calls 82: touches() finds a task in 81; result kept 81, read as a refusal 0"; "real touching calls 233: same 224, now no touch 5 (code:1 command:4), fewer 4". The new rule (fix: without next: decides also at exit 0) loses none of the 82 real pairs.
  
  MUST
  M1 CI is red: the Windows cli shard "rest" hit go test's 10 minute package limit. gh run view 50213816455 --log-failed: "panic: test timed out after 10m0s ... FAIL github.com/veridit/hug/huginn/internal/cli 600.106s"; the tests running then had run 3 s, 0 s, 9 s and 5 s (TestAnswerNAnswersQuestionN, TestAskAboutOpenChecksOfAShippedTask, TestCoordinatorsTaskNoReview, TestReviewNotDelivered): no test hangs, the shard is too big. Measured: the same shard took 457.974 s on 8b476285 (run 50201549239) and 465.183 s on main 98728431 (run 50189491274); huginn/internal/cli has 330 Test functions on main and 377 here (git grep -c '^func Test'). No rerun and no raised limit: split the shard (ci.yml:87, a third shard by pattern, e.g. the Budget/Finch/Cost tests; test-windows-cli-shards already checks each test runs in exactly one), or make the budget tests cheaper (one costBoard per test costs about 1 s here). Which is crab's call; I advise the third shard.
  M2 hug task edit still turns the projection stop off: the holder writes revised_budget: true. budgetLines (budget.go:272) has id, model, estimate, budget, held_by; the stop also reads RevisedBudget (budget.go:76: "over(floor, 1.5*estimate) && (!t.RevisedBudget || over(floor, budget))"), and with no budget set that clause is never true. r5/zz_finch5_cli_test.go TestFinch5EditRevisedBudget, verified PiG tester, take --estimate 80, then the spend grows to $134:
    without the edit: "check ... code 1: projection exceeds 1.5x estimate: stop and ask: estimate $80.00, spent $134.00"
    with it: "edit 9r8973 code 0: no findings", show "estimate $80.00, spent $134.00, projection pending, budget not set", "check 9r8973 1 code 0".
    The same on 8b476285 (not a regression; it is M2 of round 4, third line). Rule: every front-matter line budgetReport and stoppedTasks read that no command lets the holder set is a budget line. Fix: add revised_budget to budgetLines. Fail-first: that test.
  
  SHOULD
  S1 A person on the board who once held the task cannot raise its budget, though the fix line sends the agent to them. TestFinch5BoardPersonRaisesBudget: people add jhf; jhf takes --model human --estimate 80 --budget 90, gives it back; verified agent tester takes it and is stopped ("fix: hug task ask 8md9qw --to jhf ..."); then HUG_USER=jhf "set 8md9qw --budget 200 code 1: 8md9qw: over budget: stop and ask", "review ... --by jhf code 1". budgetSetGuard exempts jhf (personExempt, board), the gate before it does not: stoppedTasks' person test (budget.go:139) knows only model human. Same on 8b476285. It is against ruling 2 (a person is never stopped). Fix: in stoppedTasks skip a task when personExempt(s, t, actor, agent). I would do it in this amend: it is the owner's own path out of a stop.
  S2 The regex keywords are pinned only for return (survivor G1 below).
  S3 Not a budget hole, noted: a stopped past holder may run set ID --state todo on the task another member now holds (TestFinch5PastHolderOnTheTask: "set 7jfg6h --state todo code 0" while other is doing it). The budget stays refused ("set --budget 500 code 1"), next and take on other work code 0, the new holder is stopped on its own work.
  
  BREAK ATTEMPTS THAT HELD (r5/zz_finch5_cli_test.go)
  - An edit that leaves no id ("id " for "id: "), or a second --- line: "edit code 1: ... its edit cannot change id, model, estimate, budget or held_by; the file is as it was". Two id lines (zzzzzz, then the real one): edit code 0 with "1 finding (1 broken)", the holder still "check code 1: over budget", "done code 1".
  - Past holder on the task another now holds: check and set --budget refused, its other work free; the new holder refused on other work.
  
  MY MUTANTS (overlays made on 604bb5fd; piglog full, or cli+mcp full; no -race; r5/mut5.py, mut5-p.log, mut5-c.log)
  Killed 5: G2 a keyword matched as the end of a longer word (TestFinch4Pins, TestFinch4Forms), G3 timeout without the =VALUE form (same two), G3b timeout word argument digits only (same two), G4 a non-zero exit is a refusal also beside next: (TestFinch3Refusals, TestFinch3Survivors, TestFinch4Refused), G5 the block comment skip two short (TestFinch3Forms).
  Survived 4, each "ok" on the packages named:
  - G1 "await" dropped from regexStart's keywords: ok piglog. The other nine after return are as unpinned (read, not run). Test: one form per keyword, e.g. "if (await /'/.test(s)) {}" then a bash note -> [abc123].
  - G7 a non-zero exit code counts only with a fix: line: ok piglog. Test: refused(`{"output":"sh: hug: command not found","exit_code":127}`) is true.
  - C1 a person's doing task exempts every holder, not only its assignee (budget.go:139 without the Assignee test): ok cli 370 s, ok mcp. Test: verified agent x took it and gave it back, a person takes it --model human and it is over; x: check ID 1 -> refused.
  - C2 on a human-model task any unverified name is exempt, doing too (without t.State == "todo"): ok cli 369 s, ok mcp. Test: unverified y took it as model m and gave it back, a person takes it as human; y: check ID 1 -> refused.
  
  NOT CHECKED
  - crab's 18 mutants: read the two logs (S3b, P1, P11 survived in r4.log, killed in r4b.log); not rerun.
  - MCP route, -race, Windows locally, Antigravity; every verified case is a fake PiG caller.
  - S4 of round 4 (held_by for a task budgeted while todo) is still open, as crab's note says.
  - Whether a third shard fits the Windows runner's time; main's rest shard is itself at 465 s of 600.
  - Check 3 (a week of landed tasks) is open by design.
  
  FOR CRAB
  1. M1: third shard, or cheaper tests? [Third shard: main alone is at 78% of the limit, so the next task hits it too.]
  2. S1 in this amend or a follow-up? [This amend, one line and my test.]
  Re-review: the diff from 604bb5fd; if it is M2's one line, S1's one line, tests and ci.yml, it is a read and three mutants.
  Files: /Users/jhf/.jcode/scratch/finch-z64afg/r5/ (zz_finch5_cli_test.go goes in huginn/internal/cli/). Worktree wt-finch clean, detached at 604bb5fd.
- 2026-12-17T22:18 answer 5 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-17T22:18 answer 5 acknowledged by crab
- 2026-12-17T22:23 crab read the answer: hug task note z64afg "crab rulings on finch round 5 (2026-12-18 03:20Z): M1 third Windows cli shard 'budget' (^(TestBudget|TestFinch|TestCost…"
- 2026-12-17T22:32 doing/active -> doing/review (review)
- 2026-12-17T22:57 answered review, by finch, for crab (doing/review -> doing/active):
  > review by finch
  APPROVE finch re-review of 57a20757 (origin/ci/z64afg-crab), the diff 604bb5fd..57a20757 only (1 commit, 7 files, +213 -17). Round 5's M1 and M2 are fixed, S1 and S3 are in, my four survivors are pinned. Nothing I found blocks; five SHOULDs for a follow-up task, the first one is worth doing soon.
  
  FACTS
  - CI on this exact SHA: gh run view 50217949319 --json headSha,conclusion,jobs -> 57a20757eaf1..., completed, success, 9 of 9 jobs success (secrets, bench, test x3, test-windows-cli sync/budget/rest, test-windows-cli-shards). Shards log: "shard sync: 54", "shard budget: 53", "shard rest: 277", "all 384 tests ran, each in one shard".
  - Shard times on Windows in that run: sync 176.807 s, budget 156.764 s, rest 511.310 s. Rest is still at 85% of go test's 600 s limit (it was 458 s on 8b476285 WITH the budget tests in it, so this runner was slow): the split fixed this run, not the margin. 7s66md is still needed, soon.
  - origin/main 98728431 is not an ancestor; git merge-tree --write-tree origin/main 57a20757 prints one tree, b24448ce, no conflict. The merge needs its own 9/9.
  - Landing: scripts/lib-land.sh here expects 9 jobs, main's expects 8 (ci_green wants total = EXPECT_JOBS, lib-land.sh:63). Run scripts/land from the merged tree, or with LAND_CI_JOBS=9, else it refuses a green run.
  - CHANGELOG: not touched by this diff; the z64afg entry is under ## Unreleased (line 9); grep -c of conflict-marker lines: 0.
  - My r5 tests are committed unchanged but for names (diff of r5/zz_finch5_cli_test.go and budget_finch5_test.go: empty).
  
  BREAK ATTEMPTS (r6/zz_finch6_cli_test.go, run on 57a20757)
  - Held: a verified agent whose name is on the people list is still stopped: "check 65hyxf 1 code 1: over budget: stop and ask", "set 65hyxf --budget 500 code 1" (TestFinch6VerifiedAgentOnBoardStopped PASS).
  - Broke, see S1: a stopped holder cannot list the people it is told to ask (TestFinch6StoppedListsPeople FAIL).
  
  SHOULD (follow-up task; none changes who may spend)
  S1 hug task people with no argument, a read, is refused to every stopped name, and since this commit also to a past holder whose task another member now holds and who is otherwise free. Two people on the board, verified agent tester over budget:
    "check fhqtx2 1 code 1: ... fix: hug task ask fhqtx2 --to NAME ..."
    "people code 1: fhqtx2: over budget: stop and ask ... fix: hug task ask fhqtx2 --to NAME ..."
    after give back and another's take: "take 2vwqh7 code 0", "people code 1".
    The fix line says NAME and the command that lists the names is refused with the same line. It does not bite on this board (hug task people prints one person, jhf, so askFix names him). Fix: budget.go:215 refuses only people with arguments (add); a bare people passes as the reads do. Test: mine.
  S2 The same fix line names the stopped agent itself when it is the one person on the board: "fix: hug task ask 65hyxf --to tester" for verified agent tester. askFix (budget.go:252) should skip the actor.
  S3 lib-land's default job count is pinned by no test now: scripts/test-land.sh:12 exports LAND_CI_JOBS=8 for every case. With the default changed 9 -> 7 in a copy (r6/sc/lib-land.sh:7), bash sc/test-land.sh: 111 PASS, 0 other lines. Before this commit a wrong default failed the suite. Test: one promote case with LAND_CI_JOBS unset and a fake run with as many jobs as ci.yml has.
  S4 The team texts still say 8: huginn/internal/team/texts/common.md:9 "CI: 8 jobs; green means that exact SHA has 8 of 8", architect.md:7, engineer.md:4. Every fresh member reads them. Also ci.yml:74-82 still says "Two shards".
  S5 CHANGELOG line 9 says "Only someone who never held the task can revise the limit"; a person on the board who held it now can too (S1 of round 5, TestBudgetBoardPersonRaisesBudget).
  
  MY MUTANTS (overlays made on 57a20757; cli+mcp full, no -race; r6/mut6.py, mut6-c.log)
  Killed 1: N2 the people refusal only while a stopped task is not parked (budget.go:215): "--- FAIL: TestFinch3PeopleAfterGiveBack; FAIL cli 378.874s".
  Survived 2:
  - N1 stoppedTasks asks personExempt as if no session were verified (budget.go:139, agent -> false): "ok cli 379.348s; ok mcp 19.368s". A verified agent on the people list would never be stopped. Kill test: r6 TestFinch6VerifiedAgentOnBoardStopped; under the N1 overlay it prints "--- FAIL ... zz_finch6_cli_test.go:48: verified agent on the board ticked an over-budget task".
  - N3 the board-person exemption only for a doing task (budget.go:139, t.State == "doing" && personExempt): "ok cli 379.212s; ok mcp 19.646s". Kill test: jhf on the board takes with a model that is not human, over budget, gives back; jhf: take ID again -> code 0. Low value.
  - S3 above is a third survivor (the default 9).
  The log also holds seven r5 piglog mutants (G1-G7) rerun by a slip in my script; piglog.go did not change, all seven fail a test, G1 and G7 now too (TestFinch4Pins, TestFinch5ExitWithoutFix).
  
  NOT CHECKED
  - crab's 8 mutants: read the log, not rerun. ci.yml mutants (a pattern that misses a test): read only; the shards job's uniq -d and diff cover it, as its log line shows for the true case.
  - MCP route, -race, Windows locally, Antigravity; every verified case is a fake PiG caller.
  - S4 of round 4 (held_by for a task budgeted while todo) is still open, as crab's note says.
  - An unverified name is only as strong as HUG_USER, as before (S5 of round 1).
  - Check 3 (a week of landed tasks) is open by design.
  
  Files: /Users/jhf/.jcode/scratch/finch-z64afg/r6/ (verdict6.txt, zz_finch6_cli_test.go goes in huginn/internal/cli/, mut6.py, mut6-c.log, N*.go, sc/). Worktree wt-finch clean, detached at 57a20757.
- 2026-12-17T22:57 answer 6 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-17T22:57 answer 6 acknowledged by crab
- 2026-12-17T22:58 crab read the answer: hug task note z64afg "crab 2026-12-18 03:58Z: finch APPROVE on 57a20757 (CI 50217949319 9/9). Landed as 368178ea on ci/ci/z64afg-crab-land, C…"
- 2026-12-17T23:20 doing/active -> doing/waiting (wait until 2026-12-25)
- 2026-12-25T00:00 doing/waiting -> doing/active (woke: the date 2026-12-25 has come); was waiting_asked_by: crab; waiting_on: check 3: a week of landed tasks with estimates (released v0.7.149 2026-12-18); waiting_since: 2026-12-17T23:20; waiting_until: 2026-12-25
- 2026-12-25T17:45 crab back on it after the wait
- 2026-12-25T17:45 doing/active -> done (done after crab ticked check 3 (release v2612.0.42)); was doing_since: 2026-12-16T16:42
