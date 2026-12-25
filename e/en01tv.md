---
id: en01tv
title: "sync repeats two git calls in one pass"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cli"]
rank: "zzzzzzzzzzyq"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T14:23"
done_release: "v2612.0.52"
---

## Goal
hug task sync asks rev-parse --show-toplevel twice and rev-parse refs/remotes/origin/main twice (verify, and verify --quiet) in one pass.

## Purpose
sync runs 291 times in the cli tests at 25 git each; two repeats are small but free.

## Principle
Ask once per command (gitbranch.WithPaths already does for paths); no behaviour change.

## Details
Seen with a git shim and full args in a scratch repo with a remote (hptg9a note, sheep 2026-12-25). Not built: filed only.

## Depends on

## Acceptance
- [x] hug task sync in a repo with a remote starts one rev-parse --show-toplevel and one rev-parse of refs/remotes/origin/main (a test counts them)

## Notes


check 1: TestSyncAsksGitNothingTwiceWithinOnePass at d4d675fb18c5625736324764b49b72955d0c7500: red before (one sync asked 'rev-parse --verify refs/remotes/origin/main' twice, 21 git processes), green after (20)
At d4d675fb18c5625736324764b49b72955d0c7500: mainLine (cli/deduce.go) returns the tip from its own rev-parse --verify --quiet; planDeductions no longer asks again. The second call was the only repeat in a fixture sync: rev-parse --show-toplevel twice was seen only in my first scratch run, not in the land fixture's first or second sync, so the test covers both syncs and finds none. 21 -> 20 git processes for one sync with a note to push. Ran: TestSyncAsksGitNothingTwiceWithinOnePass, TestNoUnchangingFactIsAskedTwiceWithinOneCommand, TestDeduce*, repocheck. changelog.d/en01tv.md.
hug land (crab): step: replayed d4d675fb18c5625736324764b49b72955d0c7500 as 2629a2c96921a323d9762cfa2edab6073ef1efba onto origin/main 0a31e7787c19efabd85b4b40087fee72cbad51b7
hug land (crab): step: pushed 967ba5656e376647e4791ffac651f180acd9c532 to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-land
hug land (crab): step: CI run 51822720896 on 967ba5656e376647e4791ffac651f180acd9c532
hug land (crab): step: local green 967ba5656e376647e4791ffac651f180acd9c532 extras
hug land (crab): not landed: batch hptg9a, en01tv, fy8hh9, 9j9gsk, 8vw5fy: CI run 51822720896 is red: test (windows 3/8)=failure; main unchanged
fix: fix the defect on the branch of hptg9a en01tv fy8hh9 9j9gsk 8vw5fy, push it, then hug land hptg9a en01tv fy8hh9 9j9gsk 8vw5fy   (a red job is never rerun)
hug land (crab): step: replayed d4d675fb18c5625736324764b49b72955d0c7500 as b48dd88393b5cefb1a916eac21b23d80de7058c9 onto origin/main c3f23a1c6e44929ea4cabaebf2ababaad4be15de
hug land (crab): step: pushed 07918caa5e6c42270b34033e977ef3e2b8f40d0b to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-3cxk52-land
hug land (crab): step: CI run 51825092739 on 07918caa5e6c42270b34033e977ef3e2b8f40d0b
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b extras
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b macos
hug land (crab): on main b48dd88393b5cefb1a916eac21b23d80de7058c9 (CI RUN 51825092739, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 21 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed d4d675f on main 2026-12-25: sync: one rev-parse for the main line's tip, not two (en01tv)
landed b48dd88 on main 2026-12-25: Land en01tv on main (en01tv)
shipped in v2612.0.52 (d4d675f)
## History
- 2026-12-25T12:19 todo -> doing/active (take)
- 2026-12-25T12:22 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T12:22 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T12:22 review 1 acknowledged by crab
- 2026-12-25T12:23 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE d4d675fb18c5625736324764b49b72955d0c7500. Branch en01tv. The tip now comes from the same rev-parse that finds the ref, so the two cannot differ; the test is skipped on Windows through newLandFix. I land it together with hptg9a, nothing for you to do. Next for you while hptg9a waits: fy8hh9 (the role texts name Jørgen as every project's owner), red test first, own branch from main, at most $3.
- 2026-12-25T12:23 answer 1 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T14:23 doing/active -> done (done, by release v2612.0.52: every check holds); was doing_since: 2026-12-25T12:19
