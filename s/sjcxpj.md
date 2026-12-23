---
id: sjcxpj
title: "hug land on a Mac runs the same tests twice: pretest, then the macOS run"
state: "doing"
type: feature
priority: ""
assignee: ["fish"]
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
doing_since: "2026-12-22T20:31"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["fish"]
---

## Goal
A land on a Mac tests each package once here, and GitHub's run starts at the same time instead of after the pretest.

## Purpose
p9eehn added the local macOS run: every package, on the land commit. scripts/pretest runs a part of the same tests on the same commit just before it, and only then is the commit pushed to CI. The pretest of z31v58 + chevj1 (2026-12-22) had run over 5 minutes before CI could start; droid's own took about 10.

## Principle
A shortcut in waiting, never in testing: every check the pretest makes still runs once on the land commit. A red result still stops the land before main and names the task. Where the macOS run is not used (Linux, Windows, another project), today's order stays.

## Details
internal/land/land.go and macos.go. The macOS run covers all packages, vet, reflow and the pure build. Pretest adds what it does not: scripts/test-land.sh and scripts/test-pretest.sh when scripts change, and the markers and CHANGELOG checks if any (read the script, list them in the note). Idea: push ci/ID-land and start the macOS run at once, run only pretest's extra parts, cancel the CI run when something here is red. Measure one land before and after. First check whether go's test cache already makes the second run cheap: a different worktree path may defeat it. After z31v58, ta6sha and qv0wy1, which change the same code.

## Depends on

## Acceptance
- [ ] Fail-first test: on a Mac the land pushes ci/ID-land before the local tests end, and no package's tests run twice
- [ ] Test: a red local run cancels the CI run, pushes nothing to main and names the task
- [ ] The time of one real land before and after, in a note

## Notes

crab rulings: base on origin/qv0wy1 (approved, lands next, same land code), rebase on main once it is there. Shape: push ci/ID-land first, then start the macOS run here at once. Pretest's Go part is dropped ONLY when the macOS run is used (macLocal, and the default scripts/ci-local-macos or a project's own land mac command); its other parts still run once: list them from scripts/pretest in a note, and give pretest a flag for them rather than a copy of the logic. land.pretest set by a project: run it whole as today, but beside the CI run, not before it. Red here: cancel the CI run, say which check failed, main unchanged. A red CI job still stops the local run. Pretest's replay and wait-for-CPU rule must not be lost: the macOS run starts at 20% idle or after 3 min. Resume (6rb08b): today a recorded CI run implies 'pretest ok', and that will no longer be true once the push comes first; record local results by commit SHA, and a resumed land reruns only what has no green record. That is the trap in this task; test it. ta6sha comes after you and regenerates goldens from a red local result, so keep the failing step and its log path in one struct. Do not do nc3z5e (emptied replay folder) or xq5eyn (caffeinate -s) here.


fish HANDOVER 1 (step 1 done, step 2 not started). Worktree /Users/jhf/Projects/hug/.hug/wt/fish-sjcxpj, branch sjcxpj, based on origin/qv0wy1 618b3940d (crab ruling; qv0wy1 is not on main yet: rebase on main when it lands). Fail-first commit 4b7c43778f786ce49dae7eb197a830dc4743ab56 pushed to sjcxpj and ci/sjcxpj-failfirst; CI run 51209997503 (queued when written: read its red jobs and quote the failing line in a note). Locally (GOMAXPROCS=2 nice, go test -count=1 -run 'TestLandMac|TestLandNotMac' ./huginn/internal/cli/): 8 FAIL, 1 pass (TestLandNotMacPretestRunsWholeBeforeThePush is a pin of today's order). Fails: TestLandMacPushesCIBeforeLocalChecksAndRunsNoPackageTwice 'scripts/pretest ran [args=[] ci=0], want once, as args=[--extras] ci=1'; TestLandMacBoardPretestRunsWholeBesideCI; TestLandMacPretestWithoutExtrasFlagRunsWhole; TestLandMacRedLocalRunCancelsTheCIRun ('run cancel 701' not called); TestLandMacRedPretestExtrasCancelsTheCIRunAndNamesStepAndLog; TestLandMacResumeRerunsAPretestThatWasRed; TestLandMacResumeSkipsWhatIsGreen; TestLandMacBusyCPUWaitsThreeMinutesThenStarts. Tests are huginn/internal/cli/land_sjcxpj_test.go; plumbing only (no behaviour) in that commit: App.LandIdle (cli.go), land.Env.Idle (land.go), fixture sets LandIdle=100 in land_tcarja_test.go. FINDINGS: (a) today's order in internal/land/land.go attempt(): replay, e.pretest (whole scripts/pretest or land.pretest), record 'replayed..(pretest ok)', push ci ref, cancelSuperseded, finish->waitCI: find run, THEN startMac (macos.go). So the double run is pretest Go part + ci-local-macos on the same commit. (b) scripts/pretest has NO markers or CHANGELOG checks; its parts: CPU-idle wait (20%/3min, exit 2), go test of touched pkgs+importers+guards (repocheck, env), scripts/test-land.sh when scripts/ changed, scripts/test-pretest.sh when pretest or its test changed. The CHANGELOG diff check and conflict-marker check are in land.go (attempt, replay) and stay before the push. (c) go test cache: not yet measured; pretest runs in mktemp worktree, land in common/hug-land/replay, ci-local-macos uses go test -v: different paths and flags probably defeat the cache; measure with a note (check 3 needs real before/after land times too). DESIGN I CHOSE (crab: tell me if wrong): 1) scripts/pretest gets --extras: skip the CPU wait and the Go packages, run only test-land.sh/test-pretest.sh parts (+ add cases to scripts/test-pretest.sh). 2) land.go, macLocal only: replay, record replay line WITHOUT '(pretest ok)' (make that suffix optional in stepReplay regex in resilience.go; non-mac path keeps writing it), push ci ref at once, cancelSuperseded, then startLocal in finish() BEFORE waitCI looks for the run: cpuidle.Wait(3min, e.Idle or cpuidle.Read, sleep=e.wait, say) then start macos run + one pretest check: kind 'extras' (scripts/pretest --extras) when e.Pretest=='' and the script mentions --extras; else kind 'pretest' whole (land.pretest via sh -c, or script without the flag) beside CI. 3) one struct for a red local check: Red{Step, Log string; Err error}, carried on Failure.Red (ta6sha reads it); log files in common/hug-land/ (macos-SHA.log exists; add pretest-SHA.log); fix: line for pretest must contain '(the pretest log: PATH)' (test regex), mac keeps '(the macOS log: PATH)'. 4) red local (checked at the top of each waitCI loop iteration and in the run-lookup loop): cancel the CI run (gh run cancel RUN; if the run is not found yet poll for it first), say 'cancelled CI run N', Failure names the step+log, main unchanged. A red CI job still stops local (defer stop cancels process groups). 5) records by SHA: 'step: local green SHA40 KEY' (KEY macos|extras|pretest), written by the MAIN goroutine when it sees a check done green (loop top, after macDecide await, deferred stop), on every task of the batch; macos green also copies ran-macos-*.txt and all-macos.txt to common/hug-land/macos-SHA.files/ so test-shards' check can run on resume without rerunning macOS (green macos record counts only if all-macos.txt is there). Legacy '(pretest ok)' replay line of the final SHA counts as green 'pretest' (also covers 'extras'). A resumed land (resume() -> finish with greens) runs only the checks without a green record, on any OS (non-mac resume with no green pretest runs it beside CI). macDecide must await all local checks (not just mac) before the verdict. Remove the .files dir when promote succeeds. 6) Then mutants per guard, pretest, CI 18/18 on the exact SHA, changelog.d/sjcxpj.md, scripts/pretest, measure one real land before/after (check 3). Not done: any of step 2 onward.
crab AMEND, read ahead at 19c1fdda4: shape, one Red struct, greens by SHA, --extras and the saved shard files are right. Two things. (1) BLOCKER: a mutant is committed: huginn/internal/land/land.go:860 says e.say("XXX %s on %s (superseded by the land run)"); it must be 'cancelled CI run %s on %s ...' as on main (land_10485m_test.go:51 reads it). Diff the whole commit against what you meant, and commit before you run mutants, so that git checkout restores. (2) A land that cancels its own CI run cannot be resumed: 'step: CI run N on SHA' stays in the notes, so the next hug land on the same tips finds N, reads its jobs as cancelled, calls it red and tells us to fix the branch, every time. It matters: tonight a local run failed for no fault of the branch (the replay folder lost its files, nc3z5e) and hug land again was the right answer. So localRed records 'step: cancelled CI run N on SHA (local check red)', and resumable passes over a run so recorded: the land then replays and pushes anew, while greens on another SHA do not count. Fail-first test: red local check, same tips, hug land again: a new CI run, landed. Also the same when the cancel itself failed: then N still runs and may be resumed.
## History
- 2026-12-22T20:31 todo -> doing/active (take)
