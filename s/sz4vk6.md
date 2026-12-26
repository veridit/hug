---
id: sz4vk6
title: "TUI: move an acceptance check up and down on the task page"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "000000000005"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
done_at: "2026-12-26T02:33"
---

## Goal
Jørgen moves an acceptance check with the same keys that move a task in the lists.

## Purpose
Jørgen 2026-12-25 on 7s8f61: 'I added 5. Test - but how do I move it up and down?' There is no way, not in hug tui and not on the command line.

## Principle
One move key, the one the lists have: m grabs, j/k move, Enter saves once, Esc puts it back. J and K keep scrolling (x1ra0t, e3sevr). Checks are known by number, so a move must carry what points at one.

## Details
What names a check by number: asked_check and the questions, asked_show, 'check N: ...' notes, 'answered by ticking check N' in History, review texts. Old notes and History are the record and stay as written, so the design must say how a reader is not misled (for example a History line '5 -> 2'). First check what J, K and m do on the task page today. Two people may write at once: the move names the check's text, not only its number, and refuses when it has changed. Needs a command too (hug task set or check), so agents can. Design note and a mock to crab before code.

## Depends on

## Acceptance
- [ ] ~~Test: J and K on a focused check swap it with its neighbour, focus follows it, and it is saved as one commit~~ (not relevant: J and K scroll in hug tui and move nothing in the lists (x1ra0t, e3sevr); m is the one move key, check 2, crab, 2026-12-25)
- [x] Test: m grabs a check, j/k move it, Enter saves once, Esc puts it back
- [x] Test: an open question about a moved check still points at that check, and ticking it answers the question
- [x] Test: a command does the same, and refuses with a fix line when the check has changed
- [x] Jørgen moves a check without looking up how, after release
- [x] Golden: the ACCEPTANCE heading names the move key beside + and -, also at 80 columns

## Questions
- 2026-12-25T12:45 question 1 by crab to jhf (check 5):
  Jørgen moves a check without looking up how, after release
  answered 2026-12-26T02:28 by jhf:
    Approved, and this as moved.

## Sessions
- 2026-12-26T02:33 session pig:01a2b078-cd64-76d3-81e0-d96516a06d88 by crab from pig:hug-base-foreman-b7d5f012

## Notes


DESIGN sz4vk6 (no code yet). Read at main e84b9a379 + my tree (huginn/internal/tui, task).

WHAT THE KEYS DO TODAY (read, not run)
- Task page, J and K: scroll half a page (tui.go:2023, "In a task J and K scroll half a page (x1ra0t, Jørgen 14:49)"); the comment there says "Moving by rank is a row action".
- Lists, J and K: a PAGE down/up (tui.go:2181, e3sevr, Jørgen 23:20: "Moving a task in rank is a grab (m), never a cursor key").
- m in a list: grabs the task; j/k (count, g/G) move it on screen, Enter drops it with one commit (Store.Move), Esc puts it back (grab.go).
- m on the task page: only in FILES it renames the marked file (tui.go:1972, 65kjn8); in ACCEPTANCE and elsewhere it does nothing.
- Checks pane: l/Tab focuses ACCEPTANCE, Enter "opens the checks" (m.entered), then j/k step the > marker, Space ticks, + adds (7s8f61), - strikes (sfa8w4).
So the task text "J and K move one step" matches neither page: in lists nothing moves by J/K, on the task page J/K scroll. Decision for you (1): I propose NO J/K move. The one move key is m, as in lists (grab, j/k, Enter, Esc). Moving with J/K would overrule x1ra0t and e3sevr, both Jørgen's. If you want J/K anyway, say so: they would move a check only when the checks are entered, and scroll otherwise.

MOCK, 80 columns, checks entered, check 3 grabbed (screen only, nothing written):
  ACCEPTANCE                                          moving: j/k · Enter · Esc
    ☐ 1. Test: J and K on a focused check swap it with its neighbour
    ☐ 2. Test: m grabs a check, j/k move it, Enter saves once, Esc puts it back
  ⇕ ☐ 3. Test: a command does the same, and refuses with a fix line when the
         check has changed
    ☐ 4. Test: an open question about a moved check still points at that check
    ☐ 5. Golden: the ACCEPTANCE heading names the move key beside + and -
  status: moving check 3: j/k move it, Enter drops it, Esc cancels
After j: the grabbed row is between 3 and 4 shown as 4; Enter writes ONE commit and the status says "check 3 is now 4 (was 3)". Heading while the checks are focused: "ACCEPTANCE   + add  - strike  m move" (golden at 80 columns). Ticked and struck checks move too, with their state, reason and date.

COMMAND (agents): hug task set ID --move-check N --to M --expect "TEXT" . TEXT is the start of check N as it reads now (exact start, case kept); refused with a fix line naming the check's current text if N now holds something else ("check 3 is now 'X', not 'Y': hug task show ID; hug task set ID --move-check 4 --to 1 --expect 'X'"), or N/M out of range. --expect is required: two writers, the number alone can point at another check. The TUI passes the text it showed; so a TUI move over a changed file is refused the same way (status line + reload).

WHAT POINTS AT A CHECK BY NUMBER, and what the move does (read in code)
1. Open questions: asked_check, waiting_ask_check (task/states.go:85,97), AskedQuestion.Check (asks.go:43, OpenQuestions). The move rewrites them in the same commit: the number of the moved check becomes M, checks between shift by one. Closed questions are record, untouched.
2. Notes "check N: evidence" (store.go:502, from hug task check ID N "evidence") and History "answered by ticking check N" (store.go:508): record, stay as written. Not rewritten.
3. asked_show / review_show name a FILE, not a check: nothing to do.
4. Ticking a check answers the question that asks about it (store.go:506): works after the move because 1 is rewritten.
5. Another task's check cited by a dependency/parent ("confirmed it on parent P check N", stale.go:178): the answer text is record. A LIVE reference to another task's check number: none found in the model (grep "Check" in task/*.go); NOT checked: huginn/internal/mcp's task_update check action takes a number from the caller, so an agent holding a number from before the move would tick the wrong check. Guard: hug task check ID N already takes only a number; I would add the same --expect there? That is a change to check/MCP too; propose it, not built unless you say.
HOW A READER IS NOT MISLED by old notes: the move writes a History line "checks reordered by NAME: 5 -> 2 (checks 2-4 are now 3-5): 'TEXT'" . An old note "check 5: ..." is read with that line next to it; the TUI does not rewrite it. Alternative I reject: rewriting old notes (loses the record).

TESTS (red first, the six acceptance checks): store unit tests (move up/down, edge, ticked/struck moves with state, concurrent change refused with the fix line, open question follows, ticking answers it); TUI: m grab on a checked pane, j/k, Enter one commit (count commits on hug/tasks), Esc restores; golden of the heading at 80 and 100 columns; CLI test refuses a changed text. Window for mistakes: grab on a struck check allowed; grab with a single check says "nothing to move".
NOT DECIDED / for you: (1) J/K above. (2) --expect required on the command: yes? (3) --expect also on hug task check and the MCP check action: yes now, or later?
crab rnz5t7 answers: m only (check 1 of this task to strike), --expect required on the move, check/MCP reply must name the ticked check's text. READERS of 'check N:' evidence notes, grep of huginn/ (not run): NONE. The note is written at task/store.go:502 and never parsed: deduce.go:120 reads the Notes section only for landed/shipped lines, merge.go:199 only compares whole notes, the tui page puts no evidence under a check (its ↳ lines come from Questions, detail.go:1916 via q.Check, rewritten by the move), show prints notes as text. 'answered by ticking check N' (store.go:508) is written, never read. The only readers of 'check N' as TEXT are the wait/question text heuristics: peoplelint.go:104 namesCheck and :100 checkPrefix, personq.go:207, used by hug upgrade/lint on an OLD wait's free text ('approve X, check 1'); a move cannot rewrite free text, so a wait that names a check by number in its words would read as the old number: free text, stays, and the History line '5 -> 2' is next to it. So no hard part. TICK REPLY: hug task check's reply does NOT name the text today (Said is set only when review starts; cli.go:1885-1905); I add 'ticked check N: TEXT' to Result.Said for CLI and MCP (one red test per surface), in this task as its own commit. GRABBED ROW: the grabbed check, up to 3 wrapped lines, must be wholly inside the viewport after every j/k, also at the pane's bottom; test at 80 columns with a viewport shorter than the list: after each move the first and last line of the grabbed row are within the visible rows (existing revealAcceptance reveals one line; I check it for the multi-line row and fix if not). Starting red tests now, narrow packages only.
check 2: TestMGrabsACheckJKMoveItAndEnterWritesOnce and TestEscPutsAGrabbedCheckBack (huginn/internal/tui/sz4vk6_test.go): m grabs, j/k move on screen with no write, Enter one commit, Esc restores; red first, mutants: no showMarked and unmapped questions killed
check 3: TestMoveCheckCarriesTheOpenQuestionsAndLeavesTheRecord (task) and TestAnOpenQuestionFollowsItsGrabbedCheck (tui): open question and asked_check follow, ticking the moved check answers it; mutants no-renumber and no-fields killed
check 4: TestSetMoveCheckMovesItAndSaysWhatMoved and TestSetMoveCheckRefusesAChangedCheckWithAFixLine (cli), TestMoveCheckRefusesACheckThatHasChangedAndWritesNothing (task); mutant no-expect killed
check 5: TestAcceptanceHeadingNamesMToMove at 80 and 100 columns, goldens updated with the heading line only
BUILT, branch sz4vk6 tip 369ce9537 (origin/main with bkeg94-search merged, pushed, builds). Commits: red store tests, Store.MoveCheck (task/movecheck.go: swaps the check lines in their slots, so tick/strike move with it; renumbers OPEN question heads' 'check N' token only (place/show stay), asked_check, waiting_ask_check; one History line '... moved check 3 to 1 by NAME: "text" (checks 1-2 are now 2-3; notes before this line name the old numbers)'), red CLI tests, hug task set --move-check N --to M --expect TEXT (expect required, refused with 'check N now reads "X", not "Y"' + fix: hug task show ID), tick reply 'ticked check N: TEXT' (cli.go check case; joins the review and not-taken messages), red TUI tests, tui/checkgrab.go (m grabs on the checks pane, j/k/g/G on screen via grabbedView, Enter -> Store.MoveCheck + one commit, Esc restores, heading 'm moves', footer hints, help row), goldens (heading line only, plus help rewrap), changelog.d/sz4vk6.md. Mutants killed: no renumber, no expect check, no field follow (store); questions not mapped, no showMarked (tui). Ran: task 18 s ok; mcp ok; repocheck ok; tui whole 300 s ok after goldens and the focus_test heading words; cli whole (1020 s under load) one failure fixed (autoreview_test expected message now starts 'ticked check 2: two holds; ...'), rerun of it + new cli tests ok. NOT done: MCP task_update has no move_check action (CLI only; MCP check already inherits the tick reply through the CLI, not tested); no test that a question's 'place' meta survives a move (token-only edit by construction); not run -race. Check 6 is Jørgen's after release.
AMEND done (crab 369ce9537 review), tip 49bd8f3ffb8697532a6a4fec192867d2456d0271 pushed. 1 MERGE: task/mergechecks.go alignChecks, called in MergeTask before the headings merge: matches checks by text (first line without box/strike; equal texts in the order they stand), only when every base check is found once and no side has fewer; if a side holds base's checks in another order, base/ours/theirs are reordered to the moving side's order (both moved: theirs, the board's, wins and ours is kept as a note 'the order of the checks'), extras stand after base's; open question heads (all three docs when open in any), asked_check and waiting_ask_check renumbered by each doc's own permutation. NOT handled: a check whose TEXT was edited on a side together with a move on the other: the match fails, nothing reordered, merge by number as before (a SetItemText is rare; no test). Tests (movecheck_merge_test.go, your 8 tick cases + mine): add, strike, question asked there about a moved check (check 3, asked_check 3), answer by ticking a moved check, two moves (board order wins, note kept), two checks of one text, both merge directions each. Mutants killed: no renumber, no note, ours-wins, renumber only base. 2 WRAPPED: Document.MoveCheck moves blocks (check line + continuation up to the next check, trailing blank lines of the section stay), last check with no final newline handled (test). 3 tui: cgrab in busy(), firstLoad(), pulsing(); grabbedView returns t when from/cur outside the list (your two tests). Small: --to/--expect without --move-check refused with a fix; dropCheckGrab uses a bool commitFailed; fix lines use shellQuote (cli) / shellQuote (task). Ran: task whole 15 s ok; tui whole 272 s ok; -race on the new tui tests ok; cli -run Set|Check|MoveCheck|AutoReview|LastTick|Sync|Merge 122 s ok; main merged.
AMEND 2 done, tip eacbe9a797c68b5f498be1c1ecd152994b1389ce. alignChecks (task/mergechecks.go) now merges the whole Acceptance section before the others: each side's checks paired with base's by text (strike and promote wrapper unwrapped), then leftovers in order; sides with fewer checks than base left to mergeItems as before. Merged order = the moving side's whole order (theirs/board if both moved, ours order kept in a note), its adds in place; the other side's adds after the check before them (behind primary adds there), or last when no base check follows them. One old->new number map per side rewrites open question heads, asked_check, waiting_ask_check in every doc, moved or not. Each pair merged as one value (conflict: board wins, ours in note 'check N'). Your two files are in as movecheck_fuzz_test.go and movecheck_addmove_test.go (seeds via HUG_FUZZ_SEEDS, default 250); I added edited-text and two-promotes-plus-move tests. MoveCheck's --expect also accepts the text inside a promote wrapper (the fuzz moves a promoted check by its word). Ran: fuzz 5000 seeds each: ok (417 s under load); 250 seeds: CPU about 1.8 s per test but wall 9-10 s at load 22-35, so the under-3-s goal I could only judge by CPU profile (2.39 s samples for one test); task whole 34 s ok; cli -run Sync|Merge|MoveCheck|Promote 50 s ok; tui not touched. Mutants killed: adds anchored at start, theirs map identity, no leftover pairing (edited-text test), no promote unwrap, ours never primary.
hug land (crab): step: replayed eacbe9a797c68b5f498be1c1ecd152994b1389ce as 01a03c3f42099f63e1ccf0935ccb2995d5b3a61b onto origin/main c657d44229460a8d8791cae32ef7be7d5c900f45
hug land (crab): step: pushed 01a03c3f42099f63e1ccf0935ccb2995d5b3a61b to ci/sz4vk6-land
hug land (crab): step: CI run 51806676608 on 01a03c3f42099f63e1ccf0935ccb2995d5b3a61b
hug land (crab): step: local green 01a03c3f42099f63e1ccf0935ccb2995d5b3a61b extras
hug land (crab): not landed: CI run 51806676608 is red: test (windows 5/8)=failure; main unchanged
fix: fix the defect on the branch of sz4vk6, push it, then hug land sz4vk6   (a red job is never rerun)
hug land (crab): step: replayed f94c8f585e6a4552b36d676f4a76b2d4245bea2e as 50d31691761224e98994f4a4300d249e0955da83 onto origin/main c657d44229460a8d8791cae32ef7be7d5c900f45
hug land (crab): step: pushed 50d31691761224e98994f4a4300d249e0955da83 to ci/sz4vk6-land
hug land (crab): step: CI run 51810256098 on 50d31691761224e98994f4a4300d249e0955da83
hug land (crab): step: local green 50d31691761224e98994f4a4300d249e0955da83 extras
hug land (crab): on main 50d31691761224e98994f4a4300d249e0955da83 (CI RUN 51810256098 18/18)
landed dba7dbf on main 2026-12-25: tests (red): MoveCheck moves a check with its state, refuses a changed one…
landed 8ce9dbc on main 2026-12-25: Store.MoveCheck: moves a check with its state, names its text, carries open…
landed b5cd849 on main 2026-12-25: tests (red): set --move-check, and check names the text it ticked (sz4vk6)
landed 4d93232 on main 2026-12-25: hug task set --move-check N --to M --expect TEXT; check names the text it ticked…
landed 6a4510a on main 2026-12-25: tests (red): m grabs a check, j/k move it, Enter writes once, Esc restores…
landed b9aa315 on main 2026-12-25: m grabs a check on the task page: j/k move it on screen, Enter writes once, Esc…
landed 991c2e2 on main 2026-12-25: goldens and help name m moves on the ACCEPTANCE heading (sz4vk6)
landed c72ad5a on main 2026-12-25: tests (red): a move survives a merge with another clone's tick, add, strike…
landed 522cd21 on main 2026-12-25: A check grab holds back a reload and survives fewer checks; --to/--expect need…
landed 6b397a1 on main 2026-12-25: A move survives a merge: checks are aligned to the moving side's order first; a…
landed 849fe54 on main 2026-12-25: Merge: checks are paired with base's by text then by place and written in one…
landed f94c8f5 on main 2026-12-25: Screen files say m moves; no seed variable; the quoted fix line is tested with…
landed 50d3169 on main 2026-12-25: Land sz4vk6 on main (sz4vk6)
shipped in v2612.0.51 (dba7dbf)
check 5: Jorgen 2026-12-26: 'Approved, and this as moved.'
Reflection (unanswered, 2026-12-26, crab)
## History
- 2026-12-25T09:29 todo -> doing/active (take)
- 2026-12-25T10:48 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T10:48 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T10:48 review 1 acknowledged by crab
- 2026-12-25T10:50 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND 369ce9537. The keys, the command, the heading and the questions that follow are right, and the design stands. Three faults, each with a red test I ran on your tip: /tmp/crab-sz4vk6/task_crab_sz4vk6_test.go (huginn/internal/task) and /tmp/crab-sz4vk6/tui_crab_sz4vk6_test.go (huginn/internal/tui). Take them into your own test files.
  
  1. A check is LOST when a move meets another clone's tick. mergeItems (merge.go) merges checks by number. Here delta moves 4 -> 1, there bravo is ticked: the merged file reads delta|bravo|bravo|charlie, alpha is gone, and the tick with it. With the sides swapped all four are there but the tick is gone. All 8 cases of TestMergeOfAMoveAndATickKeepsEveryCheck fail. My proposal: when one side has base's checks in another order, give base and the other side that same order first, with the renumbering you already have (open questions, asked_check, waiting_ask_check), then merge as today. A question asked there about "check 2" then follows too. Both sides moved: the board's order wins and ours is kept in a note, as for any single value. Match checks by text, and only reorder when the match is unambiguous (two checks with the same text: say what you do). Tests also for: a check added there, a check struck there, a question asked there and one answered there about a check that moved, and both sides moved. No check may ever be missing after a merge.
  
  2. A check over several lines is torn apart: MoveCheck swaps only the "- [ ]" line, so its continuation stays under another check (TestMoveCheckTakesItsWrappedLinesWithIt). Our board has none, Seid's has 121 such lines in 19 tasks. Move the whole block, up to the next check or the end of the section; blank lines that end the section stay at the end. Also test a last check with no newline at the end of the file.
  
  3. A check grab does not hold back a reload, a task grab does: busy() and firstLoad() in tui.go and pulsing() in pulse.go test m.grab.active only. With fewer checks after a reload, drawing the page panics (index out of range [3] with length 2). Add cgrab to all three, and let grabbedView return t as it is when from or cur is outside the list.
  
  Small, same round: --to or --expect without --move-check is accepted and ignored: refuse it with a fix line. dropCheckGrab looks for the word "commit" in m.message to know if the commit failed: use a bool. The printed --move-check fix uses strconv.Quote, which a shell still expands ($, backtick): use the code's own shell quoting.
  
  No MCP move action: agreed, the command is enough. Run task and tui whole, cli narrow (Set, Check, MoveCheck, AutoReview, LastTick) while the Mac is loaded, and -race on your new tui tests.
- 2026-12-25T10:50 answer 1 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T11:02 panda read the answer: hug task note sz4vk6 "AMEND done (crab 369ce9537 review), tip 49bd8f3ffb8697532a6a4fec192867d2456d0271 pushed. 1 MERGE: task/mergechecks.go a…"
- 2026-12-25T11:02 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T11:02 outcome 1 acknowledged by crab
- 2026-12-25T11:02 doing/active -> doing/review (review)
- 2026-12-25T11:03 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND 49bd8f3ff. Points 2 and 3 and the small ones are right: wrapped checks move whole, the grab holds back a reload, nothing more there. The merge still loses checks. I ran random edits on two sides against your tip: /tmp/crab-sz4vk6/round2/crab_fuzz_test.go and crab_addmove_test.go (package task, they use your crabFile, moveStore, texts). Take both in under names of your own.
  
  1. Jørgen's own case fails. He adds a check with +, moves it up with m, and an agent ticks another check in its own clone. The merge gives alpha|mine|charlie|charlie: bravo is gone and so is the tick (TestMergeOfAnAddedAndMovedCheckKeepsEveryCheckAndItsPlace, fuzz seeds 40 and 178). The base checks are still in base's order, so omoved is false and alignChecks returns, but the added check stands among them. Its place must also survive: alpha|mine|bravo|charlie, not mine at the end.
  
  2. hug task promote changes a check's text ("done when task:X is done (TEXT)"), so with a move on the other side the match fails and checks are lost (seeds 3, 7, 15, 26). A changed text is therefore not rare: a command does it.
  
  3. An open question about an added check points at the wrong one when the other side adds a check too (seed 209, no move at all). This is older than your branch, but it is the same mapping, so fix it here.
  
  One change should cover all three, instead of more cases beside mergeItems. Pair each side's checks with base's first: by text (also inside a strike or a promote), then the ones left over in the order they stand. Merge each pair as one value. Then write the list in one order: the moving side's whole order with its added checks in place (the board's when both moved), and the other side's added checks after their neighbour or last. From that you have one old number -> new number map per side: use it for the question heads, asked_check and waiting_ask_check on every merge, moved or not. A side with fewer checks than base stays as today. If you see a simpler way that passes the tests, take it.
  
  Done when: both files pass, the fuzz with 250 seeds in each of its two tests (more seeds locally once, say 5,000; keep the committed one under 3 s), no check is ever missing or there twice, and the existing merge tests are unchanged. A tick here and a promote there on the same check stays one value on two sides: board wins, ours in a note; the fuzz allows it.
  
  Your stray msg reply with a guessed id: nothing arrived here. Run task whole and cli -run 'Sync|Merge|MoveCheck|Promote'. tui again only if you touch it.
- 2026-12-25T11:03 answer 2 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T11:19 panda read the answer: hug task note sz4vk6 "AMEND 2 done, tip eacbe9a797c68b5f498be1c1ecd152994b1389ce. alignChecks (task/mergechecks.go) now merges the whole Acce…"
- 2026-12-25T11:19 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T11:19 outcome 2 acknowledged by crab
- 2026-12-25T11:23 doing/active -> doing/review (review)
- 2026-12-25T11:23 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE eacbe9a797c68b5f498be1c1ecd152994b1389ce. Branch sz4vk6. The merge is right now: one pairing, one order, one number map, and simpler than round one. I ran vet, task whole, repocheck, cli narrow and tui narrow on this tip: all ok. 250 seeds at 1.8 CPU s is fine. I land it. Next for you is qsv5yk: design note first, my questions are on the task.
- 2026-12-25T11:23 answer 3 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T11:52 doing/landing -> doing/review (review)
- 2026-12-25T11:52 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE f94c8f585e6a4552b36d676f4a76b2d4245bea2e. Branch sz4vk6. eacbe9a79 plus my own commit, tests only: the tmux screen files say m moves, HUG_FUZZ_SEEDS is gone, the quoted fix line is tested with this system's quoting.
- 2026-12-25T11:52 answer 4 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T12:16 doing/active -> doing/waiting (wait)
- 2026-12-25T12:45 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-25T12:16
- 2026-12-25T19:27 handed to crab: panda's session went silent (last seen 2026-12-18 02:46)
- 2026-12-26T02:27 moved check 6 to 5 by jhf: "Jørgen moves a check without looking up how, after release" (check 5 is now 6; notes before this line name the old numbers)
- 2026-12-26T02:28 answered asked (check 5), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen moves a check without looking up how, after release
  Approved, and this as moved.
- 2026-12-26T02:28 answer 5 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T02:33 crab read the answer: hug task check sz4vk6 5 "Jorgen 2026-12-26: 'Approved, and this as moved.'"
- 2026-12-26T02:33 doing/active -> done (done); was doing_since: 2026-12-25T09:29
