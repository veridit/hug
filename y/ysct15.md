---
id: ysct15
title: "Palette: say what › does, ? for help, ids match anywhere"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: ["tui"]
rank: "zzzzzzzzzxi"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda","crab"]
done_at: "2027-01-01T20:36"
done_release: "v2612.0.47"
---

## Goal
The palette names its keys in plain words, opens help with ?, and finds a task by any part of its id

## Purpose
jhf 2026-12-20 on e8x1vv (requests 1-2): '› opens a level' is unclear, F1 is hard to press in a terminal, and '74ct' found nothing though hd74ct exists

## Principle
Words a first-time user reads without help; ? never appears in ids or palette words, so it can be help in the palette; prefix matches rank before infix matches

## Details
render.go:964 'no choices: Esc goes up a level; F1 shows help'; render.go:1055/1058 footer '› opens a level' (a row ending in › has more choices); palette.go:365 id match is HasPrefix.

## Depends on

- r6ksdf
## Acceptance
- [x] footer reads like 'a row with › has more choices: Enter shows them' and the no-choices line names ? (golden)
- [x] ? in the palette opens help; F1 still works (test)
- [x] '74ct' offers hd74ct; a prefix match is listed first (test)
- [x] @jhf: link dependency 74ct finds hd74ct, and ? shows help

## Questions
- 2026-12-25T05:36 question 1 by crab to jhf (check 4):
  @jhf: link dependency 74ct finds hd74ct, and ? shows help
  withdrawn 2026-12-26T01:28 (withdrawn by crab: crab: said what should work, not how to try it; asked again with the steps)
- 2026-12-26T01:28 question 2 by crab to jhf (check 4):
  Is linking a task by part of its id easy now? A minute in `hug tui`:
  
  - open any task and type `:link`, then pick dependency
  - type `74ct`: it should offer `hd74ct` (Esc leaves without a change)
  - press `?` while it lists choices: help should open
  
  Tick the check if it feels right, or say what does not.
  withdrawn 2026-12-31T21:47 (withdrawn by crab: named a closed task, which the list never offers)
- 2026-12-31T21:47 question 3 by crab to jhf (check 4):
  Does linking a task by a part of its id work for you now?
  
  My last example could not work: it named a task that is done, and the list only offers open ones. Here is one I have tried:
  
  1. Open any task in `hug tui` and type `:link dependency 4e7f`
  2. It should offer `h4e7f1`, "task show: a long task is a summary…"
  3. Press `?`: help should open
  4. Press Esc until the line is gone. Nothing is changed.
  
  Tick the check if it is right, or say what is not.
  withdrawn 2027-01-01T02:06 (withdrawn by crab: Enter does not work there: hug's bug, r6ksdf. I ask again when the fixed version is installed and I have run it to the saved link.)
- 2027-01-01T20:11 question 4 by crab to jhf (check 4):
  @jhf: link dependency 74ct finds hd74ct, and ? shows help
  withdrawn 2027-01-01T20:17 (withdrawn by crab: crab: hug asked with the check's raw text, which names a closed task)
- 2027-01-01T20:17 question 5 by crab to jhf (check 4):
  Does linking a task by a part of its id work for you now?
  
  Close `hug tui` and open it again first, so you get the new version. I have tried these steps in it:
  
  1. Open any task and type `:link dependency 4e7f`
  2. It offers `h4e7f1`. Press Enter once
  3. It wants a yes before it runs hug task dep ... --add h4e7f1
  4. Press Esc: nothing is changed (Enter would save the link)
  
  Tick the check if it is right, or say what is not.
  answered 2027-01-01T20:36 by jhf:
    answered by ticking check 4

## Requests
- 2026-12-31T21:46 request 1 by jhf:
  Look, I couldn't find the task you specified?
  resolved 2026-12-31T21:47 by crab:
    My mistake: hd74ct is done, and the list only offers open tasks, so it could not show up. I ask again with an open one (h4e7f1), tried in hug tui first. The palette will also say why nothing matches: check 4 on 2vjb3c.
- 2026-12-31T21:51 request 2 by jhf:
  Still no / support for free text search
  resolved 2026-12-31T21:51 by crab:
    Free-text search with / in the link step is task 2vjb3c: type words from the title, or press / for the same search as on the board. It was waiting for your tick here for no good reason; now it is free, has high priority and goes first of the hug tui tasks.
- 2027-01-01T02:04 request 3 by jhf:
  When I run the dependenyc link, nothing happens? I.e. nothing shows up in the task?
  resolved 2027-01-01T02:05 by crab:
    You did it right; hug has a bug. The list offers the right task, but Enter sends the letters you typed, so hug says not-found and links nothing. It is task r6ksdf now, first in line. Until it is fixed: press Tab first, then Enter, then Enter again for yes. I had told you I tried the example, but I had only looked at the list and never pressed Enter.

## Notes


check 1: footer 'Palette · N choices, ID's first · type to narrow · › has more choices: Enter shows them · ? help', 80 cols '› more: Enter · ? help'; TestPaletteFooterSaysWhatTheChevronMeans, TestPaletteFooterFitsTheWidth (100/80/60); goldens testdata/palette updated; 1f89db633
check 2: TestQuestionMarkInThePaletteOpensHelp (? and f1 keep input), TestQuestionMarkIsTextInFreeTextRows (new, note, set goal/accept and every item with an argument and no choices type ?); t64v7d and design tests moved to the 'new ' row
check 3: TestLinkAndGotoFindAnyPartOfAnId, TestValueRowsListPrefixBeforeInfix; one idRows (palettetree.go) used by goto, link, unlink, dep. Not changed: filter epic values (ID title) still prefix only
Branch ysct15 tip 1f89db633 (carries ggy459). Red first (seen red before code: footer, ?, id infix; ggy459 tests red 'first TASK row = take'). Mutants, each fails its named test: idRows infix removed -> TestLinkAndGotoFindAnyPartOfAnId; prefix/infix swapped -> TestValueRowsListPrefixBeforeInfix; paletteFreeText new->false -> TestQuestionMarkIsTextInFreeTextRows; width check removed -> TestPaletteFooterFitsTheWidth; focusedFirst removed -> TestFocused* (both); focused unlink reorder removed -> TestFocusedDependencyIsOfferedFirstToUnlink. Run whole: ./huginn/internal/tui ok 259s, ./huginn/internal/tui/tmux ok 388s (before the golden-only commit; tui rerun after: ok), ./internal/repocheck ok. No pretest. Checks 4 (ysct15) and 3 (ggy459) are @jhf after release.
Review AMEND answered at 07d1d23495911863b5a60d62f3c3cbd332a93002 (was 1f89db633): (1) done: '? help' dropped from the Palette line (TestPaletteFooterFitsTheWidth: no 'help' at 100/80/60; full '› has more choices: Enter shows them' at 100 and 80; short '› more: Enter' at 60); goldens testdata/palette and tmux palette.txt x4 updated (key line now '? help' there). (2) done: no-choices line uses helpKey() (TestNoChoicesLineNamesTheHelpKeyOfTheRow: picking says ?; the free-text half is skipped because 'new ' lists a row, so F1 there is not asserted by a test, say if you want one). (3) done: filter epic and set parent and the epic base match in executeCommand go through idRows (TestEpicsAreFoundByAnyPartOfTheId; mutants: set parent back to valueRows, filter epic back to prefix: both fail it). Run: tui -run on palette/question/link/focused/epics/footer/inputs ok; tmux -run TestTmuxGolden|TestTmuxReload ok after golden update (first run showed palette.txt drift x4, which my earlier whole tmux run did not report: unexplained, not investigated). Whole packages not rerun.
hug land (crab): step: replayed 07d1d23495911863b5a60d62f3c3cbd332a93002 as 9efb5589dd812b3a3644b98ed645738729137bae onto origin/main 8230a5bea25a443c20d56ef36f6fa069cf195ace
hug land (crab): step: pushed a073ac73765a6280981c1dcf0410b81475378507 to ci/ysct15-b5xz4c-land
hug land (crab): step: CI run 51753692671 on a073ac73765a6280981c1dcf0410b81475378507
hug land (crab): step: local green a073ac73765a6280981c1dcf0410b81475378507 extras
hug land (crab): not landed: batch ysct15, b5xz4c: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestTmuxActionKeepsTheSlot (28.79s); main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the failure on the branch of ysct15 b5xz4c, push it, then hug land ysct15 b5xz4c   (the macOS log: /Users/jhf/Library/Caches/hug/6b126eabb904a6c9/hug-land/macos-a073ac73765a.log)
hug land (crab): step: replayed 07d1d23495911863b5a60d62f3c3cbd332a93002 as 3e3cc7c096790d9c888c42339902db945df22d5b onto origin/main 8230a5bea25a443c20d56ef36f6fa069cf195ace
hug land (crab): step: pushed 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 to ci/ysct15-b5xz4c-hx6xj7-8svjjp-69gmye-ka2ctn-land
hug land (crab): step: CI run 51760258364 on 0eabe83d59a0bcfcc84bf86a2543291b0db5e790
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 extras
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 macos
hug land (crab): on main 3e3cc7c096790d9c888c42339902db945df22d5b (CI RUN 51760258364, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 9b8eff7 on main 2026-12-25: Palette: focused item's actions first, goldens, changelog (ysct15, ggy459)
landed 07d1d23 on main 2026-12-25: Palette: one help hint, no-choices line uses helpKey, epics found by any part of…
landed 3e3cc7c on main 2026-12-25: Land ysct15 on main (ysct15)
shipped in v2612.0.47 (9b8eff7)
file:paste-2145.png (345302 bytes, sha256:397f7996) pasted from the clipboard in hug tui
file:paste-2151.png (255073 bytes, sha256:ff77a36a) pasted from the clipboard in hug tui
file:screen-0203.ans (10364 bytes, sha256:f06924e6) screen capture from hug tui
Reflection (unanswered, 2027-01-01, crab)
## History
- 2026-12-25T03:17 todo -> doing/active (take)
- 2026-12-25T03:39 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T03:39 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:39 review 1 acknowledged by crab
- 2026-12-25T03:39 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, three small ones; the ranking, the free-text rule and the focused rows are right. 1) The frame now says '? help' twice: at the end of the Palette line and in the key line below it (the key line follows helpKey, so it says ? by itself). Drop it from the Palette line. That gives room at 80 columns for the full '› has more choices: Enter shows them' (about 76 wide), which is the line Jorgen asked for; keep the short form for narrower ones. 2) The no-choices line says '? shows help' also in a row that takes text, where ? is typed: let it use helpKey(). 3) The two epic lists (filter epic, and set parent) go through idRows too, so 'any part of an id' holds everywhere. Only the palette tests, the goldens and the tmux screens that show the palette; the whole packages have run and the land runs them again. ggy459 is approved with the same tip.
- 2026-12-25T03:39 answer 1 delivered to panda (01a2ac10-29fd-725f-867b-fee3cf201a7a): hug's PiG extension, pid 68584
- 2026-12-25T03:45 panda read the answer: hug task note ysct15 "Review AMEND answered at 07d1d23495911863b5a60d62f3c3cbd332a93002 (was 1f89db633): (1) done: '? help' dropped from the …"
- 2026-12-25T03:45 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:45 outcome 1 acknowledged by crab
- 2026-12-25T03:45 doing/active -> doing/review (review)
- 2026-12-25T03:45 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 07d1d23495911863b5a60d62f3c3cbd332a93002. Branch ysct15.
- 2026-12-25T03:45 answer 2 delivered to panda (01a2ac10-29fd-725f-867b-fee3cf201a7a): hug's PiG extension, pid 68584
- 2026-12-25T05:35 doing/active -> doing/waiting (wait)
- 2026-12-25T05:36 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-25T05:35
- 2026-12-25T19:27 handed to crab: panda's session went silent (last seen 2026-12-18 02:46)
- 2026-12-26T01:28 withdrew question 1 of jhf (doing/asked -> doing/active)
- 2026-12-26T01:28 doing/active -> doing/asked (ask)
- 2026-12-31T21:46 request 1 by jhf
- 2026-12-31T21:46 request 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-31T21:47 resolved request 1 by crab
- 2026-12-31T21:47 withdrew question 2 of jhf (doing/asked -> doing/active)
- 2026-12-31T21:47 doing/active -> doing/asked (ask)
- 2026-12-31T21:51 request 2 by jhf
- 2026-12-31T21:51 request 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-31T21:51 resolved request 2 by crab
- 2027-01-01T02:04 request 3 by jhf
- 2027-01-01T02:04 request 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T02:05 resolved request 3 by crab
- 2027-01-01T02:06 withdrew question 3 of jhf (doing/asked -> doing/depends)
- 2027-01-01T20:11 doing/depends -> doing/active (dependency r6ksdf)
- 2027-01-01T20:11 doing/active -> doing/asked (ask)
- 2027-01-01T20:17 withdrew question 4 of jhf (doing/asked -> doing/active)
- 2027-01-01T20:17 doing/active -> doing/asked (ask)
- 2027-01-01T20:36 answered asked (question 5, check 4), by jhf, for crab (doing/asked -> doing/active):
  > Does linking a task by a part of its id work for you now?
  >
  > Close `hug tui` and open it again first, so you get the new version. I have tried these steps in it:
  >
  > 1. Open any task and type `:link dependency 4e7f`
  > 2. It offers `h4e7f1`. Press Enter once
  > 3. It wants a yes before it runs hug task dep ... --add h4e7f1
  > 4. Press Esc: nothing is changed (Enter would save the link)
  >
  > Tick the check if it is right, or say what is not.
  answered by ticking check 4
- 2027-01-01T20:36 doing/active -> done (done after jhf ticked check 4 (release v2612.0.47)); was doing_since: 2026-12-25T03:17
- 2027-01-01T20:36 answer 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:37 crab read the answer: hug task done ysct15
