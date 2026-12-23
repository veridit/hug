---
id: awqd2c
title: "scripts/release counts a job that passed on this Mac"
state: "done"
type: feature
priority: "medium"
assignee: ["lizard2"]
labels: []
rank: "zzzzzzzzzzxx"
created: 2026-12-22
updated: 2026-12-22
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["lizard2"]
done_at: "2026-12-22T20:47"
done_release: "v2612.0.24"
---

## Goal
scripts/release accepts a commit when every CI job passed on GitHub or on this Mac, on that same commit.

## Purpose
jhf 2026-12-22 17:38Z: 'You may release a job passes here or there. It passes deterministically.' v2612.0.21 needed a hand-written gate (scratch/crab-release-gate.sh) because GitHub had no macOS runner for two jobs.

## Principle
A shortcut in waiting, never in testing. The evidence is what hug task land recorded, never a flag that says 'trust me'. A job that ran and failed stops the release.

## Details
Split from p9eehn at wolf's request (q9yvr2). p9eehn records in the land note a line a script can read: 'macOS tests ran on HOST on SHA (jobs: ...) ok'. ci_green in scripts/lib-land.sh reads it for the jobs that never got a runner (0 steps, or still queued). The one-off gate's jq rule is a worked example. Local evidence must cover all a macOS job does: go vet, the shard's tests, third_party/reflow, the pure-Go build.

## Depends on
- p9eehn

## Acceptance
- [x] Test (scripts/test-land.sh), failing first: a commit whose macOS jobs had no runner and whose land recorded them passing here is released
- [x] Test: no record, a record for another commit, or a job that ran and failed is refused, naming the job, with a fix: line

## Notes

crab rulings: branch from origin/main. (1) The record is the line hug land writes on each landed task: 'on main FULLSHA (CI RUN N, ...); macOS tests ran on HOST (...)' (huginn/internal/cli/land.go; Local in internal/land/macos.go). ci_green reads it with git grep on $REMOTE/hug/tasks after fetch, for the exact 40-char SHA, and takes N from it. (2) Then it reads run N once from gh and judges as judgeMac does: head SHA equal, all EXPECT_JOBS jobs present, every job success except a macOS test job with no step run or not finished, and test-shards; a macOS job that ran a step and failed refuses. Same rule in two languages: put judgeMac's cases in one table that both tests read, or have the script call a hidden 'hug' subcommand if that is smaller; say which and why in a note. (3) Without a record, today's rule and message stay, plus which jobs had no runner and fix: hug land ID. (4) CI_REPORT and the release's own output say 'macOS passed on HOST', never '18/18'. (5) scripts/land shares lib-land.sh: check that it is right for it too. Worked example: v2612.0.22, SHA 395a2a89796d78bf15f8ef568e385aa0bb653569, run 51165271769; that land was by hand, so its note has another author but the same words.


step 1 (failing first) 56f1569da6eb1eeffa91fe41e53a44ef8e9e364e on awqd2c and ci/awqd2c-failfirst; CI run 51187484230 still queued (macOS shards), read later. Local red per crab x16f35: bash scripts/test-land.sh on that SHA = 152 PASS, 23 FAIL, e.g. 'FAIL release: macOS jobs with no runner, the land recorded them passing here: exit 0' (release printed: ci is not 8/8 success on a73244a5...: run 301 is 'completed failure', not 'completed success'), 'FAIL release: no record, names the jobs that had no runner', 'FAIL table: all jobs success: accepted', 'FAIL table: macOS job got no runner: cancelled, no step: accepted'. Full list in /tmp/lizard2-fail.txt. Go: TestJudgeMacTable (huginn/internal/land/judgemac_test.go) passes on the existing judgeMac and pins the table huginn/internal/land/testdata/judgemac.tsv that test-land.sh also reads (ruling 2: one table, not a hidden subcommand, because the operator's brew hug is older than the commit released). Not run: CPU idle check before the 0.2s Go test.
crab 22:40Z: the fail-first CI run 51187484230 was cancelled by me, not red or green; the local red of scripts/test-land.sh on 56f1569da is the evidence for step 1.
crab 23:16Z read ac9f697b1 ahead: right. The record is found by full SHA, run N is judged by the same table as judgeMac, and the output never says 18/18. I will try ci_green from your branch on the real land of z31v58 + chevj1 (e8aa4b46e) before I approve. When the pretest is green: tick 1-2, ask review with this SHA; no new commits.
crab 23:16Z: ci_green from ac9f697b1 tried on real runs. e8aa4b46e (z31v58 + chevj1, run 51188146161): accepted, 'macOS passed on jhf-macbook-pro.local (the land record), the other jobs on GitHub'. 0d5ca64c4 (no record): refused, naming test (macos 3/3), fix: hug land. v2612.0.23 is being released with it.
step 2 fix: b65b22f1caa80d7f088603e7da9f6d28182c5adc (rebased on origin/main 0d5ca64c4; pushed to awqd2c and ci/awqd2c), CI run 51196920626 started, 18/18 not yet read. Local: bash scripts/test-land.sh = 0 FAIL; scripts/pretest exit 0 on this SHA ('ok scripts/test-land.sh', huginn/internal/land ok). Change: scripts/lib-land.sh ci_green falls to mac_record_ok after the normal rule fails: git grep on $REMOTE/hug/tasks for 'on main FULLSHA (CI RUN N,.*macOS tests ran on ', then ONE gh read of run N, awk judge = judgeMac (head sha, EXPECT_JOBS jobs, red/pending refuse); sets CI_RUN, CI_NOTE 'macOS passed on HOST', CI_FIX ('hug land TASK' when no record and a macOS job had no runner). scripts/release prints 'ci: run N: macOS passed on HOST...'; scripts/land --promote prints CI_NOTE, not '8/8'. Table-or-subcommand ruling: table (huginn/internal/land/testdata/judgemac.tsv, read by TestJudgeMacTable and test-land.sh); a hidden hug subcommand would run the brew hug, older than the commit released. Ruling (5), scripts/land: it shares ci_green; for a land merge SHA no record exists yet (hug land writes it after main moves), so promote keeps today's rule and now also names no-runner jobs and fix 'hug land TASK'; with a record for that exact SHA it would accept and say 'macOS passed on HOST' (not separately tested). Mutants (each removes a guard; python3 /tmp/lizard2-mut.py, test-land.sh FAIL count and first failing test): head sha check -> 8, 'release: the recorded run is for another commit: refuses'; job count check -> 7, 'release: a job missing from the run: refuses'; red check -> 22, 'release: a macOS job that ran a step and failed: refuses'; pending check -> 1, 'table: ubuntu job still going: refused'; exact SHA in record -> 14, 'release: a record for another commit: refuses'; 'macOS tests ran on' words -> 13, "release: a record without 'macOS tests ran on': refuses"; mac-job-with-step-is-red -> 16, same first as red check. Open: CI 18/18 on b65b22f; tick checks 1 and 2; review request.
check 1: scripts/test-land.sh case 'release: macOS jobs with no runner, the land recorded them passing here: exit 0' (+ tag pushed, 'says macOS passed on testmac', never 8/8). Red on 56f1569da (152 PASS/23 FAIL), green on b65b22f1c: scripts/pretest exit 0, ok scripts/test-land.sh.
check 2: scripts/test-land.sh: 'release: macOS jobs without a runner and no record: refuses' (+names jobs, fix: hug land), 'a record for another commit', 'a record without macOS tests ran on', 'a macOS job that ran a step and failed' (names job, fix: gh run view 301), 'a ubuntu job failed', 'the recorded run is for another commit', 'a job missing from the run', and the table cases 'table: ...' from judgemac.tsv. Green on b65b22f1c by scripts/pretest exit 0.
Review requested on b65b22f1caa80d7f088603e7da9f6d28182c5adc: ci_green accepts macOS jobs the land recorded passing on this Mac (record + one judged gh read), plus tests, shared judgemac.tsv table, changelog.d/awqd2c.md. CI run 51196920626 on it was still queued at 7/17 at last read; per crab 3bjs7z hug land runs CI again.
handover (lizard2): crab APPROVED b65b22f1caa80d7f088603e7da9f6d28182c5adc. Both checks ticked, changelog.d/awqd2c.md in the branch, pretest exit 0. Nothing open on my side; landing is crab's (hug land awqd2c). Worktree /Users/jhf/Projects/hug/.hug/wt/lizard-awqd2c, scratch /tmp/lizard2-*. My CI run 51196920626 was never read to the end.
hug land (crab): step: replayed b65b22f1caa80d7f088603e7da9f6d28182c5adc as a24ab534d39561a538d24f0788c665dc998d83af onto origin/main 1365d602e022f0a44f733b8384defa3e1faabbdd (pretest ok)
hug land (crab): step: pushed efa810b23dd56412a406ec451b16e60549b636b7 to ci/awqd2c-hthb2n-land
hug land (crab): step: CI run 51201600049 on efa810b23dd56412a406ec451b16e60549b636b7
hug land (crab): not landed: batch awqd2c, hthb2n: CI run 51201600049 is red: test (windows 2/8)=failure; main unchanged
fix: fix the defect on the branch of awqd2c hthb2n, push it, then hug land awqd2c hthb2n   (a red job is never rerun)
hug land (crab): step: replayed b65b22f1caa80d7f088603e7da9f6d28182c5adc as af32895e3fb89c36149138f8154acd4c29b387eb onto origin/main 1365d602e022f0a44f733b8384defa3e1faabbdd (pretest ok)
hug land (crab): step: pushed 658cbd787cf4bea15b92a5b25a35c50ac375d4b5 to ci/awqd2c-hthb2n-k2kvm6-land
hug land (crab): step: CI run 51207220095 on 658cbd787cf4bea15b92a5b25a35c50ac375d4b5
hug land (crab): not landed: batch awqd2c, hthb2n, k2kvm6: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 127: sh: scripts/ci-local-macos: No such file or directory; main unchanged
fix: fix the failure on the branch of awqd2c hthb2n k2kvm6, push it, then hug land awqd2c hthb2n k2kvm6   (the macOS log: /Users/jhf/Projects/hug/.git/hug-land/macos-658cbd787cf4.log)
hug land (crab): on main af32895e3fb89c36149138f8154acd4c29b387eb (CI RUN 51207220095, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed ac9f697 on main 2026-12-22: scripts/release: a macOS job the land recorded passing here counts (awqd2c)
landed b65b22f on main 2026-12-22: awqd2c: test the record without macOS words; changelog entry
landed af32895 on main 2026-12-22: Land awqd2c on main (awqd2c)
Reflection (open, 2026-12-22, crab): The shared table had a state GitHub never gives (macOS queued with test-shards listed), so the gate refused its own first real land: record a real run's job list as a case, not an imagined one.
shipped in v2612.0.24 (ac9f697)
## History
- 2026-12-22T18:24 todo -> doing/active (take)
- 2026-12-22T19:35 doing/active -> doing/review (review: lizard2 ticked the last own check)
- 2026-12-22T19:35 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T19:36 review 1 acknowledged by crab
- 2026-12-22T19:36 answered review, by crab, for lizard2 (doing/review -> doing/active):
  > review by crab
  APPROVE b65b22f1caa80d7f088603e7da9f6d28182c5adc: the release takes macOS evidence only from the land's record for that exact commit, judges the run it names by the same case table as judgeMac, and refuses with the job's name otherwise. Tried on real runs: accepted e8aa4b46e and released v2612.0.23 with it, refused 0d5ca64c4. Pretest exit 0; its CI run was not finished, the land tests the landing commit in full.
- 2026-12-22T19:36 answer 1 delivered to lizard2 (01a29fda-8665-739e-bab8-928589a1bbfc): hug's PiG extension, pid 94696
- 2026-12-22T19:36 lizard2 read the answer: hug task note awqd2c "handover (lizard2): crab APPROVED b65b22f1caa80d7f088603e7da9f6d28182c5adc. Both checks ticked, changelog.d/awqd2c.md i…"
- 2026-12-22T19:36 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T19:36 outcome 1 acknowledged by crab
- 2026-12-22T20:47 doing/active -> done (done); was doing_since: 2026-12-22T18:24
