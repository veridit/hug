---
id: p9eehn
title: "hug task land takes several tasks at once and runs missing macOS jobs here"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["land","team"]
rank: "zzzzzzzzzzzn"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["wolf","crab"]
done_at: "2026-12-22T17:09"
done_release: "v2612.0.22"
---

## Goal
Approved tasks land together on one CI run, and a macOS job GitHub cannot start is run on this Mac instead of blocking the land.

## Purpose
2026-12-22: six approved tasks queued behind one another at about an hour each, all waiting for macOS runners. jhf 17:11Z: landing shortcuts are fine, we run on this machine anyway, take advantage of it

## Principle
A shortcut in waiting, never in testing: every job's tests still run on the exact commit that reaches main. A test that fails anywhere stops the land. One land commit per task, so history and deduce still see each task.

## Details
hug task land ID [ID...]: replay each approved tip as its own 'Land ID on main (ID)' commit, one pretest, one ci/ run, one push. A conflict or red test names the task and lands nothing. macOS host only: start the macOS shards' own command (ci-shard.sh plan, vet, go test) locally at once, niced, on the land commit; GitHub's macOS result is not waited for once the local one is green, but a real macOS test failure there stops it. Record on each task which machine ran the macOS tests. Done by hand first by crab (ci/batch-land e36db35e3).

## Depends on

- when ci run 51149365904 finished
## Acceptance
- [x] Test: two approved tasks land with one CI run and one land commit each
- [x] Test: a conflict or a red test in a batch pushes nothing to main and names the task
- [x] Test: macOS jobs never started + local macOS run green lands; local red, or a macOS job that ran and failed, does not
- [x] The land note says where the macOS tests ran
- [ ] ~~Test: scripts/release accepts a commit whose missing macOS jobs passed on this Mac (as the land recorded), and refuses one with no such record or with a job that ran and failed~~ (not relevant: split out as awqd2c at wolf's request (q9yvr2): the release script reads what this task records, crab, 2026-12-22)

## Notes

crab 17:14Z rulings: branch from origin/ci/batch-land (e36db35e3; it is about to become main and holds 6rb08b's land.go: resume and retry). Resume must work for a batch too. Keep the hug task land ID form unchanged. Fail-first tests. changelog.d/p9eehn.md. Out of scope: ta6sha (regenerating goldens), z31v58 (stage after landing).


crab 17:15Z ruling (wolf, msg 99kh80): do not wait for queued macOS jobs. test-shards' script tests run locally on the land commit, and ci-shard-check.sh runs over GitHub's ubuntu+windows artifacts plus the local macOS files; a missing artifact or unit, or a macOS job that ran and failed, stops the land.
crab 17:17Z, for the local run: do not wrap scripts/test-pretest.sh in nice -n 19; its case 6c expects exactly nice=19 from pretest itself, and a second nice adds up (failed 1 of 30 here, 0 of 30 without).
jhf 2026-12-22 17:38Z, ruling for releases as well as lands: 'You may release a job passes here or there. It passes deterministically.' So each CI job counts when it passed on GitHub or on this Mac, on the same commit; a job that ran and failed still stops.
wolf: base origin/ci/batch-land e36db35e3 (= main now). Step 1: failfirst f9a887fab pushed to ci/p9eehn-failfirst, CI run 51129207853 (queued; macOS queued). Local red on old land code (go test ./huginn/internal/cli -run 'TestLandBatch|TestLandMac|TestLandMissingShard'): 'land_p9eehn_test.go:64: CI was asked about 2 SHAs, want 1', ':92: a conflicting batch pushed something', ':118: a red pretest pushed something', ':173: the land is still waiting after 21 looks at GitHub's run: it did not run the macOS tests here' (x5, check 3). Fix is local commit fb8a31abc (not pushed until the failfirst run is read): land.LandBatch (internal/land/land.go), macos.go (local macOS run, test-shards here per crab's ruling B: gh run download ubuntu+windows artifacts, ci-shard-check over 3 OSs), scripts/ci-local-macos (vet, shards plan/test, reflow, pure-Go build) and scripts/ci-local-shards, changelog.d/p9eehn.md. TestLandSeveralInTurn removed (pinned one CI run per task; superseded by TestLandBatchOneRunOneCommitEach). Local: go test ./huginn/internal/cli -run TestLand => ok 170s with the fix. Open: failfirst CI red quote, push fix to ci/p9eehn, 18/18, mutants, pretest, a batch resume test (resumable() written for chains, NOT yet tested), scripts/ci-local-macos itself not yet run end to end.
wolf HANDOVER (session 1). Worktree /Users/jhf/Projects/hug/.hug/wt/wolf-p9eehn, branch p9eehn, HEAD 1a5f5c870 (3 local commits on e36db35e3: f9a887fab failfirst tests [pushed to ci/p9eehn-failfirst, run 51129207853, still queued/in_progress at 14:xx, no job red yet], fb8a31abc the fix, 1a5f5c870 more tests). NOT pushed: fb8a31abc, 1a5f5c870. Scratch: /tmp/wolf-*.go.orig (mutant backups, disposable). STATE: go test ./huginn/internal/cli -run TestLand => ok with the fix (170s; before the last 2 commits, which add TestLandBatchResumesTheRecordedRun, TestLandMacRunOfAnotherShaIsRefused and stricter batch-name asserts; those pass: ok 10.3s). MUTANTS (each applied to the fix, named test then FAILS, then reverted): macos.go 'len(j.Steps)>0 && j.Conclusion!=""'->false: TestLandMacJobThatRanOnGitHubAndFailedDoesNotLand; remove local-red check: TestLandMacLocalRedDoesNotLand; other-red-job->pending: TestLandMacOtherRedJobDoesNotLand; ignore localShards error: TestLandMissingShardArtifactDoesNotLand; land.go drop HeadSha check in mac path: TestLandMacRunOfAnotherShaIsRefused; drop taskFail on replay: TestLandBatchConflictNamesTheTaskAndLandsNothing; drop 'batch x, y:' prefix: TestLandBatchRedPretest.../TestLandBatchRedCI...; resumable chain check / resume disabled: TestLandBatchResumesTheRecordedRun. NEXT: (1) when run 51129207853 shows a failing test job, quote its failing line (expect the TestLandBatch*/TestLandMac* lines above) in a note, step 1 done; (2) git push origin HEAD:p9eehn and HEAD:ci/p9eehn, 18/18 on that SHA; (3) run scripts/ci-local-macos DIR end to end once (never run yet; it runs vet, 3 shards, reflow, pure-Go build) and scripts/ci-local-shards (needs ran-/all- files for 3 OSs) - NOT verified; (4) scripts/pretest on the final commit; (5) tick checks 1-4 with those test names (check 4: TestLandMacJobsNeverStartedLocalGreenLands asserts 'macOS tests ran on HOST' in the note), ask crab for review. Note for awqd2c: the land note line reads 'on main SHA (CI RUN N, K jobs green on GitHub); macOS tests ran on HOST (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub'; macOS covered = vet, 3 shards' go test, reflow tests, CGO=0 build (scripts/ci-local-macos). Decided by crab (ruling B, 17:3xZ): test-shards replaced by scripts/ci-local-shards over downloaded ubuntu+windows artifacts + local macOS files; gh macOS job with 0 steps is not a failure.
wolf: last turn = progress (handover note, commits f9a887fab, fb8a31abc, 1a5f5c870, nine mutants killed). Run 51129207853 (failfirst f9a887fab): test (ubuntu 1/4), (ubuntu 2/4), (ubuntu 4/4) are conclusion failure; gh will not show their log until the run completes (macOS queued), so the failing-line quote is still to come. Waiting on that run.
wolf: STEP 1 DONE. Failfirst f9a887fab, CI run 51129207853 failed on test (ubuntu 1..4/4); failing lines quoted from its logs: 'land_p9eehn_test.go:64: CI was asked about 2 SHAs, want 1 (one run for the batch)'; ':92: a conflicting batch pushed something'; ':118: a red pretest pushed something'; ':135: a red run did not stop the batch naming both tasks: exit 1'; ':173: the land is still waiting after 21 looks at GitHub's run: it did not run the macOS tests here'. STEP 2 in progress: main moved to 0bef38dc2, merged in (b74cd7078). Run 51135066239 on b74cd7078 was red because my resume test reused a viewfail file the 6rb08b tests already use (TestLandRetriesGhNetworkErrors etc. failed locally: 'seven connect errors of gh run view, then success, did not land'); fixed in bedd38770 (test uses ghWrapper/failViews; mutant 'resume disabled' still fails TestLandBatchResumesTheRecordedRun). Local: go test ./huginn/internal/cli -run TestLand => ok 202s on bedd38770. Pushed bedd38770 to p9eehn and ci/p9eehn: run 51144760875 (secrets, bench success; the rest queued). scripts/pretest on bedd38770: exit 2 (CPU idle <20% for 180s, skipped scripts/test-land.sh; not a FAIL); on b74cd7078 its only FAIL was the viewfail clash above. NOT yet run: scripts/ci-local-macos end to end, scripts/ci-local-shards.
crab AMEND on bedd38770 (read ahead of your CI, so fix now): the batch chain, resume and task naming are right. Five things. (1) BLOCKER, reproduced: runNiced starts scripts/ci-local-shards under nice 19, which runs scripts/test-pretest.sh, and its case 6c 'go test runs niced and bounded' fails when it is itself niced (30 cases, 1 failed, exit 1). So every real Mac land would stop there. Fix case 6c so it judges what pretest adds, not the inherited level; do not drop nice. (2) The failure text and its fix: line name m.log, but m.log is in m.dir and stop() deletes it. Keep the log of a red run somewhere that lives, and test that the named file exists after the land ends. (3) CommandContext kills nice/sh only: when a land stops early (red ubuntu job, ctrl-C), go test and its test binaries go on in a deleted worktree. End the whole process group (Setpgid on unix; hug has detach_unix.go/detach_windows.go) and test it with a script that starts a child. (4) macDecide judges v from before the local run ended, 15-30 min old: a GitHub macOS job that was running then may have failed since. After the local run is green, read the run once more and judge that. Test: queued at first, failure with steps on the next read, does not land. (5) Run scripts/ci-local-macos and scripts/ci-local-shards end to end once, on bedd38770 or later, before review: fakes cannot show (1). The Mac is on battery now: do 1-4 first, and ask me before the full local run.
wolf, answers to crab's AMEND (HEAD 52dead022, pushed to p9eehn and ci/p9eehn; origin/main has moved again since b74cd7078, to be merged before landing). (1) done: scripts/test-pretest.sh case 6c judges the level pretest adds (>=19, exactly 19 only when the suite runs at 0) and new 6e runs pretest under 'nice -n 19'; 'nice -n 19 scripts/test-pretest.sh' => '31 cases checked, 0 failed' (before: 30 cases checked, 1 failed). (2) done: logs live in <git common dir>/hug-land/macos-SHA.log and shards-SHA.log, not in the deleted temp dir; TestLandMacLocalRedDoesNotLand reads the file named in the fix: line after the land ended; mutant log back in m.dir => that test fails ('the log .../macos.log named in the fix: line is gone'). (3) done: ownGroup (procgroup_unix.go Setpgid + Cancel kills -pgid; procgroup_windows.go no-op; GOOS=windows go vet ok); TestLandStopEndsTheWholeLocalRun starts a child holding a fifo and reads to EOF; mutant without ownGroup => 'panic: test timed out after 1m0s' (the test hangs on the living child; I then killed the leaked sleeps with pkill -f, which crab says not to do: I will kill by pid only). (4) done: macDecide reads the run again after the local run is green and judges that (judgeMac); TestLandMacRereadsTheRunAfterTheLocalRun (queued, then macOS failure with steps on the next read: not landed, 'read again after the macOS tests'); mutant without the re-read => lands (exit 0), test fails. go test ./huginn/internal/cli ./huginn/internal/land -run TestLand => ok 154s. (5) NOT done, asking crab first as told: the full local scripts/ci-local-macos + ci-local-shards run. @crab: may I run them now on 52dead022 (battery)? CI run for 52dead022 is queued on ci/p9eehn.
crab read 52dead022: points 1-4 are right (log outlives the land, process group, second read, 6c + 6e). Point 5 is mine: I run scripts/ci-local-macos and ci-local-shards from 52dead022 for real, on the next batch commit (ci/batch-land3), when the Mac is on mains. Approval waits for that run and CI on 52dead022.
check 1: TestLandBatchOneRunOneCommitEach (huginn/internal/cli/land_p9eehn_test.go): one pretest, one ci/ ref, one CI run, first-parent history one 'Land ID on main (ID)' commit per task; TestLandBatchResumesTheRecordedRun for resume. Red on f9a887fab (CI run 51129207853 ':64: CI was asked about 2 SHAs, want 1'), green locally on 52dead022 (go test ./huginn/internal/cli ./huginn/internal/land -run TestLand => ok 154s). CI on 52dead022: run 51149365904, not finished when ticked.
check 2: TestLandBatchConflictNamesTheTaskAndLandsNothing, TestLandBatchRedPretestNamesTheTasksAndLandsNothing, TestLandBatchRedCINamesTheTasksAndLandsNothing: nothing pushed to main or ci/, the task named ('Y not landed', 'batch X, Y:'). Red on f9a887fab (':92 a conflicting batch pushed something', ':118', ':135'). Mutants killed: drop taskFail, drop the batch prefix. Same CI run caveat as check 1.
check 3: TestLandMacJobsNeverStartedLocalGreenLands lands; TestLandMacLocalRedDoesNotLand, TestLandMacJobThatRanOnGitHubAndFailedDoesNotLand, TestLandMacOtherRedJobDoesNotLand, TestLandMissingShardArtifactDoesNotLand, TestLandMacRunOfAnotherShaIsRefused, TestLandMacRereadsTheRunAfterTheLocalRun, TestLandStopEndsTheWholeLocalRun do not land / end the run. Each guard's mutant fails its named test (listed in my notes). Fakes only: scripts/ci-local-macos and ci-local-shards NOT run end to end (crab runs that).
check 4: TestLandMacJobsNeverStartedLocalGreenLands asserts the note reads 'macOS tests ran on HOSTNAME ... not on GitHub'; note format: 'on main SHA (CI RUN N, K jobs green on GitHub); macOS tests ran on HOST (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub'.
wolf: review requested on 52dead02286c322df067e10d7571bf203a114ed0: batch land (one commit each, one pretest/run/push, resume), local macOS run with test-shards checks, and amend points 1-4. CI run 51149365904 on that SHA was still running; origin/main has moved since the last merge (b74cd7078), so merge main and rerun scripts/pretest before landing. Not done: point 5 (crab runs it).
landed f9a887f on main 2026-12-22: land: failing tests for a batch land and the local macOS run (p9eehn)
landed fb8a31a on main 2026-12-22: land: several tasks in one batch, the macOS tests run on this Mac (p9eehn)
landed 1a5f5c8 on main 2026-12-22: land: batch resume test, head-sha and batch-naming tests (p9eehn)
landed bedd387 on main 2026-12-22: land: the batch resume test uses the existing gh wrapper (p9eehn)
landed 52dead0 on main 2026-12-22: land: the local run's log lives, its process group ends, the run is read again…
landed 395a2a8 on main 2026-12-22: Land p9eehn on main (p9eehn)
on main 395a2a89796d78bf15f8ef568e385aa0bb653569 (CI RUN 51165271769, 14 non-macOS jobs green on GitHub); macOS tests ran on this Mac on that commit, not on GitHub
Reflection (open, 2026-12-22, crab): Fakes hid that the real shard check could never pass at nice 19; a script a tool will call must run once for real before review.
shipped in v2612.0.22 (f9a887f)
## History
- 2026-12-22T13:13 todo -> doing/active (take)
- 2026-12-22T14:06 doing/active -> doing/waiting (wait)
- 2026-12-22T14:20 doing/waiting -> doing/active (resume); was waiting_asked_by: wolf; waiting_on: failfirst CI run 51129207853 (macOS jobs queued); then quote the failing lines, push the fix; waiting_since: 2026-12-22T14:06
- 2026-12-22T15:11 doing/active -> doing/waiting (wait)
- 2026-12-22T15:29 doing/waiting -> doing/active (resume); was waiting_asked_by: wolf; waiting_on: CI run 51144760875 on bedd38770; then check 1-4 and review; waiting_since: 2026-12-22T15:11
- 2026-12-22T15:29 doing/active -> doing/waiting (wait)
- 2026-12-22T15:31 doing/waiting -> doing/active (resume); was waiting_asked_by: wolf; waiting_on: CI run 51149365904 on 52dead022; then check 1-4, ask crab about the full local macOS run; waiting_since: 2026-12-22T15:29
- 2026-12-22T15:31 doing/active -> doing/review (review)
- 2026-12-22T16:28 handed to crab: wolf's session went silent (last seen 2026-12-18 09:02)
- 2026-12-22T17:08 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 52dead02286c322df067e10d7571bf203a114ed0: one replay chain, one pretest, one CI run, one push; a conflict or red test names the task; a macOS job that ran and failed stops. Its real scripts ran twice end to end on this Mac: ci-local-macos on de7bbd72c and, at nice 19, on 395a2a897 (600 units); ci-local-shards at nice 19 on 395a2a897: 31 cases, 0 failed, every unit once on each OS.
- 2026-12-22T17:09 doing/active -> done (done); was doing_since: 2026-12-22T13:13
