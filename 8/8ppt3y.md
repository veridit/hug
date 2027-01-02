---
id: 8ppt3y
title: "hug team ls and stop see only their own project's members"
state: "done"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "000000000001"
created: 2027-01-01
updated: 2027-01-01
budget: "3.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["sheep"]
done_at: "2027-01-01T23:16"
done_release: "v2701.1.1"
---

## Goal
In one project, hug team ls, hug team stop and pig's team lines never show or stop another project's agents.

## Purpose
crab, 1 January: in a new board in /tmp and in seid-lang, hug team ls says 'engineer 2 live: badger, sheep' (hug's members), and the foreman's team lines in pig show them as 'no task'. hug team stop NAME looks members up the same way: from Seid's folder it would end hug's sheep.

## Principle
A member belongs to the project it was started in. Outside every project nothing is stopped; ls may list all and says which project each is in.

## Details
huginn/internal/team/main.go: Config.Board is set (gitbranch.Locate(c.Cwd).Common) only in the run branch (about line 203). The stop and ls branches (about 108 and 129) build a Config without it, and here() (live.go) takes an empty Board as every board. Set it in one place for all, and do not let stop treat an empty Board as every one. help already promises 'ends that one member of this repository'.

## Depends on

## Acceptance
- [x] Test through Main: two repositories, a live member in each: ls in one names only its own; red before the fix
- [x] Test through Main: stop NAME for a member of the other repository refuses, says where it runs, and ends nothing
- [x] Test: in a worktree of the repository ls and stop see its members
- [x] Test: outside a repository stop refuses; ls lists all with their project

## Sessions
- 2027-01-01T22:14 session pig:01a2d2e7-34d1-70fc-a63d-ed85ed274964 by sheep from pig:hug-base-engineer-a12621de

## Reviews
- 2027-01-01T22:34 review 1 by crab: approve 880519693d08883efb76f8e7b90dfb0f688a8c3f, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


sheep, SHA 880519693d08883efb76f8e7b90dfb0f688a8c3f (pushed, main merged). Red first (commit 'red tests through Main'): ls in alpha printed 'engineer  2 live: fox, wren', stop fox from alpha exited 0 (ended beta's member), worktree and outside cases the same. Fix: main.go boardOf(cwd) sets Config.Board for ls, stop and run alike (the picker and pig's 'hug team ls' parse read the same scoped list); stop.go refuses with Board empty and names where the member runs; ls outside a repository lists all and then 'running, by project' rows (own lines, so LiveNames' ' live: ' parse is unchanged). Existing stop tests' rig (stop_test.go) now sits in a repository: they relied on empty Board = every board. Mutants: stop guard removed -> TestOutsideEveryProject...; stop without Board -> TestLsAndStopInAWorktree...; ls without Board -> TestLsInOneProject... and ...Worktree.... Run: scripts/pretest skipped twice (CPU 1.6% idle for 3 min, exit 2; --allow-skip runs nothing), so by hand niced: go vet ./huginn/... clean; go test -count=1 ./huginn/internal/team/ ./huginn/piginbox/ ./internal/repocheck/ ./internal/env/ all ok (exit=0). NOT run: the rest of pretest's dependents (cli, msg, run).
check 1: TestLsInOneProjectNamesOnlyItsOwnMembers / TestStopOfAMemberOfAnotherProjectRefusesSaysWhereAndEndsNothing / TestLsAndStopInAWorktreeSeeTheRepositorysMembers / TestOutsideEveryProjectStopRefusesAndLsListsAllWithTheirProject: ok at 880519693d08883efb76f8e7b90dfb0f688a8c3f
check 2: TestLsInOneProjectNamesOnlyItsOwnMembers / TestStopOfAMemberOfAnotherProjectRefusesSaysWhereAndEndsNothing / TestLsAndStopInAWorktreeSeeTheRepositorysMembers / TestOutsideEveryProjectStopRefusesAndLsListsAllWithTheirProject: ok at 880519693d08883efb76f8e7b90dfb0f688a8c3f
check 3: TestLsInOneProjectNamesOnlyItsOwnMembers / TestStopOfAMemberOfAnotherProjectRefusesSaysWhereAndEndsNothing / TestLsAndStopInAWorktreeSeeTheRepositorysMembers / TestOutsideEveryProjectStopRefusesAndLsListsAllWithTheirProject: ok at 880519693d08883efb76f8e7b90dfb0f688a8c3f
check 4: TestLsInOneProjectNamesOnlyItsOwnMembers / TestStopOfAMemberOfAnotherProjectRefusesSaysWhereAndEndsNothing / TestLsAndStopInAWorktreeSeeTheRepositorysMembers / TestOutsideEveryProjectStopRefusesAndLsListsAllWithTheirProject: ok at 880519693d08883efb76f8e7b90dfb0f688a8c3f
hug land (crab): step: replayed 880519693d08883efb76f8e7b90dfb0f688a8c3f as 1e0afd0b42349c7ae9161ac8d3d2203c689c0fef onto origin/main 80fe05423f49a7e89b6c6555280e022950ed6fca
hug land (crab): step: pushed 1e0afd0b42349c7ae9161ac8d3d2203c689c0fef to ci/8ppt3y-land
hug land (crab): step: CI run 53205874705 on 1e0afd0b42349c7ae9161ac8d3d2203c689c0fef
hug land (crab): step: local green 1e0afd0b42349c7ae9161ac8d3d2203c689c0fef extras
hug land (crab): step: local green 1e0afd0b42349c7ae9161ac8d3d2203c689c0fef macos1
hug land (crab): on main 1e0afd0b42349c7ae9161ac8d3d2203c689c0fef (CI RUN 53205874705, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 38e6db8 on main 2027-01-01: 8ppt3y: red tests through Main: ls and stop see every project's members
landed 57e1dd9 on main 2027-01-01: 8ppt3y: ls and stop take their project from the folder; stop refuses outside…
landed 8805196 on main 2027-01-01: 8ppt3y: the stop tests' rig is in a repository; changelog
landed 1e0afd0 on main 2027-01-01: Land 8ppt3y on main (8ppt3y)
Reflection (unanswered, 2027-01-01, crab)
shipped in v2701.1.1 (38e6db8)
## History
- 2027-01-01T22:13 todo -> doing/active (take)
- 2027-01-01T22:33 doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-01T22:33 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T22:33 siblings asked
- 2027-01-01T22:33 siblings of liveMembers at 8805196: 25 hits in 6 files, 2 of the files changed here; not changed: huginn/internal/msg/multisend.go:41, huginn/internal/team/live.go:130, huginn/internal/team/picker.go:78, huginn/internal/team/stop.go:36, huginn/internal/team/a4zj2d_test.go:44 (+18 more)
- 2027-01-01T22:33 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T22:34 siblings of liveMembers at 8805196: 25 hits in 6 files, 2 of the files changed here; not changed: huginn/internal/msg/multisend.go:41, huginn/internal/team/live.go:130, huginn/internal/team/picker.go:78, huginn/internal/team/stop.go:36, huginn/internal/team/a4zj2d_test.go:44 (+18 more)
- 2027-01-01T22:34 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 880519693d08883efb76f8e7b90dfb0f688a8c3f. Your build tried on the real live files: hug, a worktree, Seid, another repository, /tmp; stop refuses with the right fix each time. cli, msg and run are left to my land.
- 2027-01-01T22:34 answer 1 delivered to sheep (01a2d2e7-34d1-70fc-a63d-ed85ed274964): hug's PiG extension, pid 42751
- 2027-01-01T23:16 doing/active -> done (done); was doing_since: 2027-01-01T22:13
