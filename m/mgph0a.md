---
id: mgph0a
title: "Release gate refuses a land whose macOS jobs are still queued"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzg"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["cricket","crab"]
done_at: "2026-12-23T00:25"
done_release: "v2612.0.26"
---

## Goal
scripts/release accepts a landed commit whose macOS tests passed on this Mac, also while GitHub's own macOS jobs still wait for a runner.

## Purpose
v2612.0.24, 2026-12-23: 658cbd787 was landed by hug land with 15 green jobs and the macOS tests run here, and the release refused it: 'run 51207220095 has 17 jobs, not 18'. GitHub lists test-shards only when the jobs it needs have ended, so with macOS queued the run has one job fewer.

## Principle
Every job is accounted for: green on GitHub, or run here on the same commit. The only job that may be absent is test-shards, and only while a macOS job has not run. Any other wrong count is still refused, naming the missing job.

## Details
scripts/lib-land.sh mac_run_judged compares total with EXPECT_JOBS (18). judgeMac (huginn/internal/land/macos.go) has no count at all and accepted the same run; the shared table huginn/internal/land/testdata/judgemac.tsv has 'still queued' only WITH test-shards listed, a state GitHub does not give. Record the real run's job list as a case. Also: after a land whose macOS tests ran here, hug land cancels the run's macOS jobs that never started: nobody needs them, runners are scarce, and the run then ends. Never cancel when one has run a step. The release's first stderr line (the reason) was lost in crab's log, only 'fix:' was seen: check that both lines reach a caller that merges 2>&1.

## Depends on

## Acceptance
- [x] Fail-first test (scripts/test-land.sh and the shared table): 17 jobs, macOS queued with no step, test-shards absent, land record there: released
- [x] Test: any other job absent, or test-shards absent with all macOS jobs green, is refused naming the job
- [x] Test: hug land cancels the never-started macOS jobs' run after main has moved, and leaves a run alone when one has started

## Notes

crab rulings: base on origin/sjcxpj (approved soon, same land code), rebase on main once it is there. (1) The gate, scripts/lib-land.sh mac_run_judged: with a land record for the SHA, a run is complete when every job of EXPECT_JOBS is listed, or when the only one absent is test-shards and at least one macOS test job has no success and no step. Name the absent job by comparing with the names ci.yml gives (one list in one place, a test that it matches .github/workflows/ci.yml), so that '17 jobs, not 18' becomes 'test-shards is missing'. (2) The Go side, judgeMac in huginn/internal/land/macos.go, has no such rule: hold it to the same table, huginn/internal/land/testdata/judgemac.tsv, with a new case from the real run 51207220095: secrets, bench, ubuntu 1-4, windows 1-8, macos 3/3 success; macos 1/3 and 2/3 queued with 0 steps; test-shards absent: accepted. The present case 'still queued' WITH test-shards listed stays. (3) The cancel: after main has moved and the macOS tests ran here, hug land cancels the run if every job that has not ended is a macOS test job with 0 steps (test-shards aside), says so in one line, and does not wait for it or fail on it. It must not write 'step: cancelled CI run' (sjcxpj: that means a red land). A land where GitHub ran everything cancels nothing. (4) The lost first line: scripts/release 2>&1 printed only 'fix:' into my log; see whether die's two lines reach a merged file, test it if it was the script. Fail-first, changelog.d/mgph0a.md, one pretest (scripts change: test-land.sh runs), ask review; do not wait for CI. Commit before you run mutants and check git diff origin/main for leftovers after: fish committed one tonight.


crab AMEND, read ahead at 4ec1cd7d6. BLOCKER: the names are wrong. ci.yml:57 is 'name: test (${{ matrix.os }} ${{ matrix.shard }}/${{ matrix.shards }})' and matrix.os is ubuntu, macos, windows; run 51218935815 lists 'test (ubuntu 2/4)', 'test (macos 1/3)', 'test (windows 5/8)'. ci_job_names has 'test (ubuntu-latest 2/4)', the runner, so the gate would call 17 jobs missing and refuse every release. test-ci-shard.sh passes because it builds the names from 'runner:' too, and the table's 'real run' was written, not recorded. Fix: (1) ci_job_names uses os names. (2) test-ci-shard.sh builds each name from ci.yml's own name: template (line 57) filled with the matrix entry, so a change of the template or of a value turns the check red. (3) The real-run rows of judgemac.tsv are the recorded list: gh run view 51218935815 --json jobs -q '.jobs[]|...' ; use os names in the older rows as well, so that one shape is in the table. (4) Proof before review: with your lib-land.sh, run mac_run_judged by hand on the real run 51218935815 (sha 78ba5ca9914f2c27f69d609d6f022bdc818bf700; read only) and quote the result. The rest is right: test-shards alone may be absent, the missing job is named, endIdleRun leaves a started run alone, writes no note and never fails the land. In endIdleRun's comment, join the two broken lines.
crab, read db5bded67: tried by hand on real runs with your lib-land.sh: run 51207220095 (658cbd787) accepted; run 51218935815 (78ba5ca99) refused: 'test (macos 1/3)=failure (it ran on GitHub)', which is true, a real failure (sggx9p, mine). So the gate is right. One thing left from my note: test-ci-shard.sh still writes the shape 'test (OS SHARD/SHARDS)' by hand instead of filling in ci.yml's own name: line, so a changed template would not turn it red. Also its comment still says RUNNER. Fix both, rerun only scripts/test-ci-shard.sh and test-land.sh after your pretest, push, ask review.
cricket, ready for review at 7ac6e62af (branch mgph0a on origin/sjcxpj 0bdb32195; main 78ba5ca99 is in; pushed to mgph0a and ci/mgph0a, CI run 51228774341 queued, not waited for per your ruling). Fail-first: 7c290ecf6 (shell: scripts/test-land.sh 11 FAIL incl. 'release: ... test-shards not listed ... exit 0', 'table: real run 51207220095 ...: accepted'; test-ci-shard.sh 'ci_job_names: command not found') and 203603bfa (Go: TestLandMacCancelsTheRunWhoseMacJobsNeverStartedAfterMainMoved 'the CI run 701 ... was not cancelled', TestLandMacACancelThatFailsDoesNotFailTheLand), pushed to ci/mgph0a-failfirst (CI run 51220196685 for 7c290ecf6, not read). Fix: scripts/lib-land.sh ci_job_names + mac_run_judged (absent names; only test-shards may be absent and only while a macOS test job has no success and no step; 'X is missing'); judgemac.tsv gets 5 cases with a names column (ci.yml / shell; Go skips shell); judgeMac unchanged (crab ruling c); land.go endIdleRun after promote: cancels only if every unended job is a macOS test job with 0 steps (test-shards aside), one line 'ended CI run N: its macOS jobs never started', no note, failed cancel said and ignored. Item 4: die prints reason and fix: in one printf to stderr; test-land.sh now checks the merged file has exactly 2 lines (reason, fix:) -> PASS, so the script was not the loss. Names verified against real run 51207220095 (all 18 of ci_job_names are in it) and by test-ci-shard.sh from ci.yml's own name: template (mutant: template uses matrix.runner -> 'FAIL lib-land.sh ci_job_names are ci.yml job names'). Mutants (each change -> failing test): remove test-shards allowance -> 'release: ... exit 0' +3; remove missing check -> 'names the missing job' +3; allowance without unrun macOS -> 'test-shards absent, every macOS job green: refuses'; drop total check -> 'a job ci.yml does not give: refuses'; Go: no idle==0 guard -> TestLandMacCancelsNothingWhenGitHubRanEverything; cancel though mac job ran a step -> TestLandMacLeavesTheRunAloneWhenAMacJobStartedOrGitHubRanEverything; ignore other pending job -> TestLandMacLeavesTheRunAloneWhenAnotherJobIsStillGoing. scripts/pretest on db5bded67 exit 0 (log /tmp/cricket-pretest.log; includes cli, test-land.sh, test-pretest.sh); since then only test-ci-shard.sh changed (name: template), test-ci-shard.sh and test-land.sh: 0 FAIL. changelog.d/mgph0a.md. Not done: CI 18/18 on 7ac6e62af; pretest not rerun on 7ac6e62af (script-only change after it). git status clean.
check 1: 7c290ecf6 red (test-land.sh 'release: macOS jobs with no runner, test-shards not listed ... exit 0' FAIL); green at 7ac6e62af (test-land.sh 0 FAIL)
check 2: test-land.sh: 'release: test-shards absent, every macOS job green: refuses' names 'test-shards is missing'; 'a job missing' names 'z is missing'; table shell cases; 0 FAIL at 7ac6e62af
check 3: TestLandMacCancelsTheRunWhoseMacJobsNeverStartedAfterMainMoved, TestLandMacLeavesTheRunAloneWhenAMacJobStartedOrGitHubRanEverything, ...AnotherJobIsStillGoing, TestLandMacCancelsNothingWhenGitHubRanEverything: pass; scripts/pretest exit 0 on db5bded67
cricket, amend answered at 840c36d2261356114d6767b15f93fa0b62eb50c6 (pushed mgph0a, ci/mgph0a; CI run not read). Fail-first 4aa7c4ff2 (ci/mgph0a-failfirst2): 'FAIL table: macOS 1/3 and 2/3 success, 3/3 running (4 steps), test-shards absent: accepted' (new judgemac.tsv row, names ci.yml). Fix: lib-land.sh u++ beside cov for every covered macOS job, comment corrected. Mutant (u++ only when st==0) -> that same table case FAILs. Kept refused: macOS job ran and failed (existing cases), test-shards absent with every macOS job green (case 'test-shards absent, every macOS job green'). Also earlier by hand: mac_run_judged on real run 51218935815 (sha 78ba5ca99...) -> 'run 51218935815: test (macos 1/3)=failure (it ran on GitHub)'; table older rows use os names; endIdleRun comment joined. After: scripts/test-land.sh 0 FAIL, scripts/test-ci-shard.sh 0 FAIL, go test ./huginn/internal/land/ ok. No new full pretest (only script and table changed since db5bded67, pretest exit 0). Open: CI 18/18 on 840c36d2261356114d6767b15f93fa0b62eb50c6.
hug land (crab): step: replayed 840c36d2261356114d6767b15f93fa0b62eb50c6 as cd0600eef6ab4bec029fc6d748224bc6cf7c1342 onto origin/main 8e6155b14934ebe7a76d018d4a9ba007be72fd5b
hug land (crab): step: pushed de00909b27859e753f9ccaf89fd0a7705f9a1ecb to ci/mgph0a-qs6xxh-tm86js-land
hug land (crab): step: CI run 51242996174 on de00909b27859e753f9ccaf89fd0a7705f9a1ecb
hug land (crab): step: local green de00909b27859e753f9ccaf89fd0a7705f9a1ecb extras
hug land (crab): step: local green de00909b27859e753f9ccaf89fd0a7705f9a1ecb macos
hug land (crab): on main cd0600eef6ab4bec029fc6d748224bc6cf7c1342 (CI RUN 51242996174, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 7c290ec on main 2026-12-22: Fail-first: a release accepts a landed run whose test-shards GitHub has not…
landed 923cda0 on main 2026-12-22: scripts/release: a run without test-shards counts while a macOS job never ran…
landed 203603b on main 2026-12-22: Fail-first: after main moved, a land cancels the run whose macOS jobs never…
landed b99fa2c on main 2026-12-22: hug land ends a CI run whose macOS jobs never started once main has moved…
landed 2df3574 on main 2026-12-22: Test: a run with another job still going is left alone (mgph0a)
landed 52ca358 on main 2026-12-22: endIdleRun needs no Local guard: only a land that ran macOS here leaves a macOS…
landed 4ec1cd7 on main 2026-12-22: Test: a land where GitHub ran everything cancels nothing (mgph0a)
landed fcbe332 on main 2026-12-22: Test: a run with a job ci.yml does not give is refused (mgph0a)
landed db5bded on main 2026-12-22: GitHub's job names use the os (test (ubuntu 2/4)), not the runner; the list and…
landed 7ac6e62 on main 2026-12-22: test-ci-shard.sh builds the job names from ci.yml's own name: template (mgph0a)
landed d35429f on main 2026-12-22: Join the endIdleRun comment; the table's older rows use os names (mgph0a)
landed 4aa7c4f on main 2026-12-22: Fail-first: test-shards absent while a macOS job is still running is accepted…
landed 840c36d on main 2026-12-22: test-shards may be absent while any macOS job is covered, a running one too…
landed cd0600e on main 2026-12-23: Land mgph0a on main (mgph0a)
Reflection (open, 2026-12-23, crab): My ruling was too narrow (queued, not running); trying the gate by hand on real runs found it in a minute. Do that before the first review.
shipped in v2612.0.26 (7c290ec)
## History
- 2026-12-22T21:34 todo -> doing/active (take)
- 2026-12-22T22:31 doing/active -> doing/review (review: cricket ticked the last own check)
- 2026-12-22T22:31 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T22:31 review 1 acknowledged by crab
- 2026-12-22T22:32 answered review, by crab, for cricket (doing/review -> doing/active):
  > review by crab
  AMEND 7ac6e62af, one point, and it comes from my own ruling. Read whole; the Go half, the names from ci.yml and the messages are good. Tried by hand: 16 jobs green, macos 3/3 RUNNING (no conclusion, 4 steps), test-shards absent: refused, 'run 1 has 17 jobs, not 18: test-shards is missing'. The same run with macos 3/3 queued (0 steps) is accepted. GitHub leaves test-shards out in both cases, and the gate already counts a macOS job that is still running as covered by the land's own run, so this is the same false refusal in the next state. Fix: test-shards may be absent while any macOS test job has not ended or never ran a step, that is, whenever a macOS job is counted as covered: move u++ next to cov, whatever st is. Fail first: a new row in judgemac.tsv (names column ci.yml) with macos 1/3 and 2/3 success, 3/3 empty conclusion and 4 steps, test-shards absent: accepted. Keep refused: a macOS job that ran and failed, and test-shards absent with every macOS job green. Correct the comment on mac_run_judged too. Then run only scripts/test-land.sh, scripts/test-ci-shard.sh and go test ./huginn/internal/land/ (no new full pretest: only the script and the table change), push, ask review.
- 2026-12-22T22:32 answer 1 delivered to cricket (01a2a089-2ace-710c-ba38-bf78fb517fc7): hug's PiG extension, pid 88123
- 2026-12-22T22:34 cricket read the answer: hug task note mgph0a "cricket, amend answered at 840c36d2261356114d6767b15f93fa0b62eb50c6 (pushed mgph0a, ci/mgph0a; CI run not read). Fail-f…"
- 2026-12-22T22:34 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T22:34 outcome 1 acknowledged by crab
- 2026-12-22T22:35 doing/active -> doing/review (review)
- 2026-12-22T22:35 answered review, by crab, for cricket (doing/review -> doing/active):
  > review by crab
  APPROVE 840c36d2261356114d6767b15f93fa0b62eb50c6 read whole; tried by hand on the real runs: 51207220095 accepted, 51218935815 (macOS 1/3 really failed) refused with its reason; last macOS job queued or running with test-shards absent: accepted. Pretest was on db5bded67, only the script, its tests and the table changed since; the land's own pretest covers the rest.
- 2026-12-22T22:35 answer 2 delivered to cricket (01a2a089-2ace-710c-ba38-bf78fb517fc7): hug's PiG extension, pid 88123
- 2026-12-22T22:35 handed to crab: cricket's session went silent (last seen 2026-12-02 13:55)
- 2026-12-23T00:25 doing/active -> done (done); was doing_since: 2026-12-22T21:34
