---
id: 5xaxd6
title: "Flaky on Linux: data race in bubbles textinput sanitizer across TUI tests"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["tui"]
rank: "zzzzzzzzzt2"
created: 2026-11-19
updated: 2026-11-19
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-26T02:30"
done_release: "v2612.1.4"
---

## Goal
huginn/internal/cli TUI tests pass under -race on Linux without the bubbles textinput sanitizer data race.

## Purpose
CI run 44610132775 (ci/x8zzzn, SHA 9073b532, a muninn-only change) failed on test (ubuntu-latest) with 2 WARNING: DATA RACE reports in huginn/internal/cli; a red ubuntu job blocks merges of unrelated work

## Principle
Fix the sharing (one sanitizer per textinput model, or no parallel TUI programs sharing one), not the test; never drop -race

## Relevant details
huginn/internal/cli TUI tests pass under -race on ubuntu: TestTUIHistorySurvivesReopen, TestTUIPaletteNoteCommits, TestEveryWriteEndsWithTheTasksLint and TestEveryRefCommandAcceptsTaskColon no longer race in charmbracelet/bubbles runeutil.(*sanitizer).Sanitize (runeutil.go:65 read vs :93 write) when two TUI programs run at once

Stack: huginn/internal/tui/tui.go:2011 updateInput -> bubbles textinput.go:286 insertRunesFromUserInput -> runeutil.go:65/93; callers tuihistory_test.go:29 and tuipalette_test.go:26 via cli.(*App).runTUI hooks.go:184. Seen 2026-11-19T20:38Z. Log: /Users/jhf/.jcode/scratch/x8zzzn/ci-failed.log

## Depends on

## Acceptance
- [ ] ~~go test -race ./huginn/internal/cli/ passes 20 times in a row on ubuntu CI with no DATA RACE line~~ (not relevant: crab: 20 runs in a row were the way to see a race that shows by chance; sheep found the cause and has a test that shows it every time under -race, crab, 2026-12-26)
- [x] Test under -race: two TUI programs that both get a space do not share its runes; red before the copy in Update, green after

## Sessions
- 2026-12-26T00:54 session pig:01a2b07f-7e38-7393-98ff-3fe01700a540 by sheep from pig:hug-base-engineer-87371345

## Reviews
- 2026-12-26T01:04 review 1 by crab: approve c13adb9dca2a76887f67c8d1b6d62b6fbfc5692e, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


sheep: cause and fix at c13adb9dca2a76887f67c8d1b6d62b6fbfc5692e (branch 5xaxd6; test first at the commit before). CAUSE: bubbletea v1.3.10 key_sequences.go:34-35 gives every space key the package-level slice spaceRunes (key.go:554); bubbles v1.0.0 textinput.go:286 sanitizes a key's runes IN PLACE (runeutil.go:93 writes runes[src], :65 reads it). Two TUI programs in one test process that both get a space write the same array: the CI report's :65 read against :93 write. Not our key handling and no patched bubbles needed. RED with -race on this Mac, deterministic: TestTwoProgramsTyping ASpaceDoNotShareItsRunes (huginn/internal/tui/keyrunes_5xaxd6_test.go): takes a real space from a bubbletea program, asserts both copies share one backing array (skips if bubbletea stops doing that), then two models in the search prompt Update with it from two goroutines: 'WARNING: DATA RACE ... runeutil.go:65 ... Previous write ... runeutil.go:93'. (The four named cli tests alone did not show it in 6 runs at -race -count=6: the race needs two programs typing a space at the same moment.) FIX: model.Update copies msg.Runes of a KeyMsg before anything sees it (tui.go, one line each side). Ran: -race ./huginn/internal/tui ok 331 s; -race -count=3 the four cli tests ok; -race -count=5 the new test ok; ./internal/repocheck ok. Not run: pretest, whole cli -race, ubuntu CI (check 1 asks 20 runs in a row on ubuntu: I cannot do that here; the deterministic test is the proof, ubuntu runs it on every land). Mutant: removing the copy = the red run above.
check 2: crab read c13adb9dc; sheep: red at 28e97375d under -race ('DATA RACE runeutil.go:65 ... Previous write runeutil.go:93'), green at c13adb9dc, -race ./huginn/internal/tui 331 s ok
hug land (crab): step: replayed c13adb9dca2a76887f67c8d1b6d62b6fbfc5692e as 54f02375ece19fba97041f8ffef002cafb05c3f4 onto origin/main a558001ecb766ab3cc6c91313d0c9f1917eb7451
hug land (crab): step: pushed 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7 to ci/5xaxd6-g7acmg-9psaxv-land
hug land (crab): step: CI run 51903175320 on 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7
hug land (crab): step: local green 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7 extras
hug land (crab): not landed: batch 5xaxd6, g7acmg, 9psaxv: CI run 51903175320 is red: test (windows 1/8)=failure; main unchanged
fix: fix the defect on the branch of 5xaxd6 g7acmg 9psaxv, push it, then hug land 5xaxd6 g7acmg 9psaxv   (a red job is never rerun)
crab: approved at c13adb9dc; the batch was red on 9psaxv's text only (run 51903175320). Lands in the next batch with y63jfs.
hug land (crab): step: replayed c13adb9dca2a76887f67c8d1b6d62b6fbfc5692e as a7c509a7e4bfbcc1164e62aebda9a675a9165918 onto origin/main a558001ecb766ab3cc6c91313d0c9f1917eb7451
hug land (crab): step: pushed f19beda8dc2939f90b47563c8b3e585403b294a2 to ci/5xaxd6-g7acmg-9psaxv-y63jfs-land
hug land (crab): step: CI run 51906612921 on f19beda8dc2939f90b47563c8b3e585403b294a2
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 extras
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 macos2
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 macos3
hug land (crab): on main a7c509a7e4bfbcc1164e62aebda9a675a9165918 (CI RUN 51906612921, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 19 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed 28e9737 on main 2026-12-26: Test first: two programs typing a space share bubbletea's runes slice (5xaxd6)
landed c13adb9 on main 2026-12-26: tui: a key's runes are copied before the models see them (5xaxd6)
landed a7c509a on main 2026-12-26: Land 5xaxd6 on main (5xaxd6)
shipped in v2612.1.4 (28e9737)
## History
- 2026-12-26T00:54 todo -> doing/active (take)
- 2026-12-26T01:04 siblings of textinput.New at c13adb9: 2 hits in 2 files, 1 of the files changed here; not changed: huginn/internal/tui/tui.go:721, muninn/internal/tui/tui.go:120
- 2026-12-26T01:04 doing/active -> doing/review (review)
- 2026-12-26T01:04 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE c13adb9dca2a76887f67c8d1b6d62b6fbfc5692e. Cause confirmed in bubbletea v1.3.10 key.go:554 and key_sequences.go:34, and in bubbles' runeutil. The other text input, muninn/internal/tui/tui.go:120, runs one program per process and no test starts two, so it stays. It goes with the next land (one is running).
- 2026-12-26T01:04 answer 1 delivered to sheep (01a2b07f-7e38-7393-98ff-3fe01700a540): hug's PiG extension, pid 17620
- 2026-12-26T02:30 doing/active -> done (done, by release v2612.1.4: every check holds); was doing_since: 2026-12-26T00:54
