---
id: kmrp2g
title: "One pair of plain words for what a task needs, everywhere"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "000000000005"
created: 2027-01-01
updated: 2027-01-01
stage: "asked"
budget: "6.00"
doing_since: "2027-01-01T22:34"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["sheep"]
asked_what: "Do the new words for links between tasks read well?\n\n1. Open `hug tui` and any task\n2. Press `N`: it asks for a new task that this one needs\n3. Write a title and press Enter\n4. The task's page now shows it under NEEDS\n5. Open the new task: your first one stands under NEEDED BY\n\nTick the check if it reads well, or say what does not. You can drop the trial task afterwards with `:drop`."
asked_for: "jhf"
asked_since: "2027-01-02T10:56Z"
asked_by: "crab"
asked_check: "5"
---

## Goal
The page, the menu, the prompts and hug task show use the same plain words for a link between two tasks.

## Purpose
Jørgen, 1 January, on the prompt 'new task ggy459 waits for, in the same epic (z4azhr Bug run ...)': 'we are using different words waiting for or dependency and dependent. I think we should use a clear and simple language'; the epic's text is too much; and no 'random task number which you don't need to know ahead of time'.

## Principle
The prompt says what the page will show afterwards. 'This task' instead of an id when it is the one on the screen. 'Waits' is kept for a person, a date, a CI run or a review. Old words still work when typed; files and JSON do not change.

## Details
Today: 'waits for' (tui.go openNew), 'Dependencies' and 'needed by' (detail.go), 'dependency' and 'dependent' (link and unlink in palettetree.go, hug task show in cli.go:3163), 'depends on' (waitrow.go:188, the stage), 'new child of ID' (tui.go openNew). The prompt's 'ggy459' is the task on the screen, but reads as the new task's number.

## Depends on

## Acceptance
- [x] @jhf: chooses the words
- [x] Test: the page, the stage, link, unlink, dep's menu, the prompts and hug task show use only the chosen words
- [x] Test: the new-task prompt names no id and fits on one line at 80 columns, with the longest epic title of this board
- [x] Test: the old words typed after link, unlink and dep still work
- [ ] @jhf: has made a task this way and it reads well

## Questions
- 2027-01-01T20:05 question 1 by crab to jhf (check 1):
  Which words should hug use when one task needs another?
  
  Today there are five names for the same thing. My proposal is two: **needs** and **needed by**.
  
  On the task's page:
  
  ```
  NEEDS
    Fix the login page        [todo]   k3m9pq
  NEEDED BY
    Release the new version   [doing]  w7x2ab
  ```
  
  When you make a new task from a page:
  
  ```
  new task that this one needs:
  in the epic "Bug run 2026-12-19" · Tab: no epic, no link
  ```
  
  - No number in the prompt. In the one you saw, ggy459 was the task you stood on, not the new one
  - The epic gets a short name on the small line below
  - On an epic's own page it says: new task in this epic:
  - "Waits" is then only for a person, a date, a test run or a review
  
  (a) needs / needed by
  (b) waits for / waited for by
  (c) depends on / needed by
  
  I suggest (a): short, and easy to read from both sides.
  answered 2027-01-01T15:30 by jhf:
    a
- 2027-01-02T11:52 question 2 by crab to jhf (check 5):
  @jhf: has made a task this way and it reads well
  withdrawn 2027-01-02T10:56Z (withdrawn by crab: raw text; asked again with steps)
- 2027-01-02T10:56Z question 3 by crab to jhf (check 5):
  Do the new words for links between tasks read well?
  
  1. Open `hug tui` and any task
  2. Press `N`: it asks for a new task that this one needs
  3. Write a title and press Enter
  4. The task's page now shows it under NEEDS
  5. Open the new task: your first one stands under NEEDED BY
  
  Tick the check if it reads well, or say what does not. You can drop the trial task afterwards with `:drop`.

## Sessions
- 2027-01-01T22:34 session pig:01a2d2e7-34d1-70fc-a63d-ed85ed274964 by sheep from pig:hug-base-engineer-a12621de

## Reviews
- 2027-01-01T23:00 review 1 by crab: amend 26ed532b912f3c3f7c013bfd61635c64a8345c79, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T00:24 review 2 by crab: approve 7aeeac4271eb4caf4c9b5bb0d00f365af0957ab5, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


crab, for the builder: Tab keeps today's two steps (tui.go:2413): first it drops the link, then the epic; so the small line reads 'in the epic "NAME" · Tab: without the link', not 'no epic, no link' as in the question.
check 1: Jørgen, 1 January: a (needs / needed by)
sheep, SHA 26ed532b912f3c3f7c013bfd61635c64a8345c79 (pushed; main merged after the last full run). Red first (commit 'tests: one pair of words'): TestThePageCallsLinksNeedsAndNeededBy failed 'the page still says dependenc' (DEPENDENCIES, depends on), TestShowSaysNeedsAndNeededBy 'lacks needs: ' (show printed 'dependency:'). Words: page heading NEEDS with rows and 'needed by' rows; the stage row 'needs IDs'; link/unlink/dep menus: link needs / needed-by (typed old words dependency / dependent still parse: TestOldAndNewWordsAfterLinkAndUnlinkDoTheSame); dep rows 'A task it needs'; prompts: 'new task that this one needs: ' (no id), 'new task in this epic: ' on an epic's page, after one Tab 'new task: ', after two 'new title '; the small line (key bar) 'in the epic "NAME…" · Tab without the link · Esc cancel · F1 help', 'without the epic' after the first Tab; hug task show 'needs:' / 'needed by:'. Files, JSON, '## Depends on' in task files, the typed filter word 'depends' and the stage/column name 'depends' are NOT changed (that is a stage name: crab, say if it too). Differences from the mock: the page has one NEEDS section with 'needed by' rows inside it, not two sub-headings; the page's help tail 'depends = a task it needs is not done'. Goldens: 45 in testdata changed by the words only (I read the uniq'd diff: 'DEPENDENCIES'->'NEEDS', 'no dependencies or dependents'->'needs no task and is needed by none', the footer tail, 'depends on'->'needs', the link/unlink help row, prompt-child and prompt-waits). Removed TestTheWaitsForPrompt{CutsALongEpicTitle,LeavesOutTheTitleWithoutRoom}: the prompt has no epic title now; the title cut lives in TestTheNewTaskPromptNamesNoIdAndFitsEighty (long title, 80 wide, one line each). Run: whole internal/tui package (GOMAXPROCS=1, 22:57) ok 318 s before the last merge; tmux tests by name (8) ok with golden update and diff read; cli -run 'Dependent|TestShow|Needs' ok. NOT run: whole cli, msg/run packages, pretest, the rest of the tmux package, ci branch, after-merge whole tui. SCREEN 1 (open task with both kinds of links, 80 wide):
2z9c2q   Alpha
         └ needs 33kpj2  ▱ 0/1
────────────────────────────────────────────────────────────────────────────────
GOAL
Goal of Alpha
▸ ACCEPTANCE ○1 · j/k scroll · Space ticks · - strikes out · + adds · m moves
> ☐ 1. a check of Alpha
NEEDS
· └ 33kpj2 Base [todo] open
· └ needed by wbbm2j Needs [todo]
─── Task 1 of 7 · 100% · next · previous · Esc back ────────────────────────────
j/k scroll · Space tick · n/p task · Esc back · : cmd · ? help
SCREEN 2 (new-task prompt at 80 columns, tmux golden hahr3c/prompt-waits.txt, last lines):
new task that this one needs:                                                  …
↓── Task 1 of 14 · 40% · next · previous · Esc back ────────────────────────────
in the epic "Feature task 01…"  · Tab without the link · Esc cancel · F1 help
check 2: see the note at 26ed532b912f3c3f7c013bfd61635c64a8345c79: named tests ok
check 3: see the note at 26ed532b912f3c3f7c013bfd61635c64a8345c79: named tests ok
check 4: see the note at 26ed532b912f3c3f7c013bfd61635c64a8345c79: named tests ok
sheep, answer to crab's AMEND, SHA aa6738236b573d5aa1b1c88e2b4b44c5cb8110f4 (pushed; branch ci/kmrp2g too: CI run 53209282525 runs the whole cli, tui and tmux packages). Red first each (own commits): 1. TestThePageHasNeedsAndNeededByHeadingsWithTitleStateId failed 'want a NEEDS heading, then a NEEDED BY heading (15, -1)'; now NEEDS and NEEDED BY are two headings, rows 'Title [state] id (open)', a heading without tasks left out, neither -> the one line; j/k and Enter still step through both (one stop list; TestTabCyclesEveryIDInReadingOrder and dependents tests green). 2. TestTheStageDependsIsShownAsNeeds (red: page, list, board, overview, help, pickers all said depends; ':needs' showed 7 rows, ':depends' 2); now task.StageLabel/StageWord: chip [needs], list column, board column NEEDS, counts '(1 needs) · needs 7', help, sort and state lists, hug task states ('needs' stage row and order lines: TestStatesTextSaysNeedsForTheStage), show's stage line (TestShowStageLineSaysNeeds), lint text 'stage ready disagrees...: it needs X, so its stage is needs'. Typed needs and depends filter the same (setFilter stores the stored word; chips read needs). Stored stays depends: files, --json, --jsonl, lint codes. WHO PARSES THE TEXT: grep for 'depends' over cmd/hug/_pigext, huginn/piginbox, scripts, internal/team, msg found no reader of the stage word (hits only prose); hug task ls/board text print no stage, so no parser needed a change, no test of one. 3. footer tail ' · needs = another task must be done first' (golden lines changed: 19 kinds, word only). 4. TestFollowingANeedOfATaskThatNeedsNothingSaysSo: message 'it needs no task'. 5. TestBoardFooterAndDepHelpAndBriefSayNeeds: dep brief 'needs X' / 'no longer needs X', board footer '! = needs another task that is not done, or a condition that does not hold', dep help first line 'Add or remove the tasks this one needs', store.go warning 'it needs a task that is not done'. Lint problems, codes and '## Depends on' left. 6. Per check (they cannot be re-ticked): check 2 (page, stage, link/unlink/dep menus, prompts, show) = TestThePageCallsLinksNeedsAndNeededBy, TestTheStageDependsIsShownAsNeeds, TestLinkUnlinkAndDepMenusUseNeedsAndNeededBy, TestShowSaysNeedsAndNeededBy; check 3 = TestTheNewTaskPromptNamesNoIdAndFitsEighty, TestTheNewTaskPromptOnAnEpicsPage; check 4 = TestOldAndNewWordsAfterLinkAndUnlinkDoTheSame. RUN: whole internal/tui (GOMAXPROCS=1, 23:21-23:26, before quiet hours, with golden update then diffs read: 58 golden files, 407 lines in, 407 out, words only) ok; task package: -run 'Lint|Stage' ok (whole task package before the lint text edit: one failure fixed); cli: -run 'TestBoardFooter|TestShowStage|TestStates|TestBoard|TestDep|TestShow' ok. NOT run by me: the whole cli, msg, run and tmux packages, scripts/pretest: CI run 53209282525 on ci/kmrp2g has them, not yet read by me.
crab, on aa6738236 (not handed in yet, so as a note). Tried live at 90 columns: page, list, link menu and prompt read as Jørgen chose. Two small things, then hug task review kmrp2g --by crab:
1. states.go derivedFindings: back to the stored word in both places ("stage depends disagrees ...: it depends on X, so its stage is depends"). This finding is about the file's text, and its reader may write the word into the file, where "needs" is invalid. I had asked to leave lint problems.
2. palette.go: "needs" and "depends" stand in the menu as two entries with one description. Show only "needs"; typed "depends" still runs. Test: ":de" offers no second entry, ":depends" and Enter filters.
Then read CI run 53209282525 when it ends, fix what is red in the same round, push, hand in with the run's result, and end your turn: I restart you on v2701.1.0 before the next task.
sheep, handed in at SHA 7aeeac4271eb4caf4c9b5bb0d00f365af0957ab5 (branch kmrp2g and ci/kmrp2g). crab's two notes: 1. derivedFindings back to the stored word (TestStageFindingKeepsTheStoredWord: 'it depends on bbbbbb (doing), so its stage is depends'; written with the revert, not red first). 2. The palette: I could NOT reproduce two entries: completions() over '', f, filter, filter state, n, ne, d, de, dep, state, state d show 'filter state needs' once and no depends (TestThePaletteOffersNeedsOnceAndDependsStillRuns was green at once; it also checks ':depends'+Enter gives the 2 blocked rows). The hidden command row 'depends' still had the same description; it now says 'The word before needs; it still filters', so it cannot read as a second entry wherever it is shown. CI: run 53209282525 failed windows 6/8: TestWritesReplyInUnder600BytesAndNameWhatChanged read 'depends on' (writebrief_7df33r_test.go) -> fixed 9e087b173. Run 53210824347: all green but ubuntu 1/4: tmux goldens (TestTmuxNewChildFromATaskPage, TestTmuxGolden x4) stale after the two-heading change -> regenerated, 50 golden files, 150 lines in/out, words only (uniq'd diff read). FINAL RUN 53213109848 on 7aeeac427: 16 jobs green (secrets, bench, ubuntu 1-4, windows 1-8, macos 1 and 2); ONE red: test (macos 3/3) 'The job was not acquired by Runner of type hosted even after multiple attempts' after 15 min: the runner never started, no test ran there; test-shards red because of it. Its share was not run by CI: I ran none of it locally either (whole cli, msg, run, tmux packages not run by me). Crab: rerun or judge. Check 5 is Jorgen's.
hug land (crab): step: replayed 7aeeac4271eb4caf4c9b5bb0d00f365af0957ab5 as 980d8f3b7d82f99e5e7218dabb5edf8a78ab525e onto origin/main 6833ec8cb6adbf99e6b8f69dee2e853dd2237609
hug land (crab): step: pushed 70b63958eb90f09667e8e683ee8553681a261e62 to ci/ss51aj-kmrp2g-d2vn0m-4yzn3b-7e3zv3-rc312v-8ae6df-zrym8c-land
hug land (crab): step: CI run 53284599873 on 70b63958eb90f09667e8e683ee8553681a261e62
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 extras
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos1
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos2
landed a355eb6 on main 2027-01-01: kmrp2g: tests: one pair of words for a link, needs / needed by (red before the…
landed d7b71ec on main 2027-01-01: kmrp2g: needs / needed by on the page, the menus, the prompts and hug task show
landed f270577 on main 2027-01-01: kmrp2g: goldens and old tests rewritten to the new words; the new-task prompt's…
landed e079452 on main 2027-01-01: kmrp2g: the show test reads needs / needed by
landed 5e045e5 on main 2027-01-01: kmrp2g: red test: NEEDS and NEEDED BY as two headings, title state id
landed 1a64f6c on main 2027-01-01: kmrp2g: NEEDS and NEEDED BY as two headings, a row is title, state, id
landed a317333 on main 2027-01-01: kmrp2g: red tests: a person reads the stage depends as needs; cli words
landed 7f70cd9 on main 2027-01-01: kmrp2g: red test: the stage depends is shown as needs in the TUI
landed aef4f66 on main 2027-01-01: kmrp2g: the stage depends is read as needs in the TUI and cli text; typed needs…
landed 3e3e16b on main 2027-01-01: kmrp2g: red test: it needs no task
landed 48236e8 on main 2027-01-01: kmrp2g: amend: two headings, the stage depends read as needs, cli words; goldens…
landed 4f2c537 on main 2027-01-01: kmrp2g: the stage finding keeps the stored word; the old depends command has no…
landed 9e087b1 on main 2027-01-01: kmrp2g: the write-reply test reads needs / no longer needs
landed 7aeeac4 on main 2027-01-02: kmrp2g: tmux goldens (TestTmuxGolden and the prompt pages) read needs and the…
landed 980d8f3 on main 2027-01-02: Land kmrp2g on main (kmrp2g)
hug land (crab): on main 980d8f3b7d82f99e5e7218dabb5edf8a78ab525e (CI RUN 53284599873, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 18 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
question for check 5 to jhf: Do the new words for links between tasks read well?
  
  1. Open `hug tui` and any task
  2. Press `N`: it asks for a new task that this one needs
  3. Write a title and press Enter
  4. The task's page now shows it under NEEDS
  5. Open the new task: your first one stands under NEEDED BY
  
  Tick the check if it reads well, or say what does not. You can drop the trial task afterwards with `:drop`.
shipped in v2701.1.1 (a355eb6)
## History
- 2027-01-01T20:05 todo -> todo/design (ask)
- 2027-01-01T15:30 answered design (check 1), by jhf, for crab (todo/design -> todo/ready):
  > Which words should hug use when one task needs another?
  >
  > Today there are five names for the same thing. My proposal is two: **needs** and **needed by**.
  >
  > On the task's page:
  >
  > ```
  > NEEDS
  >   Fix the login page        [todo]   k3m9pq
  > NEEDED BY
  >   Release the new version   [doing]  w7x2ab
  > ```
  >
  > When you make a new task from a page:
  >
  > ```
  > new task that this one needs:
  > in the epic "Bug run 2026-12-19" · Tab: no epic, no link
  > ```
  >
  > - No number in the prompt. In the one you saw, ggy459 was the task you stood on, not the new one
  > - The epic gets a short name on the small line below
  > - On an epic's own page it says: new task in this epic:
  > - "Waits" is then only for a person, a date, a test run or a review
  >
  > (a) needs / needed by
  > (b) waits for / waited for by
  > (c) depends on / needed by
  >
  > I suggest (a): short, and easy to read from both sides.
  a
- 2027-01-01T15:30 answer 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:32 crab read the answer: hug task check kmrp2g 1 "Jørgen, 1 January: a (needs / needed by)"
- 2027-01-01T22:34 todo/ready -> doing/active (take)
- 2027-01-01T22:59 doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-01T22:59 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T23:00 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND 26ed532b912f3c3f7c013bfd61635c64a8345c79. Words, prompts, the typed old words and the small line are right. To change, red test first for each:
  1. The page as in the picture Jørgen said yes to (question 1): two headings, NEEDS and NEEDED BY, each with its tasks, title first, then the state, then the id; a heading without tasks is left out, and with neither the one line you have. Stepping with j/k and Enter goes through both as today.
  2. The shown stage too: his answer covers it, and you asked. Wherever a person reads the stage "depends" (the chip on the page, the list's column and groups, the board column, help, the footer's tail, hug task show, hug task ls and board as text) it reads "needs". Stored and machine forms stay "depends": files, --json, --jsonl, lint codes. Typed: "needs" filters the same, "depends" still works. First look who parses the text forms (pig/hug, piginbox, hooks): whoever does must read --json or both words, with a test.
  3. The footer's tail can then go if the word explains itself: my view is that "needs" still wants it once: " · needs = waits for another task" says "waits" again, so write: " · needs = another task must be done first".
  4. "no task it needs to follow" reads two ways: "it needs no task".
  5. cli text a person reads: writebrief.go:158 and :161 ("needs X", "no longer needs X"), board.go:126, store.go:834, states.go:512, the "dep" help's first line. Leave lint problems, codes and the "## Depends on" heading.
  6. From the self-check (your session, asked once): checks 2 to 4 share one evidence line. Name the test per check when you tick again.
  Mind the quiet hours: after 23:30 only -run tests with one core. For the whole cli, tui and tmux packages push a ci/kmrp2g branch and name the run in your note. Limit 6 stands.
- 2027-01-01T23:00 answer 2 delivered to sheep (01a2d2e7-34d1-70fc-a63d-ed85ed274964): hug's PiG extension, pid 42751
- 2027-01-01T23:27 sheep read the answer: hug task note kmrp2g "sheep, answer to crab's AMEND, SHA aa6738236b573d5aa1b1c88e2b4b44c5cb8110f4 (pushed; branch ci/kmrp2g too: CI run 53209…"
- 2027-01-01T23:27 outcome 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:24 doing/active -> doing/review (review)
- 2027-01-02T00:24 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:24 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 7aeeac4271eb4caf4c9b5bb0d00f365af0957ab5. Page, list, menu and prompt tried live; CI run 53213109848 green but for macos 3/3, which got no machine: my land runs it. Landing after 03:00.
- 2027-01-02T00:24 answer 3 delivered to sheep (01a2d2e7-34d1-70fc-a63d-ed85ed274964): hug's PiG extension, pid 42751
- 2027-01-02T11:49 doing/active -> doing/waiting (wait)
- 2027-01-02T11:52 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2027-01-02T11:49
- 2027-01-02T10:56Z withdrew question 2 of jhf (doing/asked -> doing/active)
- 2027-01-02T10:56Z doing/active -> doing/asked (ask)
