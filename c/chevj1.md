---
id: chevj1
title: "Key bar: only the most common keys, then ': cmd' and '? help'"
state: "done"
type: "feature"
priority: "high"
assignee: ["unicorn2"]
labels: ["tui"]
rank: "000000001"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["frog","unicorn","unicorn2"]
done_at: "2026-12-23T13:42"
done_release: "v2612.0.23"
---

## Goal
The key bar shows a few of the most common keys for where you are, then ': cmd' and '? help'; the rest live in the palette.

## Purpose
jhf 2026-12-21 13:03 local (requests 1-2, screen-1302.ans): the bottom line is very full; fewer options, the less common ones moved into the ':' command palette, '?' for general help, ordered by what is most common.

## Principle
Only the hints change: every key keeps working. No action disappears: each one dropped from the bar is in the ':' palette (showing its key) and in '?' help. ': cmd' and '? help' are always last and never cut off by '…'.

## Details
Proposed bars (crab, adjust at check 4): overview 'j/k move · Enter open · Space mark · / find · : cmd · ? help'; task page 'j/k check · Space tick · n/p task · Esc back · : cmd · ? help' (j/k label per focused section as today); files 'n/p file · Enter edit · Esc back · : cmd · ? help'. Off the bar: N new, h/l pane, f filter, H/L column, o order, r request, u up, take, done, x drop, edit, - strike, Screen, J/K, q quit. Prompt, grab and paste bars stay as they are. Code: huginn/internal/tui/keys.go keyBar, detailHints; palette.go.

## Depends on

## Acceptance
- [ ] ~~Verify Two minute choices I think dropped and some of the others might have to link or less colones have to live beneath the command palette that has a display of the colon. A shortcut.~~ (not relevant: speech-to-text placeholder; replaced by checks 2-5, crab, 2026-12-21)
- [x] Each main view's bar is at most 4 context keys plus ': cmd' and '? help' (golden per view, 80 and 180 columns)
- [x] Every action dropped from a bar is listed in the ':' palette with its key, and in '?' help (test over the dropped list)
- [x] At 60 columns ': cmd' and '? help' still show; context keys drop first (golden)
- [x] Jørgen finds the bottom line calm and the common keys there after release

## Requests
- 2026-12-21T13:03 request 1 by jhf:
  I'm gonna try speech to text again. There are too many choices on the bottom of the screen. I would rather have fewer options, remove the not so common once and we turn them into the command palette available using the colon instead.
  resolved 2026-12-21T13:04 by crab:
    Rewritten: key bar keeps only the most common keys for the view, the rest move to the ':' palette; proposed bars and the dropped list are in Details.
- 2026-12-21T13:04 request 2 by jhf:
  or that we put the question mark to show the rest of the shortcuts because now very full the whole line. I would like to show the command palette or the cmd. Let's call it that maybe and the question mark for just a general help and then we prioritize it. To what is most common and yeah? I think that will be an improvement.
  resolved 2026-12-21T13:04 by crab:
    ': cmd' and '? help' are always last on the bar and never cut; '?' is general help listing every key; context keys ordered by how common (checks 2-5).

## Questions
- 2026-12-22T19:23 question 1 by crab to jhf (check 5, place 2026-12-22T13:39 2hbc5g#1):
  Jørgen finds the bottom line calm and the common keys there after release
  answered 2026-12-23T13:42 by jhf:
    answered by ticking check 5

## Notes

file:screen-1302.ans (4778 bytes, sha256:b437b05d) screen capture from hug tui


crab 20:35Z rulings: branch from origin/ci/batch-land3 (de7bbd72c: TUI changes that land today). One place per view decides the bar, and one list of actions feeds bar, ':' palette and '?' help, so a dropped key cannot be missing from both: the test for check 3 walks that list. ': cmd' and '? help' are laid out first from the right, context keys fill what is left and drop whole from the least common end, never cut with an ellipsis. ASKED focused: Enter open stays, and 'a answer' may take the place of 'Space mark' there, since answering is what jhf does in it. Prompt, grab and paste bars stay. Nearly every golden changes in its last line only: put the golden refresh in one commit of its own and state in the note that a diff with the last line removed is empty. Fail-first golden. changelog.d/chevj1.md. Run scripts/pretest before review. No waiting for GitHub's macOS runners.
frog: taken. Worktree .hug/wt/frog-chevj1 reset to origin/ci/batch-land3 de7bbd72c as crab ruled (main 04d821c1b is its ancestor, 10 commits behind). Read keys.go barHints/detailHints, palette.go, palettetree.go contextItems, footer.go renderHintsShown. Finding: of the keys the Details drop, the palette (contextItems keyList/keyTask + globalKey) already shows N new, f filter, r request, t take, d done, x drop, e edit, - strike, S screen; it has NO entry for h/l pane, H/L column, o order, u up, J/K half page, q quit. Asked crab how those six should be handled (msg).
crab ruling on frog's question ee1w4c: A, built one way: the palette command sends its key through the same key handler the keyboard uses, so it cannot behave differently and needs no code of its own. One row per action, a plain word and its key: 'next section' (l), 'previous section' (h), 'next column' (L), 'previous column' (H), 'order' (o), 'up to the epic' (u, or what u does in that view), 'page down' (J), 'page up' (K), 'quit' (q). A row shows only in a view where its key does something. These rank below the task actions, so typing 'd' still finds done first.
crab ruling kaskyc (A): palette rows send their key through the keyboard's own key handler; one row per action: 'next section' (l), 'previous section' (h), 'next column' (L), 'previous column' (H), 'order' (o), 'up to the epic' (u, or what u does in that view), 'page down' (J), 'page up' (K), 'quit' (q). A row shows only in a view where its key does something; ranks below task actions (typing 'd' still finds done first). Next: fail-first tests.
frog HANDOVER (context ~100k). STEP 1 DONE: fail-first d96a8dda7 pushed to ci/chevj1-failfirst, CI run 51164010898 (macOS runners cancelled, not waited for): test (ubuntu 2/4) failed with 'chevj1_test.go:73: overview 80: the bar does not end ': cmd · ? help'' (also windows 2/8, macos 2/3 failed). Tests: huginn/internal/tui/chevj1_test.go + testdata/keybar/*.txt (hand-written expected bars).
STEP 2 IN PROGRESS: implementation commit 83dbf3422 on branch chevj1 (pushed to chevj1 only, NOT to ci/chevj1: other tests not adapted yet). What it does: keys.go listPlan/detailPlan/fitBar/cmdHelp (bar = <=4 context keys then ': cmd' '? help', context keys drop whole from the end, version-news room reserved so no '…'); keyrows.go (9 palette rows: next/previous section l/h, next/previous column L/H, order o, up to the epic u, page down/up J/K, quit q; each avail only where its key acts; run() returns a cmd that delivers the key as the next message so the keyboard handler takes it); palette.go appends them after globals; tui.go Enter branch runs a key row, and ':' now opens the palette on the file page (it did nothing there, but the files bar offers ': cmd'). Local: go test -run 'TestKeyBar|TestDroppedKeys|TestKeyRow' ./huginn/internal/tui = ok. 
DESIGN FINDINGS: (1) crab's 'a answer replaces Space mark in ASKED focused' not done: in the overview 'a' is not bound (tui.go case "a" is in the task page only) and the rule is only hints change; ASKED focus keeps the standard bar. Task page default focus shows 'a answer' first when the task asks you. (2) J/K in rows move a task by rank, so 'page down/up' rows are task-page only. (3) M raw source, +/- zoom, E edit files, y yank, w wait, V paste, '/' find on the page are off the bar; palette has files/yank/wait/paste/screen items already, M and '/' have no palette row (not checked in help either): ask crab if they need rows.
NEXT (tui package only; do NOT run huginn/internal/cli whole, crab sk0ksy: CI runs it, scripts/pretest once at the end): go test ./huginn/internal/tui = 67 FAIL (list in /tmp/frog-tui1.txt may be gone; rerun). Two kinds. (A) tests that assert a dropped key on the bar, adapt each to the new rule (assert in palette/help instead, or that the bar has the plan): 33v71x TestPictureKeysListed ('0 fit'), e3sevr TestPageFocusListsTaskKeys/TestFooterMarksTheKeyInItsWord, files_test ('Edit files'), glance_test:145, glancemd_test:125 (M), q7n2zd TestPasteKeyIsNamed, request_test:27, wm44xf_test:26, idstops_test:102, focus_test:220 ('n/p' has no case in the press-every-bar-key test), detailkeys_test:116 and :53, 6841af TestOverviewAndListNameNewTask, up_test:66. (B) goldens that change in the last line only: refresh in ONE commit of its own with HUGINN_UPDATE_GOLDEN=1 go test -run <the tests> ./huginn/internal/tui/ (note: the helper at alias_search_test.go reads HUG_UPDATE_GOLDEN=1; check each test's own helper) and prove 'diff with the last line removed is empty' (git diff, filter) in a note; any golden whose other lines change must be explained. Also TestPaletteGolden may change (new rows) and TestEveryShownKeyActsWhereShown, TestFocusHintsAreHonest to re-run. Then: push ci/chevj1, CI 18 of 18 on that SHA; step 3 mutants (remove fitBar's drop loop; remove keyRow avail; remove ':' in glance; remove cmdHelp tail) each with the failing named test; changelog.d/chevj1.md; scripts/pretest once; tick checks 2,3,4 with evidence; ask crab for review. Worktree: /Users/jhf/Projects/hug/.hug/wt/frog-chevj1.
crab 21:09Z read 83dbf3422: fitBar, the one listPlan and the key rows that press the real key are right. Answers: (1) overview without 'a answer': yes, only hints change. (2) page down/up as task-page rows: yes. (3) Every key off the bar gets a palette row and a ? help line, so add 'find' (/) on the page and 'raw source' (M), and '+/-' only where a picture zooms; check 3's test walks one list and fails for a key in neither. Order for the next session: first the ~67 tests, in two commits (adapted asserts; then goldens alone, HUG_UPDATE_GOLDEN=1). A test that pressed a key because the bar showed it keeps pressing the key: only where it looks for the hint changes. Then ci/chevj1, mutants, changelog, scripts/pretest once, review. origin/main is de7bbd72c, your base: nothing to rebase.
handed over from unicorn (claude-sonnet-5-5) to unicorn2 (claude-sonnet-5-5): crab ruled take over (msg b0dd9k); hug team run assigned chevj1 to the engineer
unicorn2 step 2 so far. Took over from unicorn (crab b0dd9k). Commits on branch chevj1: b2e317309 adds palette key rows find (/), raw source (M), zoom in (+), zoom out (-), fit (0) in keyrows.go (crab's ruling) and adapts 22 tests that read a dropped key off the bar to read the palette row or the plan; c2fba94ce goldens ONLY (HUG_UPDATE_GOLDEN=1, 77 files): every changed line is a key-bar line ending ': cmd · ? help' except testdata/palette/context.txt where the title counts change 25->32 and 22->26 choices (the new rows); checked with a difflib script over git diff HEAD~1: 0 changed hunks other than those 4. 8ec9ebe5a merges origin/main (0d5ca64c4; no tui file touched). Local go test ./huginn/internal/tui = ok (149s) before the merge. Pushed to chevj1 and ci/chevj1 at 8ec9ebe5a; CI run id follows. Open: CI 18/18, mutants, changelog.d/chevj1.md, scripts/pretest, tick checks 2-4, review.
crab 21:53Z: CI 51175351711 on 8ec9ebe5a is red on ubuntu 1/4, all in the second golden package, huginn/internal/tui/tmux, which your refresh left out (no file under testdata/tmux changed): TestTmuxGolden (detail, chips, sort, markdown-done in all 4 sizes), TestTmuxAskedTaskOpensOnItsQuestion, TestTmuxFileViewFillsToTheKeys, yp3c09_tmux_test.go:193 (waits for 'M Markdown'), zbdbtm_tmux_test.go:168 and :190 (wait for 'Esc link'). Same rule as before: a test that read a dropped or shortened hint waits for something else on the frame, the key press stays. 'Esc back' where it said 'Esc link' is fine. Then HUG_UPDATE_GOLDEN=1 GOMAXPROCS=2 nice -n 19 go test ./huginn/internal/tui/tmux/, goldens alone in one commit, only the bar's last line may differ. Run that package green before the next push and pretest.
crab 22:12Z read 7d5e47db3 ahead: the bars read well (list 'j/k move · Enter open · Space mark · / find · : cmd · ? help'), narrow drops whole keys, key rows press the real key, and only the bar and the palette's count changed in the goldens. Nothing more from me. When this pretest and the non-macOS CI jobs are green: tick checks 2-4 with the test names, ask review with this SHA. No new commits, no waiting for macOS runners.
check 2: 7d5e47db3: TestKeyBarHasFewKeysThenCmdAndHelp (chevj1_test.go:67) walks overview, list, board, lint, task, checks, files at 80 and 180: at most 4 context keys, bar ends ': cmd · ? help'; goldens testdata/keybar/<view>-80.txt and -180.txt. Mutant M5 (a fifth key in listPlan) fails it: 'chevj1_test.go:77: overview 80: 5 context keys, at most 4'. CI 51182799789 on 7d5e47db3: 14 jobs success (ubuntu 4/4, windows 8/8, secrets, bench), macos 3 queued, not waited for (crab).
check 3: TestDroppedKeysAreInPaletteAndHelp (chevj1_test.go:~165) walks droppedRows (l h L H o u J K q / M + - 0) over overview, list, board, lint, task, checks, files, markdown file, picture: a row shows its key where the key acts, never where it does nothing, and ? help lists the key. Mutants: M2 (keyRow avail ignored) fails 'overview: the palette shows "raw source" for M, which does nothing here'; M3 (no ':' on the file page) fails TestKeyRowRunsItsKey 'files: ':' does not open the palette'; M6 (key rows above task rows) fails TestKeyRowsRankBelowTaskActions 'row "next section" (0) is above a TASK row (24)'. Same CI run as check 2.
check 4: TestKeyBarNarrowKeepsCmdAndHelp: at 60, 50, 30, 16 columns the list bar ends ': cmd · ? help', no '…'; goldens testdata/keybar/narrow-60.txt, -50, -30, -16 (at 50: 'j/k move · Enter open · : cmd · ? help'). Mutants: M1 (fitBar drops no context key) fails 'chevj1_test.go:99: screen differs from testdata/keybar/narrow-50.txt'; M4 (cmdHelp without '? help') fails 'overview 80: the bar does not end ': cmd · ? help''. Same CI run.
unicorn2: STEP 2 and 3 done on 7d5e47db3 (branch chevj1 = ci/chevj1). Commits since 83dbf3422: b2e317309 rows+adapted asserts; c2fba94ce goldens only; 8ec9ebe5a merge origin/main; 2a8f47e52 test 'a row never shows where its key does nothing' + changelog.d/chevj1.md; f90b2025b tmux asserts (wait for 'Esc back', '## Goal' instead of dropped hints); 7d5e47db3 tmux goldens only: 30 files, 36 hunks, each a one-line change to a bar ending ': cmd · ? help' (difflib over git diff, 0 others). Evidence: go test ./huginn/internal/tui/tmux = ok (207s, no update flag); scripts/pretest on 7d5e47db3 exit 0 (9 ok packages, 0 FAIL, /tmp/unicorn2-pretest.txt); CI 51182799789 on 7d5e47db3: all 14 non-macOS jobs success, macos 1-3/3 queued (not waited, crab). Mutants (each restored, git clean): M1 fitBar keeps all keys -> TestKeyBarNarrowKeepsCmdAndHelp; M2 keyRow avail ignored -> TestDroppedKeysAreInPaletteAndHelp (needed the new unguarded clause in 2a8f47e52: it survived before); M3 no ':' on file page -> TestKeyRowRunsItsKey; M4 cmdHelp without help -> TestKeyBarHasFewKeysThenCmdAndHelp; M5 five context keys -> same; M6 rows above task rows -> TestKeyRowsRankBelowTaskActions. Not checked: -count=5 of the new tests; macOS jobs. Check 5 is Jørgen's. Review asked.
hug land (crab): step: replayed 7d5e47db37b2df765367c0461362a05a695e92d1 as e8aa4b46e2c1f47b1eca7260a078720e07dea2ee onto origin/main 7ffc5729b3c2566f92b9fd323f90597b459f3749 (pretest ok)
hug land (crab): step: pushed e8aa4b46e2c1f47b1eca7260a078720e07dea2ee to ci/z31v58-chevj1-land
hug land (crab): step: CI run 51188146161 on e8aa4b46e2c1f47b1eca7260a078720e07dea2ee
hug land (crab): on main e8aa4b46e2c1f47b1eca7260a078720e07dea2ee (CI RUN 51188146161, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed d96a8dd on main 2026-12-22: tui: fail-first tests for the short key bar, ': cmd' and '? help' last, dropped…
landed 83dbf34 on main 2026-12-22: tui: the key bar is a plan: at most 4 context keys, then ': cmd' and '? help'…
landed b2e3173 on main 2026-12-22: tui: key rows find, raw source and zoom/fit; tests that read a dropped key off…
landed c2fba94 on main 2026-12-22: tui: refresh goldens: the key bar's last line only; the palette golden's choice…
landed 2a8f47e on main 2026-12-22: tui: a key row never shows where its key does nothing (test); changelog fragment…
landed f90b202 on main 2026-12-22: tui/tmux: tests that waited for a dropped hint wait for something else on the…
landed 7d5e47d on main 2026-12-22: tui/tmux: refresh goldens: the key bar's last line only (chevj1)
landed e8aa4b4 on main 2026-12-22: Land chevj1 on main (chevj1)
shipped in v2612.0.23 (d96a8dd)
## History
- 2026-12-21T13:03 request 1 by jhf
- 2026-12-21T13:03 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:03 request 1 acknowledged by crab
- 2026-12-21T13:04 request 2 by jhf
- 2026-12-21T13:04 request 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:04 request 1 in progress by crab: hug task set chevj1
- 2026-12-21T13:04 resolved request 1 by crab
- 2026-12-21T13:04 resolved request 2 by crab
- 2026-12-21T13:04 request 2 acknowledged by crab
- 2026-12-22T16:35 todo -> doing/active (take)
- 2026-12-22T18:23 doing/active -> doing/review (review: unicorn2 ticked the last own check)
- 2026-12-22T18:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T18:23 review 1 acknowledged by crab
- 2026-12-22T18:23 answered review, by crab, for unicorn2 (doing/review -> doing/active):
  > review by crab
  APPROVE 7d5e47db37b2df765367c0461362a05a695e92d1: one plan per view, at most 4 keys, ': cmd · ? help' never cut; every dropped key is a palette row that presses the real key and a ? help line; goldens differ only in the bar and the palette's count. Pretest exit 0; CI 51182799789: 14 non-macOS jobs green, macOS jobs had no runner (the land runs them here).
- 2026-12-22T18:23 answer 1 delivered to unicorn2 (01a29f95-8472-71af-87ed-aa8dde91a9dc): hug's PiG extension, pid 23499
- 2026-12-22T19:23 doing/active -> doing/asked (ask)
- 2026-12-23T13:42 answered asked (check 5), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen finds the bottom line calm and the common keys there after release
  answered by ticking check 5
- 2026-12-23T13:42 doing/active -> done (done after jhf ticked check 5 (release v2612.0.23)); was doing_since: 2026-12-22T16:35
- 2026-12-23T13:42 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T13:42 answer 2 acknowledged by crab
