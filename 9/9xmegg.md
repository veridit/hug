---
id: 9xmegg
title: "A task landed inside another's branch still waits for its land"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["land", "board"]
rank: "zzzzzzzzzzzw"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
doing_since: "2026-12-25T07:31"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
review_by: "crab"
review_since: "2026-12-25T07:48"
---

## Goal
A task whose approved commit is on main leaves stage landing by itself, whichever branch carried it there.

## Purpose
2026-12-25: ggy459 was approved on ysct15's tip 07d1d2349 and shipped in v2612.0.47, but stayed in landing, and since 8svjjp the board line told crab to run hug land ggy459 on it.

## Principle
The fact is git's: the approved commit, or its replayed one, is reachable from main. One place decides (landingOf and the note deduce writes), no second rule in the cue. No new git process on a read; the note is written where landed notes are written now.

## Details
Cause: 'landed SHA on main' is noted only for commits whose message names the task. ggy459's note named 9b8eff7, not the approved 07d1d23 that landingOf (huginn/internal/task/step.go:417) looks for. Same when one branch holds two tasks (hug task take B --with A). crab wrote ggy459's note by hand.

## Depends on

## Acceptance
- [x] Test, red first: tasks A and B approved on one tip that only names A; after hug land A both leave landing, B gets the landed note with the approved SHA, and nobody is told to land B
- [x] Test: B approved on a commit that is not on main stays in landing
- [ ] Test: after a release tag holds the approved commit of a task no commit subject names, the task gets its shipped note and closes when every check holds

## Notes


DESIGN (sheep). Fact: git's. In the deduce pass (cli/deduce.go planDeductions, already a write path, already holding git), after PlanLanded: every task in state doing whose newest review answer approves with SHA X (Task.Landing != '', i.e. still in landing) is asked ONE git call: merge-base --is-ancestor X <main ref>; when true it gets the existing note LandedNote(commit X, branch) = 'landed X7 on main DATE: SUBJECT' (hasNote prefix 'landed X7' keeps it once), which landingOf already reads as landed (prefix of the approved sha), so stage leaves landing in the same Parse; no second rule in the cue. A replayed land commit is covered as today by hug land's own 'on main' note. Not read: git is not run on reads (board commands); only the deduce pass (sync, background, hug land's end) asks, and only for landing tasks (a handful). X not on main -> no note (check 2). Idempotent per task and commit. Tests (red first): cli, land fixture: A and B approved on one tip whose commit names only A; hug land A; both leave landing, B has 'landed <approved7> on main', hug task next/lines do not tell to land B; and B approved on a commit not on main stays landing.
check 1: TestLandCarriesAnotherTaskApprovedAtTheSameTip: red at the test commit (B still in landing, no note), green at 8fe2c2a58161b7320248e2b091cd428599f3b12c
check 2: TestLandedNoteNeedsTheApprovedCommitOnMain green; mutant (is-ancestor guard off) fails it
At 8fe2c2a58161b7320248e2b091cd428599f3b12c: task.PlanApproved (deduce.go) + planDeductions asks one merge-base --is-ancestor per landing task; cli land.go landCarried runs one deduce pass after a successful land. Ran: ./huginn/internal/task, repocheck, cli '^(TestLand|TestDeduce)' ok 396 s, vet. changelog.d/9xmegg.md.
## History
- 2026-12-25T07:31 todo -> doing/active (take)
- 2026-12-25T07:48 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T07:48 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T07:48 review 1 acknowledged by crab
