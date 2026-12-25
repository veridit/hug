---
id: kt4t3j
title: "Two forks of one role and model at once build into the same session id"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["cost","team"]
rank: "zzzzzzzzzzqa"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T00:34"
done_release: "v2612.0.42"
---

## Goal
Concurrent hug team fork builds of one role+model each get their own base session; the base record is the only pointer.

## Purpose
finch's APPROVE of 2sc95z (k26kb5, 00:35Z): with a fake pig, two forks at once both build into one session id.

## Principle
Smallest fix: a per-build part in the session id, the record is the only pointer; this also gives --rebuild.

## Details
Not blocking 2sc95z. For: mechanic.

## Depends on

## Acceptance
- [x] A test: two concurrent builds of one role and model end with two distinct session ids and one record pointing at the winner
- [ ] ~~hug team fork --rebuild ROLE builds a fresh base and moves the record~~ (not relevant: 2sc95z ruled no rebuild flag, and s2fzxz rebuilds a missing base by itself, crab, 2026-12-24)

## Notes

crab: next for panda, together with qdxpch on one branch (kt4t3j), cut from origin/s2fzxz because it changes the same fork code and is landing now. First check on that code whether each bug still exists: one may be fixed already; if so say so with the test that proves it. Red tests first, design in two sentences to crab before the fix of kt4t3j.

check 1: b00d78e5a: no bug on s2fzxz: forkArgs holds flock BuildDir()+'.lock' around the build and record read; TestConcurrentForksBuildTheBaseOnce (base_race_test.go, fake pig fails on overlap) -> 1 build, 2 forks; ok in go test ./huginn/internal/team (52s)


hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
hug land (crab): step: replayed b00d78e5a6a889eab689ee7f644f43c7cd1bd281 as 0db978753bd9fb1afe8c6e62809a26837bf23ff7 onto origin/main 227c875ce93b7e908ebcf2f2f363149c144419e2
hug land (crab): step: pushed 0db978753bd9fb1afe8c6e62809a26837bf23ff7 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-e4wde3-kt4t3j-land
hug land (crab): step: CI run 51719958291 on 0db978753bd9fb1afe8c6e62809a26837bf23ff7
hug land (crab): step: local green 0db978753bd9fb1afe8c6e62809a26837bf23ff7 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep, e4wde3, kt4t3j: CI run 51719958291 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j   (a red job is never rerun)
hug land (crab): step: replayed b00d78e5a6a889eab689ee7f644f43c7cd1bd281 as e4ee8e9b353017d4011432c6346e2b164be41427 onto origin/main aaf6ccf43f0a37b306adbc3cd9ea970f4af4fe00
hug land (crab): step: pushed bc89433f885746f5d9677b2f6431241e3781cab5 to ci/g5rw1v-s2fzxz-e4wde3-kt4t3j-sdcftn-land
hug land (crab): step: CI run 51721937463 on bc89433f885746f5d9677b2f6431241e3781cab5
hug land (crab): step: local green bc89433f885746f5d9677b2f6431241e3781cab5 extras
landed e4ee8e9 on main 2026-12-25: Land kt4t3j on main (kt4t3j)
hug land (crab): on main e4ee8e9b353017d4011432c6346e2b164be41427 (CI RUN 51721937463 18/18)
shipped in v2612.0.42 (e4ee8e9)
## History
- 2026-12-24T23:44 todo -> doing/active (take with qdxpch)
- 2026-12-24T23:44 doing/active -> doing/review (review)
- 2026-12-24T23:44 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE b00d78e5a6a889eab689ee7f644f43c7cd1bd281. Read whole. Every HUG_TEAM_ variable is one hug sets for the member itself, so nothing a person sets is lost. kt4t3j needs no code: the build lock covers it.
- 2026-12-24T23:44 answer 1 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T00:34 doing/active -> done (done, by release v2612.0.42: every check holds); was doing_since: 2026-12-24T23:44; doing_with: qdxpch
