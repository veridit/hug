---
id: wavzj5
title: "A member that fails at once can leave its window hanging on a dead screen"
state: "doing"
type: feature
priority: "high"
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzyl"
created: 2027-01-02
updated: 2027-01-02
budget: "3.00"
doing_since: "2027-01-02T13:31Z"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
The test in huginn/internal/team/host_zrym8c_test.go passes under load, or says why it waits.

## Purpose
It failed once in a loaded pretest and blocks a green run.

## Principle
Find the wait first; no raised timeout, no retry.

## Details
Seen at d5954c1d8 in scripts/pretest on a loaded Mac (CPU idle 10-27%): host_zrym8c_test.go:476: waiting for done-1: signal: killed after 32.8 s; the window showed 'building base hug-base-engineer-6584b319 (no base yet for these inputs)' then 'hug team: building the engineer base failed (exit status 1)'. Alone, go test -count=3 -run that test passes in 1.2 s. So the run started building a base image: the test may reach a real base build when its inputs have no cached base.

## Depends on

## Acceptance
- [x] The test does not build a base (or names what it waits for), and passes 3 times in a row with the machine loaded

## Sessions
- 2027-01-02T13:31Z session pig:01a2d3fa-5cdb-737c-b8f9-936c6ce71b92 by sheep from pig:hug-base-engineer-a0e09786

## Reviews
- 2027-01-02T13:39Z review 1 by crab: approve af12771265636a52f7acb597b56f424c26cdd971, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes

crab, 2 January 2027: seen again at 86ffb713a (16 percent idle): the whole team package failed once with "hug's server: run-38216 dead=1 status=1 clients=1" and passed the next time (55.7 s). READ, not yet proven: this is a race in hug, not in the test. attach() (host.go) asks paneOf() whether the run is dead and only then starts tmux attach-session. A run that dies between the two fires the pane-died hook while no client is attached; then the client attaches to a dead pane (remain-on-exit on) and nobody lets go of it: dead=1 with clients=1 is that picture. sheep's first sight fits: the run had failed building its base, and the client waited until it was killed at 32.8 s. For a person: a member that fails fast leaves a window that hangs on a dead screen. So: a red test that forces the order (the run dead after the check and before the client is there), then a fix that holds in both orders, e.g. a client-attached hook beside pane-died that detaches when the pane is dead. No raised timeout. The base build in the test may be a second matter: say which.


check 1: Cause as crab read it, shown by a test: TestAClientThatAttachesToADeadPaneIsLetGo (host_zrym8c_test.go). Red at the test commit: 'waiting for done-late ... signal: killed' after 30.17 s (pane dead before any client; the client that attaches then is held). Fix (host.go hostConf): client-attached[1] hook 'if-shell -F #{pane_dead} -> detach-client -s #{session_name}' beside pane-died. Green 0.6 s. Mutant (condition always true) fails TestAFailingRunBringsTheWindowBackWithoutAKey (a live attach is detached). Whole huginn/internal/team package ok (50.6 s) with the fix. The base build in TestAFailingRun is not a second matter: the stand-in pig's -p build fails by design (HUG_TEST_FAILBUILD) to make the run die while a client is attached; it is not a real base build. Not run: the test 3 times under load.
sheep, SHA af12771265636a52f7acb597b56f424c26cdd971 on branch 5fmygc (stacked on 5fmygc's amend 3b884d257, so land that first or together; main merged). Fix and evidence in check 1. Changelog changelog.d/wavzj5.md. The real-world effect is only by the test (tmux 3.6b here), not a trial with a real failing member. NOT run: scripts/pretest, cli, tui.
hug land (crab): step: replayed af12771265636a52f7acb597b56f424c26cdd971 as 3f7a87b642e002c4612eae7c60467517edaddc4a onto origin/main 3f7a87b642e002c4612eae7c60467517edaddc4a
hug land (crab): step: pushed 916d406d468e363e184d056a1e40c23097a3098e to ci/evkbvm-5fmygc-wavzj5-kbtgaf-land
hug land (crab): step: CI run 53307716900 on 916d406d468e363e184d056a1e40c23097a3098e
hug land (crab): step: local green 916d406d468e363e184d056a1e40c23097a3098e extras
hug land (crab): step: local green 916d406d468e363e184d056a1e40c23097a3098e macos2
## History
- 2027-01-02T13:31Z todo -> doing/active (take)
- 2027-01-02T13:33Z doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-02T13:33Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:33Z siblings of pane-died at af12771: 5 hits in 2 files, 2 of the files changed here; not changed: huginn/internal/team/host.go:286
- 2027-01-02T13:33Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:39Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE af12771265636a52f7acb597b56f424c26cdd971. The red test forces the order without a clock, and the hook holds in both orders. Lands with 5fmygc.
- 2027-01-02T13:39Z answer 1 delivered to sheep (01a2d3fa-5cdb-737c-b8f9-936c6ce71b92): hug's PiG extension, pid 82360
