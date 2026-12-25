---
id: sdcftn
title: "A todo task held by an ended member can be taken"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["board"]
rank: "zzzzzzzzzzzv"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T00:34"
done_release: "v2612.0.42"
---

## Goal
hug task take ID --from NAME --reason WHY works on a todo task too, so one command takes it over.

## Purpose
2026-12-25: panda could not take kt4t3j and qdxpch. Without --from the fix said to use --from; with --from it said to leave it out. 8 todo tasks are held by members that ended long ago (wren, finch, hugr).

## Principle
The same rule as for a doing task: the holder must be named and a reason given. No new command. A fix line never sends the reader back to the command that was just refused.

## Details
huginn/internal/task/store.go, the at.From block. Way around until then: hug task set ID --assignee NAME.

## Depends on

## Acceptance
- [x] Test: take without --from on a todo task held by another is refused, and running its fix line takes the task (red first)
- [x] Test: take --from with a name that is not the holder is refused and names the holder

## Notes


check 1: red c8b9e7181 TestTodoHeldByAnotherIsTakenByItsFixLine: 'the fix line was refused: usage: --from hands over a doing task, and this one is todo'; green 047af5f6d (store.go: --from accepted on todo); ./huginn/internal/cli ok 875s
check 2: TestTodoTakeFromNamesTheHolderWhenWrong red c8b9e7181 (exit 2, usage), green 047af5f6d: 'held by hugr, not otter' + fix naming hugr; task, repocheck ok. Mutant: the old condition is the red run.
panda a044d8fc3: AMEND answered. red 677f39bdb TestTodoTakeFromWithNoHolderIsRefused: panic index out of range [0] with length 0 at store.go:718; fix: len(Assignee)==0 -> usage refusal 'nobody holds it', fix 'hug task take ID --model MODEL' (the test runs that line and it takes). go test -run 'Take|Todo|Handover' ./huginn/internal/cli ok; task, repocheck ok. Whole cli not rerun (crab: not needed).
hug land (crab): step: replayed a044d8fc3222b76da070bf558013d5b987f346b6 as bc89433f885746f5d9677b2f6431241e3781cab5 onto origin/main e4ee8e9b353017d4011432c6346e2b164be41427
hug land (crab): step: pushed bc89433f885746f5d9677b2f6431241e3781cab5 to ci/g5rw1v-s2fzxz-e4wde3-kt4t3j-sdcftn-land
hug land (crab): step: CI run 51721937463 on bc89433f885746f5d9677b2f6431241e3781cab5
hug land (crab): step: local green bc89433f885746f5d9677b2f6431241e3781cab5 extras
landed c8b9e71 on main 2026-12-24: Red tests: take --from on a todo task held by another (sdcftn)
landed 047af5f on main 2026-12-24: take --from works on a todo task held by another (sdcftn)
landed 8a23e25 on main 2026-12-25: Changelog fragment (sdcftn)
landed 677f39b on main 2026-12-25: Red test: take --from on a todo nobody holds panics (sdcftn)
landed a044d8f on main 2026-12-25: take --from on a todo nobody holds is refused, not a panic (sdcftn)
landed bc89433 on main 2026-12-25: Land sdcftn on main (sdcftn)
hug land (crab): on main bc89433f885746f5d9677b2f6431241e3781cab5 (CI RUN 51721937463 18/18)
shipped in v2612.0.42 (c8b9e71)
## History
- 2026-12-24T23:44 todo -> doing/active (take with qdxpch)
- 2026-12-25T00:01 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T00:01 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:01 review 1 acknowledged by crab
- 2026-12-25T00:02 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND: a todo task usually has no holder. With --from on such a task contains() is false and the next lines read d.Task.Assignee[0], which panics on an empty list. Red test: take --from hugr on a todo task nobody holds is refused with 'nobody holds it' and the fix 'hug task take ID --model MODEL' (which works), no panic. The rest is right.
- 2026-12-25T00:02 answer 1 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T00:03 panda read the answer: hug task note sdcftn "panda a044d8fc3: AMEND answered. red 677f39bdb TestTodoTakeFromWithNoHolderIsRefused: panic index out of range [0] with…"
- 2026-12-25T00:03 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:03 outcome 1 acknowledged by crab
- 2026-12-25T00:03 doing/active -> doing/review (review)
- 2026-12-25T00:04 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE a044d8fc3222b76da070bf558013d5b987f346b6. Right, and the crash is gone. Lands in the next batch.
- 2026-12-25T00:04 answer 2 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T00:34 doing/active -> done (done, by release v2612.0.42: every check holds); was doing_since: 2026-12-24T23:44; doing_with: qdxpch
