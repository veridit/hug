---
id: hx6xj7
title: "Screen tests skipped on a busy Mac must not read as passed"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzzzq"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T03:46"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
review_by: "crab"
review_since: "2026-12-25T03:55"
---

## Goal
An engineer who runs the tmux screen tests before a review learns when they were skipped, and how to run them for real.

## Purpose
2026-12-25 07:33Z panda's whole ./huginn/internal/tui/tmux run said ok in 388 s and was reported as green; loadGate had skipped tests on the busy CPU, and four palette screens were stale. go test hides skips without -v. GitHub's Linux job would have caught it, after a red land.

## Principle
A test still fails only for a defect, never for a busy machine; but a skip is not a pass.

## Details
huginn/internal/tui/tmux/tmux_test.go loadGate (r1vgmr, 9zmq16). Idea: an env var or a small script the review rule names, which exits non-zero with 'N screen tests skipped: CPU busy' and the command to retry only those. Check whether the land's local macOS run can skip them the same way and whether test-shards notices.

## Depends on

## Acceptance
- [x] Test: with the gate giving up, the review command exits non-zero and names the skipped tests; with an idle CPU it is the ordinary run
- [x] Note: whether the land's macOS shards can skip screen tests unseen; if so, the land says it

## Notes


check 1: TestStrictRunFailsWhenScreenTestsWereSkipped (loadguard_test.go): gate giving up records the test; skipReport names it with the retry command and a fix: line; strictExit(0,skips,true)=1, not strict or no skips =0. Red first (undefined skippedTests/skipReport/strictExit). Mutants: strictExit guard removed -> 'strict run with skips exits 0, want 1'; skip recording removed -> 'skippedTests() = []'. main_test.go TestMain prints the report on stderr and applies strictExit; HUG_TMUX_STRICT=1 set in scripts/pretest and scripts/ci-local-macos; on Known list in internal/env. 61598d814988b34137c7656359c18050d4271fdf
check 2: Land's macOS shards ran 'go test -v' but ci-shard.sh ran counts only package ok lines, so a gate skip (shown as '--- SKIP' only) was unseen; pretest ran go test without -v, also unseen. Now both set HUG_TMUX_STRICT=1: the package exits 1 with the report. Not changed: the GitHub Linux job (loadGuard returns early off darwin). Not checked: scripts/land itself beyond ci-local-macos.
Tip 61598d814988b34137c7656359c18050d4271fdf on branch hx6xj7 from origin/main 398333a3c. Run: HUG_TMUX_STRICT=1 go test ./huginn/internal/tui/tmux/ ./internal/env ./internal/repocheck exit 0 (tmux 430s, whole, CPU 38% idle, so no skips); scripts/test-pretest.sh 53 cases 0 failed. No pretest. Not proved end to end: a real busy CPU (the gate waits 3 minutes); the unit test covers recording, report and exit code.
## History
- 2026-12-25T03:46 todo -> doing/active (take)
- 2026-12-25T03:55 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T03:55 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:55 review 1 acknowledged by crab
