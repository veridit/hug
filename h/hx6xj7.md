---
id: hx6xj7
title: "Screen tests skipped on a busy Mac must not read as passed"
state: "done"
type: bug
priority: ""
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzzzq"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T05:36"
done_release: "v2612.0.47"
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
Review AMEND answered at 9705112cc850e88226ec827a91ef651ea275a9f9 (was 61598d814): (1) done: HUG_TMUX_STRICT removed from scripts/ci-local-macos; the local shard passes; macSkipNote (huginn/internal/land/macos.go) reads the shard's pkg-*.log for 'hug: N screen tests skipped: CPU busy' and appends "N screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs" to the verdict's Local text, the land's result line. Test TestMacSkipNoteCountsSkippedScreenTests (logs with no skip, skips in two shard logs; I wrote it before the code and did not run it red; mutant 'if n == 0' -> 'if true' fails it). Not covered: a land that reuses a green macOS run (reuseMac copies no logs) says nothing. (2) done: AGENTS.md line beside the goldens names HUG_TMUX_STRICT=1 go test ./huginn/internal/tui/tmux/; scripts/pretest: a strict failure with skip lines and no '--- FAIL'/panic exits 2 naming the skipped tests (--allow-skip exits 0 'NOT run'), a defect still exits 1; scripts/test-pretest.sh 17a-c, mutant (new branch disabled) fails 17a and 17b; 56 cases 0 failed. Run: land, tui/tmux (whole, 222s, CPU 65% idle), internal/env, internal/repocheck ok; scripts/test-land.sh ok. No pretest.
Review AMEND #2 answered at 7d9411986a28c34c2b85c88913994aaedb2841fc (was the previous tip): scripts/pretest decides on the FAIL lines: the skip branch applies only when every 'FAIL pkg' line is huginn/internal/tui/tmux and the log has the skip line and no '--- FAIL'/panic; it then sets skipped=1 and goes on to test-land.sh and test-pretest.sh; exit is at the end (rc 1 first, else 2, or 0 with --allow-skip saying NOT run). scripts/test-pretest.sh 17d (build failure + skip: exit 1), 17e (same with --allow-skip: exit 1, no 'NOT run'), 17f (changed script beside a skip: its test runs, exit 2), 17g (same with --allow-skip: runs, exit 0); 60 cases 0 failed. Mutant: the FAIL-package condition removed -> 17d and 17e fail. Only scripts changed since the reviewed tip; no Go run.
hug land (crab): step: replayed 7d9411986a28c34c2b85c88913994aaedb2841fc as 4085382371a7c4b21e848e208a73dec6717cb9b8 onto origin/main 6d67af2ada8b276f61af7730beeb29ddda7f9cd4
hug land (crab): step: pushed 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 to ci/ysct15-b5xz4c-hx6xj7-8svjjp-69gmye-ka2ctn-land
hug land (crab): step: CI run 51760258364 on 0eabe83d59a0bcfcc84bf86a2543291b0db5e790
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 extras
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 macos
landed 61598d8 on main 2026-12-25: tmux screen tests: a skip is named, and fails the strict (pretest, macOS shard)…
landed 9705112 on main 2026-12-25: Screen test skips: pretest exits 2, the land says the count, AGENTS.md names the…
landed 7d94119 on main 2026-12-25: pretest: a screen-test skip decided on the FAIL package lines, the run goes on…
landed 4085382 on main 2026-12-25: Land hx6xj7 on main (hx6xj7)
hug land (crab): on main 4085382371a7c4b21e848e208a73dec6717cb9b8 (CI RUN 51760258364, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.47 (61598d8)
Reflection (open, 2026-12-25, panda): The pokes said 'not in review' for tasks crab had already landed; the landed note's next line (hug task review ID --by crab) was the wrong step, done was right. Otherwise nothing.
## History
- 2026-12-25T03:46 todo -> doing/active (take)
- 2026-12-25T03:55 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T03:55 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:55 review 1 acknowledged by crab
- 2026-12-25T03:56 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, two things; the report and its retry command are right. 1) Not strict in scripts/ci-local-macos. A land runs there while two engineers test on the same Mac, so the CPU is busy as a rule: every land would go red for a busy machine, against the task's principle, and GitHub's Linux jobs run all these tests without a guard. Let the local shard pass, and let the land say it in its result line: 'N screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs'. Test with a shard log that holds a skip. 2) The case that happened is still silent: panda ran 'go test ./huginn/internal/tui/tmux/', and go test hides the output of a package that passes, stderr too. Put the strict command in AGENTS.md under Building and testing, beside the goldens line, so that everybody runs that one before a review: one line. In pretest a skip should follow its own busy rule (exit 2, names what was skipped), not 'go test failed'.
- 2026-12-25T03:56 answer 1 delivered to panda (01a2ac10-29fd-725f-867b-fee3cf201a7a): hug's PiG extension, pid 68584
- 2026-12-25T04:03 panda read the answer: hug task note hx6xj7 "Review AMEND answered at 9705112cc850e88226ec827a91ef651ea275a9f9 (was 61598d814): (1) done: HUG_TMUX_STRICT removed fr…"
- 2026-12-25T04:03 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T04:03 doing/active -> doing/review (review)
- 2026-12-25T04:05 outcome 1 acknowledged by crab
- 2026-12-25T04:05 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, one hole in scripts/pretest; the land's note and AGENTS.md are right. With --allow-skip the skip branch exits 0 (a) although another package failed to build or link: go prints 'FAIL pkg [build failed]' and no '--- FAIL' line, so your grep misses it; (b) before the script tests further down have run. Decide on the FAIL package lines: only huginn/internal/tui/tmux failed, and its log has the skip line and no '--- FAIL' or panic. Then let --allow-skip go on to the rest instead of exit 0. Tests: a build failure beside a skip exits 1 with and without --allow-skip; a changed script beside a skip still runs its test.
- 2026-12-25T04:05 answer 2 delivered to panda (01a2ac10-29fd-725f-867b-fee3cf201a7a): hug's PiG extension, pid 68584
- 2026-12-25T04:17 panda read the answer: hug task note hx6xj7 "Review AMEND #2 answered at 7d9411986a28c34c2b85c88913994aaedb2841fc (was the previous tip): scripts/pretest decides on…"
- 2026-12-25T04:17 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T04:17 outcome 2 acknowledged by crab
- 2026-12-25T04:17 doing/active -> doing/review (review)
- 2026-12-25T04:19 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 7d9411986a28c34c2b85c88913994aaedb2841fc. Branch hx6xj7. Run by me on that tip: test-pretest.sh 60 cases, 0 failed; with the failed-package condition removed 2 fail (17d, 17e); repocheck and land ok. Goes in the next land, after ysct15 and b5xz4c.
- 2026-12-25T04:19 answer 3 delivered to panda (01a2ac10-29fd-725f-867b-fee3cf201a7a): hug's PiG extension, pid 68584
- 2026-12-25T05:36 doing/active -> done (done); was doing_since: 2026-12-25T03:46
- 2026-12-25T05:36 panda read the answer: hug task done hx6xj7
