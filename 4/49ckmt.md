---
id: 49ckmt
title: "hug team reads the board's hug.toml, not one in the project root"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzz4"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-25T16:09"
done_release: "v2612.0.53"
---

## Goal
The foreman takes the coordinator's name, and role texts name the coordinator and owner, in a real project.

## Purpose
Trial 2026-12-25, v2612.0.52: hug team run foreman on a board with coordinator magpie started as lion. team.go coordinator() and owner() read ROOT/hug.toml; the board's is ROOT/.hug/tasks/hug.toml. The tests wrote it in the root, so they passed.

## Principle
One function gives the board folder, used by every reader in the team package. Tests put hug.toml where hug puts it.

## Depends on

## Acceptance
- [x] Test: with hug.toml only in .hug/tasks, the foreman starts as the coordinator, and the texts name coordinator and owner
- [x] Live: the trial project's foreman starts as magpie

## Notes


Fix at 574338b7e6e6ca908d558ffe27556cf3e5929052, branch crab-teamtoml. Red first: with the tests' hug.toml moved to .hug/tasks (writeBoardToml), 8 tests fail on the old code (team 50 s). Green: huginn/internal/team 50.8 s, huginn/run 4.2 s.
review of 574338b7e by sheep: APPROVE 574338b7e6e6ca908d558ffe27556cf3e5929052. Read: git show 574338b7e; configPath in task/config.go:25 reads <arg>/hug.toml, so passing boardDir (.hug/tasks) is right for Coordinator and People. Other readers: grep of hug.toml, .toml, repoRoot( and hugtask. calls in huginn/internal/team and huginn/run (non-test): live.go:342 reads boardDir (changed here), team.go:181 and :215 the only hugtask calls (both changed), team.go:491/498 get the coordinator through c.coordinator(); main.go:57 and the other hits are comments or .git. Tests: the only WriteFile of a hug.toml in team tests are foreman_test.go:33 (writeBoardToml, .hug/tasks) and pick_test.go:281 (.hug/tasks); a4zj2d_test.go and fy8hh9_test.go now call writeBoardToml; none writes one in the root. Ran: go test ./huginn/internal/team: ok. Not looked at: other packages (cli, land) that read the root.
check 2: The trial project's foreman, started with the fixed binary and the one command, is magpie (it was lion on v2612.0.52)
hug land (crab): not landed: the batch m1t7je k9xkvp a4mcvd 49ckmt 6v5d64 stopped at a4mcvd: the APPROVE on a4mcvd names 1f6bf5a87d304c1a2b80577f298ebe122d34b82a, but the tip of origin/a4mcvd is e606d7d89045cb5c7dc3f12fc228397563006293: the branch changed after the approval
fix: hug task review a4mcvd --by NAME
hug land (crab): step: replayed 574338b7e6e6ca908d558ffe27556cf3e5929052 as 1adc7b4d3237938663fbdc51b6bd277da084026a onto origin/main 30b41942a39944d06ae43330b7aaa3f974986f28
hug land (crab): step: pushed 0c78fb1c704cd270ba74d9378c9a46be7b60d342 to ci/m1t7je-k9xkvp-a4mcvd-49ckmt-6v5d64-land
hug land (crab): step: CI run 51835499225 on 0c78fb1c704cd270ba74d9378c9a46be7b60d342
hug land (crab): step: local green 0c78fb1c704cd270ba74d9378c9a46be7b60d342 extras
hug land (crab): not landed: batch m1t7je, k9xkvp, a4mcvd, 49ckmt, 6v5d64: CI run 51835499225 is red: test (windows 8/8)=failure; main unchanged
fix: fix the defect on the branch of m1t7je k9xkvp a4mcvd 49ckmt 6v5d64, push it, then hug land m1t7je k9xkvp a4mcvd 49ckmt 6v5d64   (a red job is never rerun)
hug land (crab): step: replayed 574338b7e6e6ca908d558ffe27556cf3e5929052 as 9842dc455bb2560e15991d9d15ef93a00c955c34 onto origin/main d3bc5e63a504a7b9ec996ddf66af720b142a94b6
hug land (crab): step: pushed dd03a6505a2ce73035dfc587248dcb3b3ced6e4d to ci/m1t7je-k9xkvp-a4mcvd-49ckmt-6v5d64-land
hug land (crab): step: CI run 51836956225 on dd03a6505a2ce73035dfc587248dcb3b3ced6e4d
hug land (crab): step: local green dd03a6505a2ce73035dfc587248dcb3b3ced6e4d extras
hug land (crab): step: local green dd03a6505a2ce73035dfc587248dcb3b3ced6e4d macos
landed 574338b on main 2026-12-25: hug team reads the board's own hug.toml, not one in the project's root (49ckmt)
landed 9842dc4 on main 2026-12-25: Land crab-teamtoml on main (49ckmt)
hug land (crab): on main 9842dc455bb2560e15991d9d15ef93a00c955c34 (CI RUN 51836956225, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 10 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2612.0.53 (574338b)
## History
- 2026-12-25T14:35 todo -> doing/active (take with z64afg)
- 2026-12-25T14:36 doing/active -> doing/review (review)
- 2026-12-25T14:42 answered review, by sheep, for crab (doing/review -> doing/active):
  > review by sheep
  APPROVE 574338b7e6e6ca908d558ffe27556cf3e5929052
- 2026-12-25T14:42 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T14:43 answer 1 acknowledged by crab
- 2026-12-25T15:11 crab read the answer: hug task check 49ckmt 2 "The trial project's foreman, started with the fixed binary and the one command, is magpie (it was lion on v2612.0.52)"
- 2026-12-25T15:11 doing/landing -> doing/waiting (wait)
- 2026-12-25T16:09 doing/waiting -> done (done, by release v2612.0.53: every check holds); was doing_since: 2026-12-25T14:35; doing_with: z64afg; waiting_asked_by: crab; waiting_on: lands with 6v5d64; waiting_since: 2026-12-25T15:11
