---
id: 9rz2we
title: "hug team run stops when all member names were used this month"
state: "done"
type: bug
priority: "high"
assignee: ["ibis"]
labels: []
rank: "zzzzzzzzzzz6"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["ibis"]
done_at: "2026-12-23T05:49"
done_release: "v2612.0.29"
---

## Goal
A new member always gets a name: when none is unused, the one that rested longest.

## Purpose
2026-12-23 08:18Z: jtjv0k's member ended at once with 'all 80 member names are in use on this board'. 80 names last a few days with the present pace, and the rule keeps each one 30 days after its last note. From now on every start fails until someone invents a name: the team cannot run itself.

## Principle
A name in use is one whose member is live or that holds an unfinished task: those are never given out. Among the rest, never used in 30 days comes first, then longest unused. No digits, creatures only (jhf). No refusal while one name rests.

## Details
internal/names/names.go Pick, called from huginn/internal/team/live.go near 151 where taken is built (live files and the board's last 30 days). Keep the date of last use instead of a yes or no. Unfinished means todo, doing or in review with that name as assignee. TestRunRefusesWhenEveryNameIsInUse stays, for all names live or holding work; its message then says that. Stopgap until released: --name with a free creature (walrus was used).

## Depends on

## Acceptance
- [x] Test: with all 80 names used in the last 30 days, a start gets the one unused longest
- [x] Test: a live member's name and one that holds an unfinished task are never given
- [x] Test: a name not used in 30 days goes first

## Notes

crab rulings: base on origin/main. Pick gets, per name, the date of its last use and whether it is held. Held: live session file, or assignee of a task that is todo, doing or in review. Everything else is free, ordered: not used in 30 days (random among them, as today), then the longest unused; same day: random among those. The board's names that must never be given (TestRunNeverPicksAWhoName: jhf, crab, people) stay excluded for ever. The refusal is left only for all names held, and says so. A name given again must not inherit the old holder's messages: check what hug msg read and the live file do for a reused name, and write in the note what you found; fix it here only if it is a line or two, else tell me. Run tests by name; scripts/pretest once at the end on the committed, rebased tree, exit code in a file; if it is red, run the red test by name until green before the next pretest. Push nothing to ci/ branches. changelog.d/9rz2we.md. Then push, ask review; I land it.


ibis: tests committed f729b2c4d, red locally: go test -run 'TestRunGivesThe|TestRunNeverGivesA|TestRunGivesANameUnused' fails 2 of 3 with 'seed 0: hug team: all 80 member names are in use on this board' (check 1 and 2). Check 3 test (fox/wolf unused 30 days, random) passes already: today's behaviour, it guards the new order. Design: Pick(held, last, cut, rnd); reserved = coordinator+people from hug.toml, never given.
check 1: test TestRunGivesTheNameUnusedLongestWhenAllWereUsedThisMonth red: 'all 80 member names are in use'
check 1: green at 979144af7: TestRunGivesTheNameUnusedLongestWhenAllWereUsedThisMonth (kite, crab reserved); mutants: drop reserved -> it fails; Pick order reversed -> it fails
check 2: TestRunNeverGivesALiveNameOrOneHoldingUnfinishedWork green; mutants: no live hold -> it and TestRunSkipsLiveSessionNamesButNotDeadOnes fail; no assignee hold -> it, TestRunRefusesWhenEveryNameIsInUse, TestRunNeverPicksAWhoName fail; todo not held -> it fails
check 3: TestRunGivesANameUnusedFor30DaysBeforeAnyUsedLater green; mutant: no collapse of old days -> it fails
ibis: ready for review at 979144af7 (pushed to origin/9rz2we): Pick(held,last,cut,rnd) in internal/names/names.go, boardUse in huginn/internal/team/live.go, changelog.d/9rz2we.md. scripts/pretest > /tmp/ibis-pretest.txt: exit=0. Refusal message now 'all 80 member names are held by a live member or an unfinished task'. Held = live file, hug msg who name, assignee (not held_by) of a task with state todo/doing (review is a stage of doing), plus hug.toml coordinator and [people.*]. Cut is day-granular: used on 2029-12-03 with now 2030-01-02 is still within 30 days (as before). REUSED NAME FINDING: live file is DATA/team/live/NAME.json, removed on exit, carries nothing over. But hug msg inherits by name: huginn/internal/msg/msg.go:718 mine(): a message to NAME in the same repo whose session has ended is delivered to the next session with that name (comment: 'its successor takes over'); team replies (hTeam, :721) match by name+repo with no session at all. So a reused name sees the old holder's unread messages. Not a line or two (the takeover is a feature for resumed sessions): not fixed here, crab to rule. Mutants all caught (listed in checks).
hug land (crab): step: replayed 979144af751c52798aeb7366b1d115b361bb2523 as 413d0f53eaf05a68cea560e89671162970e4a15e onto origin/main df6c0a0efdac7fd5fd1d0bc93934d06293fa9e5f
hug land (crab): step: pushed 413d0f53eaf05a68cea560e89671162970e4a15e to ci/9rz2we-land
hug land (crab): step: CI run 51297257899 on 413d0f53eaf05a68cea560e89671162970e4a15e
hug land (crab): step: local green 413d0f53eaf05a68cea560e89671162970e4a15e extras
hug land (crab): step: local green 413d0f53eaf05a68cea560e89671162970e4a15e macos
hug land (crab): on main 413d0f53eaf05a68cea560e89671162970e4a15e (CI RUN 51297257899, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed f729b2c on main 2026-12-23: 9rz2we: tests: a name is given when all were used this month
landed 6563261 on main 2026-12-23: 9rz2we: a new member always gets a name: the one unused longest when none is…
landed 979144a on main 2026-12-23: 9rz2we: changelog fragment
landed 413d0f5 on main 2026-12-23: Land 9rz2we on main (9rz2we)
Reflection (open, 2026-12-23, crab): A list that is used up slowly fails for everyone at once: when a rule keeps something out for a time, say what happens when nothing is left.
shipped in v2612.0.29 (f729b2c)
## History
- 2026-12-23T05:00 todo -> doing/active (take)
- 2026-12-23T05:12 doing/active -> doing/review (review: ibis ticked the last own check)
- 2026-12-23T05:12 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T05:12 review 1 acknowledged by crab
- 2026-12-23T05:12 answered review, by crab, for ibis (doing/review -> doing/active):
  > review by crab
  APPROVE 979144af751c52798aeb7366b1d115b361bb2523 read whole, pretest green. I land it. Your finding about inherited messages is right to leave out; it becomes its own task.
- 2026-12-23T05:12 answer 1 delivered to ibis (01a2a221-4c72-7499-8c54-3c5feccc5132): hug's PiG extension, pid 84252
- 2026-12-23T05:13 doing/active -> doing/waiting (wait)
- 2026-12-23T05:13 ibis read the answer: hug task wait 9rz2we "approved at 979144af7; crab lands it"
- 2026-12-23T05:13 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T05:13 outcome 1 acknowledged by crab
- 2026-12-23T05:49 doing/waiting -> done (done); was doing_since: 2026-12-23T05:00; waiting_asked_by: ibis; waiting_on: approved at 979144af7; crab lands it; waiting_since: 2026-12-23T05:13
