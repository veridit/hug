---
id: c38qet
title: "TUI package tests near go test's 10 min limit under -race"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T23:18"
done_release: "v0.7.130"
---

## Goal
huginn/internal/tui's tests finish under 300 s on CI ubuntu under -race, with every check kept.

## Purpose
Main CI on cce22289 (run 47837398160) took 585.4 s for the package on ubuntu -race, up from 338.6-442.6 s on earlier runs; tet13b's CI 47848385576 timed out at 600.2 s inside TestTmuxFileViewFillsToTheKeys. Every task touching the TUI risks a red main.

## Principle
Same as gwgncy: find where the time goes first; smaller fixtures where the property holds, shared setup, t.Parallel where tests share nothing, or split the tmux tests into their own package. Never raise -timeout, never skip under -race, never weaken an assertion.

## Details
Slowest passing top-level tests on ubuntu in 47848385576: TestTmuxReload 25.5 s, TestTmuxActionKeepsTheSlot 24.3 s, TestTmuxGolden 21.5 s, TestTmuxActionsKeepTheView 21.1 s, TestTmuxFocusPulse 18.5 s; passed top-level tests sum to 2047 s across the run's three test jobs. Windows (no race) 329.5 s, macOS 198.8 s on cce22289.

## Depends on

## Acceptance
- [x] before/after table of the 15 slowest tests (local -race) and the test name set unchanged (diff)
- [x] CI ubuntu -race time for the package under 300 s on two runs
- [x] three existing TUI mutants (from task notes) still killed

## Notes


PROFILE 16:45Z (c38qet at 183b6208). LOCAL -race (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test -race -count=1 -v -json, tmp/c38qet/before.json): package 'pass ... Elapsed 444.986'; 473 top-level tests sum 426.3 s, no gaps >1 s between tests (so no hidden setup outside tests). tmux: 21 tests 166.5 s (TestTmuxGolden 24.03, FocusPulse 18.94, ActionKeepsTheSlot 17.11, Reload 16.80, ActionsKeepTheView 16.52, PasteClipboard 13.30, MarkedRequest 7.78, FileViewFillsToTheKeys 6.97, ServerSlowStarts 6.35). non-tmux: 452 tests 259.8 s: 376 under 1 s = 87.9 s, 62 at 1-3 s = 98.3 s, 13 at 3-10 s = 54.3 s, TestHelpKeysAreBound 19.30. CI ubuntu 47848385576 attempt 1 (timeout): 455 finished tests sum 579.1 s; tmux 17 tests 158.0 s; non-tmux 421 s (329 tests under 1 s = 92.7 s, 77 at 1-3 s = 130.0, 30 at 3-10 s = 156.8, HelpKeysAreBound 31.39 + PageFollowsAFold 10.24). So on CI the unit tests, not tmux, are 73% of the package. WHERE (pprof of the non-tmux tests under -race, 179 s CPU): syscalls 29% (syscall.Open 21%: task.Store.Tasks walking the board 20.8%, via newModelCtx/loadSnapshot 13.6% and refresh 14.7%), tsan MemoryRangeSet 13%, mallocgc 10%. Fixtures rebuilt per test: manyModel 0.10-0.12 s each (94 call sites), idBoard 0.24 s, helpContexts 0.51-0.55 s, and TestHelpKeysAreBound calls helpContexts 12 times (1 + 11 in its heading loop). Every tmux test go-builds its own binary (15 builds of ./cmd/huginn + 2 of ./cmd/hug; 1.6 s warm here, 6.0 s first; cold non-race compile on CI). No test in the package calls t.Parallel except TestTmuxServerGoneWhenTestEnds' 4 subtests. Static scan of the non-tmux tests (+ the helpers they reach): 225 share nothing (87.8 s local); 247 set env, assign a package hook (now, readFile, clipboard, turnWait...), read a package counter or judge time (171.7 s), 98.8 s of it via helpers glanceModel/memoBoard/pictureModel/captureModel (t.Setenv + hook). PLAN: (1) tmux tests to their own package huginn/internal/tui/tmux (goldens moved, sha256 identical) with one binary build shared per package; (2) t.Parallel on unit tests that share nothing; (3) TestHelpKeysAreBound builds its contexts once; (4) then the hook/Setenv helpers if still over.
18:29Z pushed 5169d965 to c38qet and ci/c38qet, CI run 47891120678. Changes: (1) the 22 tmux tests (17 files) moved, names unchanged, to package huginn/internal/tui/tmux; goldens and boards stay in huginn/internal/tui/testdata (read via ../testdata, no golden file moved or rewritten: git diff 183b6208 -- '*testdata*' is empty); png1, cell, sgrAt, cellAt, goldenFile copied (ansiColour stays in tmux_test.go, a copy added to tui's code_tint_test.go for its 3 users); one go build per (main, ldflags) per test process, hard-linked to the path each test named (huginn vs hug kept). (2) t.Parallel on 61 tui model tests the static scan finds share nothing (no Setenv, no package hook, no package counter, no time judge; transitively through helpers). (3) TestHelpKeysAreBound builds helpContexts once for its 11 heading checks. Local -race (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19): tui 'Elapsed 444.986' -> 'Elapsed 188.572'; tui/tmux 'Elapsed 142.566'. Names: go test -json pass/skip lines before (473 top, 604 with subtests) vs after (tui + tui/tmux): diff empty.
crab 18:34Z review of 5169d965: 28 files got t.Parallel, none assigns debounce/maxDelay/turnWait/turnPoll/pollEvery/readDir (grep). Goldens stay in tui/testdata (no byte moves). My mutants, both in one tree, go test -race ./huginn/internal/tui/ (191.7 s): (1) tet13b watch.go:290 'first = now' removed -> TestLateRefEventsAfterTheTurnAreOneSignal FAIL; (2) footer.go:36 key underline removed -> TestFooterMarksTheKeyInItsWord and TestOneColourPerMeaning FAIL. Both killed with the parallel tests.
CI 47891120678 attempt 1 on 5169d965: 8/8 success. ubuntu -race: 'ok github.com/veridit/hug/huginn/internal/tui 252.785s' (was 585.443s on cce22289, 600.229s timeout in 47848385576), 'ok .../huginn/internal/tui/tmux 134.906s'; macOS tui 178.945s, tui/tmux 0.240s; windows tui 309.257s (no race; was 329.466s on cce22289), tui/tmux 0.262s. Rerun requested for the second run (attempt 2).
check 1: 5169d965, local -race (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test -race -count=1 -v -json). Package: tui 'Elapsed 444.986' (183b6208) -> tui 'Elapsed 188.572' + tui/tmux 'Elapsed 142.566'. 15 slowest before -> after (s): TestTmuxGolden 24.03->22.01 (tmux), TestHelpKeysAreBound 19.30->8.04, TestTmuxFocusPulse 18.94->16.28, TestTmuxActionKeepsTheSlot 17.11->11.53, TestTmuxReload 16.80->15.44, TestTmuxActionsKeepTheView 16.52->12.97, TestTmuxPasteClipboard 13.30->3.41, TestTmuxMarkedRequest 7.78->3.67, TestTmuxFileViewFillsToTheKeys 6.97->5.60, TestLeavingSearchKeepsFoundTask 6.51->6.80 (now parallel), TestTmuxServerSlowStarts 6.35->6.36, TestEveryShownKeyActsWhereShown 5.98->5.44, TestTmuxTryItHereLinksOpen 5.75->4.32, TestTmuxAutoRefresh 5.61->6.40, TestTmuxSearchResults 5.38->4.09 (tmux drops are the per-test go build gone). Names: pass/skip/fail Test names from -json, before (tui) vs after (tui + tui/tmux): 604 = 604 with subtests, 473 = 473 top-level, diff empty; no renames, 22 tests moved package (17 files git mv, R100 until the build lines). Goldens: git diff 183b6208..5169d965 -- '*testdata*' empty (no golden moved or rewritten).
check 3: On 5169d965 (wt-c38qet-mut, one exact edit each, restored, sha256 equal): (a) tet13b 'first = now at release' (watch.go held->free branch reduced to held = time.Time{}): KILLED 'watch_test.go:476: one write whose ref events came after the turn was free gave 2 change signals, want 1' (x2). (b) golden-affecting, in the moved package: sortLabel writes ' v' for ' ↓' (sort.go): KILLED by TestTmuxGolden in huginn/internal/tui/tmux, 4 subtests 'tmux_test.go:378: screen never settled on "sort: priority ↓ · type"'. (c) crab's 0r39a5 tagNest mutant (drop 'if under[u] != "" { continue }'), its tests now t.Parallel: KILLED 'panic: test timed out' in tagNest via tagNestBoard. (d) s7yrr1 walk-skip (search.go 'if !m.stop(p, r) { continue }' removed): SURVIVES, and survives on the baseline 183b6208 too (full tui package 'ok 273.268s' with the mutant): a gap from before this task (since 0r39a5 TestSearchWalkSkipsStandInWhenGrouped no longer reaches it), not made by c38qet. Outputs: /tmp/c38/mut/*.out.
FINAL 19:27Z (hatchling). Head 3c52683a (c38qet = ci/c38qet; also pushed to ci/c38qet-b for a retrigger). Over 5169d965: t.Parallel on 164 more model tests that the static scan clears (225 in all; the scan follows every helper and now also flags writes to other packages' vars: TestRowStageCountsConditions sets cond.LoadAverage and stays sequential); pressed builds its 5 places lazily, same places in the same order (TestHelpKeysAreBound 8.04 -> 3.31 s). Local -race: tui 'Elapsed 187.880', 0 DATA RACE, names 604 = 604 (diff empty). CI on 5169d965 (47891120678): attempt 1 ubuntu tui 252.785s, tui/tmux 134.906s; attempt 2 ubuntu tui 322.910s (over 300), tui/tmux 142.272s; both 8/8. CI on 3c52683a: GitHub started no run (push to ci/c38qet: 0 runs; ci/c38qet-b 47899868708 startup_failure then queued with 0 jobs); crab owns that wait (19:23Z). MUTANTS, one exact edit each, restored by sha256, on 3c52683a and on main b0d578d6: tet13b first=now: KILLED on both ('watch_test.go:476: ... gave 2 change signals, want 1'); golden (sortLabel ' v' for ' ↓'): KILLED on both by TestTmuxGolden ('screen never settled on "sort: priority ↓ · type"', in tui/tmux on 3c52683a, in tui on main); 0r39a5 tagNest (drop 'if under[u] != "" { continue }'): KILLED on both ('panic: test timed out' in tagNest via tagNestBoard). s7yrr1 walk-skip: survives on baseline too (183b6208 and main b0d578d6), filed by crab separately.
crab 19:27Z ruling on hatchling's question (fixtures pass NO_COLOR and hooks into the model instead of t.Setenv and package vars, so ~100 s more can run in parallel): yes, but only if 3c52683a's CI shows ubuntu tui at or over 300 s; it is a follow-up commit by a new worker, with the same gates (names equal, 0 DATA RACE, the 3 killed mutants still killed). If the model needs a production-code seam for it, keep it to an option the fixtures set, with no change to behaviour.
check 1: hatchling: before/after table of 15 slowest (local -race) in the report; test names 604=604 incl subtests, 473=473 top-level, diff empty.
check 2: CI ubuntu -race huginn/internal/tui: 271.641s on 3c52683a (run 47928287087, 8/8) and 152.151s on the merge e7221237 (run 47930840208, 8/8; tui/tmux 128.996s). Earlier 5169d965: 252.785s / 322.910s.
landed: main e7221237 (merge of 3c52683a onto b0d578d6), the exact SHA of CI 47930840208 8/8. Tests only, no release. ci/c38qet* branches deleted.
Reflection (open, 2026-12-07, crab): The profile first found the cost was model tests, not tmux (421 of 579 s); t.Parallel on share-nothing tests, checked by a scan for writes to package vars, did most of it.
landed 5169d96 on main 2026-12-07: hug tui tests: tmux tests in their own package, one binary build each…
landed 3c52683 on main 2026-12-07: hug tui tests: t.Parallel on 164 more model tests that share nothing; pressed…
shipped in v0.7.130 (5169d96)
## History
- 2026-12-07T17:20 todo -> doing/active (take)
- 2026-12-07T22:03 handed to crab: hatchling's session ended (closed 2026-12-07 20:26)
- 2026-12-07T23:18 doing/active -> doing/review (review)
- 2026-12-07T23:18 doing/review -> done (done); was doing_since: 2026-12-07T17:20; review_by: crab; review_since: 2026-12-07T23:18
