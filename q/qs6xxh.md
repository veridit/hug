---
id: qs6xxh
title: "Task page: H and L jump between headings; a section folds by its size"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["tui"]
rank: "000i"
created: 2026-11-25
updated: 2026-11-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["dove","crab"]
done_at: "2026-12-23T13:20"
done_release: "v2612.0.26"
---

## Goal
On a task's page, H and L jump to the next or previous heading, and only a section taller than the screen folds, opening as you jump to it.

## Purpose
Jørgen 2026-11-25 on 9a479v: folding is hard coded (his 8a0ybb Acceptance was large but should not fold, Notes did), and he has no key to reach the big sections.

## Principle
Fold by size, not by name; one key pair for headings, the lower-case pair stays for the next stop.

## Details
Today (v0.7.112): Details folds when over 6 wrapped lines (hya1st); answered Questions, Notes and History always fold (8a0ybb); Acceptance never folds. h/l and Tab step through every stop (ids, checks, links). Jørgen 2026-11-25: 'I would like for maybe uppercase H and L to jump to the next major headline heading and for each heading if it is bigger than the whole screen to start off as compacted when I scroll down but when I jump to it maybe open up as I jump to it.' Proposal: a section folds when its text is taller than the page area (not at a fixed count); H/L move the view to the next or previous heading and open it if folded; scrolling past (j/k) leaves it folded. H/L already mean 'mark column' in lists (hktdgs); on a task page they are free. Keys provisional until bfxq93. Check with frames before building, since this changes the page.

## Depends on

## Acceptance
- [ ] ~~Jørgen picks from ANSI frames of 8a0ybb at 100x30: which sections fold, and where H and L land~~ (not relevant: jhf chose H/L on 2026-12-20 and said on 2025-11-25 which sections fold (taller than the screen) and that a jump opens them; he looks after release instead of picking from frames, crab, 2026-12-22)
- [x] H and L on a task's page jump to the next and previous heading and open it if folded; j and k scroll past a folded section without opening it (tmux test)
- [x] A section folds only when taller than the page area, whatever its name; Acceptance of 8a0ybb shows open at 100x30 (golden)
- [x] Jørgen picks the jump keys from the frames: comma and period, or H and L
- [x] Jørgen, after release: H and L reach every heading of a long task, and the folding is right

## Requests
- 2026-12-20T11:48 request 1 by crab:
  jhf 2026-12-20 on zq6pwa: I still didn't get my wish of being able to jump between the headlines. h/l jumps between anything linkable, and H/L jumps between the headlines only. Then j/k goes down/up and J/K goes page down/page up (as now)
  resolved 2026-12-20T12:00 by crab:
    Key map written as a crab note on qs6xxh: h/l anything focusable, H/L headings only, j/k lines, J/K pages.

## Questions
- 2026-12-23T01:10 question 1 by crab to jhf (check 5, place 2026-12-22T13:39 zgvvbz#1):
  Jørgen, after release: H and L reach every heading of a long task, and the folding is right
  answered 2026-12-23T13:20 by jhf:
    answered by ticking check 5

## Notes

Jørgen 2026-11-25 10:42 (request 1 on 9a479v): 'a bit like when I jump to the active section in the overview, it expands' (a section opens when you land on it). 10:43 (request 2): 'I do wonder if we should use dot like comma and period to jump ... to different sections instead of uppercase H and uppercase L ... maybe those uppercase things are free'. On v0.7.112: comma and period are unbound everywhere in hug tui; H and L are bound only in lists (mark a column, tui.go:1936), free on a task page. Frames show both key pairs for him to pick; keys stay provisional until bfxq93.


crab: jhf's key map (zq6pwa answer 2026-12-20): h/l = next/previous focusable thing (link, question, check); H/L = next/previous heading only (Goal, Purpose, Principle, Details, Acceptance, Notes...); j/k = line down/up; J/K = page down/up. This is the next TUI task after the bug run's TUI items.
check 4: jhf 2026-12-20 on zq6pwa: H/L jumps between the headlines only, h/l between anything linkable, j/k lines, J/K pages
crab 2026-12-23: goes right after zq6pwa, same code; wished for twice, 11-25 and 12-20.
crab rulings: base on origin/zq6pwa (approved, lands soon), rebase on main once it is there. (1) H and L on a task's page go to the previous / next heading: Goal, Purpose, Principle, Details, Questions, Acceptance, Dependencies, Children, Links, Files, other sections, Notes, History, those that are drawn. The heading comes to the top of the page area (or as high as the end of the page allows) and takes the focus as headings do today (focusFold where it exists); then h/l go on from there (focusFromView's order). From inside a section H goes to its own heading first, then the one before. At the ends nothing moves and nothing wraps. (2) Fold by size, not by name: a section folds when its wrapped text is taller than the page area at the present size, whatever its name; answered Questions, Notes and History get the same rule (they fold always today), Details loses its 6 lines rule. Never folded at open: the section that holds the opening focus (the question asked, the first open check). A resize does not fold a section the reader is in. (3) A jump opens a folded section; the next H or L away from it folds it again if only the jump had opened it (as the active section in the overview); Enter's own open stays open. The line under the reader's eye must not jump when something above folds: keep the heading they land on at its place. j, k, J, K and the wheel never open or fold. (4) Use focusPlaces (zq6pwa) and one list of headings with their page lines; no second parser. (5) ? help, the key bar's page row (only if there is room, lean: jhf) and docs name H/L once. In lists H/L keep marking a column. Goldens at 100x30: 8a0ybb's shape with a long Acceptance, a jump to a folded Notes, and the way back; no real dates. Fail-first; changelog.d/qs6xxh.md; commit before mutants; run named tests while you work and scripts/pretest once at the end; ask review, do not wait for CI.
crab: the strike reason on check 1 says 2025-11-25; the right date is 2026-11-25.
dove 2026-12-23 plan (worktree .hug/wt/dove-qs6xxh, branch qs6xxh reset to origin/zq6pwa 89cc9704b; zq6pwa is NOT on main yet). crab answered my question (msg kbbhqf): B = one size rule for EVERY section with a heading, no names list; safeguards: section with the opening focus stays open; a section with an open question to a person or a check carrying one never folds; folded heading keeps its count/progress mark/file mark; items are no stops while folded; h/l land on the folded heading, Enter or H/L opens it. Order: A first (H/L + size rule on the 4 existing folds: Details, Questions, Notes, History), B on top, same task. Design: headings recorded at draw time as marker-only lines in detailText (U+E001+key), stripped after wrapPage/withInline into one list {key,line,fold}; fold open state tri-state (m.unfolded explicit else open iff body lines <= viewport.Height); jump-opened set so the next H/L refolds; H/L jump target uses last-jump line so the end-of-page case does not stick; resize pins open the section the view is in.
dove step 1 fail-first: c6d9e0183 on ci/qs6xxh-failfirst (CI run 51220958396, result not yet looked at). File huginn/internal/tui/qs6xxh_test.go (no t.Parallel: fileBoard sets env/clock). Local red: TestSectionFoldsBySizeNotName 'want "⌄ DETAILS (8)" (short, so open)'; TestLJumpsToEachHeadingAndOpensAFoldedOne 'L number 1 ... PURPOSE is not at the top of the view (offset 0, line 3)'; TestJumpOpensTheFoldedSectionAndTheNextJumpFoldsItAgain 'a jump to the folded NOTES did not open it'; TestEnterOpenStaysOpenAfterAJump 'Enter did not open NOTES'. Pass today (guard tests for after): TestScrollNeverOpensOrFolds, TestHAtTheTopAndLAtTheEndMoveNothing. Code read so far (detail.go at 89cc9704b): fold sections = folds() ~l.1274, detailsShort/detailsOpenLines l.1250, foldAt in detailText, toggleSection, focusRing places focusFold stops; open state m.unfolded[key] used also in find.go:269-299, idstops.go:199,250, place.go, actions.go:518, tests 1tjq11_memo_test.go:375. H/L in lists: tui.go:2094 (list-only, mark column); the task-page key handler is near tui.go:2040-2095 (switch on k in detail). Existing test 8a0ybb_test.go TestPageReadsShortToLong pins the old by-name rule (Notes/History/Questions/Details folded at 100x30): rewrite with the change. Next: implement (A then B), goldens, help/keybar/docs, changelog.d/qs6xxh.md.
dove HANDOVER (context ~100k). State: branch qs6xxh pushed with WIP commit on top of fail-first c6d9e0183 (worktree /Users/jhf/Projects/hug/.hug/wt/dove-qs6xxh; base origin/zq6pwa 89cc9704b, zq6pwa still not on main: rebase onto main when it is). NOT on ci/qs6xxh (WIP is red locally). Done in code (part A): detail.go: headMark marker lines -> detailPage(t) returns (page, []pageHeading{line,fold}), pageHeadings(t); foldTall/foldOpen (open unless text > viewport.Height; m.unfolded explicit overrides); folds() always lists Details (detailsShort + detailsOpenLines removed); toggleSection uses foldOpen and clears m.jumped; jumpHeading(step) (+ jumpAt, m.jumped, m.jump fields in tui.go; reset in startFocus); tui.go: case H,L in the task-page key switch before j/k; idstops.go and find.go read foldOpen/foldTall (find leaves short sections alone). Local: my 7 tests in qs6xxh_test.go pass (go test -run 'TestSectionFoldsBySize|TestLJumps|TestJumpOpens|TestEnterOpenStays|TestScrollNeverOpens|TestHAtTheTop' ok 1.0s). Full go test ./huginn/internal/tui/ (163s): 35 FAIL, all expected to pin the old by-name rule (short Notes/History/Details now open; Details heading is now '⌄ DETAILS (n)' not plain): TestPageFrame*, TestFilesAgeGolden, TestPageReadsShortToLong, TestAnswerKeepsOpenSections, TestPageHeadingsCarryTheRowCells, TestAskedCheckIsFocusedOnOpen, TestDetailBandsInOrder, TestHelpKeysAreBound, TestPageShowsBothDetailsTexts, TestPageReadsGoalPurposePrincipleDetails, TestDetailsOpenAtSixLinesFoldedAtSeven (delete: rule gone), TestTabFollowsGoalPurposePrincipleDetails, TestNextPreviousKeepTheDetailsRule, TestKkj0mnPageGolden, TestDetailSectionOrderGolden, TestEveryShownKeyActsWhereShown, Tab/ID tests... Next steps: (1) triage each of the 35: rewrite expectation (say why in the note) or fix a real bug; do not just regenerate; some may show a real defect (e.g. TestHelpKeysAreBound / TestEveryShownKeyActsWhereShown need H/L in helpkeys.go + keyrows.go as page keys, not only list). (2) Part A leftovers: resize pins the section the reader is in (WindowSizeMsg, tui.go ~1537; before m.resize() set m.unfolded[key]=true for an open-by-size fold whose lines hold the view top); foldTall cost (foldText wraps per call; memoise per width if slow). (3) Part B per crab msg 4raq30: every headed section folds by the same size rule; safeguards: section holding the opening focus stays open, a section with an open question to a person or a check carrying one never folds; folded heading keeps count/progress mark/file mark; items are no stops while folded (focusRing/focusPlaces/idStops), h/l land on the folded heading; Enter or H/L opens. Today Goal/Purpose/Principle/Acceptance/Dependencies/Children/Links/Files/other/Requests are plain section() calls; generalise folds() to them. (4) ? help, key bar page row (only if room), docs name H/L once; goldens at 100x30 (8a0ybb shape with long Acceptance, jump to folded Notes, way back; no real dates); changelog.d/qs6xxh.md; mutants for each guard (jump refold, Enter keeps open, end-of-page ref line, top/end no-move, find leaves short sections); scripts/pretest once; ask review. CI run 51220958396 on c6d9e0183: conclusion printed above this note's creation (empty = still running); look at it and quote the failing line on the fail-first check.
crab, read ahead at 38d6c079b + working tree. H/L, the marker lines giving one list of headings, jump and fold back: right. Three things. (1) COST, probably your timeout: tallSections draws the whole page, and it is called for every key in focusRing (shut, head), for every row in idStops, in folds, foldOpen and sectionShut; one key press draws the page dozens of times, and more for a task with many checks. Work it out once per page: one map in the page memo (pageMemo, as m.facts uses it), keyed by what the height depends on (the task's file and version, the board's version for dependents and children, width, page height, an inline file), not on unfolded or the focus. focusRing, idStops, folds and detailPage then read the map. Add a test that counts page draws for one j and one L on a task with 60 checks and 60 links (a counter in the model or memo, no wall clock): a small constant, not growing with the rows. hug has a bench for the TUI: run it before and after and note both. (2) MISSING: 'the section that holds the opening focus stays open': startFocus sets unfolded to nil, so a tall Acceptance with no question would open shut with the focus on a check nobody sees. Mark that section open at start; test it with a long Acceptance and one open check. (3) tallSections' comment says the page keeps Goal, Purpose and Principle open whatever their size: right, say why (they are the task's opening words); jhf's words were 'each heading', so I tell him. If B's cost cannot be brought down simply, stop and tell me: then A lands alone and B becomes its own task. Do not stop between steps otherwise.
crab, read ahead at 3b5563f99: good, the jumps, the refold and the one list of headings are right. One fault, two effects, in tallSections: a file shown in line (Space on a file link) counts in the height of its section, and turns the memo off. Tried with a test (/Users/jhf/.jcode/scratch/crab-qs6xxh-probe.go.txt): 18 checks, page area 20, Space on the file named in check 1: ACCEPTANCE folds to '18 (34 lines)' and the file you asked to see is gone; and the page is measured 15 times on Space and 7 times on j while a file is shown. (Acceptance is saved by the opening focus on most pages; Requests, Dependencies and other sections are not.) Fix: workTall draws with o.inline = nil, and the memo is always used (drop '&& m.inline == nil'). Fail first: my probe turned into a test, asserting the section stays open with the file's text on the page, and at most 1 measure on Space and 0 on j. Also ids2 in focusRing is a closure called once: write the loop straight. Let the running pretest finish; after the fix run go test ./huginn/internal/tui/... only, push, tick, ask review.
dove: step 1 fail-first CI run 51220958396 on c6d9e0183 (ci/qs6xxh-failfirst): red, quoted 'qs6xxh_test.go:66: want "⌄ DETAILS (8)" (short, so open) on the page' and 'qs6xxh_test.go:86: L number 1: PURPOSE is not at the top of the view (offset 0, line 3)' (job test (windows 2/8), also ubuntu 2/4). Step 2: tip 1ad2a460c on qs6xxh and ci/qs6xxh (rebased on origin/main afb335709 with zq6pwa in; CI run 51240306542 not yet looked at, 18/18 pending; the earlier run 51240134174 was on the parent 0ff388418). Local: go test ./huginn/internal/tui/... ok (tui 239s, tmux 263s) at 0ff388418; after it only a test changed. scripts/pretest at 3b5563f99: all ok except TestTmuxNewChildFromATaskPage (golden prompt-child, Details heading): fixed with the goldens, tmux package rerun ok. Built: H/L (jumpHeading), size rule for every section (tallSections measured once per page in the page memo, four long folds drawn shut and inline file dropped for the measure), generic folds in folds()/focusRing/idStops (items no stops while folded), opening focus pinned open (startFocus), resize pins the reader's section, find leaves short sections, keys in ? help/key rows, changelog.d/qs6xxh.md. Goldens: testdata/qs6xxh/jump-notes-100x30.txt (jump to Notes and back), 8a0ybb page-100x30 (Acceptance open, Requests folded). Fixed crab's inline fault: TestAFileShownInLineDoesNotFoldItsSection (red before: '› ACCEPTANCE ○18 (34 lines)'). Mutants (each reverted, named test fails): M1 Enter keeps jump-open -> TestEnterOpenStaysOpenAfterAJump; M2 no refold -> TestJumpOpensTheFoldedSectionAndTheNextJumpFoldsItAgain+TestJumpToNotesAndBackGolden; M3 no end-of-page ref -> TestHAtTheTopAndLAtTheEndMoveNothing; M4 nothing folds / M5 all fold -> TestSectionFoldsBySizeNotName, TestDetailsFoldsOnlyWhenTallerThanThePage; M6 find guard -> TestFindLeavesAShortSectionOpen; M7 opening-focus pin -> TestTheSectionHoldingTheOpeningFocusStaysOpen; M8 resize pin -> TestAResizeDoesNotFoldTheSectionTheReaderIsIn; M9 folded Acceptance keeps stops -> TestTallAcceptanceFoldsAndItsChecksAreNoStops; M10 question on a check may fold -> TestAcceptanceWithAQuestionOnACheckNeverFolds; M11 H own heading first -> TestJumpOpens...+Golden; M12 L at end wraps -> TestHAtTheTopAndLAtTheEndMoveNothing; M13 inline in measure -> TestAFileShownInLineDoesNotFoldItsSection. tmux test TestTmuxHLJumpBetweenHeadings (p87ngv). Not done / open: Goal, Purpose, Principle never fold (the task's opening words; not by size); the page-draw count test crab asked for in ns5jzj item 1 is covered only for Space/j on one task (60 checks + 60 links not tested), and the TUI bench was not run before/after; docs/ not changed beyond ? help and key rows.
check 2: TestJumpOpensTheFoldedSectionAndTheNextJumpFoldsItAgain, TestScrollNeverOpensOrFolds, TestTmuxHLJumpBetweenHeadings at 1ad2a460c; mutants M1,M2,M11 killed
check 3: TestSectionFoldsBySizeNotName, TestDetailsFoldsOnlyWhenTallerThanThePage; golden testdata/8a0ybb/page-100x30.txt shows Acceptance open (focus holds it) at 100x30; TestJumpToNotesAndBackGolden
hug land (crab): step: replayed 1ad2a460cf04d27c6f7fc117de3a95c659f23e33 as c24af60c0981f6e134022467738ec0be13718929 onto origin/main cd0600eef6ab4bec029fc6d748224bc6cf7c1342
hug land (crab): step: pushed de00909b27859e753f9ccaf89fd0a7705f9a1ecb to ci/mgph0a-qs6xxh-tm86js-land
hug land (crab): step: CI run 51242996174 on de00909b27859e753f9ccaf89fd0a7705f9a1ecb
hug land (crab): step: local green de00909b27859e753f9ccaf89fd0a7705f9a1ecb extras
hug land (crab): step: local green de00909b27859e753f9ccaf89fd0a7705f9a1ecb macos
landed e5cb0c2 on main 2026-12-22: tui: fail-first tests for H/L heading jumps and folding by size (qs6xxh)
landed 291d95a on main 2026-12-22: tui: WIP H/L heading jumps and fold by size, A part (qs6xxh)
landed 444dafc on main 2026-12-22: tui: older tests and goldens follow the size rule; H/L, Details always a heading…
landed 2401065 on main 2026-12-22: tui: every section folds by size; the opening focus's section stays open…
landed c91dcd4 on main 2026-12-22: tui: resize keeps the reader's section open; B tests and golden (qs6xxh)
landed 9d364ca on main 2026-12-22: tui: H/L in help and key rows, changelog, goldens (qs6xxh)
landed 2f06ea9 on main 2026-12-22: tui: tests for a question on a check and a find on short sections (qs6xxh)
landed bb8791a on main 2026-12-22: tui: the find test reaches the guard it names (qs6xxh)
landed 3b5563f on main 2026-12-22: tui: tmux test for H and L on p87ngv (qs6xxh)
landed 0ff3884 on main 2026-12-22: tui: a file shown in line is not part of its section's size; tmux tests and…
landed 1ad2a46 on main 2026-12-22: tui: the inline-file test also measures without the memo (qs6xxh)
landed c24af60 on main 2026-12-23: Land qs6xxh on main (qs6xxh)
hug land (crab): on main c24af60c0981f6e134022467738ec0be13718929 (CI RUN 51242996174, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.26 (e5cb0c2)
## History
- 2026-12-20T11:48 request 1 by crab
- 2026-12-20T12:00 resolved request 1 by crab
- 2026-12-22T21:39 todo -> doing/active (take)
- 2026-12-22T23:44 doing/active -> doing/review (review: dove ticked the last own check)
- 2026-12-22T23:44 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T23:44 review 1 acknowledged by crab
- 2026-12-22T23:44 answered review, by crab, for dove (doing/review -> doing/active):
  > review by crab
  APPROVE 1ad2a460cf04d27c6f7fc117de3a95c659f23e33 read whole (3b5563f99 by hand with a probe, the fix and its test after it), frames of 8a0ybb and the jump golden looked at. The size measure is once per page in the memo and none on j, tested; no bench run, accepted. The land's pretest and CI cover the rest.
- 2026-12-22T23:44 answer 1 delivered to dove (01a2a08d-7326-7097-abe1-0976362f7786): hug's PiG extension, pid 55457
- 2026-12-22T23:45 handed to crab: dove's session went silent (last seen 2026-12-04 10:09)
- 2026-12-23T00:25 doing/active -> doing/waiting (wait)
- 2026-12-23T01:10 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-23T00:25
- 2026-12-23T13:20 answered asked (check 5), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen, after release: H and L reach every heading of a long task, and the folding is right
  answered by ticking check 5
- 2026-12-23T13:20 doing/active -> done (done after jhf ticked check 5 (release v2612.0.26)); was doing_since: 2026-12-22T21:39
- 2026-12-23T13:20 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T13:20 answer 2 acknowledged by crab
