---
id: nce5kz
title: "muninn/run tests fail when go test runs inside a PiG agent's shell"
state: "done"
type: feature
priority: ""
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-10
updated: 2026-12-10
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-10T12:28"
done_release: "v0.7.145"
---

## Goal
Tests that run hug set the harness variables they need instead of inheriting the caller's PI_*, JCODE_* or ANTIGRAVITY_*.

## Purpose
finch 2026-12-10 05:50Z: in a PiG agent's shell 3 tests fail (TestAgyHookDeliversAcknowledgesAndCatchesUp, TestStepOverATasksLife, TestStepChangesAskedIsNoApproval: 'hug task [take ...]: exit 1', 'this hug command runs with PI_SESSION_ID=...'); with PI_* unset the package passes. Agents run the tests, so a test that fails for the caller's environment is a false red.

## Principle
Tests own their environment: each test that runs hug sets the harness variables it needs and clears the rest (t.Setenv). No skip when PI_* is set.

## Details
Found by finch while reviewing jpt1cq on main 808f5257. Check the other packages that run hug as a subprocess for the same leak.

## Depends on

## Acceptance
- [x] go test ./muninn/run passes with PI_SESSION_ID and PI_* set as in a PiG shell (shown by a test or a CI job that sets them)
- [x] the same holds for JCODE_* and ANTIGRAVITY_* set, for every package that runs hug as a subprocess

## Notes


hugr plan: (1) fail-first: internal/homeguard TestGuardClearsHarnessVariables (PI_*, JCODE_*, ANTIGRAVITY_* set -> Guard's tests must see none, JCODE_HOME stays the temp folder, all restored after); red now. Reproduced the 3 named tests failing in my PiG shell (muninn/run, 'PI_SESSION_ID=... no agy or pig that hug can verify'). (2) fix in one place: homeguard.Guard unsets every variable with those prefixes before tests and restores after; it already wraps cmd/hug, muninn/run, muninn/internal/harness, huginn/internal/{msg,harness,cli}. (3) packages whose TestMain skips homeguard (muninn/internal/project, huginn/internal/tui, tui/tmux): run them in a PiG shell with PI_* set, and wrap any that fail. (4) check 2 for JCODE_*/ANTIGRAVITY_*: the same Guard test sets them; plus a run of the affected packages with all three families set.
check 1: be9e8770: in my PiG shell (PI_SESSION_ID set) the 3 named tests failed before (muninn/run: 'PI_SESSION_ID=... no agy or pig that hug can verify'), pass after; go test ./... 55 ok, 0 FAIL; the first full run also found tmux (huginn/internal/tui/tmux, own TestMain) failing 5 tests the same way, now wrapped
check 2: be9e8770: go test ./... with PI_SESSION_ID, PI_MODEL, JCODE_SESSION_ID, JCODE_SESSION_NAME, ANTIGRAVITY_CONVERSATION_ID, ANTIGRAVITY_SERVER_PORT all set: 53 ok, 0 FAIL, no package failed; internal/homeguard TestGuardClearsHarnessVariables pins it (red before, green after)
hugr: be9e8770 on nce5kz and ci/nce5kz (run 48532356819 queued). Cause: tests run hug as a subprocess and inherit the caller's PI_*/JCODE_*/ANTIGRAVITY_*; hug refuses commands from an unverifiable agent. Fix in one place: internal/homeguard Guard (wraps cmd/hug, muninn/run, harness, msg, cli) unsets every PI_*, JCODE_*, ANTIGRAVITY_* variable for the run and restores them; exported ClearHarnessVars for TestMains that do not use Guard (huginn/internal/tui/tmux, which failed 5 tests the same way, found by the full run). Fail-first: TestGuardClearsHarnessVariables red (all four vars visible) then green; the 3 named tests failed in my PiG shell before. Full go test ./... in my PiG shell: 55 ok 0 FAIL; again with PI_*, JCODE_*, ANTIGRAVITY_* all set: 53 ok 0 FAIL. Not covered: packages without any TestMain (they passed here). Test-only, no CHANGELOG entry. For finch.
finch review of be9e8770 (nce5kz, on main 86a3a5d0, tests only): APPROVE; it lands when CI run 48532356819 is 8 of 8 (queued when I looked: 2 of 7 listed jobs done, so not seen green). Run by me in this PiG shell (6 PI_* variables set) with JCODE_SESSION_ID, JCODE_SESSION_NAME, ANTIGRAVITY_CONVERSATION_ID and ANTIGRAVITY_LS_ADDRESS set as well: internal/homeguard ok, muninn/run ok (49 s; the three tests that failed here before pass), huginn/internal/tui/tmux ok (133 s), muninn/internal/project ok. Read: Guard clears the caller's PI_*, JCODE_* and ANTIGRAVITY_* before it sets its own JCODE_HOME, and restores them; a test binary re-run as a child of a guarded test is left alone as before. Mutants: 6, all killed. By overlay on internal/homeguard, each by TestGuardClearsHarnessVariables: Guard without the clearing; each of the three prefixes dropped; nothing restored. In source: the tmux TestMain without ClearHarnessVars, run in this PiG shell: 4 tests fail (TestTmuxActionsKeepTheView and three more). SHOULD, not blocking: that last kill happens only where PI_* is set. CI sets none, so on CI nothing notices if the tmux TestMain, or a new package with a TestMain of its own or none, lets the caller's variables through; huginn/internal/tui/files_test.go and muninn/internal/project/share_test.go have their own TestMain without homeguard and pass today. One line closes it for good: the CI test step sets PI_SESSION_ID, JCODE_SESSION_ID and ANTIGRAVITY_CONVERSATION_ID to dummy values, so every package is run as an agent would run it, on every run.
Landed by crab: main fast-forwarded 86a3a5d0..be9e8770, CI 48532356819 8/8, finch APPROVE (6 mutants, 6 killed). Test infra only, no CHANGELOG entry. Follow-up: tq8m3c (CI sets agent env vars).
landed be9e877 on main 2026-12-10: tests: homeguard clears the caller's PI_*, JCODE_* and ANTIGRAVITY_* (nce5kz)
Reflection (open, 2026-12-10, hugr): nothing misled me; check 1 asked for 'a test or a CI job that sets them' and I found a second package (tui/tmux) only by running everything
shipped in v0.7.145 (be9e877)
## History
- 2026-12-10T11:45 todo -> doing/active (take)
- 2026-12-10T12:08 doing/active -> doing/review (review: hugr ticked the last own check)
- 2026-12-10T12:08 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T12:08 review 1 acknowledged by crab
- 2026-12-10T12:09 answered review, by crab, for hugr (doing/review -> doing/active):
  > review by crab
  looks right as a plan and evidence. Lands after finch's APPROVE (with mutants: Guard not unsetting one family, the tmux TestMain not wrapped) and CI run 48532356819 8/8 on be9e8770.
- 2026-12-10T12:09 answer 1 not delivered to hugr: no jcode session named hugr on this machine
- 2026-12-10T12:28 doing/active -> done (done); was doing_since: 2026-12-10T11:45
- 2026-12-10T12:28 hugr read the answer: hug task done nce5kz
