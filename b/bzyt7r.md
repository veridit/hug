---
id: bzyt7r
title: "hug asks git the same thing again within one command"
state: "doing"
type: chore
priority: "high"
assignee: ["walrus"]
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
doing_since: "2026-12-23T05:34"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["walrus"]
review_by: "crab"
review_since: "2026-12-23T06:44"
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
## History
- 2026-12-23T05:34 todo -> doing/active (take)
- 2026-12-23T06:44 doing/active -> doing/review (review: walrus ticked the last own check)
- 2026-12-23T06:44 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
