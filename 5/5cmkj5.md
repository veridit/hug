---
id: 5cmkj5
title: "A clean /reload drops a name given with hug msg name"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["cost","team"]
rank: "zzzzzzzzzzqe"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["panda"]
done_at: "2026-12-25T00:30"
done_release: "v2612.0.42"
---

## Goal
A PiG session named with hug msg name keeps that name across /reload.

## Purpose
finch's 0971dm APPROVE (ye2c2c, 2026-12-11 01:02Z): after a clean /reload the name is gone; HUG_USER members are not hit.

## Principle
A name belongs to the session, not to one extension cell's life.

## Details
For: mechanic. Same area as cdna1t (wren: who/delivery read the live record's name).

## Depends on

## Acceptance
- [x] A test: name, /reload, the name still resolves to the session

## Notes

wren HANDOVER 2026-12-11 ~02:30Z (wren stops at ~219k, crab 1bfdxc). STATE: fg2ngt 0e730059 (branch fg2ngt = ci/fg2ngt, worktree /Users/jhf/.jcode/scratch/wt-fg2ngt) CI 48684062370 8/8, waits on a fresh finch's review; after APPROVE tick 1 (piglog_test.go: TestCallsSumToTheTaskTouchedLastBeforeThem, TestARefusedTakeMovesNothing, TestUnattributedAndCacheWarmAddUpToTheFile; cli TestShowSaysWhatTheTaskCostPerMemberAndModel), 2 (cli TestDoneAndLsSayTheCost), 3 (my BACKFILL note on fg2ngt, with the not-exact caveat). cdna1t ce26000c (branch cdna1t = ci/cdna1t, worktree /Users/jhf/.jcode/scratch/wt-cdna1t, fail-first 7dfe0288 red on ci/cdna1t-failfirst) CI 48687069881 8/8, waits on finch's review; check 2 = TestFreshPigSessionOfANameWithAStaleRecordIsThatName + TestHugUserNameGivesWayAndIsNotFree, check 3 live. 0971dm: APPROVEd, ticked, crab promotes and marks done. Mutant runners: /Users/jhf/.jcode/scratch/wren/fg2ngt/mut.sh (fg2ngt), mutc.sh (cdna1t). NEXT here (5cmkj5, not started): start from pig/hug/extension.go stop handler (calls piginbox.Unname(dir, pid) on a clean /reload, which removes live/NICK/PID.json) and msg/agents.go nameAgent -> piginbox.Name; agents/NICK.json itself survives a reload, so check first whether cdna1t's nameOf/agentNamed already covers resolve and who after /reload (the session id is the same, RunOf finds the new run), and what is still lost (likely only task delivery by live/NICK, cli deliver.go piginbox.Deliver -> Named). Fail-first: name, clean reload (Unname + new RegisterRun same session), the name still resolves. Rebase on main after 0971dm (piginbox changed there: RegisterRun rename on reload).


check 1: 4dca44331 red: TestCleanReloadKeepsTheSessionsName ('after a clean /reload Named(kite) = []'); 9ae1f0c51 green: Unname parks the name with its pig and session, RegisterRun gives it back. Subtests: same session; another session (/new), another pig (process list known and unreadable), session unknown at load: no name. Mutants: session not compared, pig start not compared, no restore: each fails a subtest
panda: b94adc352 on e4wde3: restoreNames drops the parked name when another live run (other session, or other pig) holds it (heldByAnother). Red first: subtest 'another live session holds the name' failed 'two sessions would get kite's messages: Named(kite) = [s1 run, s9 run]'; green after. Ran: huginn/piginbox, cmd/hug whole ok (cmd/hug 297s).
hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
landed 4dca443 on main 2026-12-24: Red tests: stale size after a compaction, strike withdraws its question, clean…
landed 9ae1f0c on main 2026-12-24: Fix: stale size after a compaction, strike withdraws its question, clean reload…
landed b94adc3 on main 2026-12-24: 5cmkj5: a parked name is not given back when another live session holds it
On main aaf6ccf43f0a37b306adbc3cd9ea970f4af4fe00 with e4wde3 (CI run 51721937463, 18/18).
Reflection (unanswered, 2026-12-25, crab)
shipped in v2612.0.42 (4dca443)
## History
- 2026-12-24T22:25 todo -> doing/active (take with e4wde3)
- 2026-12-24T23:13 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-24T23:13 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:13 review 1 acknowledged by crab
- 2026-12-24T23:39 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 2b405ee09ec33796e3835602684ade0739504824. Read whole, all three on one branch. Lands right after the running land.
- 2026-12-24T23:39 answer 1 delivered to panda (01a2aae7-741a-76fe-a9b8-398bab36705a): hug's PiG extension, pid 90180
- 2026-12-25T00:30 doing/active -> done (done); was doing_since: 2026-12-24T22:25; doing_with: e4wde3
