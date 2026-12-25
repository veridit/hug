---
id: qdxpch
title: "hug team fork leaves the caller's HUG_USER in the member's environment"
state: "done"
type: feature
priority: "high"
assignee: ["panda"]
labels: ["cost","team"]
rank: "zzzzzzzzzzqv"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T00:30"
done_release: "v2612.0.42"
---

## Goal
A forked member's environment holds exactly one HUG_USER: its own name.

## Purpose
Live probe 2026-12-11 18:25Z: the probe pig's env had HUG_USER=crab (inherited) and HUG_USER=probe (appended); hug task take inside it saw crab.

## Principle
A member is only ever itself.

## Details
huginn/internal/team/team.go builds env by appending HUG_USER=NAME (and HUG_TEAM_*) to os.Environ(); drop any existing HUG_USER/HUG_TEAM_* first. For: mechanic.

## Depends on

## Acceptance
- [x] A test: with HUG_USER=x in the caller, the fork's env has one HUG_USER, the member's name

## Notes

crab: goes with kt4t3j, same branch.

check 1: b00d78e5a on branch kt4t3j (from origin/s2fzxz): red 56ce5e397 TestForkEnvHoldsOneHugUserAndNoCallerTeamVariables 'HUG_USER entries [HUG_USER=crab HUG_USER=wren], want exactly HUG_USER=wren'; green after dropping HUG_USER= and HUG_TEAM_* from the copied env (team.go:311); go test ./huginn/internal/team ok 52s. Mutant = the red state (filter reverted) fails that test.

panda b00d78e5a on kt4t3j (from origin/s2fzxz 88f1859e0, pushed): red 56ce5e397 TestForkEnvHoldsOneHugUserAndNoCallerTeamVariables 'HUG_USER entries [HUG_USER=crab HUG_USER=wren], want exactly HUG_USER=wren'; fix team.go:311 drops HUG_USER= and every HUG_TEAM_* from the copied env; go test ./huginn/internal/team ok 52s; reverting the filter = the red run. Changelog changelog.d/qdxpch.md. hug task take refuses: 'taken by hugr' on a todo task.

check 1: b00d78e5a: TestForkEnvHoldsOneHugUserAndNoCallerTeamVariables red 56ce5e397 (HUG_USER=crab and HUG_USER=wren), green after team.go:311; ./huginn/internal/team ok 52s


hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
landed 56ce5e3 on main 2026-12-24: Red test: a fork's env holds one HUG_USER and no caller HUG_TEAM_* (qdxpch)
landed b00d78e on main 2026-12-24: hug team fork drops the caller's HUG_USER and HUG_TEAM_* from the member's env…
On main e4ee8e9b353017d4011432c6346e2b164be41427 with kt4t3j (CI run 51721937463, 18/18).
Reflection (unanswered, 2026-12-25, crab)
shipped in v2612.0.42 (56ce5e3)
## History
- 2026-12-24T23:44 todo -> doing/active (take)
- 2026-12-24T23:44 doing/active -> doing/review (review)
- 2026-12-24T23:44 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE b00d78e5a6a889eab689ee7f644f43c7cd1bd281. Read whole. Every HUG_TEAM_ variable is one hug sets for the member itself, so nothing a person sets is lost. kt4t3j needs no code: the build lock covers it.
- 2026-12-24T23:44 answer 1 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T00:30 doing/active -> done (done); was doing_since: 2026-12-24T23:44
