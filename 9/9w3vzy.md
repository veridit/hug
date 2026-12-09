---
id: 9w3vzy
title: "Release v0.7.138 failed: a git process outlives TestCatchUpStopLeavesNoReader"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzz3"
created: 2026-12-09
updated: 2026-12-09
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-09T04:39"
done_release: "v0.7.139"
---

## Goal
No git process started by a catch-up replay outlives it, and the v0.7.138 code reaches brew through a release that passes.

## Purpose
release.yml run 48208004524 on tag v0.7.138 (main 3fc0872c) failed: 'testing.go:1464: TempDir RemoveAll cleanup: unlinkat /tmp/TestCatchUpStopLeavesNoReader4000637502: directory not empty' then '--- FAIL: TestCatchUpStopLeavesNoReader (1.07s)'. Something still wrote GIT_TRACE2_EVENT files into the test's trace dir after the test returned: a git process outlived the replay. 1 failure in the last 30 release runs; CI 48206230903 passed the same code 8/8.

## Principle
Find the process, never retry or rerun to get green, never raise timeouts. Fix the cause (production or fixture), prove it with a test that fails first.

## Details
Test: huginn/gitbranch/catchup_count_test.go:150 (0n4rnx, 2026-11-18). It sets GIT_TRACE2_EVENT to t.TempDir() around r.CatchUp and asserts every cat-file --batch exited. Suspects: a detached git child (gc --auto / maintenance --auto with autoDetach) started by a commit, merge or fetch in the replay, or a cat-file reader whose Wait is not reached on the stop path. The release job runs 'go test -v ./...' with HUG_SKIP_TIMING=1 (release.yml:31). Log: /Users/jhf/.jcode/scratch/rel138.log. After the fix: release as v0.7.139 (the v0.7.138 tag stays, with no published assets), CHANGELOG notes v0.7.138 was not published.

## Depends on

## Acceptance
- [x] The process that wrote after the test is named, with the trace event lines (cmd and pid) that show it (note)
- [x] A test that fails first on the cause and passes with the fix, without sleeps or timeouts; go test -count=200 -run TestCatchUpStopLeavesNoReader ./huginn/gitbranch/ passes (output in a note)
- [x] release.yml succeeds on the next tag, and brew installs it: hug version shows it (note)

## Notes


Cause (sunflower, 2026-12-09 03:05Z): git's detached auto maintenance. Every `git commit` the replay makes in its private worktree (huginn/gitbranch/catchup.go:660, and :673) and CatchUp's `git fetch` (catchup.go:354 -> gitbranch.go:812) start `git maintenance run --auto --detach`. git daemonizes it and the parent returns, so hug's Wait (runAt, gitbranch.go:195-209) ends while the daemon keeps running. It inherits GIT_TRACE2_EVENT, and the test removes that folder (002) when it ends. A late daemon then opens the path 002 again, as a FILE (trace2 opens the path with O_CREAT when it is not a directory: tr2_dst.c:341-344, 179). RemoveAll has already removed 002, so rmdir of the test folder fails: "unlinkat /tmp/TestCatchUpStopLeavesNoReader...: directory not empty", the CI line. It is not a cat-file reader: all 1474 `cat-file --batch` starts in 491 traced runs exited before CatchUp returned.

Trace (git 2.56.1 = CI's ubuntu-26.04 runner, log line 55 'git version 2.56.1'; docker ubuntu:26.04 + git-core PPA 1:2.56.1-0ppa1~ubuntu26.04.1, go1.26.11, --cpus=2):
- census of 491 stop-path CatchUps: 1964 `git ... commit -q --no-verify --allow-empty -C <sha>` and exactly 1964 `["git","maintenance","run","--auto","--quiet","--detach"]`, plus 491 `["git","maintenance","run","--auto","--no-quiet","--detach"]` (one per fetch). Each one: region_enter category=maintenance label=detach at builtin/gc.c:1424, then the parent exits code 0 while the forked daemon goes on.
  {"event":"child_start","sid":"20261209T020506.489989Z-Hcdb03900-P00000677",...,"file":"run-command.c","line":740,"child_id":0,...,"argv":["git","maintenance","run","--auto","--quiet","--detach"]}
  {"event":"child_start","sid":"20261209T020506.412896Z-Hcdb03900-P00000661",...,"child_id":2,...,"argv":["git","maintenance","run","--auto","--no-quiet","--detach"]}   (parent: fetch origin +refs/heads/huginn:refs/remotes/origin/huginn)
- written AFTER CatchUp returned (2026-12-09T02:39:18.603554876Z), the daemon started by a replay commit, pid 0x5ac, and the worktree prune it runs, pid 0x5af:
  +117ms .../P000005ac/...P000005af event=start argv=[/usr/lib/git-core/git worktree prune --expire 3.months.ago]
  +319ms .../P000005af event=error   ("Unable to read current working directory: No such file or directory": its cwd was the private worktree hug just removed)
  +739ms .../P000005ac event=child_exit code=128
  +1.005s .../P000005ac event=region_leave label=worktree-prune category=maintenance
  +1.011s .../P000005ac event=exit code=1
  (out4: maintenance.worktree-prune.auto=-1 + 16 CPU hogs in the 2-CPU container; 5 of 13 runs had late events)
- Exact CI failure, unforced auto conditions, daemons only scheduled late (GIT_EXEC_PATH wrapper runs the real `maintenance run --auto` 0-2 s after the commit returns): go test -count=150 -run '^TestCatchUpStopLeavesNoReader$': 3 FAIL, verbatim 'testing.go:1464: TempDir RemoveAll cleanup: unlinkat /tmp/TestCatchUpStopLeavesNoReader1057080536: directory not empty'. With GOTMPDIR kept: -count=100 6 FAIL. The leftover is `002` as a 6288-byte FILE at the top of the test folder: '"exe":"2.56.1"' ... '"argv":["/usr/lib/git-core/git","maintenance","run","--auto","--quiet","--no-detach"]' ... '"msg":"Unable to read current working directory: No such file or directory"'.
- Without amplifier: 491 runs (200 under a parallel `go test ./huginn/...`, 291 with 6 CPU hogs) 0 late events. On CI the daemon was simply scheduled late: 1 in 30 release runs.
- Real-use evidence, not only the test: (1) the replay commits' daemons run in a private worktree hug removes moments later. When they run late they die on "Unable to read current working directory" (141 of 141 late daemons in out7), so the maintenance they were for never happens. (2) While `git worktree remove` is running, the admin folder without gitdir makes worktree-prune due: `git maintenance is-needed --auto --task=worktree-prune` exits 0 then (1 when the folder is whole). So the daemons start `git worktree prune` against the user's live repository while hug is still adding or removing its private worktree (ybbfsa flake 4: prune deleted a half-made .git/worktrees/NAME). (3) ybbfsa flake 3: a detached repack under the replay's reads ('fatal: bad revision ...^{tree}').

So a fixture-only fix is not enough. hug's own replay leaves these daemons behind in real use, against the user's repository, from a cwd it is about to delete.

Proposed fix (production, narrow): a replay starts no auto maintenance. Repository gets an unexported flag (`noAutoMaintenance`). runAt (gitbranch.go:178) puts `-c maintenance.auto=false` in front of every git it runs for a handle with the flag. CatchUp sets it on its handle before its fetch (catchup.go:354). replay() (catchup.go:425) sets it on live and private, so every replay commit and the fetch run without the daemon. Checked on git 2.56.1: `git -c maintenance.auto=false commit` / `fetch`: 0 maintenance starts (default: 2). Nothing else changes: the next ordinary hug or user commit/fetch still runs auto maintenance on the repository (git's own behaviour), from a cwd that exists. No sleep, timeout or retry.
Test that fails first: TestCatchUpStartsNoMaintenance in catchup_count_test.go. Stop path and success path under GIT_TRACE2_EVENT: no trace `start` with argv "maintenance","run". It is deterministic: base starts 5 per stop-path run (1 fetch + 4 commits), so it fails on 3fc0872c every time, with no sleep. Then -count=200 TestCatchUpStopLeavesNoReader, and -overlay mutants on the guard (prefix dropped in runAt, flag not set in CatchUp, flag not set on private).
Not included, for crab to rule: (a) ordinary Sync's pull->fetch (gitbranch.go:815) before resolveDiverged's replay also starts a daemon. Narrow: leave it. Broad: flag that fetch too. (b) The fixture's own setup commits (replayPair) start daemons without the trace env. They can still write into 001/two/.git/objects, which happened only under the delay amplifier: 1 of 6 failures was '.../001/two/.git/objects: directory not empty'. Fixture quieting (maintenance.auto=false in fixture(), as ybbfsa did elsewhere) would close that too.
crab 03:05Z ruling on sunflower's 03:03Z cause (git maintenance run --auto --detach from replay commits and fetch; a late daemon recreates the trace path): approved, an unexported Repository flag making runAt pass -c maintenance.auto=false. Scope: every path that owns hug's private worktree, i.e. CatchUp and Sync's divergence path (resolveDiverged -> r.replay, catchup.go:409). An ordinary Sync with no replay keeps the user's maintenance. Fixture setup commits: maintenance.auto=false the same way gitInit does (npzcgv). Mutants: the flag unset in CatchUp, unset on diverged Sync, runAt ignoring it. CHANGELOG line. -count=200 plus the container repro at 150/100 must show 0 failures.
Fix (sunflower, crab's ruling 03:04Z): commit 1cbecebc on 3fc0872c, pushed to 9w3vzy and ci/9w3vzy. CI 48218980152 on 1cbecebc56218a0778e998e64527da315b7cb7ab: completed success, 8/8 (secrets, test ubuntu/macos/windows, test-windows-cli rest/sync, test-windows-cli-shards, bench: all success).
Change: Repository.noMaintenance (gitbranch.go:69-72). runAt puts `-c maintenance.auto=false` in front of git for a flagged handle (gitbranch.go:189-195). quiet() returns a flagged copy (catchup.go:372-381). CatchUp runs its fetch and replay through r.quiet() (catchup.go:353-354), and resolveDiverged runs r.quiet().replay (catchup.go:422). The caller's handle, ordinary syncs with no replay, and the user's own maintenance are unchanged. Fixture: fixture() and pair() set maintenance.auto=false on one, remote.git and two (gitbranch_test.go:56-63, 69, 84), following gitInit (ybbfsa). The guard tests turn it back on in their repository (loudMaintenance).
Fail-first (3fc0872c production via -overlay, new tests):
  catchup_count_test.go:242: stops=true: the replay started git auto maintenance 5 times, want 0:
  catchup_count_test.go:242: stops=false: the replay started git auto maintenance 5 times, want 0:
  catchup_count_test.go:294: the diverged sync's replay started git auto maintenance 3 times, want 0:
Fix: --- PASS: TestCatchUpStartsNoMaintenance (4.69s), --- PASS: TestDivergedSyncReplayStartsNoMaintenance (1.81s), --- PASS: TestCatchUpStopLeavesNoReader (2.39s), --- PASS: TestCatchUpProcessesPerCommit (2.98s).
Mutants (go test -overlay, all killed):
  m1 flag never set in CatchUp: 'catchup_count_test.go:242: stops=true: the replay started git auto maintenance 5 times, want 0:' (and stops=false, 5)
  m2 diverged-sync path not quiet: 'catchup_count_test.go:294: the diverged sync's replay started git auto maintenance 3 times, want 0:'
  m3 runAt ignores the flag: 'catchup_count_test.go:242: stops=true: ... 5 times, want 0:' and 'catchup_count_test.go:294: ... 3 times, want 0:'
-count=200 (host, git 2.54.0, GOMAXPROCS=2 -p=2 nice 19): go test -count=200 -run '^TestCatchUpStopLeavesNoReader$' ./huginn/gitbranch/ -> 'ok  	github.com/veridit/hug/huginn/gitbranch	507.107s'.
Container repro on the fix (git 2.56.1, delayed-maintenance amplifier, same counts as the cause): -count=150 'ok  	github.com/veridit/hug/huginn/gitbranch	40.958s' (base: 3 FAIL); -count=100 with GOTMPDIR kept 'PASS', 0 leftover folders (base: 6 FAIL).
Container full packages, git 2.56.1: 'ok  	github.com/veridit/hug/huginn/gitbranch	7.483s', 'ok  	github.com/veridit/hug/huginn/internal/cli	49.224s'.
CHANGELOG Unreleased: the maintenance fix, and that v0.7.138 was tagged but not published.
Check 3 (release v0.7.139 + brew) is open: not merged, tagged or released, per the assignment.
released: v0.7.139 (main 1e4c8e3f; release.yml 48221228936 success; brew: hug version = v0.7.139). v0.7.138 tag never published (9w3vzy). 1cbecebc CI 48218980152 8/8.
check 3: v0.7.139 release.yml 48221228936 success; brew upgrade; hug version v0.7.139
landed 1cbeceb on main 2026-12-09: gitbranch: a replay starts no git auto maintenance (9w3vzy)
shipped in v0.7.139 (1cbeceb)
Reflection (open, 2026-12-09, crab): Guided well: the rule 'never retry or rerun to get green' made the worker find git's detached maintenance, which also hit real use.
## History
- 2026-12-09T02:54 todo -> doing/active (take)
- 2026-12-09T04:04 handed to crab: sunflower's session went silent (last seen 2026-12-02 01:40)
- 2026-12-09T04:39 doing/active -> done (done, by release v0.7.139: every check holds); was doing_since: 2026-12-09T02:54
