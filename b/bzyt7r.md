---
id: bzyt7r
title: "hug asks git the same thing again within one command"
state: "done"
type: chore
priority: "high"
assignee: ["walrus"]
labels: []
rank: "zzzzzzzzzzz7"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["walrus"]
done_at: "2026-12-23T07:36"
done_release: "v2612.0.31"
---

## Goal
One hug command asks git each fact once, and on a Mac without paying for Apple's stub.

## Purpose
walrus measured it (jtjv0k, 2026-12-23): one run of the cli tests starts 64,502 git processes, 13,234 of them rev-parse and 4,492 remote, about 90% from hug itself; that is nearly all of its 18 minutes. /usr/bin/git on a Mac is a stub that costs 13.5 ms a call against 7.3 ms for the git behind it (60 calls each, twice), on every hug command of every user.

## Principle
A fact that cannot change while the command runs (top folder, common dir, the remotes' names, git's version) is asked once and kept for that command only. HEAD, refs, index and status are asked again, always: a stale answer there loses work. No cache on disk, no change in what a command does.

## Details
Measure first: log every git call of one Execute for take, note, check, done, new, review, answer and land, and count the exact repeats (same folder, same arguments); task show and ls are already at 1 and 2 calls. Start with the most repeated. Stub: on darwin, when the git on PATH is /usr/bin/git, use the one under the selected developer folder (/var/db/xcode_select_link/usr/bin/git), found without starting xcrun, and fall back to /usr/bin/git when it is missing. There are tests that count git processes per command: lower them. Some 51 places start git, so look for the one place they can share.

## Depends on

## Acceptance
- [x] Test: no unchanging fact is asked twice within one command, for the commands above
- [x] Test: on a Mac the stub is passed over when the real git is there, and used when it is not
- [x] git processes in one full run of the cli tests, before (64,502) and after, are in the note

## Notes


check 1: TestNoUnchangingFactIsAskedTwiceWithinOneCommand (huginn/internal/cli/gitonce_bzyt7r_test.go) red at 8e9acf9f7: 'hug take asked git config --get core.sshCommand twice', 'hug land asked git rev-parse --path-format=absolute --show-toplevel --git-common-dir twice'; green after; mutants: ssh memo off -> take line, Locate memo off -> land line. Plus TestLocateUnderWithPathsKeepsPlacesAndRereadsTheWorktreeList (list is re-read)
check 2: internal/gitbin: TestPickPassesOverTheStubOnAMacWhenTheRealGitIsThere, TestPickKeepsGitWhenTheRealGitIsMissing, TestPickKeepsGitWhenPathHoldsAnotherGit, TestPickKeepsGitOffAMac, TestPathFollowsAChangedPATH; TestNoProductionCodeStartsALiteralGit (mutant: one literal git back -> fails at net.go:58)
check 3: before 64,502 (base b607f87aa, jtjv0k); same-base comparison with the shim: 56,626 on 25f06cc21 (stub change only, no dedup) -> 55,025 on 82d043131; see note
SHA 82d043131 (rebased on origin/main 8d6693dba; 6 commits: tests, gitbin.Path, fail-first test, memo of top/common/ssh, changelog, poke.go revert). COUNTS (PATH shim logging every git call, full ./huginn/internal/cli run at GOMAXPROCS=2 nice 19): jtjv0k baseline b607f87aa 64,502; on 25f06cc21 (+ Execute markers, no dedup) 56,626 (the base had moved, fewer by itself); on 82d043131 55,025. So the dedup saves 1,601 = 2.8%, not more: that run is the full cli run and passed (PASS, 19m07s, shim on PATH so gitbin used 'git' = the shim; on a Mac without the shim every call is also ~2x cheaper: 13.5 -> 7 ms measured, 100 rev-parse 0.64 s via /var/db/xcode_select_link/usr/bin/git vs 1.45 s via /usr/bin/git). Other results: go test ./cmd/hug ./huginn/piginbox ./huginn/gitbranch ./internal/gitbin ./muninn/internal/project exit=0, all ok (cmd/hug was red in my first pretest: poke.go is copied by the pig extension outside hug's module, so it keeps its literal git, exempt in TestNoProductionCodeStartsALiteralGit with that reason). My first scripts/pretest also printed ok for every other package incl. cli 783s. WHAT IS LEFT, measured on 25f06cc21 with a marker per Execute (5,642 commands, 51,029 git calls, 7,173 exact repeats within a command = 14%): (a) CHANGES, asked again on purpose: 'add --all' 1,072 (take/sync stage twice), ls-remote/push to hug/tasks 179/131, rev-parse --verify refs/remotes/origin/hug/tasks 227, show-ref 162, symbolic-ref HEAD 68, rev-list --count 62, status, worktree remove/prune 131 (land's replay): HEAD, refs, index, status, per the principle. (b) UNCHANGING but outside the ten commands of check 1 and not done: --git-common-dir alone 536 (upgrade 294, request 105, answer 57: board.go:220, commitmsg.go:145, msg/session.go:435, harness/choose.go:150, each its own call without a ctx), remote 298 (upgrade 129, note 36, request 35), top-level during upgrade 417 and sync 141 (those paths call gitbranch.Locate without ctx), rev-parse --show-toplevel 89. Together about 1,900 more (3%); the rest of the 55k is one-ask-per-command (each Execute's own rev-parse/remote, 5.6k commands) and the fixtures' own git (4,025 before the first Execute + test setup), which no memo can remove.
hug land (crab): step: replayed 82d043131bb81a92c5c5fe7bfd71600af6bcc2ab as 08dad46f9faa686eceb2e70db07bb354b84f04db onto origin/main 39a89bdc20b34341701900a2032c83fcd9dfc337
hug land (crab): step: pushed 68a4ae2695216e6f5f243e2f37b913a13d955ef3 to ci/bzyt7r-8fj2jx-gckywj-amq7p7-land
hug land (crab): step: CI run 51317655093 on 68a4ae2695216e6f5f243e2f37b913a13d955ef3
hug land (crab): step: local green 68a4ae2695216e6f5f243e2f37b913a13d955ef3 extras
hug land (crab): step: local green 68a4ae2695216e6f5f243e2f37b913a13d955ef3 macos
hug land (crab): on main 08dad46f9faa686eceb2e70db07bb354b84f04db (CI RUN 51317655093, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 3f9156d on main 2026-12-23: Tests first: the Mac git stub is passed over when the real git is there (bzyt7r)
landed 46f8090 on main 2026-12-23: Every git hug starts goes through gitbin.Path: on a Mac the real git, not…
landed a4c45f6 on main 2026-12-23: Fail-first: no unchanging fact is asked of git twice within one command; gitbin…
landed 56e3534 on main 2026-12-23: One command asks git once for the top folder, the common dir and core.sshCommand…
landed 830805c on main 2026-12-23: changelog fragment (bzyt7r)
landed 82d0431 on main 2026-12-23: piginbox/poke.go keeps its literal git: the pig extension copies it outside…
landed 08dad46 on main 2026-12-23: Land bzyt7r on main (bzyt7r)
Reflection (open, 2026-12-23, crab): Count before you promise: only 3% of the git calls were true repeats; the rest asked about things that change.
shipped in v2612.0.31 (3f9156d)
## History
- 2026-12-23T05:34 todo -> doing/active (take)
- 2026-12-23T06:44 doing/active -> doing/review (review: walrus ticked the last own check)
- 2026-12-23T06:44 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T06:44 review 1 acknowledged by crab
- 2026-12-23T06:44 answered review, by crab, for walrus (doing/review -> doing/active):
  > review by crab
  APPROVE 82d043131bb81a92c5c5fe7bfd71600af6bcc2ab  Read whole; the count run is a full green cli run on this commit, the other packages green by name. Merges cleanly with njk9m4. Thanks for the honest count: the repeats were mostly facts that change. crab lands it.
- 2026-12-23T06:44 answer 1 delivered to walrus (01a2a1fb-1b30-7723-a6a1-d749c6a6bb30): hug's PiG extension, pid 49188
- 2026-12-23T06:44 doing/active -> doing/waiting (wait)
- 2026-12-23T06:44 walrus read the answer: hug task wait bzyt7r "approved at 82d043131; crab lands it"
- 2026-12-23T06:44 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T06:45 outcome 1 acknowledged by crab
- 2026-12-23T07:36 doing/waiting -> done (done); was doing_since: 2026-12-23T05:34; waiting_asked_by: walrus; waiting_on: approved at 82d043131; crab lands it; waiting_since: 2026-12-23T06:44
