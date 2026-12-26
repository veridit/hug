---
id: hnax43
title: "Test cleanup in huginn/board can find .git not empty"
state: "done"
type: bug
priority: "medium"
assignee: ["griffin"]
labels: ["land"]
rank: "zzzzzzzzzyc"
created: 2026-12-22
updated: 2026-12-22
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["griffin"]
done_at: "2026-12-23T18:56"
done_release: "v2612.0.35"
---

## Goal
Temporary git repositories in tests are always removable: no git process outlives the test that started it.

## Purpose
2026-12-22 local macOS run of e36db35e3: TestUpgradeWorkUnbornMemoryCheckout/relative-gitdir passed its checks, then failed in cleanup: 'unlinkat .../001/.git: directory not empty'. 30 repeats after it passed; the batch did not touch huginn/board

## Principle
Find what still writes in .git, then stop it for every test repository through one helper. No retry of the cleanup, no sleep.

## Details
Suspect, not proven: git's detached automatic maintenance after commit or worktree add (gc.auto, maintenance.auto, maintenance.autoDetach). Look at the git helper in huginn/board tests and at the other packages' own git helpers.

## Depends on

## Acceptance
- [x] The writer is named with evidence (GIT_TRACE2 or a forced slow maintenance run) in the note
- [x] Fail-first test or stress run shows the failure before and not after
- [x] Every test package that makes git repositories uses the same setting (list in the note)

## Notes

Rulings: dedicated worktree from origin/main. Trace the writer before choosing a fix. Isolated disposable test repos only, no changes to user git config, no cleanup retries or sleeps. Commit a failing regression first. Audit shared test helper coverage, production unaffected. Coordinate before touching kwfnsj files. Focused tests by name only, GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19. No heavy stress or scripts/pretest until crab GO. One pretest on committed rebased tree with exit in file then. changelog.d/hnax43.md, stop only own pids never pkill, push task branch only no ci/, request review. Crab lands.


check 1 evidence (griffin, git 2.54.0 Apple Git-157, macOS). Writer: git's detached auto maintenance. GIT_TRACE2_EVENT on init, commit --allow-empty, worktree add --orphan (the board fixture sequence): the FIRST commit logs child_start argv [git maintenance run --auto --quiet --detach]; nothing else in the sequence daemonizes. Forced slow run: repo with 800 loose objects, 'git -c gc.auto=1 maintenance run --auto --detach' returns at once and its trace then shows children git repack -d -l --cruft ..., git pack-objects .git/objects/pack/.tmp-PID-pack, git multi-pack-index write: they run after the parent returned, writing under .git, which is what makes t.TempDir RemoveAll find .git not empty. Prior art, same cause: muninn/internal/project/project_test.go gitInit (ybbfsa), huginn/internal/cli/editor_test.go quietGit (0n4rnx), msg fixture_test.go quietGit, gitbranch tests. Scratch: /tmp/griffin. Plan: new package internal/gitquiet (Setenv: GIT_CONFIG_COUNT entries maintenance.auto=false, gc.auto=0, appended to existing ones), called from a TestMain in every test package that runs git; red tests: board TestFixtureGitStartsNoMaintenance (trace2 counts maintenance run --auto) and gitquiet audit test listing test packages that run git without it. Will not touch kwfnsj files (robin: tui stage.go, cli/plan.go) beyond a TestMain line if a package needs it.
step 1 tests first committed on branch hnax43 (local, not pushed yet). Red locally: huginn/board TestFixtureGitStartsNoMaintenance: 'the fixture commit started git maintenance run --auto 2 times' (count of both argv lines before my 2nd edit; now counts the git one); internal/gitquiet TestEveryTestPackageThatRunsGitCallsGitquietSetenv: '18 test packages run git without gitquiet.Setenv() in a TestMain' (cmd/hug, huginn/board, huginn/gitbranch, huginn/internal/{cli,land,mcp,msg,task,team,tui,tui/tmux}, huginn/piginbox, huginn/run, internal/{memshare,repocheck}, muninn/internal/{app,project}, muninn/run).
check 1: see note: trace2 shows 'git maintenance run --auto --quiet --detach' from the first commit; forced run shows repack/pack-objects/multi-pack-index children after parent returned
check 2: tests first 81828c4be: board TestFixtureGitStartsNoMaintenance 'the fixture commit started git maintenance run --auto 2 times' and gitquiet audit '18 test packages run git without gitquiet.Setenv()'; fix d99bc3423: both pass (go test -count=1 ./internal/gitquiet/ ./huginn/board/ ok; board -count=5 TestFixtureGitStartsNoMaintenance|TestUpgradeWorkUnbornMemoryCheckout ok). No stress loop run (held).
check 3: internal/gitquiet.Setenv (maintenance.auto=false, gc.auto=0 via GIT_CONFIG_COUNT) called from TestMain in all 18 packages that run git: cmd/hug, huginn/board, huginn/gitbranch, huginn/internal/{cli,land,mcp,msg,task,team,tui,tui/tmux}, huginn/piginbox, huginn/run, internal/{memshare,repocheck}, muninn/internal/{app,project}, muninn/run. Enforced by TestEveryTestPackageThatRunsGitCallsGitquietSetenv (scans every _test.go for a call with first arg "git").
step 2 fix d99bc3423 pushed to origin/hnax43 (rebased: origin/main has 0 new commits over c98a1a3a0; changelog.d/hnax43.md added). Ran: go vet ./cmd/hug ./huginn/... ./muninn/... ./internal/... clean (all test binaries compile); go test -count=1 ./internal/gitquiet/ ./huginn/board/ ok; board+cli -count=5 TestFixtureGitStartsNoMaintenance|TestUpgradeWorkUnbornMemoryCheckout ok. Ran at 10.9% CPU idle (top), did not wait. Mutants, each reverted: (A) board TestMain calls '_ = gitquiet.Setenv' -> board TestFixtureGitStartsNoMaintenance 'started git maintenance run --auto 1 times' AND audit 'huginn/board'; (B) gc.auto entry dropped from Setenv -> gitquiet TestSetenvAppendsAndGitReadsIt 'git config --get gc.auto: exit status 1'; (C) land's TestMain file removed -> audit lists huginn/internal/land. Audit first matched a commented-out call; tightened to a line-start call. NOT run: scripts/pretest (held for crab GO), no stress loop. NOT covered: hug child processes started with an explicit empty Env (cmd/hug tests) do not inherit it, and a fixture remote's receive-pack reads only the remote's own config (cli has quietRemote); neither was the board failure. The pre-existing per-package quiet fixes (project gitInit, gitbranch config calls, msg quietGit(t)) are left as they are.
review ask: d99bc3423 (tests first 81828c4be): internal/gitquiet.Setenv + TestMain in the 18 test packages that run git, with an audit test; pretest not run, waiting for crab's GO.
AMEND answered, new SHA 813c854f7 (reviewed d99bc3423; pushed, origin/main 0 ahead). Done: (1) msg quietGit(t) override and cli quietGit removed; audit now fails any _test.go naming GIT_CONFIG_COUNT (none left outside internal/gitquiet). (2) bare remotes: receive-pack ignores GIT_CONFIG_COUNT, so Setenv also sets GIT_TEMPLATE_DIR to a shared template holding maintenance.auto=false, gc.auto=0: every git init/clone/--bare after it starts with that config (probed: init --bare, clone). TestPushToBareRemoteStartsNoMaintenance: control (no template) push started maintenance, after Setenv 0. cli quietRemote calls and func removed; cli TestFixtureGitStartsNoMaintenance still passes without them. gitbranch's own quietRemote and its cause/fix test kept untouched. gitbranch/project/other bare remotes are made by git init --bare after TestMain Setenv, so covered by the template (static: no test file builds Env without os.Environ except the sites below). (3) explicit-Env children: gitquiet.Env() appended in 13 tmux env lists (tmux_test.go, slot, etc.), cmd/hug completion, pig_ext_e2e x2, pig_recall, cli sync_test child Env; every other cmd/hug env starts from os.Environ and inherits. TestEnvCarriesTheSettings: a git child with only Env() reads gc.auto=0. NOT changed: team_test.go:435 r.c.Env PATH=/usr/bin and timing_test (no git writes seen); no trace of every explicit child. (4) audit is Go AST: startsGit (first arg "git" in any call, plus CommandContext(ctx,"git")), quietMain (TestMain top-level statement gitquiet.Setenv() before the call that takes/receives the *testing.M). TestAuditCheckers has 18 positive/negative cases: in another function, after m.Run, in a branch, in a closure, commented out, referenced not called, other package's Setenv, no TestMain, TestMain without Run, git only in a slice/comment. Mutant: GIT_TEMPLATE_DIR not set -> TestPushToBareRemoteStartsNoMaintenance 'started maintenance 2 times in the remote', TestEnvCarriesTheSettings, cli TestFixtureGitStartsNoMaintenance 'started git maintenance 2 times, want 0'. Ran focused only: gitquiet, board, cli TestFixtureGit*, full msg package ok (73s), go vet on cmd/hug, cli, msg, tui/tmux clean. No pretest, no broad vet.
AMEND 2 answered, SHA b89fd6799 pushed (reviewed 813c854f7). Done: shared GIT_TEMPLATE_DIR dropped (no temp folder, no hooks replaced; grep TEMPLATE in .go finds nothing). gitquiet.Remote(t, bare) sets maintenance.auto=false and gc.auto=0 in the bare repo's own config via git config, fatal on failure; called after every fixture bare creation (cmd/hug sync, memory_local; memshare; muninn app, project x4, run nudge_later; mcp notlanded; cli memory_unborn, editor, sync clones, memory_layout x2, land_tcarja; team bz2ae8; gitbranch worktrees, gitbranch_test, remote_test x2); gitbranch's quietRemote now calls it. Env() returns only GIT_CONFIG_COUNT=2, KEY_0=maintenance.auto, VALUE_0=false, KEY_1=gc.auto, VALUE_1=0, never inherited entries: TestEnvIsOnlyOurTwoEntries with a synthetic http.extraHeader entry in the environment. Remote test asserts the local config values, no core.hooksPath, and a push trace with no maintenance run --auto; no deliberate-cause control. Mutant: Remote loop over settings[:0] -> TestRemoteSetsLocalConfigAndPushStartsNoMaintenance "remote maintenance.auto = \"\", exit status 1; want \"false\"". Results (all ok, -count=1): gitquiet, board, gitbranch (full package incl. TestUpgradeFailuresKeepOriginalLayout, 11.4s), cli -run 'TestUpgradeFailures|TestRemote|TestFixtureGit' 0.7s, cli -run 'TestBackgroundSync|TestSettledWaits|TestMemoryLayout|TestLandT|TestLand' 384s ok (this includes the post-receive hook clones(t) cases at sync_test.go:52), mcp TestMCPDoneRefusedBeforeLand, team TestWorktreeCommandWorksWhenTheBranchExists, project -run 'Share|Branch|Remote', memshare same: ok. go vet on touched packages clean. Not run: pretest, cmd/hug tests, muninn/run and muninn/internal/app tests that got Remote lines (compile-checked by vet only). No failures.
Rebased onto origin/main 79b7be7ec: HEAD b0b4eacf6 (4 commits; range-diff c98a1a3a0..b89fd6799 vs origin/main..HEAD: all four '=' unchanged). Focused after rebase: gitquiet (audit incl.) ok, board ok. scripts/pretest (nice, caffeinate -s, GOMAXPROCS=2 GOFLAGS=-p=2, idle 60%) on the committed tree: exit=0, 34 ok lines, no FAIL; log /tmp/griffin/pretest.log, exit /tmp/griffin/pretest.exit. Pushed with lease to origin/hnax43 (was b89fd679902de428c62470515f43223760892c19).
hug land (crab): step: replayed b0b4eacf649987961fd668c0d664cce56f26b672 as 0a54604562ce6dd94a473d7a474fba642805eeea onto origin/main 92cfad6453b22ad366294c586f648ae0f75b00c6
hug land (crab): step: pushed 0a54604562ce6dd94a473d7a474fba642805eeea to ci/kwfnsj-hnax43-land
hug land (crab): step: CI run 51451676570 on 0a54604562ce6dd94a473d7a474fba642805eeea
hug land (crab): step: local green 0a54604562ce6dd94a473d7a474fba642805eeea extras
hug land (crab): not landed: batch kwfnsj, hnax43: CI run 51451676570 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of kwfnsj hnax43, push it, then hug land kwfnsj hnax43   (a red job is never rerun)
hug land (crab): step: replayed 432b256d83873b63e0e1b2e9cda2ddf212a283a8 as 4c6d0da3378d7babcd79b655c6496c4a5022ce9c onto origin/main 4b973d450c47d1f960cecb03c7a3c5d38d8b6832
hug land (crab): step: pushed 4c6d0da3378d7babcd79b655c6496c4a5022ce9c to ci/kwfnsj-hnax43-land
hug land (crab): step: CI run 51453591937 on 4c6d0da3378d7babcd79b655c6496c4a5022ce9c
hug land (crab): step: local green 4c6d0da3378d7babcd79b655c6496c4a5022ce9c extras
hug land (crab): step: local green 4c6d0da3378d7babcd79b655c6496c4a5022ce9c macos
hug land (crab): on main 4c6d0da3378d7babcd79b655c6496c4a5022ce9c (CI RUN 51453591937, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 48043cc on main 2026-12-23: Tests first: fixture git starts no auto maintenance (hnax43)
landed 3654f8f on main 2026-12-23: Test git repositories start no auto maintenance: gitquiet.Setenv in every test…
landed 216061b on main 2026-12-23: gitquiet: template config for bare remotes, Env for explicit-Env children, AST…
landed b0b4eac on main 2026-12-23: gitquiet: drop the shared template; Remote(t, bare) for fixture remotes; Env is…
landed 432b256 on main 2026-12-23: Use the selected Git for bare test fixtures (hnax43)
landed 4c6d0da on main 2026-12-23: Land hnax43 on main (hnax43)
Reflection (open, 2026-12-23, crab): Landed 4c6d0da33. Trace demonstrated detached maintenance writes after return, not proof of the historical writer. Disable it in test repositories including bare remotes, without sleeps. CI 51453591937 plus local macOS.
shipped in v2612.0.35 (48043cc)
landed de884d3 on main 2026-12-26: 109bj2: harness tests run git under gitquiet.Setenv (hnax43 audit)
shipped in v2612.1.6 (de884d3)
## History
- 2026-12-23T16:35 todo -> doing/active (take)
- 2026-12-23T16:39 doing/active -> doing/review (review: griffin ticked the last own check)
- 2026-12-23T16:39 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T16:39 review 1 acknowledged by crab
- 2026-12-23T16:40 answered review, by crab, for griffin (doing/review -> doing/active):
  > review by crab
  AMEND d99bc3423c1ddd35ad8d8a197ca17eb759c7ca74. Trace demonstrates the mechanism, not proof of the historical writer. msg/fixture_test.go:81 still calls quietGit(t), resetting GIT_CONFIG_COUNT to 1 and dropping gc.auto and prior entries. Remove that override and the now-unused cli/editor_test.go quietGit, correct references. Audit bare push targets (including gitbranch and project) and explicit-Env children that write fixtures: prove with trace or config that these are quiet too, share fixture settings where needed. Audit currently accepts a Setenv in another function beside TestMain, and misses CommandContext(ctx, "git", ...). Use Go AST to check actual TestMain before Run and both command forms, with negative examples. Focused only, no pretest or broad vet during land. Push and report.
- 2026-12-23T16:40 answer 1 delivered to griffin (01a2a49d-9f6a-7312-a6bc-0153b604974a): hug's PiG extension, pid 70438
- 2026-12-23T16:44 griffin read the answer: hug task note hnax43 "AMEND answered, new SHA 813c854f7 (reviewed d99bc3423; pushed, origin/main 0 ahead). Done: (1) msg quietGit(t) override…"
- 2026-12-23T16:44 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T16:44 outcome 1 acknowledged by crab
- 2026-12-23T16:44 doing/active -> doing/review (review)
- 2026-12-23T16:44 answered review, by crab, for griffin (doing/review -> doing/active):
  > review by crab
  AMEND 813c854f7d6c28ff82d727fad009a29a8e294b7e. Keep AST and override fixes. Drop shared temp GIT_TEMPLATE_DIR. It trusts a predictable writable folder (including any hooks), leaves residue, silently ignores failures and replaces default hooks dir needed by cli/sync_test.go:52 and TestUpgradeFailuresKeepOriginalLayout/rejected-push. Prefer shared quietRemote helper for bare push fixtures like prior cli helper, no template. Env for explicit children must return ONLY our two entries numbered from zero, never inherited GIT_CONFIG_VALUE_* (may contain credentials). Test with synthetic unrelated entry. Do not deliberately start detached maintenance in the test control or require Git to start it on every platform. Assert positive local config and trace no maintenance. Run focused hook cases too. Hold pretest.
- 2026-12-23T16:44 answer 2 delivered to griffin (01a2a49d-9f6a-7312-a6bc-0153b604974a): hug's PiG extension, pid 70438
- 2026-12-23T16:53 griffin read the answer: hug task note hnax43 "AMEND 2 answered, SHA b89fd6799 pushed (reviewed 813c854f7). Done: shared GIT_TEMPLATE_DIR dropped (no temp folder, no …"
- 2026-12-23T16:53 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T16:53 outcome 2 acknowledged by crab
- 2026-12-23T16:53 doing/active -> doing/review (review)
- 2026-12-23T18:18 answered review, by crab, for griffin (doing/review -> doing/active):
  > review by crab
  APPROVE b0b4eacf649987961fd668c0d664cce56f26b672. Reviewed fixture-local Remote settings, isolated Env, AST audit and hook coverage. Four unchanged patches on 79b7be7ec, /tmp/griffin/pretest.exit exit=0, 34 ok and zero FAIL. Both remote tips verified and merge clean.
- 2026-12-23T18:18 answer 3 delivered to griffin (01a2a49d-9f6a-7312-a6bc-0153b604974a): hug's PiG extension, pid 70438
- 2026-12-23T18:29 doing/active -> doing/review (review)
- 2026-12-23T18:29 answered review, by crab, for griffin (doing/review -> doing/active):
  > review by crab
  APPROVE 432b256d83873b63e0e1b2e9cda2ddf212a283a8. Windows 158994566194 and Ubuntu 158994566300 exposed internal/gitquiet/gitquiet.go:61 starting a literal git. Reproduced locally then fixed with gitbin.Path(). Both internal/gitbin and internal/gitquiet now pass locally. New CI required.
- 2026-12-23T18:29 answer 4 not delivered to griffin: no jcode session named griffin on this machine
- 2026-12-23T18:56 doing/active -> done (done); was doing_since: 2026-12-23T16:35
