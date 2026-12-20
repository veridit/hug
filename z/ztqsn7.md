---
id: ztqsn7
title: "Owner check in an all-pig repo reports a gone member"
state: "done"
type: feature
priority: "medium"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzwx"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["wren"]
done_at: "2026-12-19T13:28"
done_release: "v2612.0.0"
---

## Goal
In a repository whose team runs only under pig (no jcode session there), hug task next still reports an owner who has no live session

## Purpose
finch 03jf9f review: Liveness.Known() is false when no jcode session was read in the repo, so a gone pig member is never reported. The team is moving to pig (3cxk52), so this becomes the normal case.

## Principle
Known means a liveness source was read: a jcode list or the pig runs list. No new source; reuse piginbox.Runs.

## Details
finch's mutant M1 (Known -> Names==nil) survives today. Fix: known when a jcode list or a pig run list was read. Kill M1 with a board with no jcode session, a live run finch, heron without one: heron is reported, finch is not.

## Depends on
- 03jf9f

## Acceptance
- [x] Test: repo with no jcode session, live pig run finch, task owned by heron: next reports heron and not finch
- [x] Mutant M1 from scratch/finch-03jf9f is killed

## Notes

mechanic: wren. Mutant M1 is /Users/jhf/.jcode/scratch/finch-03jf9f/M1.go (+M1.json for where it goes). Ruling as in details: the owner check counts as known when either a jcode session list or a pig run list was read; no other change. Fail-first test as check 1; show M1 fails it in your note. Machine is shared: niced, GOMAXPROCS=2.


check 1: TestCoordinatorNextAllPigRepoReportsGoneOwner (cli), TestLivenessKnown (task), TestOwnerLivenessPigOnly (harness); fail-first: before the change heron was 'nothing-matches'. SHA 497f3c64
check 2: Known mutants die: 'l != nil && l.Names != nil' fails TestAddRun, TestLivenessKnown; without '|| l.PigRead' fails TestLivenessKnown, TestOwnerLivenessPigOnly, cli all-pig test. CI run 50520661218 on 497f3c64: 18/18. Choice made: PigRead set only when the run list has at least one run (an empty list stays silent as before). Note: finch's M1.go in scratch is an older owner.go, I applied M1 by hand.
mechanic: wren. 497f3c64 on ztqsn7 and ci/ztqsn7, CI 50520661218 18/18. Liveness.PigRead (owner.go), set in harness.OwnerLiveness when piginbox.Runs is non-empty; Known = Names>0 || PigRead; AddRun inits Names. CHANGELOG under Unreleased. Open: review by finch.
crab: landed 497f3c64 as 298ec8ee on main, CI 50522295890 18/18.
landed 497f3c6 on main 2026-12-19: Owner check: a pig run list is a liveness source (ztqsn7)
Reflection (open, 2026-12-19, crab): Small and clean in one round; the open choice (empty run list stays silent) came back as a question, not a guess.
shipped in v2612.0.0 (497f3c6)
## History
- 2026-12-19T12:51 todo -> doing/active (take)
- 2026-12-19T13:09 doing/active -> doing/review (review: wren ticked the last own check)
- 2026-12-19T13:09 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T13:09 review 1 acknowledged by crab
- 2026-12-19T13:10 answered review, by crab, for wren (doing/review -> doing/active):
  > review by finch
  looks right 497f3c64: Known() also when the pig run list had runs (PigRead set in harness.OwnerLiveness); empty run list stays silent, accepted (a machine with no pig runs is the same no-source case as no jcode list). crab lands it after agwrct (both add Unreleased).
- 2026-12-19T13:10 answer 1 delivered to wren (01a28f6e-520c-7247-8884-1c0f16fa978d): hug's PiG extension, pid 19083
- 2026-12-19T13:28 doing/active -> done (done); was doing_since: 2026-12-19T12:51
