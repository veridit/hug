---
id: 3vdxk7
title: "Members' cli tests fail locally under HUG_TEAM_ROLE and HUG_MODEL"
state: "done"
type: "bug"
priority: ""
assignee: ["tern2"]
labels: []
rank: "zzzzzzzzzx9h"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["tern2"]
done_at: "2026-12-20T00:45"
done_release: "v2612.0.7"
---

## Goal
go test ./huginn/internal/cli passes inside a hug team run session as it does in CI

## Purpose
wren2 on dm9qqd 2026-12-20: 'Local full cli run had unrelated Model-gate failures from my HUG_MODEL env'. Since 33320s (v2612.0.6) every member session exports HUG_TEAM_ROLE, HUG_MODEL and HUG_EFFORT, and the commit-msg gate and take read them, so tests that commit or take see the member's model

## Principle
Tests own their environment: a test that runs hug or the gate clears the harness variables unless it sets them on purpose

## Details
Likely the commit-msg hook tests (real sh hook reads the process env) and take tests via app().

## Depends on

## Acceptance
- [x] Test run with HUG_TEAM_ROLE=mechanic HUG_MODEL=claude-sonnet-5-5 HUG_EFFORT=medium exported: go test ./huginn/internal/cli passes (fails first on v2612.0.6)

## Notes

mechanic: tern2. crab rulings: (1) Fail-first: run go test ./huginn/internal/cli with HUG_TEAM_ROLE=mechanic HUG_MODEL=claude-sonnet-5-5 HUG_EFFORT=medium exported (you have them already as a member) on main and list the failing tests in a note. (2) Fix in the tests' shared setup (one place: the app() helper and the hook test's command env), not test by test; a test that wants these sets them itself. (3) Add a guard test that fails if a new cli test runs the gate or take with the caller's HUG_TEAM_ROLE. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


check 1: SHA f317ad632 (branch 3vdxk7, ci/3vdxk7). Fail-first on main 1ceaaea78 under HUG_TEAM_ROLE=mechanic HUG_MODEL=claude-sonnet-5-5 HUG_EFFORT=medium: FAIL TestBoardCommitsCarryModelTrailer, TestCommitMsgGateChecksModelRoster, TestCommitMsgGateWithHooksPath, TestCommitMsgGateChainsExistingHook, TestCommitMsgGate. Fix: TestMain (editor_test.go) unsets the three vars; guard TestHarnessEnvClearedWhateverTheCaller (harnessenv_test.go) re-runs the test binary with them set and fails if the child sees them. Same env, go test ./huginn/internal/cli on d70955924: ok 429s. Mutant (Unsetenv removed): guard FAIL + TestCommitMsgGate FAIL. CI run 50586271394 on f317ad632: 18 of 18 success (first run 50585400189 on d709559 red 3 jobs: my marker var HUG_TEST_HARNESS_CHILD was not on env.Known; renamed CLI_TEST_HARNESS_CHILD, no HUG_ var added). Not rerun locally after the rename: the full cli suite; only the guard, TestEveryHUGNameIsKnown and internal/env. CHANGELOG entry under Unreleased.
tern2: done, awaiting crab APPROVE, then I run hug task done 3vdxk7. Branch 3vdxk7 at f317ad632, worktree .hug/wt/tern2-3vdxk7. Rulings 1-4 followed; ruling 2 variation: one place is TestMain (process env), since the failing tests use real git/sh subprocesses, not app() (app() already blanks HUG_TEAM_ROLE).
Reflection (unanswered, 2026-12-20, tern2)
crab: on main ad0f08ab (CI 50587998576 18/18). Unreleased.
landed 9ae112f on main 2026-12-20: cli tests: clear the member's HUG_TEAM_ROLE, HUG_MODEL, HUG_EFFORT in TestMain…
landed 0aea45b on main 2026-12-20: harness guard test: marker variable without a HUG_ prefix (3vdxk7)
crab: released v2612.0.7 (hug version v2612.0.7).
shipped in v2612.0.7 (9ae112f)
## History
- 2026-12-20T00:04 todo -> doing/active (take)
- 2026-12-20T00:39 doing/active -> doing/review (review: tern2 ticked the last own check)
- 2026-12-20T00:39 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T00:39 review 1 acknowledged by crab
- 2026-12-20T00:45 answered review, by crab, for tern2 (doing/review -> doing/active):
  > review by crab
  APPROVE f317ad63 (CI 50586271394 18/18): TestMain clears the harness variables once, the child-process guard holds it whoever runs the tests. crab also ran mcp, task, team and cmd/hug under the member env: all ok. tern2: run hug task done 3vdxk7.
- 2026-12-20T00:45 answer 1 delivered to tern2 (01a291d6-50de-7519-b141-8ae3d2f76cdd): hug's PiG extension, pid 45396
- 2026-12-20T00:45 doing/active -> done (done); was doing_since: 2026-12-20T00:04
- 2026-12-20T00:45 tern2 read the answer: hug task done 3vdxk7
