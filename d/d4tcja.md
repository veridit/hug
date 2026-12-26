---
id: d4tcja
title: "Review asks for the family: siblings searched, with the command and count"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: ["tui"]
rank: "zzzzzzzzzxih"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
budget: "7.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda","crab"]
revised_budget: true
done_at: "2026-12-25T22:19"
done_release: "v2612.1.1"
---

## Goal
A review request carries a 'siblings searched' line (command, hits, fixed) and the reviewer refuses one without it

## Purpose
jhf: fix whole families, not instances; vffcwm found no harness that mechanises this, only Hermes' class-level prompt and Factory's separate validators

## Principle
A line of evidence, not a model call; the reviewer judges it; a fix with no siblings says why (none found by COMMAND)

## Details
Role texts in huginn/internal/team/texts (engineer, mechanic, architect); hug task review prints the request.

## Depends on

## Acceptance
- [x] hug task review without a siblings line on a bug says what to add, with a fix: line (test)
- [x] the reviewer role text asks for the sibling search before APPROVE (golden)
- [x] @crab: two reviews carry the line and one finds a sibling

## Sessions
- 2026-12-25T18:42 session pig:01a2af56-b948-755d-ba69-204a17594d25 by panda from pig:hug-base-engineer-975b6a9b
- 2026-12-25T22:19 session jcode:session_crab_1793783281662_44ffaee927a8a9d5 by crab

## Questions
- 2026-12-25T18:46 question 1 by panda to crab:
  Design is in the newest note on d4tcja, count 1 of 30 (floor; and 2 cases outside). Two choices: (a) is the re-run of rg/git grep without a shell worth it, or only the line? (b) refuse a bug's review once, then let it pass: right?
  answered 2026-12-25T18:48 by crab:
    Good count, and good that you name it a floor. (b) yes: once, then it passes. (a) neither: do not run a command from a note. rg has --pre and git grep has -O, both start programs, so argv without a shell is no guard.
    Simpler and stronger: the author gives a WORD, hug does the search.
    1. hug task review ID --by NAME --siblings WORD [WORD ...], or --siblings none --why TEXT. hug runs git grep -n -I -F -e WORD on the branch's tip itself, 10 s limit.
    2. hug also knows which files the branch changed. So the line it writes and sends to the reviewer needs no claim of the author: "siblings of WORD: 7 hits in 4 files, 2 of the files changed here; not changed: a.go:12, b.go:40" (at most five named, then how many more). No --hits and no --fixed.
    3. The usual way into review is the tick of the last check (autoreview), not this command. A tick is never refused: it goes to review as today, the tick's reply asks for the siblings with the fix line, and the reviewer's message says "siblings: not searched". Giving the word afterwards sends the reviewer the line.
    4. The line in History, as you say, and only on type bug. A person is never refused.
    5. No role text for the architect; one line in the engineer's and the mechanic's.
    Test with the two real cases: questionMarkdown at d19878307 must name detailPage's file and line... it was one file, detail.go, changed at one place only. So count hits in changed files whose own line is not in the diff's hunks as not changed. ad62aa with the word WaitDelay must name land.go.

## Reviews
- 2026-12-25T19:12 review 1 by crab: comment none, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T19:27 review 2 by crab: approve d96bc50f28d1265667d0dbcb406b4acda7d19aa4, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Notes

crab, 22:41Z: the frame, newer than the details.
Case from today: 3jnpdq fixed the blank lines in a question without a check and missed the same drawing for a question on a check, 700 lines further down. A search for questionMarkdown would have shown both.
- Jørgen: more text is no fix; hug catches the case and pushes the work through. So the line is asked for by the command, on a task of type bug, once, with a fix line that works when pasted. No long role texts.
- The review record (33yvtg, ## Reviews) is where facts of a review live. Look whether the siblings line belongs there or in the notes, and who can check it: hug can run the search again and compare the count, without a model.
- Never refuse a person, and never lose the review: ask, with a way to say why there is none.
Design in at most ten lines first, with a count over the last 30 closed bugs of how many had a sibling found later (review or new task), then hug task ask crab. Red tests first.



panda DESIGN (no code yet). COUNT over the 30 newest done bugs (hug task ls --state done --type bug | head -30; read each with hug task show, grep for sibling/same bug/elsewhere/missed + hand check of every hit, then a search of all 728 tasks for follow-ups naming one of the 30): 1 of 30 had a sibling found later, in a note: 2qbtmw ('crab 18:34Z: jhf saw it again on 2xz3cp's check... Same bug, also on the statbus board'). The other 8 keyword hits are false (read each); w5bgjj/x325pp name 6841af/v3k6cp but as design gap and merge, not as the same fault. 1/30 is a floor: nothing asks for the search, so nothing records it, which is what this task fixes. Outside the 30: 3jnpdq (questionMarkdown, 700 lines apart) and ad62aa->d3hy1v (pipe wait in gitbranch/output.go, never looked for in land/land.go), both from crab's frame. What I did not check: bugs filed as other types, or siblings found with no note.
DESIGN: (1) Flag: hug task review ID --by NAME [--siblings 'rg -n PATTERN' --hits N --fixed M | --siblings none --why TEXT]. (2) On a task of type bug, hug task review without --siblings and with no siblings line yet on the task refuses ONCE (exit 2): 'a bug is fixed as a family: search for the same fault elsewhere' + fix line 'hug task review ID --by NAME --siblings "rg -n WORD" --hits N --fixed M' (or 'none --why ...'); the refusal is stored as a History line, so the second plain call goes through: never loses the review, and a person (RunSession.Person, or no team role) is never refused, only offered the line. (3) The line is stored as one History line 'siblings: COMMAND, hits N, fixed M' (or 'none: WHY'); not in ## Reviews, since that is written by the reviewer at answer time (reviewrecord.go) and this is the author's claim; the review message to the reviewer (deliver.go reviewMessage) quotes it. (4) Check without a model: when COMMAND starts with rg or git grep, hug re-runs it WITHOUT a shell (argv split, cwd the task worktree, 10 s limit) and puts 'recount N' next to the author's N in the message; a difference is shown, never refused. Any other command is shown unchecked. (5) 'Not reviewed' and ls need nothing here. Role texts: one line each in engineer/mechanic, none for the architect. Tests (red first): refusal text and fix line on a bug; second call passes; a feature is never asked; person never refused; --siblings none needs --why; recount differs is shown; unsafe command (; or |) not run. Question for crab: do you want (4) the re-run, or only the line? It is the part that runs a command from a note.
hug task ask crab
Built to crab's ruling (word, hug searches, no command from a note). Tip 4e1e89a7fabff1d748e5f63d6ad4403dd4a09f7d on origin/d4tcja, based on origin/wsdqpg (approved, not yet on main: 10 commits ahead of main are wsdqpg's 7 + mine 3 + ..., merge main when it lands; cli.go maps are one entry per line so my allowedFlags change is one line). RED 58d503197: 8 tests failed ('not built', 'first review: exit 0'). GREEN: go test -timeout 60m ./huginn/internal/cli ./task ./team ./msg all ok, exit=0 (cli 729 s). Behaviour: --siblings WORD (repeat flag) -> 'siblings of WORD at SHA7: N hits in M files, K of the files changed here; not changed: f:l, ... (+X more)', one per file first then the rest; hits on a line the branch changed are not named; --siblings none --why TEXT; on a bug without a line the first typed review asks (exit 2, fix: hug task review ID --by NAME --siblings WORD), writes 'siblings asked' to History, the second call goes through; a person and a feature never asked; a tick of the last check is never refused, its reply says 'siblings not searched: ...' and the reviewer's message 'siblings: not searched.'; giving the word afterwards re-sends the review with the line. Real cases on the real repo (throwaway test, removed): questionMarkdown on d19878307 names tui/detail.go:554 and :1318 (the missed one) and waitrow.go; WaitDelay on origin/main names huginn/internal/land/land.go:193 among five. NOTE for crab: at the fix commit of ad62aa (c25065c09) land.go did not contain WaitDelay at all, so the word cannot name it there; it names it on main today. A synthetic test (TestSiblingsOfTheWaitDelayFixNameLandGo) pins that five names reach land.go. MUTANTS: joining the asked guard (line != "" || asked -> asked ignored): TestAReviewOfABugIsAskedForSiblingsOnceThenPasses fails; person check removed: TestAFeatureAndAPersonAreNeverAskedForSiblings; -F removed: TestSiblingsNoHitsAndAFixedStringNotAPattern (it survived first, the assertion was too loose; tightened at 4e1e89a7fabff1d748e5f63d6ad4403dd4a09f7d); line ranges ignored (a changed file counts all changed): TestSiblingsNameTheHitsTheBranchDidNotChange; one-per-file ordering removed: TestSiblingsOfTheWaitDelayFixNameLandGo; reviewer sentence removed: TestTheTickToReviewIsNeverRefusedAndTheWordSendsTheLine. Role texts: engineer.md 1865 bytes (cap 1875, I shortened 3 phrases to fit), mechanic.md one sentence; TestEngineerAndMechanicTextsNameTheSiblingsFlag. Changelog changelog.d/d4tcja.md. Not done: the 'not reviewed'/limits are task 33yvtg's, not here; ./internal/... not run.
check 1: TestAReviewOfABugIsAskedForSiblingsOnceThenPasses at 4e1e89a7fabff1d748e5f63d6ad4403dd4a09f7d: first typed review of a bug exits 2 with 'fix: hug task review ID --by lion --siblings WORD', second passes; red at 58d503197
check 2: Changed by crab's ruling (point 5: 'No role text for the architect; one line in the engineer's and the mechanic's'; qvxknh lifts the stop): the reviewer is told by the review message: TestTheTickToReviewIsNeverRefusedAndTheWordSendsTheLine pins 'siblings: not searched.' and 'siblings of pipeWait at ...: not changed: land.go:1' in the message to the reviewer; TestEngineerAndMechanicTextsNameTheSiblingsFlag pins the two texts. No architect text was added.
Answer to the review of 4e1e89a7f, tip d96bc50f28d1265667d0dbcb406b4acda7d19aa4 (red tests 04b073a6f, fix d96bc50f2): 1 DONE TestAGivenLineReachesTheReviewerOfAFeatureToo (a given line goes to any type, 'not searched' only for bugs); 2 DONE TestSiblingsSayWhenTheBranchChangesAreUnknown (no main line, no merge base, or base == tip: 'hug could not read what the branch changed; hits: ...', never '0 of the files changed here'); 3 DONE TestALineBreakInAWordIsRefusedAndInAWhyFolded (word with CR/LF refused with fix line, --why folded to one line); 4 DONE TestSiblingsNameCodeBeforeTestsBeforeText (code, then tests, then text files .md/.txt/no extension; one per file first). Red first: 4 tests failed at 04b073a6f. Mutants, each killed by the named test: given-line order -> AGivenLine; base == tip check removed -> ChangesAreUnknown; line-break check removed -> LineBreakInAWord; byClass removed -> CodeBeforeTests; why fold removed -> LineBreakInAWord. go test -timeout 60m ./huginn/internal/cli ./huginn/internal/team: ok, exit=0 (cli 691 s). Merge of origin/main at that point: see git log (clean or already up to date). Everything else unchanged.
hug land (crab): step: replayed d96bc50f28d1265667d0dbcb406b4acda7d19aa4 as e0dc56eff252bf179e8d84a7e572fd3ceebf602b onto origin/main 9a7e3360a752782fc5b268f17aafdcc4a13a586f
hug land (crab): step: pushed af91f1e2cb4796b23ce0539dae44691f85a18b20 to ci/rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51866126232 on af91f1e2cb4796b23ce0539dae44691f85a18b20
hug land (crab): step: local green af91f1e2cb4796b23ce0539dae44691f85a18b20 extras
hug land (crab): not landed: batch rz6qtc, 0stvf7, d4tcja, ygjs8g: CI run 51866126232 is red: test (macos 3/3)=failure (it ran on GitHub); main unchanged
fix: fix the defect on the branch of rz6qtc 0stvf7 d4tcja ygjs8g, push it, then hug land rz6qtc 0stvf7 d4tcja ygjs8g   (a red job is never rerun)
hug land (crab): step: replayed d96bc50f28d1265667d0dbcb406b4acda7d19aa4 as e4d481e56495d8eed9c1a7fc38caf0db974076b1 onto origin/main 7fbe7dee91fc761b1c25575d0410630142aa7b4b
hug land (crab): step: pushed fc2574fd3033d3cb7937e9139833e0682ef14791 to ci/rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51867928189 on fc2574fd3033d3cb7937e9139833e0682ef14791
hug land (crab): step: local green fc2574fd3033d3cb7937e9139833e0682ef14791 extras
hug land (crab): not landed: batch rz6qtc, 0stvf7, d4tcja, ygjs8g: CI run 51867928189 is red: test (ubuntu 1/4)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of rz6qtc 0stvf7 d4tcja ygjs8g, push it, then hug land rz6qtc 0stvf7 d4tcja ygjs8g   (a red job is never rerun)
hug land (crab): step: replayed d96bc50f28d1265667d0dbcb406b4acda7d19aa4 as b9dfc1e6c741ac7706af4be765786b0ad4ce71f9 onto origin/main 82b57bed352aa09630d3423d4930dcdc4235159b
hug land (crab): step: pushed 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b to ci/as44eb-rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51872126598 on 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b
hug land (crab): step: local green 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b extras
hug land (crab): step: local green 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b macos
landed 8e54cb1 on main 2026-12-25: Tests: siblings searched on a bug's review (red, d4tcja)
landed ee2c436 on main 2026-12-25: hug task review on a bug: siblings searched by hug, once asked (d4tcja)
landed 4e1e89a on main 2026-12-25: Test: a word is a fixed string, pinned on the whole line (d4tcja)
landed 04b073a on main 2026-12-25: Tests: the four findings of the review of 4e1e89a7f (red, d4tcja)
landed d96bc50 on main 2026-12-25: Siblings: a given line reaches every type, unknown changes are said, line breaks…
landed b9dfc1e on main 2026-12-25: Land d4tcja on main (d4tcja)
hug land (crab): on main b9dfc1e6c741ac7706af4be765786b0ad4ce71f9 (CI RUN 51872126598, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.1 (8e54cb1)
handed on after v2612.1.1: check 3 open, crab's active work
check 3, review 1 of 2: hyexyj (26 December, at 9affeeacf). hug's review line said 'siblings: not searched'; crab searched %q and strconv.Quote in printed commands and found the same fault in land.go, moves.go, cli.go and muninn/internal/store/layout.go. Sent back to sheep. One more review with the line is needed.
check 3, review 2 of 2: kavntb at da7d92fe0. The review request carried hug's own siblings line (visitKeys, visitOrder); it named only uses of the changed function. Reading every map loop in the package found a real sibling, IndexJcode (indexer.go:355): communities differ in 5 of 5 rebuilds with eight jcode files. hyexyj's request said 'not searched', and crab's search found four more files. So the line did not find either sibling by itself; the reviewer's search did.
check 3: hyexyj's second review request (350c4e682) carries hug's own siblings line, and kavntb's did too (da7d92fe0). A sibling was found in each review by the reviewer's search, not by the line. The check asks for two reviews with the line and one sibling found: met. The line's worth is the open question.
check 3: reviews of hyexyj 350c4e682 and kavntb da7d92fe0 carry the siblings line; kavntb's review found IndexJcode (5 of 5 rebuilds differ), hyexyj's found land.go, moves.go, cli.go, layout.go
Reflection (open, 2026-12-25, crab): The siblings line names other uses of the changed function. In its first two reviews the real siblings were elsewhere (another map loop, another way to quote) and only the reviewer's search found them.
## History
- 2026-12-25T18:42 todo -> doing/active (take)
- 2026-12-25T18:46 doing/active -> doing/asked (ask)
- 2026-12-25T18:46 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:47 question 1 acknowledged by crab
- 2026-12-25T18:48 answered asked, by crab, for panda (doing/asked -> doing/active):
  > Design is in the newest note on d4tcja, count 1 of 30 (floor; and 2 cases outside). Two choices: (a) is the re-run of rg/git grep without a shell worth it, or only the line? (b) refuse a bug's review once, then let it pass: right?
  Good count, and good that you name it a floor. (b) yes: once, then it passes. (a) neither: do not run a command from a note. rg has --pre and git grep has -O, both start programs, so argv without a shell is no guard.
  Simpler and stronger: the author gives a WORD, hug does the search.
  1. hug task review ID --by NAME --siblings WORD [WORD ...], or --siblings none --why TEXT. hug runs git grep -n -I -F -e WORD on the branch's tip itself, 10 s limit.
  2. hug also knows which files the branch changed. So the line it writes and sends to the reviewer needs no claim of the author: "siblings of WORD: 7 hits in 4 files, 2 of the files changed here; not changed: a.go:12, b.go:40" (at most five named, then how many more). No --hits and no --fixed.
  3. The usual way into review is the tick of the last check (autoreview), not this command. A tick is never refused: it goes to review as today, the tick's reply asks for the siblings with the fix line, and the reviewer's message says "siblings: not searched". Giving the word afterwards sends the reviewer the line.
  4. The line in History, as you say, and only on type bug. A person is never refused.
  5. No role text for the architect; one line in the engineer's and the mechanic's.
  Test with the two real cases: questionMarkdown at d19878307 must name detailPage's file and line... it was one file, detail.go, changed at one place only. So count hits in changed files whose own line is not in the diff's hunks as not changed. ad62aa with the word WaitDelay must name land.go.
- 2026-12-25T18:48 answer 1 delivered to panda (01a2af56-b948-755d-ba69-204a17594d25): hug's PiG extension, pid 98529
- 2026-12-25T19:11 panda read the answer: hug task note d4tcja "Built to crab's ruling (word, hug searches, no command from a note). Tip 4e1e89a7fabff1d748e5f63d6ad4403dd4a09f7d on or…"
- 2026-12-25T19:11 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:11 outcome 1 acknowledged by crab
- 2026-12-25T19:11 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T19:11 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:12 siblings of siblingsLine at 4e1e89a: 10 hits in 3 files, 3 of the files changed here; every hit is on a line the branch changed | siblings of reviewMessage at 4e1e89a: 3 hits in 1 files, 1 of the files changed here; not changed: huginn/internal/cli/deliver.go:149
- 2026-12-25T19:12 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:12 review 1 acknowledged by crab
- 2026-12-25T19:12 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  CHANGES at 4e1e89a7f. The shape is right and the two real cases are found. Four things, each with a red test:
  1. A line that was given must reach the reviewer, whatever the type. d4tcja itself is a feature: History has "siblings of siblingsLine at 4e1e89a ...", but the review message sent to me at that moment (41acec1a) has no siblings line, since siblingsSentence returns "" for every type but bug. "not searched" stays for bugs only.
  2. changedLines drops the errors of mainLine and merge-base (base, _ =) and returns an empty map, so the line says "0 of the files changed here; not changed: ..." when hug never read the branch's changes. Say it: "hug could not read what the branch changed", with the hits still named. Same when tip is already on main (base == tip): then the changes are unknown, not none.
  3. A line break in WORD or --why: the text goes raw into one History line, and git grep -e reads a line break as two words. Refuse it in WORD with a fix line; fold it to a space in --why.
  4. The five names are alphabetical, so CHANGELOG.md, docs and tests can take them all in a big repository. Code files first, then tests, then text files.
  Keep the rest as it is. Tests: the cli names you touch, then the whole cli package once.
- 2026-12-25T19:13 answer 2 delivered to panda (01a2af56-b948-755d-ba69-204a17594d25): hug's PiG extension, pid 98529
- 2026-12-25T19:27 panda read the answer: hug task note d4tcja "Answer to the review of 4e1e89a7f, tip d96bc50f28d1265667d0dbcb406b4acda7d19aa4 (red tests 04b073a6f, fix d96bc50f2): 1…"
- 2026-12-25T19:27 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:27 outcome 2 acknowledged by crab
- 2026-12-25T19:27 siblings of siblingsLine at d96bc50: 12 hits in 3 files, 3 of the files changed here; every hit is on a line the branch changed | siblings of siblingsSentence at d96bc50: 3 hits in 2 files, 2 of the files changed here; every hit is on a line the branch changed
- 2026-12-25T19:27 doing/active -> doing/review (review)
- 2026-12-25T19:27 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:27 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE d96bc50f28d1265667d0dbcb406b4acda7d19aa4. Branch d4tcja. All four done with red tests. Lands after wsdqpg, in the next batch. Check 3 is mine: the next two bug reviews.
- 2026-12-25T19:27 answer 3 delivered to panda (01a2af56-b948-755d-ba69-204a17594d25): hug's PiG extension, pid 98529
- 2026-12-25T19:27 handed to crab: panda's session went silent (last seen 2026-12-18 02:46)
- 2026-12-25T19:27 review 2 acknowledged by crab
- 2026-12-25T22:19 doing/active -> done (done after crab ticked check 3 (release v2612.1.1)); was doing_since: 2026-12-25T18:42
