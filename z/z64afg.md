---
id: z64afg
title: "Tasks carry a cost estimate and budget; hug projects and warns"
state: "doing"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "00000009h"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-16T16:42"
stage: "review"
model: "gpt-6.1-sol"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
review_since: "2026-12-17T16:48"
review_by: "finch"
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
- [ ] A week of landed tasks: estimate vs actual listed per member, noted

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
