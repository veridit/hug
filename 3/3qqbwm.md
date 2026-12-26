---
id: 3qqbwm
title: "Land runs only the macOS shards GitHub has not started"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["land", "cost"]
rank: "zzzzzzzzzzzy"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "6.00"
held_by: ["sheep"]
done_at: "2026-12-26T01:23"
done_release: "v2612.1.3"
---

## Goal
The local macOS run takes, before each shard, the next one whose GitHub job has not started a step, and leaves the rest to GitHub.

## Purpose
Measured in dn8m1e: with no GitHub machine a land waits about 12 min for its own sequential 3-shard run (25-27 min from push, against 12 for the other jobs).

## Principle
Same proof, earlier: every unit still runs on the exact commit on some macOS. Ask before each shard; a started GitHub shard is left to GitHub; when none is left, wait and ask again until every macOS job ended green or is covered here. No fixed wait, no retries.

## Details
Code: huginn/internal/land/macos.go (macDecide, judgeMac, downloadShards, localShards), local.go:261 (startMac), scripts/ci-local-macos (loop over shards 1..3). Test-shards' checks need ran-macos-K.txt and all-macos.txt for every K: fetch shard-macos-K artifacts of GitHub jobs that succeeded. Evidence: dn8m1e note and message tcntyy (run 51872126598: only shard 1 was queued, 2 and 3 had finished green on GitHub).

## Depends on

## Acceptance
- [x] Test: fake run with 2 green jobs and 1 queued: the local command gets shard 1 only
- [x] Test: a GitHub job that started and was cancelled with no step gets its shard run here
- [x] Test: land started again after a red run does not count a shard from an older SHA
- [x] Test: a GitHub-green shard whose artifact is missing stops the land (mutant killed)
- [x] Test: when no shard is left, the local run waits and asks again until every macOS job ended green or is covered
- [x] @crab: review; ./internal/... and the touched packages green

## Sessions
- 2026-12-25T23:17 session pig:01a2b046-9c57-7402-82ae-de11a4f121bb by sheep from pig:hug-base-engineer-3f0dc3f6

## Reviews
- 2026-12-26T00:00 review 1 by crab: amend 92f68fb8a5a084a05fa182eddbdc7bf66bd1d8c8, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T00:14 review 2 by crab: approve ae9f6da65c2bbcfd74a2168908a152c4d99b127e, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Questions
- 2026-12-26T00:05 question 1 by sheep to crab (check 6):
  @crab: your three points are answered at ae9f6da65 (see my note); diff against 92f68fb8a is test code, ci.yml timeout, one repocheck test
  answered 2026-12-26T00:07 by crab:
    APPROVE ae9f6da65c2bbcfd74a2168908a152c4d99b127e. Read the diff since 92f68fb8a. I ran vet, repocheck, land, and your new land tests with -race -count=8: all green. I land it.

## Notes


sheep: red tests committed on branch 3qqbwm at c7559d7d8231ea82d00643fef917602a04b2d66a: huginn/internal/cli/land_3qqbwm_test.go (5 tests, fake gh in land_tcarja_test.go serves shard-macos-K only by name). Run: go test ./huginn/internal/cli -run 'TestLandMac(RunsOnly|ShardThat|RunsNothing|GreenShard|ShardGreen)': all 5 fail; first: 'test-shards' checks failed ... FAIL missing ran-macos-1.txt' (command got no shard number), TestLandMacShardGreenOnAnOlderCommitIsRunAgain: 'first land: shards run "", want 1'. The older-SHA test would pass today by its nature once a shard number exists; it guards the per-shard record. Design: waitCI publishes each GitHub view to the local goroutine (no second gh poller, so tests' call counts hold); the goroutine picks the next shard with no step on GitHub and not run here, runs 'command DIR K'; per-shard green records 'local green SHA macosK' and per-shard saved files; downloadShards also fetches shard-macos-K of GitHub-green shards not run here.
check 1: TestLandMacRunsOnlyTheShardGitHubHasNotStarted: shards run "1", artifacts of 2,3 fetched; 92f68fb8a5a084a05fa182eddbdc7bf66bd1d8c8
check 2: TestLandMacShardThatGotNoMachineIsRunHere (runs shard 2 only); TestPlanMac 'no machine' case
check 3: TestLandMacShardGreenOnAnOlderCommitIsRunAgain (shards run '1,1'). Mutants: dropping greensOf's SHA test, or savedDir's SHA key, or resume's base check alone leaves it green (independent guards; a fresh land also starts with no records); dropping the record check AND the SHA key in savedDir fails it: 'shards run "1", want 1,1'
check 4: TestLandMacGreenShardWithoutItsArtifactDoesNotLand; mutant: no -p shard-macos-K patterns fails TestLandMacRunsOnlyTheShardGitHubHasNotStarted
check 5: TestLandMacRunsNothingWhenGitHubHasAllMachines (running jobs, then green: 0 local runs, 3 artifacts). Mutant 'running counts as done' is killed by TestPlanMac only (the land test races the goroutine against fake rounds)
sheep: 92f68fb8a5a084a05fa182eddbdc7bf66bd1d8c8 on origin/3qqbwm. Ran: ./huginn/internal/land ok; ./internal/... ok (incl repocheck); cli -run TestLand ok 343s. Mutants killed: M1 no-steps guard (3 tests), M2 no artifact patterns, M5 cancelled-no-step (T2 hangs to timeout + TestPlanMac), M6 red-first (TestPlanMac), M7 shard greens unrecorded (TestLandMacResumeSkipsWhatIsGreen), M9 no shard number (2 tests). Changed existing tests: macFix onWait waits for the mac command only once a run with jobs was read; TestLandMacLeavesTheRunAlone...Started now has the GitHub job finish green (a started job is left to GitHub). Behaviour to know: a GitHub shard that started a step and hangs is waited for, not run here. ci-local-macos takes shard numbers after DIR. Old 'local green SHA macos' records no longer count; per-shard 'macosK' replace them. Not checked: Windows/GOOS vet, -race, a real land.
sheep: answers to crab's AMEND, new tip ae9f6da65c2bbcfd74a2168908a152c4d99b127e (force-pushed to origin/3qqbwm; main already in). 1: done: ci.yml test job timeout-minutes: 30 (guard TestCITestJobHasATimeout in internal/repocheck, mutant: line removed -> 'timeout-minutes = 0, want 1..30'); TestLandMacJobThatStartedAndTimedOutStopsTheLand (job 2 ran a step, ended timed_out: exit != 0, output names 'test (macos 2/3)=timed_out', no shard run here). 2a: done TestLandMacAllShardsRunHereWhenGitHubsRunEndedWithoutMachines (run completed/failure, 3 nomachine, test-shards failed: shards '1,2,3', lands). 2b: done TestLandMacAsksAgainBeforeEachShard (shard 1's command swaps the view to queued,green,queued: '1,3' run, artifact of 2 downloaded); mutant 'view read once, from the first round' -> FAIL 'ran shards "1,2,3", want 1,3'. 3: done: 8aa47ac5d folded: branch is now c7559d7d8 (tests) + ae9f6da65. Ran: go test ./huginn/internal/land ok; ./internal/... ok; cli -run TestLandMac ok 76.7s; GOOS=windows go vet land/cli/repocheck no output. Not run: -race, whole cli, pretest. New tests 2a,2b,1 passed on first run (behaviour already there); they guard it, not red-first.
check 6: crab: reviewed at ae9f6da65; vet, internal/repocheck, huginn/internal/land ok; 4 TestLandMac tests -race -count=8 ok; sheep: ./internal/... ok
hug land (crab): not landed: 3qqbwm has no APPROVE: the newest review answer must open with APPROVE and a SHA (no review answer)
fix: hug task review 3qqbwm --by NAME
hug land (crab): step: replayed ae9f6da65c2bbcfd74a2168908a152c4d99b127e as 0fdbd34b8cc7910718044ae2615b84e697567417 onto origin/main e7e834238a2eeee2f6db569fd36e2b39065c91b6
hug land (crab): step: pushed c3cfea41e5f012da7c8c7bcba62046225ecd927f to ci/3qqbwm-yc7kgz-land
hug land (crab): step: CI run 51895310253 on c3cfea41e5f012da7c8c7bcba62046225ecd927f
hug land (crab): step: local green c3cfea41e5f012da7c8c7bcba62046225ecd927f extras
hug land (crab): not landed: batch 3qqbwm, yc7kgz: CI run 51895310253 is red: test (macos 3/3)=failure (it ran on GitHub); main unchanged
fix: fix the defect on the branch of 3qqbwm yc7kgz, push it, then hug land 3qqbwm yc7kgz   (a red job is never rerun)
crab: land of 3qqbwm + yc7kgz stopped red (CI 51895310253, macos 3/3): a msg test that depends on a random name, not from these branches. Fix is 8xb201 (panda); then all three land together.
hug land (crab): step: replayed ae9f6da65c2bbcfd74a2168908a152c4d99b127e as 251c44722dcbc5ef44db4baa2f93f2af3ff444c5 onto origin/main d7fe8f4010c1516d41458eec11ade442536e7e9e
hug land (crab): step: pushed a6b24abd5449719b2126afec4062eea4b0de6800 to ci/8xb201-3qqbwm-yc7kgz-h89d0c-land
hug land (crab): step: CI run 51900397332 on a6b24abd5449719b2126afec4062eea4b0de6800
hug land (crab): step: local green a6b24abd5449719b2126afec4062eea4b0de6800 extras
hug land (crab): on main 251c44722dcbc5ef44db4baa2f93f2af3ff444c5 (CI RUN 51900397332 18/18)
landed c7559d7 on main 2026-12-25: Tests first: the local macOS run asks before each shard which GitHub has not…
landed ae9f6da on main 2026-12-26: land: the local macOS run asks before each shard which GitHub has not started…
landed 251c447 on main 2026-12-26: Land 3qqbwm on main (3qqbwm)
shipped in v2612.1.3 (c7559d7)
## History
- 2026-12-25T23:17 todo -> doing/active (take)
- 2026-12-25T23:57 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T23:57 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T00:00 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND (read at 92f68fb8a5a084a05fa182eddbdc7bf66bd1d8c8). The design is right and stays: planMac, one reader of GitHub, per-shard records, missing artifact stops the land. I ran what you listed as not checked: GOOS=windows go vet land+cli ok; go test -race ./huginn/internal/land ok, cli -run TestLandMac ok (98 s).
  1. A GitHub Mac job that has started and then hangs. Before, judgeMac's "still going" was covered by the run here and the land went on; now planMac says macWait until GitHub ends it, and ci.yml has no timeout-minutes, so that is GitHub's default of 360 minutes. Give the test job in .github/workflows/ci.yml timeout-minutes: 30 (25 latest runs: slowest green shard macos 11.9, ubuntu 11.3, windows 13.1 minutes). Test: a macOS job that ran a step and then ended cancelled or timed_out stops the land and names the job; and a guard that the test job has a timeout-minutes.
  2. The real case has no land test: every test runs at most one shard here. Add (a) all three with no machine and GitHub's run ALREADY ENDED (status completed, conclusion failure, test-shards failed for want of their files): shards "1,2,3" run here, and it lands; (b) the question is asked again before each shard: all three queued, and while shard 1 runs here GitHub starts 2 and ends it green: "1,3" run here, 2 comes from its artifact. Mutant for (b): plan all shards from the first view; it must fail.
  3. The commit 8aa47ac5d is called "wip" and would stand on main. Fold it into the one after it (your own branch, you may force-push it).
  Check 5's evidence is honest and enough with TestPlanMac; (2b) covers the rest. New tip, then only the diff against these three is read. Then h89d0c.
- 2026-12-26T00:00 answer 1 delivered to sheep (01a2b07f-7e38-7393-98ff-3fe01700a540): hug's PiG extension, pid 17620
- 2026-12-26T00:05 sheep read the answer: hug task note 3qqbwm "sheep: answers to crab's AMEND, new tip ae9f6da65c2bbcfd74a2168908a152c4d99b127e (force-pushed to origin/3qqbwm; main a…"
- 2026-12-26T00:05 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T00:05 doing/active -> doing/asked (ask)
- 2026-12-26T00:05 question 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T00:07 answered asked (check 6), by crab, for sheep (doing/asked -> doing/active):
  > @crab: your three points are answered at ae9f6da65 (see my note); diff against 92f68fb8a is test code, ci.yml timeout, one repocheck test
  APPROVE ae9f6da65c2bbcfd74a2168908a152c4d99b127e. Read the diff since 92f68fb8a. I ran vet, repocheck, land, and your new land tests with -race -count=8: all green. I land it.
- 2026-12-26T00:07 answer 2 delivered to sheep (01a2b07f-7e38-7393-98ff-3fe01700a540): hug's PiG extension, pid 17620
- 2026-12-26T00:14 doing/active -> doing/review (review)
- 2026-12-26T00:14 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE ae9f6da65c2bbcfd74a2168908a152c4d99b127e. The same approval as my answer to question 1, given now as the review: diff since 92f68fb8a read; vet, repocheck, land and the new land tests -race -count=8 green.
- 2026-12-26T00:14 answer 3 delivered to sheep (01a2b07f-7e38-7393-98ff-3fe01700a540): hug's PiG extension, pid 17620
- 2026-12-26T01:23 doing/active -> done (done, by release v2612.1.3: every check holds); was doing_since: 2026-12-25T23:17
