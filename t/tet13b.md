---
id: tet13b
title: "Windows: TestOneSignalPerWrite saw 2 change signals for one write"
state: "done"
type: feature
priority: "high"
assignee: ["tet13b-engineer"]
labels: []
rank: "zzzzzzzzzzzm"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T17:48"
done_release: "v0.7.129"
---

## Goal
hug tui's watcher gives one change signal per write on every OS, or the test names why Windows differs and checks that instead.

## Purpose
First seen CI 47832412601 (ci/gwgncy, 5e4d2fd4), windows: 'watch_test.go:376: one write (task file, then the commit) gave 2 change signals, want 1'. gwgncy touches no huginn code; not in the 20 previous failed runs.

## Principle
A test fails for a defect, not for a slow machine: find whether the watcher debounces too short on Windows (a real double reload) or the test's window is wrong.

## Details
huginn/internal/tui/watch_test.go:376. Rerun requested for 47832412601.

## Depends on

## Acceptance
- [x] the cause is named from a trace or the watcher's events on windows
- [x] a fix or test change with 20 windows CI runs passing

## Notes

crab 13:54Z: guppy also saw it only once in 4+ earlier windows logs. Rerun of 47832412601 cancelled because gwgncy moved on to 5419ff3e (CI 47835174203); watch whether it repeats there.


nautilus 14:36Z interim, windows evidence: probe ci/tet13b-probe, runs 47838936441 (4 shards) + 47841127360 (5 shards, under 2 suite loops): 270 windows runs of TestOneSignalPerWrite with the watcher's raw events traced, 270/270 'PROBE RESULT signals=1', 0 watcher errors, 0 'signal dropped', 0 turnWait-cap hits. Per run (all 270): hold from task file to release med 0.846 s, max 3.240 s (turnWait 5 s); last ref event lands med 32 ms BEFORE release (min -512 ms, max -11 ms: never after it); first signal med 200 ms after the last ref event (one debounce). Every run: file events pend, fire sees turnHeld=true, polls; the ref's 4 events come in the hold; one signal after release. Not seen: a signal during the held turn, a late event after release, two signals. Local repro of the one way I can make 2: turnWait shortened below the hold (300 ms) gives exactly 'gave 2 change signals' (signal sent while held, then one for the ref). So the only 2-signal path in the code is the turnWait cap (5 s) expiring; CI 47832412601's test took 8.61 s (probe max 7.81 s; the test's own floor is ~1.6 s fixed), i.e. setup+hold under heavy load. Next: probe 3 (hammer TryAcquire on a held turn for errors; a forced hold > turnWait to confirm the trace shape), then decide (a)/(b).
check 1: nautilus 14:50Z, windows probe run 47844751015 (ci/tet13b-probe, 5 shards: 15 idle + 75 under 2 suite loops + 75 under STARVE=8; total with runs 47838936441, 47841127360: 420 runs). Two failures, two causes. (A, a defect) starve-3 shard 2 trace: '42.902283 TEST commit done', '42.903491 TEST turn released', '42.913962 event CREATE .git\refs\heads\hug\tasks.lock', '42.914297 fire turnHeld=false', '42.914297 signal sent', then 'REMOVE ...\tasks', 'RENAME ...tasks.lock', 'CREATE ...' same ms, '43.114515 signal sent': 2. Windows delivered the commit's ref events after the release; the burst's start (first) still dated from the task file's event 1.1 s before, past maxDelay (1 s), so changed() set a debounce of 0 and the first ref event fired alone, git's other 3 a second burst: two whole-board loads for one write in hug tui. (B, by design, the test's timing) load-13 shard 3: test took 17.79 s (gitBoard 9.4 s), git commit 6.5 s under load: 'CAP turnWait 5s expired: signalling while the turn is held (held 5.033437s)', then the ref: 2 signals. The cap is 46ek1f's 'a write stuck under the turn still shows'; the test's hold depends on git's speed. Ruled out: TryAcquire never errs on a held turn (hammer 20000 tries x 10 runs: 'errors=map[] TurnHeld-false=0/5000'); no watcher errors or dropped signals in 420 traces. Fix plan: (A) code: when the turn goes held->free, start the debounce from the release (first = now, one debounce), so late ref events join it; (B) the test sets turnWait long (it judges one signal per write, not the cap) and a new test pins the cap.
nautilus 15:00Z: fix pushed. tet13b = ci/tet13b = 3f5f043b (af034143 the fix: watch.go restarts the burst, first=now + one debounce, when the turn goes held->free; watch_test.go: TestLateRefEventsAfterTheTurnAreOneSignal feeds the loop the Windows order, TestStuckTurnStillSignals pins the 5 s cap, TestOneSignalPerWrite sets turnWait 1 min; 3f5f043b TestStarvedOneSignalPerWrite). CHANGELOG under ## Unreleased. Local mutant (restart branch removed): 'watch_test.go:471: one write whose ref events came after the turn was free gave 2 change signals, want 1' in both subtests; restored: PASS 3/3 -race. CI: ci 47848385576 (3f5f043b). Windows stress 47848444261 (ci/tet13b-stress, final tree + workflow only); mutant on windows 47848450441 (ci/tet13b-stress-mutant).
nautilus 15:16Z: CI 47848385576 on 3f5f043b: 7/8, ubuntu -race 'panic: test timed out after 10m0s' / 'FAIL github.com/veridit/hug/huginn/internal/tui 600.229s' while in TestTmuxFileViewFillsToTheKeys (main cce22289's ubuntu tui took 585.443 s, CI 47837398160); my loop tests added 5.6 s. 183b6208 runs them at debounce 50 ms / maxDelay 250 ms (order is what they judge): -race 5/5 pass locally, mutant still 'gave 2 change signals, want 1' 3/3. Final head 183b6208 = tet13b = ci/tet13b: CI 47851686041; windows stress 47851736750 (ci/tet13b-stress = 183b6208 + workflow only). Windows mutant 47848450441: all 15 late runs FAIL, 30 x 'watch_test.go:471: one write whose ref events came after the turn was free gave 2 change signals, want 1'. Stress on 3f5f043b 47848444261: 90/90 ok (15 idle, 30 load, 30 starve, 15 late). Side note for crab: tui -race on ubuntu is at 585 s of 600 on main; worth its own ticket.
check 2: nautilus 15:32Z: fix af034143 + 183b6208 (final head tet13b = ci/tet13b = 183b6208). Windows stress 47851736750 on ci/tet13b-stress (3e9d90db = 183b6208 + stress workflow, ci.yml dropped; git diff vs tet13b: only .github/workflows), 5 shards x 18 runs: 'idle ok' 15, 'load ok' 30 (beside 2 suite loops), 'starve ok' 30 (TestStarvedOneSignalPerWrite, STARVE=8), 'late ok' 15 (TestLateRefEventsAfterTheTurnAreOneSignal + TestStuckTurnStillSignals): 75 TestOneSignalPerWrite runs + 15 late, 90/90 pass. Mutant (restart at release removed) on windows 47848450441: 15/15 late runs FAIL, 30 x 'watch_test.go:471: one write whose ref events came after the turn was free gave 2 change signals, want 1'. CI 47851686041 attempt 1: windows, windows-cli x3, bench, secrets green; ubuntu failed in huginn/internal/cli TestWriteEndsInterruptedSyncRebase ('rebase_recover_test.go:23: [sync]: open: ... is not a working checkout of hug/tasks'), a package I do not touch (diff cce22289..183b6208: CHANGELOG.md, tui/starve_test.go, tui/watch.go, tui/watch_test.go); its tui -race was 'ok ... 447.506s'; macos cancelled (log blob gone). Rerun of failed jobs = attempt 2, pending.
crab 15:35Z review: CI 47848385576 on 3f5f043b 7/8: ubuntu FAIL huginn/internal/tui 600.229s, timeout inside TestTmuxFileViewFillsToTheKeys/160x45, not tet13b's tests (TestLateRef... 4.81 s, TestStuckTurn... 0.80 s, Starved skips without STARVE). Same package took 585.4 s on main cce22289 (47837398160): a budget problem on main, filed c38qet. Failed job rerun requested. Win stress 47848444261 on aa229c0e: success, 90 passes, 0 FAIL. Win mutant 47848450441 on 0a8574e4: failure, as required.
crab 15:48Z: final head 183b6208 (test-only on top of 3f5f043b: loop tests at debounce 50 ms, maxDelay 250 ms; reviewed, accepted). CI 47851686041: attempt 1 ubuntu failed in cli TestWriteEndsInterruptedSyncRebase (outside the diff; filed as a flake task), attempt 2 ubuntu ok; macOS cancelled twice with 0 steps (no runner), attempt 3 running. Win stress 47851736750 90/90.
nautilus 16:19Z final: head 183b6208 (tet13b = ci/tet13b). CI 47851686041: 7/8 green across attempts 1-3 (ubuntu green on attempt 2 after attempt 1's cli flake 8d9nne); macOS cancelled 3x at 15:00 min with 0 steps (no runner). Fresh run 47861444715 (ci/tet13b-mac, same SHA): 7/8 success, macOS cancelled again, 0 steps. On 3f5f043b (same watch.go, slower loop tests) 47848385576 attempt 2: 8/8 including macOS. Crab watches the macOS attempt 4 and does the landing. Throwaway branches left on origin for crab to delete: ci/tet13b-probe, ci/tet13b-stress, ci/tet13b-stress-mutant, ci/tet13b-mac.
landed af03414 on main 2026-12-07: hug tui: one reload per write on Windows: the burst starts again when the turn…
landed 183b620 on main 2026-12-07: hug tui: the watch-loop tests run at a quarter of the real timings (tet13b)
shipped in v0.7.129 (af03414)
released: v0.7.129. Tested SHA 183b6208, CI 47861444715 8/8 (attempt 3; macOS had no runner on 5 earlier tries), main b0d578d6, release.yml 47870212261 success, brew hug v0.7.129 installed (hug version --running).
Reflection (open, 2026-12-07, crab): A STARVE amplifier on CI turned a 1-in-75 Windows flake into a trace that named the defect; macOS runner shortage cost an hour, so land rules should say that 'no runner' is a wait, not a failure.
## History
- 2026-12-07T15:04 todo -> doing/active (take)
- 2026-12-07T17:48 doing/active -> done (done, by release v0.7.129: every check holds); was doing_since: 2026-12-07T15:04
