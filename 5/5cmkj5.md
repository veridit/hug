---
id: 5cmkj5
title: "A clean /reload drops a name given with hug msg name"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["cost","team"]
rank: "zzzzzzzzzzqe"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
doing_with: "e4wde3"
doing_since: "2026-12-24T22:25"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["panda"]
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
- [ ] A test: name, /reload, the name still resolves to the session

## Notes

wren HANDOVER 2026-12-11 ~02:30Z (wren stops at ~219k, crab 1bfdxc). STATE: fg2ngt 0e730059 (branch fg2ngt = ci/fg2ngt, worktree /Users/jhf/.jcode/scratch/wt-fg2ngt) CI 48684062370 8/8, waits on a fresh finch's review; after APPROVE tick 1 (piglog_test.go: TestCallsSumToTheTaskTouchedLastBeforeThem, TestARefusedTakeMovesNothing, TestUnattributedAndCacheWarmAddUpToTheFile; cli TestShowSaysWhatTheTaskCostPerMemberAndModel), 2 (cli TestDoneAndLsSayTheCost), 3 (my BACKFILL note on fg2ngt, with the not-exact caveat). cdna1t ce26000c (branch cdna1t = ci/cdna1t, worktree /Users/jhf/.jcode/scratch/wt-cdna1t, fail-first 7dfe0288 red on ci/cdna1t-failfirst) CI 48687069881 8/8, waits on finch's review; check 2 = TestFreshPigSessionOfANameWithAStaleRecordIsThatName + TestHugUserNameGivesWayAndIsNotFree, check 3 live. 0971dm: APPROVEd, ticked, crab promotes and marks done. Mutant runners: /Users/jhf/.jcode/scratch/wren/fg2ngt/mut.sh (fg2ngt), mutc.sh (cdna1t). NEXT here (5cmkj5, not started): start from pig/hug/extension.go stop handler (calls piginbox.Unname(dir, pid) on a clean /reload, which removes live/NICK/PID.json) and msg/agents.go nameAgent -> piginbox.Name; agents/NICK.json itself survives a reload, so check first whether cdna1t's nameOf/agentNamed already covers resolve and who after /reload (the session id is the same, RunOf finds the new run), and what is still lost (likely only task delivery by live/NICK, cli deliver.go piginbox.Deliver -> Named). Fail-first: name, clean reload (Unname + new RegisterRun same session), the name still resolves. Rebase on main after 0971dm (piginbox changed there: RegisterRun rename on reload).


## History
- 2026-12-24T22:25 todo -> doing/active (take with e4wde3)
