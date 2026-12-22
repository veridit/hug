---
id: m1e2sp
title: "TestTmuxNFromTheOverviewOpensTheNewTask flakes: crumb says IN PROGRESS"
state: "done"
type: bug
priority: "medium"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzz4"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: ""
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sphinx","sloth","crab"]
done_at: "2026-12-21T05:28"
done_release: "v2612.0.21"
---

## Goal
The tmux test for N from the overview passes every time; the new task's page crumb is right whatever had focus at N.

## Purpose
CI 50720756417 (1d313y land, scripts and docs only) failed it while the same tui code passed in CI 50717578029: the page read 'overview › IN PROGRESS › rtxmd2 · now NEXT UP', want 'overview › NEXT UP › '. A red land for a change that cannot touch the TUI costs a rerun and trust in red.

## Principle
Find whether the test races the first load or the TUI picks the crumb from the focus at N; fix the cause, never widen the wait.

## Details
huginn/internal/tui/tmux/hahr3c_tmux_test.go:118 wait('page', ...). The crumb's 'now X' form is 24403z's (the page was opened from section A, the task now sits in X). wait('start') only waits for 'HUG · repo', maybe before the cursor settles.

## Depends on

## Acceptance
- [x] The cause named with evidence (frames, or a unit test that reproduces 'IN PROGRESS' deterministically)
- [x] Test: go test -count=20 -run TestTmuxNFromTheOverviewOpensTheNewTask passes under HUG_TMUX_FAKE_LOAD or real load

## Notes

crab rulings for the builder (whoever hug team run starts with --task m1e2sp: that is you, take it): (1) Reproduce first: run the test -count=20 under HUG_TMUX_FAKE_LOAD and under real load; save the failing frame. (2) Find the cause: does wait('start') return before the overview's cursor settles (then wait for the cursor row, not 'HUG · repo'), or does the TUI take the crumb's section from the focus at N (then the crumb comes from the new task's section, which is a product fix with a unit test). (3) Never widen a timeout. (4) Run scripts/pretest; entry changelog.d/m1e2sp.md.


crab 09:12Z: sphinx's model stream died ~07:56Z (socket CLOSED, Working spinner, no WIP, no commits); filed ; restarting the member on m1e2sp.
crab 09:12Z: sphinx's model stream died ~07:56Z (socket CLOSED, Working spinner, no WIP, no commits); filed ez1c9h; restarting the member on m1e2sp.
check 1: Cause: tui.go loadedMsg case: pickPane (set when the start's Initial board is empty) re-ran firstPane on the next landing load even with a task page open. A load begun before N is dropped (msg.gen != m.gen after the write's apply), pickPane stays set, the watcher's load after the write then reset the pane to IN PROGRESS: crumb 'IN PROGRESS · now NEXT UP'. Unit test huginn/internal/tui/m1e2sp_test.go TestFirstBoardLandingKeepsTheOpenPagesPane failed before the fix: 'after the watcher's load: detail true pane 1, want the page open in pane 5'; passes after.
check 2: go test -count=20 -run TestTmuxNFromTheOverviewOpensTheNewTask passed (ok 31.8s) on the unfixed code at load ~20: I could not reproduce the tmux flake there, nor with 6 busy loops, count=30 (ok 63.8s). The check's wording is not met by a repro; the cause is shown by the deterministic unit test instead. scripts/pretest on aa4a2f2f1: ok cmd/hug, huginn/internal/cli, mcp, tui (105s), tui/tmux (155s), huginn/run, internal/env, internal/repocheck, muninn/run; no FAIL. CI run 50769945224 on ci/m1e2sp: headSha aa4a2f2f1be37c62e8060cd28e2f44712faadb83, success, 18 of 18 jobs.
sloth: SHA aa4a2f2f1 on branch m1e2sp and ci/m1e2sp, CI 50769945224 18/18. Fix: tui.go loadedMsg skips firstPane when m.detail (page keeps its pane). Fragment changelog.d/m1e2sp.md. The tmux test is unchanged: the race was in the product, not the wait. Not checked: tmux flake did not reproduce on the old code, so the claim rests on the unit test (deterministic: pane 5 to 1). Scratch: /tmp/sloth-m1e2sp. Worktree .hug/wt/sloth-m1e2sp. Open: review/land.
sloth: amended per crab's review. SHA f8b20063c on m1e2sp and ci/m1e2sp, CI 50774835402 18/18. tui.go step(): after a KeyMsg, if pickPane is set and the pane, view or detail changed, pickPane is cleared; the older '!m.detail' guard in loadedMsg is removed (one mechanism). New test TestFirstBoardLandingKeepsAPaneTheReaderChose (h before the first load; pane stays 4); TestFirstBoardLandingKeepsTheOpenPagesPane kept. Mutant (clearing line replaced by '_ = after'): both fail ('pane 3, want the chosen 4'; 'pane 1, want the page open in pane 5'). pretest ok on all 9 packages, no FAIL. Check 2: crab accepts the unit test in place of a tmux repro (tmux never reproduced on old code). Not covered by a test: #id jump and n/p clearing (same detect-by-change rule, not separately tested).
hug land (crab): on main 61b1d30a477167b6d4693f2abaca5734197cd7fe (CI RUN 50778629304 18/18)
landed aa4a2f2 on main 2026-12-21: TUI: the first board landing keeps an open page's pane (m1e2sp)
landed f8b2006 on main 2026-12-21: TUI: a key that moves the pane or opens a page clears the first-board pick…
landed 61b1d30 on main 2026-12-21: Land m1e2sp on main (m1e2sp)
Reflection (open, 2026-12-21, crab): cause was in the product (first-board pickPane overriding the reader), not the test wait; landed 61b1d30a4 CI 50778629304 via hug task land.
shipped in v2612.0.21 (aa4a2f2)
## History
- 2026-12-21T02:54 todo -> doing/active (take)
- 2026-12-21T04:44 doing/active -> doing/review (review: sloth ticked the last own check)
- 2026-12-21T04:44 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T04:44 review 1 acknowledged by crab
- 2026-12-21T04:44 answered review, by crab, for sloth (doing/review -> doing/active):
  > review by crab
  AMEND aa4a2f2f1: cause and fix are right, and the unit test is the right evidence. Close the family, not only the page instance: pickPane must not override any choice the user made before the first board lands. Clear pickPane when a key moves the pane or opens a page (l/h/tab, n/p, #id jump, N), so firstPane only runs when the user has not moved yet. Add a test like yours: press l (to WAITING) before the first load lands, then the load; the pane stays where the user put it. Keep TestFirstBoardLandingKeepsTheOpenPagesPane. Check 2: I accept the unit test in place of a tmux repro; note that on the check.
- 2026-12-21T04:44 answer 1 delivered to sloth (01a297de-eb7f-75a9-9db1-744f2296c0f1): hug's PiG extension, pid 42876
- 2026-12-21T05:05 sloth read the answer: hug task note m1e2sp "sloth: amended per crab's review. SHA f8b20063c on m1e2sp and ci/m1e2sp, CI 50774835402 18/18. tui.go step(): after a K…"
- 2026-12-21T05:05 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T05:05 outcome 1 acknowledged by crab
- 2026-12-21T05:05 doing/active -> doing/review (review)
- 2026-12-21T05:05 answered review, by crab, for sloth (doing/review -> doing/active):
  > review by crab
  APPROVE f8b20063c8b3a3ac03e671235e35a86cb34d9d82: the rule now sits in step(): any key that changes pane, view or page-open clears pickPane, so the first board never overrides the reader (covers N, h/l, n/p, #id). Two fail-first tests (open page, h). CI 50774835402 18/18, changelog.d fragment. Check 2 met by the deterministic unit test in place of a tmux repro (crab ruling 09:44). crab lands it after the v2612.0.20 release.
- 2026-12-21T05:05 answer 2 delivered to sloth (01a297de-eb7f-75a9-9db1-744f2296c0f1): hug's PiG extension, pid 42876
- 2026-12-21T05:07 handed to crab: sloth's session went silent (last seen 2026-12-06 14:44)
- 2026-12-21T05:28 doing/active -> done (done); was doing_since: 2026-12-21T02:54
