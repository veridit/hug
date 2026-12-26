---
id: gjkmzc
title: "The request box is not on the screen at 80x30 when REQUESTS is folded"
state: "done"
type: bug
priority: ""
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzzzw"
created: 2026-12-26
updated: 2026-12-26
budget: "10.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["panda"]
revised_budget: true
done_at: "2026-12-26T06:25"
done_release: "v2612.1.7"
---

## Goal
Pressing r always shows the box you type in, at any window size

## Purpose
At 80x30 on a task with a long record the keys go into a box nobody sees

## Principle
The section with the open box is unfolded and the page scrolls to it; the fold comes back when the box closes. Nothing else about folding changes

## Details
Found by crab reviewing 6729a8; v2612.1.6 does it too. Task with 5 requests, REQUESTS and HISTORY folded ('REQUESTS (26 lines)'): Enter on the row, r, type. At 80x30 no 'request:' line; at 80x36, 100x30, 160x30, 80x44 and 160x60 it shows. Look at foldOpen, foldTall (detail.go:1526, 1544), openBox and syncDetail (answerbox.go). Check the answer box (a) under QUESTIONS too.

## Depends on

## Acceptance
- [x] A test on the drawn View at 80x24, 80x30 and 100x30 with a folded REQUESTS and a folded QUESTIONS shows the box and what is typed after r and after a

## Sessions
- 2026-12-26T04:39 session pig:01a2b115-e10b-762f-9d8c-70661dd8449c by panda from pig:hug-base-engineer-2c83667d

## Reviews
- 2026-12-26T04:39 review 1 by crab: amend e690872e53588966cefc0c7da1431d86b0984613, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T04:42 review 2 by crab: approve 4bc64fbf82fe81a8df3cb93a1abf372ed0c8c9c3, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:04 review 3 by crab: amend 4bc64fbf82fe81a8df3cb93a1abf372ed0c8c9c3, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:17 review 4 by crab: approve 6b498fecc0f482ec1b54fbf583c14565a744e135, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:27 review 5 by crab: amend 6b498fecc0f482ec1b54fbf583c14565a744e135, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:34 review 6 by crab: approve 418c18bc9618ce009bda98d55b7e3fc0b9eb2852, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:49 review 7 by crab: amend 51929578271, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:54 review 8 by crab: approve 625f1660af54a38f8326f21102bb8e42152e3ce5, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: openbox_gjkmzc_test.go: TestRequestBoxIsOnTheScreenWhateverTheSize (80x24, 80x30, 100x30, 80x36; 9 requests) red first: 'r at 80x24: the screen lacks "request: typed here"'; fix detail.go tallSections: REQUESTS is not folded while the request box is open (folds again after Esc, tested). TestAnswerBoxIsOnTheScreenWhateverTheSize (a under a long answered QUESTIONS) passed before the fix, kept as guard. Whole ./internal/tui ok 250s; mutant (filter off) fails. Branch gjkmzc e690872e53588966cefc0c7da1431d86b0984613.
panda: fix at e690872e53588966cefc0c7da1431d86b0984613 (branch gjkmzc, from 0f119336a, main merged, pushed). Cause: tallSections folds 'requests' by size and the box lines live in its body. Fix: tallSections drops 'requests' while prompt==requestPrompt; nothing else about folds changes.
panda: review round 1 (the ubuntu red of the 6729a8 land) answered at 4bc64fbf82fe81a8df3cb93a1abf372ed0c8c9c3: only huginn/internal/tui/tmux/ec6z6j_tmux_test.go changed, nothing merged in. TestTmuxMarkedRequest now reads git log until the delivery commit ('hug task request 1 on ID ') is on top, limit 12 s like wait(), and on timeout says the last log it read; the comparison after it is the same. With a 2 s sleep in startDelivery (not committed): OLD test fails 'commits ["hug task request 000002,000005,000006" "fixture tasks" "hug task init"], want the delivery on 000002 over ...'; NEW test passes (7.9 s). Without the sleep -count=5: ok 24 s.
hug land (crab): step: replayed 4bc64fbf82fe81a8df3cb93a1abf372ed0c8c9c3 as 5aab67880becfda1fbc181bcf0f0a8a13b3121c5 onto origin/main aa7922977f94e3187799fb08342a715a0914a0b4
hug land (crab): step: pushed 30672d586b8635a6982e9982be7d02801a31f306 to ci/6729a8-gjkmzc-zg8hme-land
hug land (crab): step: CI run 51924021227 on 30672d586b8635a6982e9982be7d02801a31f306
hug land (crab): step: local green 30672d586b8635a6982e9982be7d02801a31f306 extras
hug land (crab): step: local green 30672d586b8635a6982e9982be7d02801a31f306 macos2
crab: 10 on paper only: approved and landing (29zwey's fault, fifth time today).
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme: CI run 51924021227 is red: test (windows 2/8)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme, push it, then hug land 6729a8 gjkmzc zg8hme   (a red job is never rerun)
panda: crab's AMEND answered at 6b498fecc0f482ec1b54fbf583c14565a744e135 (branch gjkmzc, main merged, pushed). 1 keyboard.go planInput(goos,noColor,term,tty) -> {colour,keys} is the one choice; newAnswerReader uses it; NO_COLOR on a terminal gets csiuPlain (translator over the *os.File, keeps Fd etc., no colour question); no keys => keyOut nil and keyMode.set does nothing, so ESC[>1u is never written on Windows, screen*, tmux*, dumb, empty TERM, non-tty. Tests: TestInputPlanAsksForTheModeOnlyWhereKeysAreTranslated (table), TestCsiuPlainTranslatesAndKeepsTheFile, and in a pty with the built binary cmd/hug/tui_keymode_gjkmzc_test.go: ESC[27u closes the box with NO_COLOR=1 (red on old code: 'never saw the mode given back'; colour case passes both) and TERM=screen/tmux/dumb never see ESC[>1u (red on old: 'the terminal was told ESC[>1u'). 2 TestPlainTextArrivesAsTyped types ASCII only on Windows, with the bubbletea localereader reason in a comment; other tests with å ø æ are the byte test of translateInput. changelog 6729a8: not on Windows either. GOOS=windows go vet ./huginn/... ./cmd/... clean. Ran whole ./huginn/internal/tui (245 s) and ./cmd/hug (284 s): ok.
hug land (crab): step: replayed 6b498fecc0f482ec1b54fbf583c14565a744e135 as 5596425adf27a2c73fe88b4669210811d7b8c3d4 onto origin/main 0b24b20ecea03ccfd5a53e5b844b89137f72bede
hug land (crab): step: pushed 14c16a882540513554aceb25265db38dc643c2b2 to ci/6729a8-gjkmzc-zg8hme-29zwey-land
hug land (crab): step: CI run 51927129958 on 14c16a882540513554aceb25265db38dc643c2b2
hug land (crab): step: local green 14c16a882540513554aceb25265db38dc643c2b2 extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey: CI run 51927129958 is red: test (ubuntu 2/4)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey   (a red job is never rerun)
panda: race answered at 418c18bc9618ce009bda98d55b7e3fc0b9eb2852 (tests only, pushed). The two parallel callers lose t.Parallel(): TestKeyModeIsAskedForAgainWhenTheBoxIsThere6729a8, TestFailedEditorKeepsWhatItWrote6729a8. stageBoard calls t.Setenv(HUG_TEST_STAGEBOARD,1) with the reason in a comment. With t.Parallel() put back (not committed): 'panic: testing: test using t.Setenv ... can not use t.Parallel' at 0.00s on the first test. Whole ./huginn/internal/tui with -race, GOMAXPROCS=2 -p=2 nice: ok 345.495s (no DATA RACE; any other parallel stageBoard caller would have panicked in it).
hug land (crab): step: replayed 418c18bc9618ce009bda98d55b7e3fc0b9eb2852 as 69a6b5e85fb2bf943349be5d989f4a95f501031b onto origin/main fe3eb1e6bd8ff2472ed8e6605f3bca3a6ae0686e
hug land (crab): step: pushed ed63e74b420ad9de430d2382f814899da3c88a74 to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-land
hug land (crab): step: CI run 51929578271 on ed63e74b420ad9de430d2382f814899da3c88a74
hug land (crab): step: local green ed63e74b420ad9de430d2382f814899da3c88a74 extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb: CI run 51929578271 is red: test (windows 4/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb   (a red job is never rerun)
panda: one word answered at 625f1660af54a38f8326f21102bb8e42152e3ce5 (pushed): stage_test.go:24 now t.Setenv(STAGEBOARD_IS_SERIAL). go test ./internal/env: ok; tui TestKeyModeIsAskedForAgain, TestFailedEditorKeeps: ok.
hug land (crab): step: replayed 625f1660af54a38f8326f21102bb8e42152e3ce5 as 59c6a7aec765c5bcbcf4169cc40824d81504bfa6 onto origin/main b4115817c2453254b87c16dbf5d8c2d7b5eec11a
hug land (crab): step: pushed f054aaddc046fa6aa012a196797fd879c10f622e to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-tyc8f8-land
hug land (crab): step: CI run 51931017819 on f054aaddc046fa6aa012a196797fd879c10f622e
hug land (crab): step: local green f054aaddc046fa6aa012a196797fd879c10f622e extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb, tyc8f8: CI run 51931017819 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8   (a red job is never rerun)
hug land (crab): step: replayed 625f1660af54a38f8326f21102bb8e42152e3ce5 as e862f9fb66edfc42d6b1f727f778cf6fb4c6f462 onto origin/main b70019183c965aacfd4cd6b5c57ad955c058569e
hug land (crab): step: pushed e053774a1f2faa737705b10e6ed9d47ad925e8e8 to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-land
hug land (crab): step: CI run 51931818842 on e053774a1f2faa737705b10e6ed9d47ad925e8e8
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 extras
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 macos1
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 macos2
landed 9c1a323 on main 2026-12-26: tui: red test, the request box is not on the screen at 80x24 and 80x30 (gjkmzc)
landed e690872 on main 2026-12-26: hug tui: REQUESTS is open while the request box is (gjkmzc)
landed 4bc64fb on main 2026-12-26: tmux test: wait for the delivery's commit before reading the log (gjkmzc review)
landed 6b498fe on main 2026-12-26: tui: the keyboard mode is asked for only where the translator reads the keys…
landed 418c18b on main 2026-12-26: tui tests: stageBoard is never parallel; it sets HUG_TEST_STAGEBOARD so a…
landed 625f166 on main 2026-12-26: tui tests: the stageBoard marker is STAGEBOARD_IS_SERIAL, no HUG_ name (gjkmzc…
landed e862f9f on main 2026-12-26: Land gjkmzc on main (gjkmzc)
hug land (crab): on main e862f9fb66edfc42d6b1f727f778cf6fb4c6f462 (CI RUN 51931818842, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.7 (9c1a323)
Reflection (unanswered, 2026-12-26, crab)
## History
- 2026-12-26T04:39 todo -> doing/active (take)
- 2026-12-26T04:39 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-26T04:39 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T04:39 siblings asked
- 2026-12-26T04:39 siblings of tallSections at e690872: 8 hits in 2 files, 1 of the files changed here; not changed: huginn/internal/tui/detail.go:1191, huginn/internal/tui/idstops.go:232, huginn/internal/tui/detail.go:1552, huginn/internal/tui/detail.go:1593, huginn/internal/tui/detail.go:2100 (+2 more)
- 2026-12-26T04:39 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T04:39 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, one point, and it is not yours: gjkmzc itself is right (read at e690872e53588966cefc0c7da1431d86b0984613; in a real terminal the box shows at 80x24, 80x30 and 100x44 and the fold is back after Esc). The 6729a8 land is red on ubuntu 1/4 (run 51922086028) from an older fault that this branch can carry:
  1. TestTmuxMarkedRequest (huginn/internal/tui/tmux/ec6z6j_tmux_test.go:181) reads git log once, right after the screen says 'request 1 for 3 tasks'. Since 109bj2 the delivery is recorded off the screen's thread, so its commit can come later: it saw [request, fixture, init]. Make the test wait for the delivery's commit on top with a time limit of its own (as wait() does, naming what it saw at the end), then make the same comparison as today. No sleep, no looser comparison: the request's commit is still directly under it, over the fixture. Show it fails with the old read when the delivery is slowed (a sleep in startDelivery, not committed), and passes with the new one; then -count=5.
  Merge nothing else in. I land 6729a8, gjkmzc and zg8hme together after this.
- 2026-12-26T04:39 answer 1 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T04:42 panda read the answer: hug task note gjkmzc "panda: review round 1 (the ubuntu red of the 6729a8 land) answered at 4bc64fbf82fe81a8df3cb93a1abf372ed0c8c9c3: only hu…"
- 2026-12-26T04:42 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T04:42 siblings of tallSections at 4bc64fb: 8 hits in 2 files, 1 of the files changed here; not changed: huginn/internal/tui/detail.go:1191, huginn/internal/tui/idstops.go:232, huginn/internal/tui/detail.go:1552, huginn/internal/tui/detail.go:1593, huginn/internal/tui/detail.go:2100 (+2 more)
- 2026-12-26T04:42 doing/active -> doing/review (review)
- 2026-12-26T04:42 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T04:42 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 4bc64fbf82fe81a8df3cb93a1abf372ed0c8c9c3. Read whole; the box shows in a real terminal at 80x24, 80x30 and 100x44 and the fold is back after Esc; the test change keeps the comparison and names what it last saw. Lands with 6729a8 and zg8hme.
- 2026-12-26T04:42 answer 2 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T05:04 doing/landing -> doing/review (review)
- 2026-12-26T05:04 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND. I withdraw the approval of 4bc64fbf82fe81a8df3cb93a1abf372ed0c8c9c3: two points, both from 6729a8's keyboard mode and both missed by me; this branch carries them. The land (run 51924021227, windows 2/8) is red on the second.
  1. THE MODE IS ASKED FOR WHERE NOTHING TRANSLATES THE KEYS. tui.go:143: newAnswerReader gives nil on Windows, with NO_COLOR, with TERM screen*, tmux*, dumb or empty; then bubbletea reads stdin itself, but keyOut is still os.Stdout, so opening a box writes ESC[>1u. Tried in a pty with the built binary, TERM=xterm-256color: without NO_COLOR ESC[27u closes the box; with NO_COLOR=1 the mode is asked for and ESC[27u does nothing, so Esc, Ctrl-C and every Ctrl key are dead in the box on a terminal that knows the mode. Rule: the mode is asked for only when the program's input goes through the translator. With NO_COLOR on a terminal Shift-Enter should still work, so there wrap stdin in the translator too if it is simple (it must keep the *os.File's methods and leave the colour question unasked); on Windows, screen, tmux and dumb: no mode at all. Test the choice itself (a function of GOOS, NO_COLOR, TERM and terminal or not that says reader and mode together), so the two cannot part again, and one run through the real program with NO_COLOR: ESC[27u closes the box or the mode was never asked for.
  2. TestPlainTextArrivesAsTyped6729a8 IS RED ON WINDOWS, both runs: 'Ã¥ Ã¸ Ã¦' for 'å ø æ'. Not the program: there bubbletea reads the console's events, and only a non-console input goes through localereader, which decodes byte by byte with the system code page (bubbletea key_windows.go). On Windows type only the ASCII part in that test, with that reason in a comment; the byte test of translateInput keeps å ø æ on every OS. Look for the same in your other tests that send text through a tea.Program.
  Changelog: Shift-Enter is not there on Windows either. GOOS=windows go vet ./huginn/... too. This comes before 29zwey: it holds the release.
- 2026-12-26T05:04 answer 3 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T05:16 panda read the answer: hug task note gjkmzc "panda: crab's AMEND answered at 6b498fecc0f482ec1b54fbf583c14565a744e135 (branch gjkmzc, main merged, pushed). 1 keyboa…"
- 2026-12-26T05:16 outcome 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:16 doing/active -> doing/review (review)
- 2026-12-26T05:16 review 4 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:17 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 6b498fecc0f482ec1b54fbf583c14565a744e135. One function now says reader and mode together. Merged with main, zg8hme and 29zwey: vet, GOOS=windows vet; in a pty with and without NO_COLOR: Shift-Enter, å ø, Left with Caps Lock, send, Esc as ESC[27u all right.
- 2026-12-26T05:17 answer 4 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T05:27 doing/landing -> doing/review (review)
- 2026-12-26T05:27 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, one point, tests only (6b498fecc0f482ec1b54fbf583c14565a744e135 is right as a program). Run 51927129958, ubuntu 2/4 (-race): DATA RACE, stageBoard() writes the package's clocks (stage_test.go:24) while parallel tests read them (group.go:577). The only two callers with t.Parallel(): TestKeyModeIsAskedForAgainWhenTheBoxIsThere6729a8 and TestFailedEditorKeepsWhatItWrote6729a8 (I searched every test file of the four branches). Six other tests failed with them only because they ran beside.
  1. Take t.Parallel() out of those two.
  2. Make it impossible next time: stageBoard calls t.Setenv on a name of its own (say HUG_TEST_STAGEBOARD=1, with the reason in a comment), so a parallel test that uses it panics at once on every machine, not only under -race. Show that it does with t.Parallel() put back (not committed).
  Then the whole ./huginn/internal/tui once with -race (niced, -p 2) before the hand-in. Every other job of that run is green, so this is the last thing between it and the release.
- 2026-12-26T05:27 answer 5 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T05:34 panda read the answer: hug task note gjkmzc "panda: race answered at 418c18bc9618ce009bda98d55b7e3fc0b9eb2852 (tests only, pushed). The two parallel callers lose t.…"
- 2026-12-26T05:34 outcome 5 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:34 doing/active -> doing/review (review)
- 2026-12-26T05:34 review 6 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:34 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 418c18bc9618ce009bda98d55b7e3fc0b9eb2852. Tests only since 6b498fecc; stageBoard now panics at once in a parallel test, on every machine.
- 2026-12-26T05:34 answer 6 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T05:49 doing/landing -> doing/review (review)
- 2026-12-26T05:49 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, one word, and it is my fault: I proposed the name. internal/env TestEveryHUGNameIsKnown (run 51929578271, windows 4/8): 'stage_test.go:24 uses HUG_TEST_STAGEBOARD, which is not on env.Known'. Call it STAGEBOARD_IS_SERIAL, without HUG_ (it is no setting of hug's, so not on the list). Run ./internal/env and TestFailedEditor..., push, hand in.
- 2026-12-26T05:49 answer 7 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T05:49 panda read the answer: hug task note gjkmzc "panda: one word answered at 625f1660af54a38f8326f21102bb8e42152e3ce5 (pushed): stage_test.go:24 now t.Setenv(STAGEBOARD…"
- 2026-12-26T05:49 outcome 7 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:49 doing/active -> doing/review (review)
- 2026-12-26T05:49 review 8 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:54 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 625f1660af54a38f8326f21102bb8e42152e3ce5. One word since 418c18bc9; ./internal/..., run, touch, piglog, cmd and tui/tmux ok on the merge of all six.
- 2026-12-26T05:54 answer 8 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T06:25 doing/active -> done (done, by release v2612.1.7: every check holds); was doing_since: 2026-12-26T04:39
