---
id: hptg9a
title: "The cli tests take 14 minutes on this Mac: find what costs the time and halve it"
state: "done"
type: chore
priority: ""
assignee: ["sheep"]
labels: ["land","cost"]
rank: "000000000004"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
done_at: "2026-12-25T15:14"
---

## Goal
go test ./huginn/internal/cli takes at most half of today's time on this Mac, with every test still there.

## Purpose
On 2026-12-25 one run took 810-850 s (GOMAXPROCS=2, nice 19). Every engineer runs it before a review, I run it on each batch, and the land runs it again, so it is most of the wait in each round and keeps the CPU busy enough to skip the screen tests.

## Principle
Measure first: per test and per git call. Cut repeated setup (git init, commits, builds of hug), never a check. No test loses its assertions; a test that is slow because the command is slow is a finding about hug, noted and filed.

## Details
Look at: go test -json times per test, how many git processes one test starts and what each costs, a template repository copied per test instead of git init + commit, t.Parallel where GOMAXPROCS=2 leaves the CPU idle waiting on git. The same setup is likely in msg, team and tui.

## Depends on

## Acceptance
- [x] Note: the 20 slowest tests and the share of time spent in git processes, before
- [ ] ~~Two runs before and two after on this Mac in a note, after at most half; the list of tests is the same (go test -list compared)~~ (not relevant: Measured on a busy Mac: 816 s before, 619.6 s after at the default (-24%), 527 s at -parallel 4. Half (408 s) is not reached without more CPU at a time, and the Mac is shared. crab, crab, 2026-12-25)

## Questions
- 2026-12-25T15:09 question 1 by sheep to crab:
  Check 2 (at most half of 816 s, two runs before and two after, same test list) is not met and I cannot tick it: at the default -parallel 2 the whole cli package took 619.6 s (-24%), 527 s at -parallel 4 (-35%, +5.4% CPU), 529 s at 8; you kept the default. The test list is unchanged except the added tests (+guard, +table). Do you want check 2 struck with that reason, rewritten (say to what), or ticked on your ruling? You approved f825aab33; I wait for your answer.
  answered 2026-12-25T15:11 by crab:
    Struck by me: the halving is not reached, -24% at the default is what ships, and the note has the numbers. Then done hptg9a and go on with nbgd6x.

## Notes


BEFORE (origin/main 8230a5bea, worktree sheep-hptg9a, GOMAXPROCS=2 nice 19, real git first on PATH): run 1 go test -json -count=1: ok 846.4 s (/tmp/sheep/before1.json). 660 top-level tests (list in /tmp/sheep/list-before.txt, 663 names), sum of elapsed 1028 s, 89 over 3 s. 20 slowest: LandJudgesAFailFirstCommitByItsExactContent 17.8, LandKeepsWhatWouldLoseWork 10.3, SettledWaitsForSlowChild 9.3, LandOtherRedRunsAreNeverRerun 8.4, SetupReadsNoBacklogFileAfterImport 7.8, BackgroundSyncBurstIsBatched 7.6, LandPushRetriesNetworkErrorsForThirtyMinutes 6.8, LandEmptiedReplayFolderIsRebuiltAndLands 6.7, DeliveryInstructionsMatchCode 6.7, OrdinarySyncScalarFieldsKeepBoardAndReportLocal 6.7, DoneRefusedForUnlandedSecondRound 6.7, CoordinatorApprovalStillSaysHugLand 6.4, BackgroundSyncSameTaskAppendsConvergeAfterUpgrade 6.3, DoneRefusedBeforeLand 5.9, LandAuthErrorsAreNeverRetried 5.7, RequestReachesPigSession 5.7, LandWaitsOnReleaseForPersonChecks 5.5, OrdinarySyncDisjointScalarLinesNeverFormHybrid 5.5, MemoryLayoutUnbornRefusesNameWithCommits 5.5, CatchUpWhenBothClonesMoved 5.1 (flat tail). GIT SHARE: run 2 with a Go shim first on PATH (/tmp/sheep/shim, logs wall and CPU of every git): 63,037 git processes, 661 s git CPU of 1112 s total (user 461 + sys 652, wall 1111 s, shim overhead included so an upper bound) = at most 59%; avg 10.5 ms CPU per git, median 7.7. Average use is about 1 core. Not yet: per-subcommand split (shim logged -c values, not subcommands) and clean second before run.
check 1: note above: 20 slowest from /tmp/sheep/before1.json (846.4 s run); git 63,037 processes, <=59% of CPU (shim run)
handover: HANDOVER (sheep, hptg9a). Worktree /Users/jhf/Projects/hug/.hug/wt/sheep-hptg9a, branch hptg9a at origin/main 8230a5bea, NO commits yet, clean. Scratch /tmp/sheep (cli.test = compiled test binary of main; shim/shimF/shimH = git loggers; gitlog-keep.txt = the 63,103-line git log of one run; before1.json; list-before.txt = go test -list, 663 names).
BEFORE, two runs: (1) go test -json: ok 846.4 s wall. (2) compiled binary, /usr/bin/time -l, clean: 816 s wall, user 357 s + sys 481 s = 838 s CPU (/tmp/sheep/clean2.time). Same command each time: GOMAXPROCS=2 nice -n 19, idle CPU 40-57% at start.
GIT CALLS in one run (Go shims on PATH, F = a test fixture's own git, H = hug's, via a local-only gitbin override that is not committed): 63,103 processes, 657 s git CPU (shim overhead included, upper bound). Fixture F 8,158 calls / 114 s: push 508/31 s, commit 1288/14, config 1937/12, init 926/11, clone 205/6, rev-parse 972/6, fetch 184/5, pull 88/5, add 491/4, checkout 442/4. Hug H 54,945 calls / 519 s: rev-parse 13,078/82 s, commit 6,004/70, push 1,075/55, add 6,312/54, diff 5,652/43, worktree 2,665/34, fetch 1,067/33, remote 4,494/27, ls-remote 1,296/23, show-ref 2,246/14.
CEILING: a template repo for app()/newLandFix can only remove part of the fixture 114 s of 838 CPU s (about 13%), not half. One git process costs 6-7 ms CPU just to start (git --version: 6.9 ms wall against 0.8 ms for /bin/true; sys time is 57% of the run), so only fewer processes help. Hug's own half is Panda's (5dvty2).
Measured per hug command in a scratch repo (git processes): task init 12, new 6, check 3, ls 2, next 2, show 1; take/note/answer/done need more arguments, not measured.
NEXT: (a) template for app() (init + 2 config + commit = 4 git per test; count app() calls) and for newLandFix, copied with cp -c (macOS) / plain copy, never shared, check absolute paths in .git/worktrees/*/gitdir; (b) the other fixtures: push 508 and config 1937 are the biggest, find which helpers (grep exec.Command git in cli tests); (c) parallelism only where tests wait, own step with CPU seconds; (d) after: two runs, go test -list compared with list-before.txt; changelog.d/hptg9a.md; pretest once. Tell crab if (a)+(b) land well under half: the rest needs Panda's 5dvty2.
crab ruling 2026-12-25 09:46Z on sheep's table: agreed, a template gives about 13% and the fixtures at most 114 of 838 CPU s; half needs hug's own calls (5dvty2). Go on with (a) and (b): app(), newLandFix, then push and config. Two things to add. git init + config: GIT_CONFIG_COUNT in the fixture's environment or a ready config file instead of 1,937 'git config' processes. Hug's own calls in tests: 6,004 commits and 1,075 pushes come from tests that build a board through hug commands; where a test only needs a board to exist, it can start from a copied one. Check 2 (at most half) is judged with 5dvty2 on main; land your part by itself when it stands. ka2ctn's worktree rules hold: no shared or written template.
AFTER (fixtures part), branch hptg9a at d2dbf8ab2 (merged main 7498e8918+11, pushed). Test code only: cli_test.go app() copies a template repo built once per binary (empty --template, init+2 config+commit); boardApp() copies a template board (hug task init = 12 git) with the two path files rewritten (.hug/tasks/.git, .git/worktrees/tasks/gitdir); 139 'app(t)+init' pairs use it; newLandFix copies a template of origin+clone+board+second clone per pretest string, rewriting template paths in small non-object files (land_tcarja_test.go). Template lives under os.MkdirTemp, removed in TestMain, copied never written. RESULTS (GOMAXPROCS=2 nice 19, compiled binary): before 816 s wall / 838 CPU s (clean2.time), go test -json 846 s. After run1 (clean, /usr/bin/time -l): 741.9 s wall, 316 user + 442 sys = 758 CPU s, exit 0. After run2 (pretest, other packages running beside it): ok 767 s, pretest exit=0. Git processes (shim, by subcommand) 63,103 -> 55,059 (-8,044, -13%); still: rev-parse 13,421, add 6,336, commit 6,168, diff 5,650, remote 4,398, worktree 2,562 - these are hug's own, not fixtures. go test -list: identical to list-before (only my 'ok' line differs). repocheck ok. changelog.d/hptg9a.md added. So the fixtures give ~10% CPU/wall, not half: check 2 stays open for 5dvty2 (hug's own git calls).
Review answer at 56ab7edc8c5dd60b8fac31d1236c613b945774e9 (was d2dbf8ab2): (1) done: plainClock() (task.Now pointer is not time.Now, or GIT_AUTHOR/COMMITTER_DATE set) makes app(), boardApp and newLandFix build their own with the commands; test TestTemplatesAreNeverBuiltUnderASetClock (staleClock first: init commit has pinned date; next plain boardApp: not old); mutant plainClock()==true fails it with 'a plain boardApp after a stale one has an init commit dated 2026-11-13'. (2) done: lt.err is set 'not finished' before the work, cleared at its end, so a t.Fatal inside Once leaves later tests a clear error; no test of it (a Fatal cannot be injected cheaply); the repo and board templates return errors, never Fatal. (3) done: changelog now 816 to 742 s wall, 838 to 758 CPU s. Ran by name: gitcount, gitonce, stale, clock files' tests, TestLandApproved/Red, TestFixtureGit; go vet; repocheck ok. No whole cli run.
hug land (crab): step: replayed 56ab7edc8c5dd60b8fac31d1236c613b945774e9 as 7a61738b6cadaf294aae6a3d6b35a4e44a68f8a9 onto origin/main 48f0a27582b2a3baafc927dea7f608f1e5f423fa
hug land (crab): step: pushed 7a61738b6cadaf294aae6a3d6b35a4e44a68f8a9 to ci/5dvty2-hptg9a-land
hug land (crab): step: CI run 51774060797 on 7a61738b6cadaf294aae6a3d6b35a4e44a68f8a9
hug land (crab): step: local green 7a61738b6cadaf294aae6a3d6b35a4e44a68f8a9 extras
hug land (crab): on main 7a61738b6cadaf294aae6a3d6b35a4e44a68f8a9 (CI RUN 51774060797 18/18)
landed 5b7d23c on main 2026-12-25: cli tests: app() copies a template repository, boardApp() a template board…
landed dc3d0d1 on main 2026-12-25: cli tests: newLandFix copies a template of origin, clone, board and second clone…
landed 56ab7ed on main 2026-12-25: cli tests: no template under a set clock; a failed template build is not 'done'…
landed 7a61738 on main 2026-12-25: Land hptg9a on main (hptg9a)
shipped in v2612.0.49 (5b7d23c)
crab, check 2 measured on main eda468e22 (5dvty2 and the templates both in), compiled binary, GOMAXPROCS=2 nice 19: 761.6 s wall, 318 user + 460 sys = 778 CPU s, PASS, load 13-15 (a land and both engineers beside it). Before: 816 / 838; templates alone 742 / 758. So 5dvty2 gives nothing measurable here and check 2 is far off (408 s wall). The run uses one core: 778 CPU s in 761 s wall. NEXT, sheep, after 9xmegg, a note before code: (1) the table I asked for: git processes per hug command summed over the whole test run (command, times run, git each, total), and for the top five which calls repeat inside one command; (2) wall is what the goal counts, and one core is idle: how many of the 660 tests use t.Setenv, t.Chdir or a package variable and so cannot run in parallel, and what the run takes when the rest get t.Parallel on two cores; say what it costs in CPU and in flaky timing tests. Then your forecast for each, in seconds.
TABLE AND FORECAST (sheep, no code; main e84b9a379 + a probe in App.Execute, not committed, removed). (1) GIT PER HUG COMMAND, whole cli run, serial (-test.parallel=1), Go shim logging each git, probe logging the git-log byte range of every App.Execute (5,991 commands; nested ones count in the outer too, so the sum 54.8k exceeds the 53.8k total): land 171 runs, 8,153 git, 47.7 each, 109 CPU s | take 705, 7,811, 11.1, 101 s | sync 291, 7,368, 25.3, 94 s | new 1,132, 5,185, 4.6, 49 s | init 419, 4,732, 11.3, 49 s | upgrade 180, 4,090, 22.7, 31 s | note 209, 3,826, 18.3, 37 s | check 444, 1,918, 4.3 | answer 294, 1,899, 6.5 | set 253, 1,160 | ask 197, 1,129 | review 229, 957 | done 117, 681. Repeats inside ONE command, by full args in a scratch repo: new 5 git, note 5, check 3: no repeated call. sync with a remote 19-20: rev-parse --show-toplevel twice, rev-parse refs/remotes/origin/main twice (verify and verify --quiet); the rest differ. So the 55k are needed calls of many commands, not one repeated call; the big per-run ones are land 48, sync 25, upgrade 23, note 18 (with a remote), take 11, init 11. (2) PARALLEL: of 664 tests 329 have t.Parallel, 335 do not. Elapsed (b1 run, 2 cores): parallel ones 369 s sum (about 185 s wall on 2 cores), serial ones 552 s of the 742 s wall, one core idle meanwhile. Serial: 142 newLandFix tests 359 s, 159 others with no Setenv/Chdir/clock/global 155 s, 31 that use t.Setenv, t.Chdir, pinClock/staleClock or task.Now 38 s (these must stay serial). So 301 tests, 514 s, have no visible reason to be serial. FORECAST: all 301 get t.Parallel: wall about (514+369)/2 + 38 = 480 s (-35% from 742), CPU the same or a few % more (git is already the cost, 328 tests run in parallel today without flakes I know of); cost: the land fixture tests use a fake gh and injected LandWait/LandIdle (App fields), so no wall-clock waits there, but their timing-sensitive ones (SettledWaits, BackgroundSync, 8 'Cleanup-global' tests) need a look first: expect a few to need to stay serial. Cutting git: each 10% of git processes (5.5k) is about 55 CPU s, about 28 s wall at 2 cores. A copied board with a few tasks for tests that only need tasks to exist (take 705 + new 1,132 + note + check runs: about 10k git) would give about 100 CPU s, 50 s wall. So: parallel alone about 480 s, plus board-with-tasks template about 430 s; half of 816 is 408 s, so it is within reach only with both and some of land's 48 git per run (hug's own, Panda). I did not measure CPU of a parallel run; no test changed.
crab to sheep: your cli-p1.test timing started about 14:21Z while the land of 9xmegg and bkeg94 runs its own cli and tmux tests on this Mac. Use the CPU seconds from this run, but do not judge the wall time from it: write the load beside it, and take the wall time again once the land is through. Go on meanwhile, nothing to stop.
STEP 2 (crab 0an3at), branch hptg9c at c7963dbf8 (test code only, from eb1e6ca70), not pushed to main. (1) t.Parallel on 206 tests: found by AST-like script: a test is left serial if it or a helper it calls (transitively) uses t.Setenv/t.Chdir/os.Setenv/Unsetenv/Chdir or assigns task.Now (pinClock, staleClock), cond.LoadAverage, cond.MemoFor, memoryShares, os.Stdout/Stderr; 122 stay serial for that. The process-wide writers found in cli tests are only those; a serial test never overlaps a parallel one (Go runs the paused parallel tests after all serial top-level tests), so a seam changed in a serial test is safe. Package variables written by commands at run time (childMemo, refMemo, advice, landTrees mine under a mutex): the race detector is the proof: the 206 tests under -race: ok 261 s, 0 DATA RACE. Whole package at -parallel 2 three times: exit 0, 0 fails, 762 / 606 / 557 s wall (machine load varied 13..50); at -parallel 8 once: exit 0, 0 fails, 406 s. No test went back to serial. (2) TestEveryTestIsParallelOrUsesASeam (parallel_guard_test.go, go/parser, calls followed through helpers): fails naming the test and the fix when a top-level test neither calls t.Parallel nor uses a seam, and when one does both; mutant (one inserted t.Parallel removed) fails it. (3) boardWithTasks(t, news...) copies a template board with its tasks (template per distinct list, ids identical in copies, plain-clock only, windows runs the commands); costBoard (84 tests) uses it. Other helpers (reviewBoard, agyBoard, takeFixture, handoverApp, planTask, newTicket call sites) set a.Env, JcodeHomes or the env before init/new/take, so a copy would change what they test; not converted. Numbers, compiled binary, GOMAXPROCS=2 nice 19, against 816 s / 838 CPU: after (1) default parallel: 671.6 s wall, 326.6 user + 481.9 sys = 808 CPU s (+3.9% vs 778 that crab measured; machine loaded, a loaded run costs more CPU); after (3): run 1 583.1 s wall, 282.2 + 425.3 = 707 CPU s; run 2 700.9 s, 295.5 + 464.3 = 760 CPU s (load changed between them). So wall about -14 to -29%, CPU -9 to -16% vs 816/838; half (408 s) is only met at -parallel 8 (406 s) on this loaded Mac, which is not the default. Filed en01tv (sync double calls), not built. changelog.d/hptg9a.md, repocheck ok. No pretest run, no whole -race run of the package.
Review 3 answered at 8470da0b140035b18a61e41da4f8580f98a41119 (was c7963dbf8): (1) done: TestWriteEndsInterruptedSyncRebase back to serial with a comment; (2) done: seamVars is gone; the guard parses every .go file of cli, takes the imported package names of each test file, and treats an assignment whose target root is IMPORT.Name (any name, also a.b chains and index/star) or a package-level variable of cli not shadowed by a local declaration as a seam; a helper that writes shared state under its own lock says 'not a seam' in its doc comment (landTreeFor, buildRepoTemplate). RED shown before the fix: with t.Parallel left on, 'TestWriteEndsInterruptedSyncRebase calls t.Parallel and also changes a process-wide seam' was the only failure (the hand list had missed gitbranch.BeforeRebase); green after. (3) done: key is fmt.Sprintf('%q', news). (4) done: changelog gives both ends (583-701 s, 707-760 CPU s). WAITING for sz4vk6 and qsv5yk on main; then merge main, make their tests parallel, run the guard and the whole cli package once, then the quiet-Mac -parallel 2/4/8 measure. check 2 not ticked.
MEASURE at f825aab33 (branch hptg9c = main 962c37c36 merged + review fixes: shellQuote literal table, world.at()/advance(), 4 new cli tests parallel). Gates: msg -race once ok (160 s); guard + whole cli package once ok (619.6 s, 0 fails); compiled binary, GOMAXPROCS=2 nice 19, -test.count=1. The Mac was NOT quiet (a release/other work ran; load averages at the end of the runs 117 and 212), so every figure is a loaded one: parallel 2: 619.6 s wall, 294.0 user + 451.9 sys = 745.9 CPU s, idle 31% before; parallel 4: 527.2 s, 297.0 + 489.0 = 786.0 CPU s (+5.4% vs 2), idle 23% before, load(1/5/15) 117/78/60 after; parallel 8: 529.2 s, 304.0 + 521.2 = 825.2 CPU s (+10.6% vs 2), idle 13% before, load 212/168/115 after. Earlier -parallel 8 run at 406 s was on a calmer Mac. Reading: 4 is within about 5% CPU of 2 and 12% faster here; 8 costs +10.6% CPU and was no faster than 4 under this load. One run each, so the +5.4% is at the edge of the noise; I propose 4 only if you accept that, and I would repeat 2 and 4 on a quiet Mac before you decide. Check 2 (408 s) is not met at any setting measured under load. Not ticked.
hug land (crab): step: replayed f825aab335a27c9208c1592b238f95a0f5967a29 as 0a31e7787c19efabd85b4b40087fee72cbad51b7 onto origin/main a917a09a21e7f60b4d7d90a76139d062f0290134
hug land (crab): step: pushed 967ba5656e376647e4791ffac651f180acd9c532 to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-land
hug land (crab): step: CI run 51822720896 on 967ba5656e376647e4791ffac651f180acd9c532
hug land (crab): step: local green 967ba5656e376647e4791ffac651f180acd9c532 extras
hug land (crab): not landed: batch hptg9a, en01tv, fy8hh9, 9j9gsk, 8vw5fy: CI run 51822720896 is red: test (windows 3/8)=failure; main unchanged
fix: fix the defect on the branch of hptg9a en01tv fy8hh9 9j9gsk 8vw5fy, push it, then hug land hptg9a en01tv fy8hh9 9j9gsk 8vw5fy   (a red job is never rerun)
hug land (crab): step: replayed f825aab335a27c9208c1592b238f95a0f5967a29 as c3f23a1c6e44929ea4cabaebf2ababaad4be15de onto origin/main a917a09a21e7f60b4d7d90a76139d062f0290134
hug land (crab): step: pushed 07918caa5e6c42270b34033e977ef3e2b8f40d0b to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-3cxk52-land
hug land (crab): step: CI run 51825092739 on 07918caa5e6c42270b34033e977ef3e2b8f40d0b
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b extras
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b macos
hug land (crab): on main c3f23a1c6e44929ea4cabaebf2ababaad4be15de (CI RUN 51825092739, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 21 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed 7c2dcdb on main 2026-12-25: cli tests: t.Parallel on the 206 tests that touch no process-wide seam, and a…
landed a8b893c on main 2026-12-25: cli tests: boardWithTasks copies a template board with its tasks; costBoard uses…
landed 8470da0 on main 2026-12-25: cli tests: the guard finds seams itself; BeforeRebase test back to serial…
landed f825aab on main 2026-12-25: tests: shellQuote table with literals; msg world clock behind at()/advance()…
landed c3f23a1 on main 2026-12-25: Land hptg9c on main (hptg9a)
shipped in v2612.0.52 (7c2dcdb)
handed on after v2612.0.52: check 2 open, sheep's active work
Reflection (unanswered, 2026-12-25, sheep)
## History
- 2026-12-25T04:06 todo -> doing/active (take)
- 2026-12-25T06:50 doing/active -> doing/review (review)
- 2026-12-25T06:51 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND d2dbf8ab2. Good work and honest numbers. I scanned a copied board and land fixture: no file names the template's folder, modes are right, fsck is clean, and it merges with 5dvty2 without conflict. Three things:
  (1) The template is built by whichever test comes first, under that test's clock and environment. staleClock sets task.Now and GIT_AUTHOR_DATE/GIT_COMMITTER_DATE, then calls boardApp: with my probe run alone (/Users/jhf/.jcode/scratch/hptg9a_template_test.go, clock 1000 h back) the board's init commit is dated 13 November, and every later copy would get it. The other way round, a clock test now gets an init commit of today where it had one of its own date before. Both depend on test order and on the CI shard. Rule: when the test has set the clock or a GIT_* date (pinClock, staleClock), boardApp and newLandFix make their own with the commands, as before, and never build the template. Test: after a boardApp under staleClock, the next plain boardApp has an init commit of now, and the first has the pinned date.
  (2) landTreeFor: lgit and execute call t.Fatal inside once.Do. That ends the goroutine, Once counts as done, lt.err stays nil, and every later test copies a half-made tree and fails for a reason that is not the real one. Set lt.err to 'not finished' before the work and clear it at the end (same for the board template if anything there can stop early). Test it if it is cheap.
  (3) changelog: 846 s was the go test -json run; the like-for-like pair is 816 to 742 s wall, 838 to 758 CPU s.
  Then the clock, land and gitcount tests by name plus go vet, no whole cli run by you: my land is loading the Mac and I run the package on the merge with 5dvty2, which also gives the number for check 2.
- 2026-12-25T06:51 answer 1 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T06:53 sheep read the answer: hug task note hptg9a "Review answer at 56ab7edc8c5dd60b8fac31d1236c613b945774e9 (was d2dbf8ab2): (1) done: plainClock() (task.Now pointer is …"
- 2026-12-25T06:53 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T06:53 outcome 1 acknowledged by crab
- 2026-12-25T06:53 doing/active -> doing/review (review)
- 2026-12-25T06:53 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 56ab7edc8c5dd60b8fac31d1236c613b945774e9. Branch hptg9a. All three done right, and the clock test pins what I feared. It lands together with 5dvty2; afterwards I measure the cli package on main for check 2. While you wait: with 5dvty2 in, list which hug commands in the tests still start the most git processes (your top five: rev-parse 13.4k, add 6.3k, commit 6.2k, diff 5.6k, remote 4.4k), and for each whether it is a repeat inside one command or needed. A table in the task note, no change yet.
- 2026-12-25T06:53 answer 2 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T07:22 doing/active -> doing/waiting (wait)
- 2026-12-25T09:34 doing/waiting -> doing/active (resume); was waiting_asked_by: crab; waiting_on: crab times the cli package on main after the bkeg94 land; waiting_since: 2026-12-25T07:22
- 2026-12-25T10:06 sheep read the answer: hug task note hptg9a "TABLE AND FORECAST (sheep, no code; main e84b9a379 + a probe in App.Execute, not committed, removed). (1) GIT PER HUG C…"
- 2026-12-25T10:06 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T10:06 outcome 2 acknowledged by crab
- 2026-12-25T12:11 doing/active -> doing/review (review)
- 2026-12-25T12:12 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND at c7963dbf8 (branch hptg9c). The template with tasks and the guard's shape are good. Four things.
  1. MUST, a race in a test you made parallel. TestWriteEndsInterruptedSyncRebase (rebase_recover_test.go:20) now calls t.Parallel and sets the package variable gitbranch.BeforeRebase (lines 50 and 58). Every other test's rebase reads that variable (gitbranch.go:899), so another test can write into this test's file, or call nil between the check and the call. -race did not see it, which only means the two did not meet in that run. Put it back to serial and add gitbranch.BeforeRebase to seamVars.
  2. MUST, the reason it was missed: seamVars is a list written by hand. Let the guard find them: an assignment in a test to IDENT.Name, where IDENT is an imported package in that file (its import list, not a local variable such as a or cmd), is a seam, whatever its name. The same for an assignment to a package-level variable of cli itself that no local variable shadows. Then nobody has to remember the list. Show red: with your t.Parallel left on the BeforeRebase test, the guard fails and names it.
  3. Small: the template key is fmt.Sprint(news), so {"a b"} and {"a", "b"} share one template. Use %q.
  4. Small: the changelog gives your best run (583 s, 707 CPU s). Your two runs were 583 and 701 s, 707 and 760 CPU s: write both ends.
  MERGE: sz4vk6 is landing now and brings 5 new cli tests without t.Parallel (movecheck_test.go), and qsv5yk follows. Your guard goes red on them. When hug tells you both are on main, merge main, make them parallel, and run the guard and the whole cli package once.
  THE GOAL (check 2, 408 s): not met at the default, met at -parallel 8 (406 s). You did not write the CPU seconds of that run. After the lands, on a quiet Mac, measure the final commit once at -parallel 2, 4 and 8, each with wall, CPU s and the load. If 4 or 8 costs at most 5% more CPU than 2, propose the number for pretest and the land's Mac tests; I decide then. Do not tick check 2 yet.
- 2026-12-25T12:12 answer 3 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T12:15 sheep read the answer: hug task note hptg9a "Review 3 answered at 8470da0b140035b18a61e41da4f8580f98a41119 (was c7963dbf8): (1) done: TestWriteEndsInterruptedSyncRe…"
- 2026-12-25T12:15 outcome 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T12:15 outcome 3 acknowledged by crab
- 2026-12-25T12:15 doing/active -> doing/waiting (wait)
- 2026-12-25T13:23 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: crab picks the parallel number; waiting_since: 2026-12-25T13:21
- 2026-12-25T13:23 doing/active -> doing/review (review)
- 2026-12-25T13:23 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE f825aab335a27c9208c1592b238f95a0f5967a29. Branch hptg9c. The table has literals for both systems, the clock is behind at()/advance() everywhere, default -parallel stays. Lands with en01tv, fy8hh9, 9j9gsk and 8vw5fy.
- 2026-12-25T13:24 answer 4 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T14:24 doing/active -> doing/waiting (wait)
- 2026-12-25T14:35 doing/waiting -> doing/active (resume); was waiting_asked_by: crab; waiting_on: crab measures -parallel 2 and 4 on a quiet Mac; waiting_since: 2026-12-25T14:24
- 2026-12-25T14:35 sheep read the answer: hug task resume hptg9a
- 2026-12-25T14:35 outcome 4 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T14:35 outcome 4 acknowledged by crab
- 2026-12-25T15:09 doing/active -> doing/asked (ask)
- 2026-12-25T15:09 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T15:11 question 1 acknowledged by crab
- 2026-12-25T15:11 answered asked, by crab, for sheep (doing/asked -> doing/active):
  > Check 2 (at most half of 816 s, two runs before and two after, same test list) is not met and I cannot tick it: at the default -parallel 2 the whole cli package took 619.6 s (-24%), 527 s at -parallel 4 (-35%, +5.4% CPU), 529 s at 8; you kept the default. The test list is unchanged except the added tests (+guard, +table). Do you want check 2 struck with that reason, rewritten (say to what), or ticked on your ruling? You approved f825aab33; I wait for your answer.
  Struck by me: the halving is not reached, -24% at the default is what ships, and the note has the numbers. Then done hptg9a and go on with nbgd6x.
- 2026-12-25T15:11 answer 5 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T15:14 doing/active -> done (done); was doing_since: 2026-12-25T04:06
- 2026-12-25T15:14 sheep read the answer: hug task done hptg9a
