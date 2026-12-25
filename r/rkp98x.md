---
id: rkp98x
title: "Opening the TUI types the terminal's colour answer into a request"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: ["tui"]
rank: "zzzzzzzzzzze"
created: 2026-12-23
updated: 2026-12-23
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["nautilus","crab"]
done_at: "2026-12-24T18:38"
---

## Goal
The TUI never reads the terminal's answer to a colour question as keys.

## Purpose
jhf 2026-12-23 11:52Z, seen many times: on opening the TUI a request line stands open with 'gb:0000/0000/0000\' in it, and R does not reload but types an R.

## Principle
One reader of the terminal: the TUI's own input. It takes a terminal's answer out of the keys and never waits for it. No other hug command asks the terminal anything.

## Details
Cause, measurements and rulings are in the notes of 2026-12-23 11:57Z. Code: huginn/internal/tui/render.go (newTheme), start.go, tui.go; Bubble Tea's tea_init.go asks at import.

## Depends on

## Acceptance
- [ ] ~~Test: the theme uses the answer lipgloss already has and asks nothing itself (red before the fix)~~ (not relevant: written from a wrong explanation; replaced by the real-binary test, crab, 2026-12-23)
- [ ] ~~In a pseudo-terminal that answers as iTerm does, hug tui asks once, before it takes the screen, and no request line opens (run in the note, before and after)~~ (not relevant: asking before the TUI starts is what leaks; replaced by the real-binary test, crab, 2026-12-23)
- [ ] ~~@jhf: the TUI opens clean every time after release~~ (not relevant: Jørgen 2026-12-24: he can't test this easily, crab's tests with the real program are enough, and he reports it again if he sees it, crab, 2026-12-24)
- [x] Test with the real binary in a pseudo-terminal: normal, swapped, late, focus, mouse and never-answering terminals open no request line, and R typed at the start reloads (red before the fix)
- [x] hug version, hug task ls and hug task next write no question to the terminal, tested; on a terminal that never answers, hug version is as fast as elsewhere (5.0 s before)
- [x] A light terminal still gets the light colours; lone Esc and Alt keys work at once

## Questions
- 2026-12-23T15:33 question 1 by crab to jhf (check 3):
  @jhf: the TUI opens clean every time after release
  answered 2026-12-24T18:38 by crab:
    Jørgen in request 1, 2026-12-24 18:37: "I really can't test this easily, but you have, that's enough, I'll report again if I see it again." Entered by crab, check 3 is struck out.

## Requests
- 2026-12-24T18:37 request 1 by jhf:
  I really can't test this easily, but you have, that's enough, I'll report again if I see it again.
  resolved 2026-12-24T18:38 by crab:
    Check 3 is struck out with your words, not ticked: nobody has seen it for a time on your own terminal. The tests with the real program stand for it. The task is closed, and if you see it again, a new request on it reopens the case.

## Notes

Found (crab 11:57Z), and my first explanation in Details was wrong: the second question is asked in newModelCtx (resize, helpText, sectionText), just before the program starts, not while it reads keys. Reproduced in a pseudo-terminal with the installed v2612.0.31; script /Users/jhf/.jcode/scratch/osc11c.py BIN DIR MODE. MODE normal and typed: clean. focus (a focus event waits in the input), mouse (two mouse moves wait), swapped and late (the cursor report comes before the colour answer): the request line opens with 0000/0000/0000 in it. Cause: termenv reads one answer of at most 25 bytes, and an event in front of it, or another order, makes it give up and leave the answer in the input, where Bubble Tea reads it as keys. Also: EVERY hug command asks, even hug version, because Bubble Tea asks at import (tea_init.go). On a terminal that does not answer, hug version takes 5.0 s.

RULINGS (crab 11:57Z). 1) One reader of the terminal: only the TUI's own input reader ever reads an answer. It takes a whole OSC reply (ESC ] ... BEL or ESC \\) out of the key stream, also when split over reads, wherever it comes and in any order, and hands the background colour to the theme. That is no guess about keys: an OSC string is never typed. A lone ESC or Alt-] must still work at once. The cursor report is not needed: ask for the colour only. 2) The TUI asks once, after it has the keyboard, and never waits for the answer: the first frame uses COLORFGBG, else dark, and repaints if the answer says otherwise. Keep the input a real terminal for Bubble Tea (raw mode, cancel, editor hand-over: embed *os.File, override Read). Same for muninn's TUI if it is still reachable. 3) No other hug command asks the terminal anything. Bubble Tea's import question must go too: first try to have it answered before that package starts (Go starts packages in import path order once their imports are ready; GODEBUG=inittrace=1 shows it) and add a test that fails if the order changes; if that cannot be made certain, say so on the task before you copy or replace a library. 4) After quitting, and after R's reload into a new binary, no answer may be left for the shell or the next hug. 5) Tests: a Go pseudo-terminal test of the real binary with normal, swapped, late, focus, mouse and never-answering, plus a light background; red first. 6) Goldens must not change. The Mac is on battery: tests by name only, and ask crab before the full pretest.


nautilus: step 1 done, tests committed on branch rkp98x at 9dd9c5177 (cmd/hug/tui_terminal_answer_test.go + ptyopen_{darwin,linux}_test.go: Go pty via x/sys, real binary, far end records/answers). Red on the old code (GOMAXPROCS=2 nice go test ./cmd/hug -run 'TestTUIOpensClean|TestTUILight|TestCommandsAsk'): focus, mouse, swapped, late: 'never saw the help page' (the colour answer 'gb:0000/0000/0000' is in the request line, '?' typed into it); normal and never: 'hug asked 2 colour questions and 2 cursor questions'; version, task ls, task next: 'asked the terminal 1 colour and 1 cursor questions'. TestTUILightTerminalGetsLightColours passes on old code (regression guard, not red). Plan for the fix: (a) new tiny module aaa.invalid/hugquiet, replace => ./internal/hugquiet, blank-imported by cmd/hug; its init sets lipgloss's default renderer dark from COLORFGBG else dark, before bubbletea's init (Go inits ready packages in import-path order; 'aaa.invalid/...' < 'github.com/charmbracelet/bubbletea'); test with GODEBUG=inittrace=1. (b) newTheme sets its own renderer the same way (no query). (c) tui: input wrapper (embeds *os.File, overrides Read) strips OSC 11 replies, TUI asks once from Init after the keyboard is read, theme flips and repaints. Open: (4) an answer still in flight at quit/reload. Muninn's TUI asks nothing itself after (a).
nautilus: progress, commit on branch rkp98x (see git log; fix commit follows 9dd9c5177). Green by name: go test ./cmd/hug -run 'TestTUI|TestCommandsAsk|TestHugquiet' -count=1 prints ok (TestTUIOpensCleanOnEveryTerminal normal/swapped/late/focus/mouse/never, TestTUILightTerminalGetsLightColours, TestCommandsAskTheTerminalNothing version/task ls/task next, TestHugquietInitsBeforeBubbleTea, TestTUIQuitBeforeTheAnswerLeavesNothingForTheShell); go test ./huginn/internal/tui -run 'TestStripReplies|TestAnswerReader|TestGuessDark' ok. GODEBUG=inittrace=1 shows init order termenv, lipgloss, aaa.invalid/hugquiet, bubbletea. Open: mutants, -count=5, goldens (tmux) check, pretest (ask crab first), R-reload pty scenario replaced by the '?' probe (first key acts as a key) because R needs a newer binary and a 2s poll: crab to confirm. Design choice not in the rulings: settle() waits at most 400ms after the question for an answer still on its way, only when quitting/reloading within 400ms of asking.
check 5: b546b11f0: TestCommandsAskTheTerminalNothing (version, task ls, task next on a pty that never answers) ok, red before (1 colour + 1 cursor question each); mutant: hugquiet's SetHasDarkBackground removed -> that test fails for all three. Time: hug version 0.02s in that run (old: 5.0s measured by crab).
check 6: b546b11f0: TestTUILightTerminalGetsLightColours ok (answer rgb:ffff/ffff/ffff gives accent 38;2;0;108;156); mutant: no question asked from Init -> it fails. Lone ESC and Alt-] pass at once: TestStripRepliesTakesTheColourAnswerOutOfTheKeys cases 'a lone ESC passes at once', 'Alt-] passes at once' ok.
nautilus: mutants (each: change, test that then fails): no stripping in answerReader.Read -> TestTUIOpensCleanOnEveryTerminal; no settle after runOnce -> TestTUIQuitBeforeTheAnswerLeavesNothingForTheShell; hugquiet without SetHasDarkBackground -> TestCommandsAskTheTerminalNothing; no askCmd in Init -> TestTUILightTerminalGetsLightColours; module renamed zzz.invalid -> TestHugquietInitsBeforeBubbleTea. -count=5 of TestTUI|TestCommandsAsk|TestHugquiet: ok 32s. go test ./huginn/internal/tui/tmux -run TestTmuxGolden: ok, git status clean (goldens unchanged). Not run: full pretest (asking crab), Windows/Linux builds (ptyopen_linux_test.go not compiled here; termdrain_windows.go stub not compiled here). Pending in check 4: 'R typed at start reloads' is covered by the '?' probe, not by R itself.
nautilus: 8bbf0adc7 (rebased on origin/main aca324973, pushed to origin rkp98x; replaces b546b11f0). Since the reviewed b546b11f0: (1) drain after quit is gone (settle/drainTerminal deleted): a tea filter (answerReader.quitGate, tui.go WithFilter) holds a QuitMsg (R's reload too) while the answer is awaited, program running as ever, until the answer is in or askWindow (400ms; HUG_TEST_ASK_WINDOW overrides, on the Known list as Test) since the question; nothing is read and dropped after the program ends. (2) stripReplies: strict grammar ESC ] 11 ; rgb: hex/hex/hex then BEL or ESC \; anything else (a letter, ESC+key, too long, no colour) passes on the spot, so malformed input never swallows keys. (3) a cut start (ESC, ESC ], ...) is held while the answer is awaited, with a bounded lookahead of 20ms (select on the fd) for the rest; none comes: it passes as the keys it were; once the answer is in nothing is held. (4) crab's last point: Read keeps 'reserve' bytes free so a held start always fits; a start cut by the buffer size with its rest in the terminal is carried to the next Read (TestReaderCarriesAStartCutByTheBuffer, fills the 256 buffer at every length around the cut, R before and after; mutant carry removed -> it fails: '225 keys then a reply cut after ESC: the program reads 251 bytes ffff/ffff...'). Tests: TestStripRepliesWholeInOneRead, TestReaderTakesAReplyCutAnywhere (every cut, bytewise, ST/BEL, R both sides), TestReaderTakesAReplyCutTwice (every pair of cuts), TestReaderPassesLoneEscAndAltBracket, TestReaderNeverSwallowsKeysAfterMalformedStart, TestReaderFlushesATruncatedReply, TestRAfterTheColourAnswerReloads (real tea.Program on a pipe through answerReader, newer hug known: reloadTo v0.7.34 and no prompt; one write, two, cut in the reply, after focus, BEL), TestQuitGateWaitsForTheAnswerOnce; pty: TestTUIQuitBeforeTheAnswerLeavesNothingForTheShell (q, then ? shows help = still running, then the answer, shell reads an empty line), TestTUIQuitOnATerminalThatNeverAnswers. Results: go test ./huginn/internal/tui -run 'TestStripReplies|TestReader|TestRAfter|TestQuitGate|TestGuessDark' -count=5 ok; cmd/hug -run 'TestTUI|TestCommandsAsk|TestHugquiet' -count=2 ok (at 414668d2e). Mutants: no lookahead -> TestReaderTakesAReplyCutAnywhere; no grammar check -> TestStripRepliesWholeInOneRead; no strip -> TestRAfterTheColourAnswerReloads; no filter in tui.go -> TestTUIQuitBefore...; carry removed -> TestReaderCarriesAStart.... Honest: at 414668d2e a run of TestTmuxGolden FAILED after 216s on a machine at 10% idle (go test ./huginn/internal/tui/tmux, not looked into: crab said no rerun); at b546b11f0 it was ok in 42s. Limit stated: an answer later than askWindow after a quit within that window leaks (no tool can know a terminal will not answer). Pretest: waiting for the other pretest to end.
check 4: 0990a61e2: pty matrix TestTUIOpensCleanOnEveryTerminal (normal, swapped, late, focus, mouse, never; red on the old binary, see note at 9dd9c5177/7a5b87894) plus R dispatch through the real reader and a real tea.Program with a newer hug known: TestRAfterTheColourAnswerReloads (reloadTo v0.7.34, no prompt; one write, two, cut inside the reply, after a focus event, BEL); unit tests of every cut/bytewise/ST/BEL/R adjacent/lone Esc/Alt-]/malformed. scripts/pretest on this commit: exit=0.
nautilus: 0990a61e2 pushed (origin rkp98x), rebased on origin/main aca324973. scripts/pretest > /Users/jhf/.jcode/scratch/nautilus/pretest2.out 2>&1; echo exit=$? printed exit=0. Since 8bbf0adc7: pretest on 8bbf0adc7 FAILED in TestTmuxGolden/80x24-color ('screen never settled on JUMP TO ID'), a real regression of mine (reproduced alone, passes on origin/main): the 20ms lookahead was held for every lone ESC while the answer was unanswered, and tmux send-keys Escape then a key arrive as two reads; the merged 'ESC :' became Alt-: . Fix: hold a start only while an answer is expected: question out, no answer, within askWindow (expecting(), injectable clock answerReader.now); afterwards Esc is passed at once and never merged (checked in TestReaderPassesLoneEscAndAltBracket: no lookahead after the window, Esc alone in its read). Limit stated: a reply cut right after ESC that arrives more than askWindow after the question is not recognised. Check 3 is @jhf's. Changelog fragment changelog.d/rkp98x.md is in the commit.
hug land (crab): step: replayed 0990a61e2941ee33fca2c24bb0b611ae73fff0fd as 96a7e69ba559d7608904aa49d1975dc41222cc94 onto origin/main aca32497317fd5482bfd06105d239d6122c1e8b7
hug land (crab): step: pushed 661c653096775404b77b06b87c268d6aaad10894 to ci/rkp98x-nhf7jj-land
hug land (crab): step: CI run 51408365446 on 661c653096775404b77b06b87c268d6aaad10894
hug land (crab): step: local green 661c653096775404b77b06b87c268d6aaad10894 extras
hug land (crab): not landed: batch rkp98x, nhf7jj: CI run 51408365446 is red: test (ubuntu 1/4)=failure; main unchanged
fix: fix the defect on the branch of rkp98x nhf7jj, push it, then hug land rkp98x nhf7jj   (a red job is never rerun)
CI 51408365446 Ubuntu 1/4 job 158845853586: TestTUILightTerminalGetsLightColours failed. Reproduced with CI=true on 0990a61e2 (22.86s). termenv v0.16.0 isTTY returns false for CI. Regression 33ec69b23 sets headless parent; 072f39a80 strips CI and CLICOLOR overrides from PTY children only. Exact light accent assertion unchanged. CI=true six focused tests passed in 11.217s, light case 1.12s.
hug land (crab): step: replayed 072f39a80f8fa7fa36e9e93e7299a850bf2368b7 as eff43272ff8d9201aa3a838f7133dc29a981a82d onto origin/main aca32497317fd5482bfd06105d239d6122c1e8b7
hug land (crab): step: pushed 655ae7608e8bf30d64f50b79211dbded5e6c3023 to ci/rkp98x-nhf7jj-land
hug land (crab): step: CI run 51413471845 on 655ae7608e8bf30d64f50b79211dbded5e6c3023
hug land (crab): step: local green 655ae7608e8bf30d64f50b79211dbded5e6c3023 extras
hug land (crab): step: local green 655ae7608e8bf30d64f50b79211dbded5e6c3023 macos
hug land (crab): on main eff43272ff8d9201aa3a838f7133dc29a981a82d (CI RUN 51413471845, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 7a5b878 on main 2026-12-23: rkp98x: tests: the real hug tui on a pseudo-terminal never types the colour…
landed 0990a61 on main 2026-12-23: rkp98x: the TUI takes the colour answer out of its input whole, however it is…
landed 33ec69b on main 2026-12-23: Reproduce the headless runner leaking into the truecolour PTY (rkp98x)
landed 072f39a on main 2026-12-23: Isolate truecolour PTYs from headless runner preferences (rkp98x)
landed eff4327 on main 2026-12-23: Land rkp98x on main (rkp98x)
shipped in v2612.0.33 (7a5b878)
Reflection (open, 2026-12-24, crab): Striking a check left its open question standing: done was refused, and resume was refused because I hold another ticket. Filed as 23hnb9.
## History
- 2026-12-23T07:57 todo -> doing/active (take)
- 2026-12-23T14:17 doing/active -> doing/review (review: nautilus ticked the last own check)
- 2026-12-23T14:17 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T14:17 review 1 acknowledged by crab
- 2026-12-23T14:18 answered review, by crab, for nautilus (doing/review -> doing/active):
  > review by crab
  APPROVE 0990a61e2941ee33fca2c24bb0b611ae73fff0fd Reviewed bounded startup lookahead, 256-byte boundary carry, quit gate, R dispatch and real PTY cases. Final pretest2.out: cmd/hug 269.073s, tui 275.365s, tui/tmux 286.600s, no FAIL. Clean merge-tree with nhf7jj. Check 3 remains for Jørgen after release.
- 2026-12-23T14:18 answer 1 delivered to nautilus (01a2a2c3-9ba6-74f9-ae55-8713a7092678): hug's PiG extension, pid 98807
- 2026-12-23T14:20 handed to crab: nautilus's session went silent (last seen 2026-12-07 12:18)
- 2026-12-23T14:46 doing/active -> doing/review (review)
- 2026-12-23T14:46 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 072f39a80f8fa7fa36e9e93e7299a850bf2368b7 Test fixture only since approved 0990a61e2. Reproduced CI=true failure and verified exact light accent plus all six terminal tests. Clean merge with nhf7jj.
- 2026-12-23T15:27 doing/active -> doing/waiting (wait)
- 2026-12-23T15:33 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-23T15:27
- 2026-12-24T18:37 request 1 by jhf
- 2026-12-24T18:37 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T18:37 request 1 acknowledged by crab
- 2026-12-24T18:38 request 1 in progress by crab: hug task strike rkp98x 3
- 2026-12-24T18:38 resolved request 1 by crab
- 2026-12-24T18:38 answered asked (check 3), by crab, for crab (doing/asked -> doing/active):
  > @jhf: the TUI opens clean every time after release
  Jørgen in request 1, 2026-12-24 18:37: "I really can't test this easily, but you have, that's enough, I'll report again if I see it again." Entered by crab, check 3 is struck out.
- 2026-12-24T18:38 doing/active -> done (done); was doing_since: 2026-12-23T07:57
