---
id: bz2ae8
title: "Role texts name the project repo, never the foreman's worktree"
state: "doing"
type: feature
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
doing_since: "2026-12-18T08:22"
doing_with: "wm44xf"
stage: "review"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
review_by: "crab"
review_since: "2026-12-18T08:47"
---

## Goal
Role texts tell a member to add its own worktree from the project repo and name no scratch path

## Purpose
2026-12-18 13:05Z: wren checked out and committed wm44xf inside crab's release worktree /Users/jhf/.jcode/scratch/rel-7d600ff, because huginn/internal/team/texts/common.md:5 says 'git -C /Users/jhf/.jcode/scratch/rel-7d600ff fetch origin, then worktree add from origin/main'. otter did the same earlier.

## Principle
Tool, not doctrine: the text names the project folder hug team run already knows (HUG_TEAM_PROJECT) and a worktree path per member and task; a test refuses a role text naming /.jcode/scratch/ or an absolute home path.

## Details
Suggested: 'git: only in your own worktree: git -C PROJECT fetch origin && git -C PROJECT worktree add ../wt-NAME-ID -b ID origin/main', PROJECT and NAME filled by hug team run. Check Seid's texts (testdata/seid) too.

## Depends on

## Acceptance
- [x] No role text names a /.jcode/scratch/ path; a test over huginn/internal/team/texts fails on one
- [x] hug team run's first prompt shows the worktree command with this project's path and the member's name

## Notes

mechanic: wren, after wm44xf (same session).


check 1: TestBuiltInTextsNameNoPath (huginn/internal/team/bz2ae8_test.go); mutant adding a /.jcode/scratch/ line to common.md fails it; CI 50304837713 18/18 on eab8e0fb
check 2: TestFirstMessageShowsTheWorktreeCommand: first message has 'git -C REPO fetch origin && git -C REPO worktree add .../wt-wren-wm44xf -b wm44xf origin/main'; mutants (no -b, no repo block) fail it
## History
- 2026-12-18T08:22 todo -> doing/active (take with wm44xf)
- 2026-12-18T08:47 doing/active -> doing/review (review: wren ticked the last own check)
- 2026-12-18T08:47 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
