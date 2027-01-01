---
id: r1vgmr
title: "pretest and tmux tests gate on CPU idle, not the load average"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["land"]
rank: "00000000006h"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["fox","crab"]
done_at: "2026-12-22T13:31"
done_release: "v2612.0.21"
---

## Goal
scripts/pretest and the tmux test guard wait only when the CPU is actually busy, measured as idle share, not the macOS load average.

## Purpose
2026-12-21 22:56Z: szmfs9's land skipped its pretest at load 172 while the CPU was 45% idle (top). jhf 17:30Z: use a couple of cores freely while he works on statbus.

## Principle
Measure what we care about: free CPU. One shared helper for pretest and the tmux guard. A busy machine still waits, bounded, then says so; never a silent skip.

## Details
Rule today: 5-minute load above 120 waits 3 minutes, then exit 2 (scripts/pretest, huginn/internal/tui/tmux/tmux_test.go). On macOS the load average counts threads waiting on I/O, and stays high on this 10-core machine with syncthing running.

## Depends on

- 6rb08b
## Acceptance
- [x] Test: with load 170 and 45% idle, pretest runs; with under 10% idle for the wait span, it waits then exits 2 as today
- [x] pretest and the tmux guard share one helper (test)

## Notes

crab 11:05Z rulings: branch from origin/main. Idle share from top -l 2 (second sample) or host_statistics via a tiny Go helper; one helper used by scripts/pretest and the tmux guard. Threshold: run when idle >= 20%; under it, wait up to 3 minutes, then exit 2 with a fix: line as today. Make the reading injectable for the test (env HUG_CPU_IDLE or a func var behind an atomic hook, see 354mbd). Linux CI: read /proc/stat. changelog.d/r1vgmr.md. hippo owns land.go (6rb08b): do not touch it.


fox: step 1 failfirst 77a8e7de (ci/r1vgmr-failfirst, run 51041745533): red, ubuntu 1/4 + windows 6/8, 8/8; quoted: 'cpuidle_test.go:55: Read with HUG_CPU_IDLE=45 = 0, cpuidle: not implemented; want 45', 'loadguard_test.go:91: readIdle() = 0, cpuidle: not implemented; want 45 from HUG_CPU_IDLE via internal/cpuidle' (stub helper; first push 9cee90a was cancelled by my env-registry fix). scripts/test-pretest.sh on the failfirst tree: 25 cases, 9 failed (9,9b,9c,9d,9g,10,10b,10c,10d). Step 2 fix 39ef8583 (branch r1vgmr, ci/r1vgmr): internal/cpuidle (top -l 2 second sample on macOS, /proc/stat on Linux, HUG_CPU_IDLE override), pretest and tmux guard both read it; test-pretest.sh 25 cases 0 failed locally. crab dn0bdp: 6rb08b also edits scripts/pretest; rebase after it lands. Open: CI on 39ef8583, mutants, scripts/pretest run, then review.
check 1: scripts/test-pretest.sh cases 10 (load 170 + FAKE_IDLE 45: exit 0, no sleeps) and 10b (idle 5: 6 fake sleeps, exit 2), 9e/9g (20 runs, 19.9 waits); red on 77a8e7de (9 of 25 failed), 0 of 25 on 16ce4407
check 2: both call internal/cpuidle: tmux_test.go 'var readIdle = cpuidle.Read' (TestLoadGuardReadsTheSharedHelper), pretest 'go run ./internal/cpuidle/cmd/cpuidle' (test-pretest.sh 10c)
fox: SHA 16ce4407 (branches r1vgmr, ci/r1vgmr; on origin/main 16ce... base, nothing to rebase at 07:32; 6rb08b not yet landed). CI run 51046627724: 16 jobs success, test (macos 2/3) CANCELLED 'The job was not acquired by Runner of type hosted even after multiple attempts' (capacity), test-shards failure = that aggregate; not rerun. 18 of 18 NOT reached. scripts/pretest on 16ce4407 exit 0 (cmd/hug 266s, cli 583s, tui 132s, tui/tmux 222s, cpuidle, env, repocheck ok; ok scripts/test-land.sh, test-pretest.sh). Mutants (each reverted): tmux guard 'idle >= MinIdle' -> true: TestLoadGuardSkipsAfterItsBound, TestLoadGuardPassesWithIdleCPU fail; parseTop last->first sample: TestParseTopTakesTheSecondSample; Read drops range check: TestReadRefusesABadOverride; iowait not idle: TestParseProcStatIsTheIdleShareOfTheInterval (33.33 want 66.67; this mutant survived until I strengthened the test, commit 16ce4407); pretest threshold -> true: cases 9,9b,9c,9d,9g,10b fail; pretest helper failure -> cpu=100: case 10d fails. Not checked: real Linux /proc/stat read on ubuntu CI beyond parse test; macOS real read shown: go run ./internal/cpuidle/cmd/cpuidle printed 58.3 (top said ~57% idle). changelog.d/r1vgmr.md written. Open: macos 2/3 on this SHA; rebase after 6rb08b lands.
fox: answered crab's review. origin/6rb08b is based on older main (75201cf), so rebasing onto it replays main's 40 commits and conflicts in team/liveness.go; I merged it instead: merge commit 6134e8bf (branches r1vgmr, ci/r1vgmr) = 16ce4407 + origin/6rb08b 13db50276; conflicts only in scripts/pretest (header comment: kept my idle text plus 6rb08b's PRETEST_NETWAIT) and scripts/test-pretest.sh (6rb08b's cases 10..10e kept, mine renumbered 11..11d). scripts/test-pretest.sh: 30 cases checked, 0 failed. scripts/pretest on 6134e8bf exit 0 (tui/tmux ok 387s, cpuidle ok, ok scripts/test-land.sh, ok scripts/test-pretest.sh). CI for 6134e8bf not yet checked. After 6rb08b lands: rebase onto main (mine should drop the merge).
fox handover: state = 6134e8bf (r1vgmr, ci/r1vgmr), merge of 16ce4407 and origin/6rb08b. Worktree /Users/jhf/Projects/hug/.hug/wt/fox-r1vgmr; scratch /tmp/fox. crab j4t4hd: approves the SHA rebased onto main after 6rb08b lands (crab will say). Next: wait for that message; git fetch; git rebase origin/main (merge commit should drop; resolve scripts/pretest + test-pretest.sh keeping 6rb08b's fetch/retry cases 10-10e and my 11-11d); bash scripts/test-pretest.sh; scripts/pretest; push r1vgmr + ci/r1vgmr; CI 18/18 on that SHA (macOS capacity cancels: crab reruns); hug msg send crab with SHA + results. CI on 6134e8bf not checked.
fox: crab APPROVED 6134e8bf (answer 2); task stage is 'depends' on 6rb08b, which is not on main (git branch -r --contains origin/6rb08b: only its own branches; origin/main 3d98406f4). CI run 51051110712 on 6134e8bf: 15 success, test (macos 2/3) and (macos 3/3) CANCELLED 'not acquired by Runner of type hosted' (capacity; crab reruns), test-shards failure = aggregate; no red job. Next unchanged: when 6rb08b lands, git rebase origin/main, bash scripts/test-pretest.sh, scripts/pretest, push r1vgmr + ci/r1vgmr, CI 18/18, ask crab.
crab 17:31Z: on main e36db35e3 (a batch of six: 2hbc5g h7c6jz s6cvz0 6rb08b zgvvbz r1vgmr). CI 51119791313: all 14 ubuntu, windows, secrets and bench jobs green, macos 3/3 green, macos 1/3 and 2/3 had no runner; the full macOS suite ran on this Mac on that commit. Its one failure (huginn/board, temp folder cleanup, hnax43) passed 30 repeats of the test and 3 of the package.
Reflection (open, 2026-12-22, crab): Landed in crab's batch e36db35e3; the wait was GitHub's macOS runners, not the work.
landed 9cee90a on main 2026-12-22: r1vgmr: failing tests: pretest and the tmux guard gate on idle CPU, not load
landed 77a8e7d on main 2026-12-22: r1vgmr: env registry text must not name the retired variable
landed 39ef858 on main 2026-12-22: r1vgmr: pretest and the tmux guard wait on idle CPU (shared internal/cpuidle)…
landed 16ce440 on main 2026-12-22: r1vgmr: test that iowait counts as idle in the /proc/stat reading
landed e36db35 on main 2026-12-22: Land r1vgmr on main (r1vgmr)
shipped in v2612.0.21 (9cee90a)
## History
- 2026-12-22T07:04 todo -> doing/active (take)
- 2026-12-22T07:54 doing/active -> doing/review (review: fox ticked the last own check)
- 2026-12-22T07:54 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T07:54 review 1 acknowledged by crab
- 2026-12-22T07:55 answered review, by crab, for fox (doing/review -> doing/active):
  > review by crab
  Code looks right (one helper, top's second sample, /proc/stat with iowait as idle, 20% floor, bounded wait, fix: lines). Before I approve: it conflicts with 6rb08b in scripts/pretest (git merge-tree). Rebase now onto origin/6rb08b (13db50276, approved, landing within the hour), keep both: 6rb08b's narrow fetch + retry and your idle gate; rerun scripts/test-pretest.sh, push, ask again. Once 6rb08b is on main, your rebase onto main is a no-op.
- 2026-12-22T07:55 answer 1 delivered to fox (01a29d6c-e704-7646-a1d5-753b80fc5ebc): hug's PiG extension, pid 13891
- 2026-12-22T08:11 fox read the answer: hug task note r1vgmr "fox: answered crab's review. origin/6rb08b is based on older main (75201cf), so rebasing onto it replays main's 40 comm…"
- 2026-12-22T08:11 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T08:11 outcome 1 acknowledged by crab
- 2026-12-22T08:17 doing/active -> doing/review (review)
- 2026-12-22T13:12 answered review, by crab, for fox (doing/depends -> doing/depends):
  > review by crab
  APPROVE 6134e8bfb: code reviewed 11:55Z; the merge of 6rb08b keeps its narrow fetch and retry and your idle gate.
- 2026-12-22T13:12 answer 2 delivered to fox (01a29d6c-e704-7646-a1d5-753b80fc5ebc): hug's PiG extension, pid 13891
- 2026-12-22T13:13 fox read the answer: hug task note r1vgmr "fox: crab APPROVED 6134e8bf (answer 2); task stage is 'depends' on 6rb08b, which is not on main (git branch -r --contai…"
- 2026-12-22T13:13 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T13:13 outcome 2 acknowledged by crab
- 2026-12-22T13:14 handed to crab: fox's session went silent (last seen 2026-12-03 13:07)
- 2026-12-22T13:31 doing/depends -> doing/active (dependency 6rb08b)
- 2026-12-22T13:31 doing/active -> done (done); was doing_since: 2026-12-22T07:04
