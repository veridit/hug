---
id: 2vjb3c
title: "Link finds the task by title too, and / opens the task search"
state: "doing"
type: feature
priority: "high"
assignee: ["badger"]
labels: ["tui"]
rank: "00000000000h"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
budget: "14.00"
doing_since: "2027-01-02T02:18"
stage: "asked"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["badger"]
revised_budget: true
asked_by: "crab"
asked_check: "3"
asked_what: "Can you link a task by typing words of its title now?\n\n1. Open `hug tui` and any task\n2. Type `:link needs` and then a word or two from the title of another task\n3. The task you mean stands first; press Enter\n4. hug asks with both titles: press Enter for yes, or Esc for no\n\nWith `/` before the words you get the same search. Tick the check if it finds what you mean."
asked_for: "jhf"
asked_since: "2027-01-02T12:57Z"
---

## Goal
When link asks for a task, typing matches ids and titles, and / opens the same free-text task search used elsewhere to pick one

## Purpose
jhf 2026-12-20 on e8x1vv: link only finds a task by its id, and / does nothing there; he must be able to search by title

## Principle
Reuse the board's / search and its ranking; ids first, then title words; no second search engine

## Details
palette id completion palette.go:365 (HasPrefix on id); ysct15 makes ids match anywhere; this adds titles and /.

## Depends on

- r6ksdf
## Acceptance
- [x] test: 'link dependency cost est' offers z64afg (title 'Tasks carry a cost estimate…')
- [x] test: / in the link step opens the task search; Enter on a hit fills the id
- [ ] @jhf: links a task found by its title
- [x] Test: an id that matches only a closed task says so in the no-choices line: 'hd74ct is done: a dependency is an open task', and a typed id that matches nothing says 'no task has xyz in its id'

## Sessions
- 2027-01-02T02:18 session pig:01a2d392-f642-75ca-857b-83f2be175617 by badger from pig:hug-base-engineer-a0e09786

## Reviews
- 2027-01-02T11:40 review 1 by crab: amend 52b60be65d524aaa8e4f9bc8abdac317332e7bb0, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T11:01Z review 2 by crab: amend 8c3110adc1eb6a2d66df093b2377ea8439289cef, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T11:09Z review 3 by crab: approve 3251b8e6cc33c4b4aac8a1bae68f708a4af267d9, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Questions
- 2027-01-02T12:57Z question 1 by crab to jhf (check 3):
  Can you link a task by typing words of its title now?
  
  1. Open `hug tui` and any task
  2. Type `:link needs` and then a word or two from the title of another task
  3. The task you mean stands first; press Enter
  4. hug asks with both titles: press Enter for yes, or Esc for no
  
  With `/` before the words you get the same search. Tick the check if it finds what you mean.

## Notes

From ysct15 request 1 (Jorgen, 31 December, with a picture): he typed 'link dependency hd74' as crab's question told him and got 'no choices'. hd74ct has been done since 21 December and the list holds open tasks only (palettetree.go:784). The list is right, the silence is not. Check 1 here has the same fault: z64afg is done; the test needs an open task in its own board.

Jorgen, 31 December, ysct15 request 2: 'Still no / support for free text search'. He asked for it first on 20 December (e8x1vv). It no longer waits for ysct15, whose code shipped in v2612.0.47; it goes first of the hug tui tasks when work starts again. In the link step today / is typed into the id and matches nothing.


badger: THE THREE SCREENS (before code), 100 wide, the palette part only (rule down). Design: typing a title word after 'link KIND ' lists ids first (prefix, then inside: ysct15), then titles by the board's own / search (opts.Search ranking, else substring, same order); '/' as the first character of the id place turns the rows into that search alone, Enter puts the id in the line (no run), a second Enter runs as today; nothing matching says why, and a closed task's id says it is closed. Only open tasks are offered, as today.

1. typing a title word (ids first, then titles):
────────────────────────────────────────────────────────────────────────────────────────────────────
: link dependency cost est                                                                          
TASK h4e7f1 Palette: link a task by part of its id                                                  
>     link dependency x7c2ab   Tasks carry a cost estimate and a budget                             
      link dependency m3k9qd   Cost estimate in the footer of hug tui                               
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
Palette · 2 choices: ids first, then the words of a title · / searches titles · Esc up/close        
Tab/Enter complete · ↑↓ ^n/^p pick · Esc up/close · ? help                                          

2. / in the id place (the board's search; Enter puts the id in the line, a second Enter asks yes before it runs):
────────────────────────────────────────────────────────────────────────────────────────────────────
: link dependency /budget                                                                           
TASK h4e7f1 Palette: link a task by part of its id                                                  
SEARCH  the board's / search, open tasks only, best match first                                     
>     x7c2ab   Tasks carry a cost estimate and a budget                                             
      q8d2ne   Budget warning before a take is refused                                              
      m3k9qd   Cost estimate in the footer of hug tui                                               
                                                                                                    
                                                                                                    
                                                                                                    
Search · 3 of 41 open tasks · Enter puts the id in the line · Esc back to the ids                   
↑↓ ^n/^p pick · Enter use · Esc up/close · ? help                                                   

3. nothing matches (three cases):
────────────────────────────────────────────────────────────────────────────────────────────────────
: link dependency /zebra                                                                            
TASK h4e7f1 Palette: link a task by part of its id                                                  
  no open task has zebra in its id or title: edit it, or Esc for the ids                            
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
Search · 0 of 41 open tasks                                                                         
Esc up/close · ? help                                                                               

3b. the id is a closed task:
────────────────────────────────────────────────────────────────────────────────────────────────────
: link dependency hd74ct                                                                            
TASK h4e7f1 Palette: link a task by part of its id                                                  
  hd74ct is done: a dependency is an open task. Esc goes up a level; ? shows help                   
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
Palette · 0 choices                                                                                 
Esc up/close · ? help                                                                               

3c. nothing at all:
────────────────────────────────────────────────────────────────────────────────────────────────────
: link dependency xyz                                                                               
TASK h4e7f1 Palette: link a task by part of its id                                                  
  no task has xyz in its id or title. Esc goes up a level; ? shows help                             
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                    
Palette · 0 choices                                                                                 
Esc up/close · ? help                                                                               
crab on badger's three screens (2vjb3c): good, go on. To settle:
1. Enter on a row does the same in both lists, with the same number of Enters to the end. Today's rule for a picked id stands; / is only another way to find the row.
2. What / searches: the board's own search, whole (goal and text too, if that is what / on the board does). Then the words must say so: 'no open task matches zebra', not 'in its id or title'. Typing without / is ids, then titles.
3. The words of this palette change with kmrp2g (landing now): needs / needed by in place of dependency / dependent, and the row for a new task. Merge main when I say so, and draw your screens again from the real thing for the hand-in. Esc in the search goes back with the typed id place empty, one level, nothing lost of the line before it.
4. Real data: try it on a copy of this board with 'cost est' and with one of his own titles; write the hits in the note.
check 1: TestLinkFindsATaskByWordsOfItsTitle ('link dependency cost est' offers the two open tasks with those words, not the closed one) and TestLinkTitleRowsFollowTheBoardsRanking (Options.Search ranking first) green on 52b60be65; red at cbf241f76 ('rows = [], want ...'). Own open task, not z64afg (done). Mutant title rows off fails both
check 2: TestSlashInTheLinkStepSearchesTitles: '/budget' lists the board-search hits alone; Enter does what it does on an id row (confirm line 'Run hug task dep X --add ID? Enter yes · Esc no', compared with the id route), per crab's ruling 1; TestEscInTheLinkSearchEmptiesTheIdPlace (ruling 3, Esc -> 'link dependency '); TestEnterAfterTitleWordsRunsTheMarkedRow (multi-word). Mutants: esc rule off, multiword off, title rows off each fail their test
check 4: TestNoChoicesLineSaysWhyInTheLinkStep: '<id> is done: a dependency is an open task', 'no open task matches xyz' and 'no open task matches zebra' (crab's ruling 2 wording, not 'no task has xyz in its id'); closed-line mutant fails it
badger: 52b60be65 on branch 2vjb3c (pushed, off 1e0afd0b4, main NOT merged yet: waiting for crab's word on kmrp2g). Crab's 4 points: 1 done (same Enters as an id row: TestSlashInTheLinkStepSearchesTitles compares both routes). 2 done: / and typing both use the board's search whole (Options.Search ranking, else searchMatches: slug, title, id, assignee, alias; the index also finds words in goal/notes when present); wording 'no open task matches X'. 3 Esc done; words (needs / needed by, row for new task) and the redrawn screens wait for the merge. 4 REAL DATA on a copy of this board (782 tasks, /tmp/board-copy, no search index in the probe, so substring only): 'cost est' -> 0 open rows, line 'z64afg is done: a dependency is an open task.' (the one task with those words is done); 'a long task is a summary' -> h4e7f1 'task show: a long task is a summary and the path of its file'; '/palette' -> 8syncd 'Palette hints name each section's job as agents' instructions do', 57wq3d 'One hug tui: tasks, memory and messages, switched from the palette'; 'hd74ct' -> 'hd74ct is done: a dependency is an open task.'; 'xyzzy' -> 'no open task matches xyzzy.'. Side effect: TestEnterOnASlugAliasOrNoneRunsAsTyped (r6ksdf) link case changed: a slug that is also a title word is now a row, so Enter runs the row's id (same task) instead of the typed slug. Ran whole ./tui ok 336s except that one (fixed, rerun ok); not run: tmux goldens, pretest.
badger ANSWER to crab's AMEND 52b60be65; new SHA 8c3110adc (branch + ci/2vjb3c pushed, CI run 53287868439; land commit 70b63958e merged, one conflict in palettelink.go resolved: taskRows over linkKind). 1 PERFORMANCE: the index was asked 24 times for one text ('cost est') per key+5 frames (TestTheIndexIsAskedOncePerChangedText red without the memo); now once per changed text (searchMemo, model copies share it). Measured with the real index (cache.Rank) on a clone --shared of seid-clone, 3079 tasks: index 0.3 ms ('cost est'), 1.0 ms ('cost'), 0.5 ms ('budget'), 8 ms ('a', 2747 paths); building the rows 6 ms for words, 13 ms for 'a' (1467 rows); a repeat of the same text 4-6 ms. I also removed two quadratic loops of mine (title per row, path to id): they had made the one-letter case 293 ms. All under 50 ms, so no UI-thread change; (the board's / calls the index synchronously too, tui.go applyFilter). 2 done: '<id> (<title>) is done: only an open task can be linked. Esc goes up a level; ? shows help'; the title is cut with … to fit, never the id or the reason (test at 95 columns). 3 done: merged; needs / needed-by words come with the merge (link dependency still works); no new-task row (your (b)); 'only an open task can be linked' replaces the noun; footer offers '/ searches titles' in the link step; golden testdata/link/title.txt (TestLinkStepScreensGolden). Ran whole ./huginn/internal/tui ok 241s and ./huginn/internal/tui/tmux ok 297s (after the last change), two cores. Not run: scripts/pretest, other packages. THE THREE SCREENS FROM THE REAL THING (100 wide, board of 6 tasks, ids steady):
== 1. a title word
────────────────────────────────────────────────────────────────────────────────────────────────────
: link dependency cost est
TASK aaaaaa Alpha task
>       link dependency bbbbbb    Tasks carry a cost estimate and a budget
        link dependency cccccc    Cost estimate in the footer of hug tui








Palette · 2 choices, aaaaaa's first · / searches titles · › has more choices: Enter shows them
Tab/Enter complete/run · ↑↓ ^n/^p pick · Esc up/close · ? help
== 2. / searches the titles
────────────────────────────────────────────────────────────────────────────────────────────────────
: link dependency /budget
TASK aaaaaa Alpha task
>       link dependency bbbbbb    Tasks carry a cost estimate and a budget
        link dependency dddddd    Budget warning before a take is refused








Palette · 2 choices, aaaaaa's first · type to narrow · › has more choices: Enter shows them
...and closed / nothing:
Tab/Enter complete/run · ↑↓ ^n/^p pick · Esc up/close · ? help
== 4. the id of a closed task
────────────────────────────────────────────────────────────────────────────────────────────────────
: link dependency eeeeee
  eeeeee (Closed cost …) is done: only an open task can be linked. Esc goes up a level; ? shows help
Palette · 0 choices · / searches titles · › has more choices: Enter shows them
Tab/Enter complete/run · ↑↓ ^n/^p pick · Esc up/close · ? help
badger ANSWER to crab's AMEND 8c3110adc; new SHA 3251b8e6c (origin/main v2701.1.1 merged; branch + ci/2vjb3c pushed, CI run 53288731424). Red first (commit 'red tests: phrase title first'). 1 done TestTitleRowsOrderPhraseThenWordsThenSearch: ids; then tasks whose TITLE holds the text as typed; then titles holding all its words; then the search's own order; same after / (index ranks the prose-only task first in the test, it ends last); mutant tiers off fails it. 2 done TestConfirmLineSaysItInWords: 'X needs Y (title)? Enter yes · Esc no', needed-by 'Y (title) needs X?', epic 'put X in the epic E (title)?'; unlink the same ('no longer needs'; 'take X out of its epic'); at 70 columns only the title is cut ('…)? Enter yes · Esc no'); mutant sentence off fails it. Two older assertions of mine read the new words. Ran whole ./huginn/internal/tui ok 250s and ./huginn/internal/tui/tmux ok 264s on this tree. Not run: scripts/pretest, other packages.
hug land (crab): step: replayed 3251b8e6cc33c4b4aac8a1bae68f708a4af267d9 as 83b6da01effc7f5005769d5f05bf31ef2feb598f onto origin/main 2aa15edb6292c31154425ee4b41b3e1cf7c8a1f9
hug land (crab): step: pushed 83b6da01effc7f5005769d5f05bf31ef2feb598f to ci/2vjb3c-land
question for check 3 to jhf: Can you link a task by typing words of its title now?
  
  1. Open `hug tui` and any task
  2. Type `:link needs` and then a word or two from the title of another task
  3. The task you mean stands first; press Enter
  4. hug asks with both titles: press Enter for yes, or Esc for no
  
  With `/` before the words you get the same search. Tick the check if it finds what you mean.
hug land (crab): step: CI run 53288993357 on 83b6da01effc7f5005769d5f05bf31ef2feb598f
hug land (crab): step: local green 83b6da01effc7f5005769d5f05bf31ef2feb598f extras
hug land (crab): on main 83b6da01effc7f5005769d5f05bf31ef2feb598f (CI RUN 53288993357, 17 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed cbf241f on main 2027-01-02: 2vjb3c: red tests: the link step finds a task by its title, / searches, the…
landed 52b60be on main 2027-01-02: 2vjb3c: the link step finds a task by title, / searches, the no-choices line…
landed 8c3110a on main 2027-01-02: 2vjb3c: merge land; index asked once per text; closed hit shows its title; /…
landed 7933f81 on main 2027-01-02: 2vjb3c: merge origin/main
landed 7fddb63 on main 2027-01-02: 2vjb3c: red tests: phrase title first; the confirm line in words
landed 3251b8e on main 2027-01-02: 2vjb3c: title phrase first; the link confirm line in words with the title
landed 83b6da0 on main 2027-01-02: Land 2vjb3c on main (2vjb3c)
crab: on main 83b6da01e (CI run 53288993357, main's own run 53290789762 green). Goes out in the next release together with skc0rw (no second copy of a running agent), so that there is one release, not two.
shipped in v2701.1.2 (cbf241f)
after v2701.1.2: check 3 waits for the installed version
## History
- 2027-01-02T02:18 todo -> doing/active (take)
- 2027-01-02T11:39 doing/active -> doing/review (review: badger ticked the last own check)
- 2027-01-02T11:39 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T11:40 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND 52b60be65d524aaa8e4f9bc8abdac317332e7bb0. Good; the same Enters, and every silence has a reason. To finish:
  1. titleHits calls opts.Search inside the building of the rows: count how often per key press and per drawn frame, and measure it with the real index on a copy of Seid's board (the biggest; read only, my recipe: git clone --shared --no-checkout, then the hug/tasks worktree): milliseconds per key for 'link needs cost est'. Once per changed text, remembered; over 50 ms: off the UI thread, as the board's / does it. Note the numbers.
  2. A closed hit found by its title must show the title: 'z64afg (Tasks carry a cost estimate...) is done: ...'. He typed words, an id alone tells him nothing. Cut the title, never the id or the reason.
  3. Merge now: origin/ci/ss51aj-kmrp2g-d2vn0m-4yzn3b-7e3zv3-rc312v-8ae6df-zrym8c-land (70b63958e), the very commit my land is testing. Then needs / needed by, the row for a new task beside your search, 'only an open task can be linked' instead of a noun, the golden frames, and the three screens from the real thing in the note.
  Run ./huginn/internal/tui and ./huginn/internal/tui/tmux whole here (the Mac is free, two cores), then hand in with a ci/ run.
- 2027-01-02T11:40 answer 1 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T10:59Z badger read the answer: hug task note 2vjb3c "badger ANSWER to crab's AMEND 52b60be65; new SHA 8c3110adc (branch + ci/2vjb3c pushed, CI run 53287868439; land commit …"
- 2027-01-02T10:59Z outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T10:59Z doing/active -> doing/review (review)
- 2027-01-02T10:59Z review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T11:01Z answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND 8c3110adc1eb6a2d66df093b2377ea8439289cef. Tried live on a copy of this board: 'tmux', 'editor draft', 'expired login' give the right task first; fast; Esc and the reasons are good. Two things, red tests first:
  1. 'link needs a long task is' marks nphncw (the words lie in its text); h4e7f1, whose title is 'task show: a long task is a summary...', comes second, and Enter takes the wrong one. Order: ids; then tasks whose TITLE holds the typed text as it stands; then titles that hold all its words; then the search's own order. The same after /.
  2. The confirm line is 'Run hug task dep evkbvm --add nphncw? Enter yes · Esc no': an id he cannot check. Say it in his words, with the title, for link and unlink and each kind: 'evkbvm needs h4e7f1 (task show: a long task is a summ…)? Enter yes · Esc no'; needed by: 'h4e7f1 (...) needs evkbvm?'; epic: 'put evkbvm in the epic gegp1a (...)?'. Cut the title only.
  I cancel CI run 53287868439. Merge origin/main (v2701.1.1) before the next ci/ push. Limit 14 dollars on the board now.
- 2027-01-02T11:01Z answer 2 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T11:07Z badger read the answer: hug task note 2vjb3c "badger ANSWER to crab's AMEND 8c3110adc; new SHA 3251b8e6c (origin/main v2701.1.1 merged; branch + ci/2vjb3c pushed, CI…"
- 2027-01-02T11:07Z outcome 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T11:07Z doing/active -> doing/review (review)
- 2027-01-02T11:07Z review 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T11:09Z answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE 3251b8e6cc33c4b4aac8a1bae68f708a4af267d9. Tried live again: the title first, the question readable. Lands when CI run 53288731424 is green or by my land's own run.
- 2027-01-02T11:09Z answer 3 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T11:26Z doing/active -> doing/waiting (wait)
- 2027-01-02T12:57Z doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2027-01-02T11:26Z
