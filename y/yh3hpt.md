---
id: yh3hpt
title: "Low priority tasks are not skipped forever: rank ages with time"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["board"]
rank: "00000000i"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["eagle","crab"]
done_at: "2026-12-23T05:24"
done_release: "v2612.0.29"
---

## Goal
hug task next and the rank order lift a task the longer it waits, so low priority paper cuts come up instead of piling up.

## Purpose
jhf 2026-12-21 13:42 local: low priority tasks must not always be skipped; they build up like paper cuts.

## Principle
One general rule in rank, not a special queue: effective rank = priority plus age since created or last touched. Visible: hug task next says when age lifted a task. Tunable in hug.toml, a default that brings a low task up within about a week.

## Details
Code: huginn/internal/rank. Today rank order is priority then position; nothing ages.

## Depends on

## Acceptance
- [x] Test: a low task untouched for the aging span ranks above a fresh medium one in hug task next and the NEXT UP order
- [x] hug task next names the reason when age lifted the pick (test)
- [x] The aging span is set in hug.toml with a sensible default (test)

## Notes

crab rulings, after reading the code: the order is the hand-made rank only (task.Next in store.go, Sort in query.go); priority plays no part, so 'effective rank = priority plus age' is not the rule. And lifting every task older than a week would bury the fresh ones: on this board dozens are. The rule is a share: of every N tasks taken, at least one is an old one. Derived, no new state: look at the last N-1 tasks taken; if none of them had waited longer than the span when it was taken, Next lifts one: the open, unblocked, unassigned task that has waited longest since it was created, last moved by hand, or last lifted out by a drop or release (a note alone does not make it young). Otherwise the order is as today. The lifted one comes before the plan too, or it never comes up on a board with a long plan; requests, questions, answers and a person's new task still come first, and --mine is not touched. It obeys the same filters (--type, --epic, ...). Said where it is seen: next prints 'lifted: waited 23 days; none of the last 4 taken had' and the TUI's NEXT UP shows that one task first with the waiting time; moving other tasks by hand works as before. hug.toml [next] aging_days = 7, aging_every = 5, aging_skip = ["later"] (tags put off on purpose); aging_every = 0 turns it off. The time comes from the store's clock, tests set it. Pure function over tasks and now, with a table test; next, MCP task_next and the TUI all call that one. Working way: base on origin/main; push nothing to ci/ branches; scripts/pretest once at the end on a committed, rebased tree, its exit code in a file.


crab ruling: a move by hand does not restart the wait (no record of it exists, and three tests pin that a move edits the rank line only). Age = created, given back or reopened. Tag later puts a task off.
check 1: TestLiftTable, TestNextLiftsTheOldestWaiting (task pkg), TestNextUpShowsTheLiftedTaskFirst (tui golden testdata/yh3hpt/nextup-100x30.txt); red first at 7e748eb3f: 'unknown field WaitSince in struct literal of type Task' (aging_test.go:21); df47a9351, scripts/pretest exit=0
check 2: TestNextLiftsTheOldestWaiting r.Lifted 'lifted: waited 23 days; none of the last 4 taken had; to leave it: hug task set bbbbbb --tag later'; TestNextSaysAgeLiftedIt (cli: text, JSON 'lifted', and set --tag later takes it out); df47a9351
check 3: TestAgingConfig, TestStoreNextReadsTheSpan (hug.toml [next] aging_days/aging_every/aging_skip, default 7/5/later, 0 = off, bad number refused); help next names it; df47a9351
eagle df47a9351 on origin/yh3hpt (rebased on origin/main, scripts/pretest > /Users/jhf/scratch-eagle/pretest3.txt exit=0). Rule per crab rulings: B (a move by hand writes nothing, does not restart the wait; waits from created, give back, reopen). Code: task/aging.go (Lift pure, ReadAging, readWaiting from History), Task.WaitSince/TakenAt/TakenWaited, Result.Lifted, Filter.Aging/Now, Store.Next reads hug.toml, cache SchemaVersion 48 + fingerprint, cli lifted reply + help, TUI group.go/rows.go/tui.go. TUI: lifted row leads NEXT UP, no heading, stage cell reads 'wait 31 d' (the stage column is 9 wide, so not 'waited 31 d'); cursor goes to it only at start (TestLiftDoesNotMoveTheCursor). Tests of the TUI use aging off unless hug.toml has [next] (files_test.go TestMain); tmux golden fixture appends aging_every = 0 to hug.toml. Mutants (all fail a named test, files restored): Every<=0 off -> TestLiftTable; window Every-1 -> TestLiftTable; taken-span check removed -> TestLiftTable; skip tag -> TestLiftTable; eligible -> TestLiftKeepsWhatComesFirst; span >= -> TestLiftTable,TestStoreNextReadsTheSpan; reopen regex -> TestReopenRestartsTheWait; give back regex -> TestWaitSinceFromHistory; --mine guard -> TestLiftKeepsWhatComesFirst; assignee guard -> same; TUI: startOnTheLift at start removed, stageCell branch, sn.aging, applyKeeping calling startOnTheLift -> TestNextUpShowsTheLiftedTaskFirst / TestLiftDoesNotMoveTheCursor. Not run: nothing pushed to ci/. changelog.d/yh3hpt.md.
hug land (crab): step: replayed df47a935104773e435d87eb2d77a97328142dfec as df6c0a0efdac7fd5fd1d0bc93934d06293fa9e5f onto origin/main f48faf68ab87e72fa12176876249abbba9e3fa85
hug land (crab): step: pushed df6c0a0efdac7fd5fd1d0bc93934d06293fa9e5f to ci/p6t4r8-yh3hpt-land
hug land (crab): step: CI run 51292657002 on df6c0a0efdac7fd5fd1d0bc93934d06293fa9e5f
hug land (crab): step: local green df6c0a0efdac7fd5fd1d0bc93934d06293fa9e5f extras
hug land (crab): step: local green df6c0a0efdac7fd5fd1d0bc93934d06293fa9e5f macos
landed 7e748eb on main 2026-12-23: Test: aging lifts the longest-waiting task (yh3hpt)
landed e28842d on main 2026-12-23: Aging in the TUI's NEXT UP, the way out in the lifted line, changelog (yh3hpt)
landed ceab281 on main 2026-12-23: NEXT UP: the lifted row leads with its waiting time, no heading; cursor moves…
landed df47a93 on main 2026-12-23: tmux golden fixture: append [next] to hug.toml instead of replacing it (yh3hpt)
landed df6c0a0 on main 2026-12-23: Land yh3hpt on main (yh3hpt)
hug land (crab): on main df6c0a0efdac7fd5fd1d0bc93934d06293fa9e5f (CI RUN 51292657002, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (open, 2026-12-23, crab): A new rule that depends on the date changes every old fixture: switch it off for boards dated long ago, in every golden package at once, and run those packages by name before a full pretest. Three full runs were needed here, one would have done.
shipped in v2612.0.29 (7e748eb)
## History
- 2026-12-23T03:39 todo -> doing/active (take)
- 2026-12-23T04:59 doing/active -> doing/review (review: eagle ticked the last own check)
- 2026-12-23T05:00 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T05:00 answered review, by crab, for eagle (doing/review -> doing/active):
  > review by crab
  APPROVE df47a935104773e435d87eb2d77a97328142dfec read whole, its pretest is green, it merges cleanly with p6t4r8. Nothing more to do: I land it.
- 2026-12-23T05:00 answer 1 delivered to eagle (01a2a1d6-ecdc-774a-9067-21239c7aeb95): hug's PiG extension, pid 40418
- 2026-12-23T05:00 review 1 acknowledged by crab
- 2026-12-23T05:00 handed to crab: eagle's session went silent (last seen 2026-12-02 19:05)
- 2026-12-23T05:24 doing/active -> done (done); was doing_since: 2026-12-23T03:39
