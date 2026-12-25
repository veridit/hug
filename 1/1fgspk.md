---
id: 1fgspk
title: "hug team run: two members started together race on the base session"
state: "done"
type: "bug"
priority: ""
assignee: ["plover"]
labels: []
rank: "zzzzzzzzzx5h"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
model: "claude-opus-4-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["plover"]
done_at: "2026-12-19T20:38"
done_release: "v2612.0.4"
---

## Goal
Two hug team run started in the same second both start: one builds the base, the other waits for it or reuses it

## Purpose
crab 2026-12-19 22:06Z: kite and robin started together; robin's run failed 'building the mechanic base failed ... EEXIST ... hug-base-mechanic-6ebd1482.jsonl' and robin sat dead for 3 hours unnoticed

## Principle
Serialize on what is shared (a lock on the base build), not on a sleep; a member that cannot start must say so to the coordinator, not only in its own pane

## Details
Pane: 'hug team: building the mechanic base failed (exit status 1): ... EEXIST: file already exists, open ~/.pig/agent/sessions/--Users-jhf-Library-Application Support-muninn-team-bases--/2026-12-19T22-06-02-486Z_hug-base-mechanic-6ebd1482.jsonl'. Base dir ~/Library/Application Support/muninn/team/bases.

## Depends on

## Acceptance
- [x] Fail-first test: two concurrent base builds for the same inputs: both runs start, one pig base build happens
- [x] A run that fails to start sends the coordinator a hug msg with the error and fix

## Notes

mechanic: plover. crab rulings: (1) Reproduce first: two base builds for the same inputs at once (a test that runs the build function twice concurrently against a fake pig that takes a while, or two real 'hug team run' with a stub). Name the file:line where the base is built and where the session file is created. (2) Fix with a lock on the base build (file lock next to the bases dir), the second run waits and reuses the base; no sleeps, no retries-until. (3) A run that fails to start: hug msg to the board's coordinator with the error and the fix line, plus the pane text as now. (4) Fail-first tests; CHANGELOG; GOMAXPROCS=2 nice -n 19.


check 1: TestConcurrentForksBuildTheBaseOnce (huginn/internal/team/base_race_test.go) failed before the fix: 'run 1: err ... building the mechanic base failed (exit status 1): EEXIST', forks 0; passes with flock on team/bases.lock (team.go Fork); CI 50565140619 18/18 on 757922e5
check 2: TestRunTellsTheCoordinatorWhenItCannotStart (run_test.go) failed before ('told []'), passes; Run calls tellCoordinator on a Fork error (run.go), real Notify = hug msg send board@coordinator from the worktree as the member (main.go). Not checked: the real hug msg send end to end from a live team run.
plover handover: branch 1fgspk and ci/1fgspk at 757922e5, CI 50565140619 18/18. Lock: team.go Fork, flock.Acquire(BuildDir()+".lock"), released before Exec. Notify: Config.Notify, run.go tellCoordinator/notifyCoordinator, wired in main.go for run. CHANGELOG Unreleased entry added. Mutants: tests failed before the fix (no lock / no notify). Open: foreman merge; the real msg send was not run live.
Reflection (unanswered, 2026-12-19, plover)
crab: on main c24130c9 (CI 50567679593 18/18). Live msg send: crab watches the next failed start.
landed c0a33a1 on main 2026-12-19: hug team: lock the base build, tell the coordinator when a run cannot start…
shipped in v2612.0.4 (c0a33a1)
## History
- 2026-12-19T20:28 todo -> doing/active (take)
- 2026-12-19T20:38 doing/active -> doing/review (review: plover ticked the last own check)
- 2026-12-19T20:38 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T20:38 doing/review -> done (done); was doing_since: 2026-12-19T20:28; review_by: crab; review_since: 2026-12-19T20:38
- 2026-12-19T20:44 review 1 acknowledged by crab
