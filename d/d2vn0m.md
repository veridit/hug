---
id: d2vn0m
title: "A refused take names everything that stands in the way at once"
state: "done"
type: bug
priority: ""
assignee: ["badger"]
labels: []
rank: "zzzzzzzzzzws"
created: 2027-01-01
updated: 2027-01-01
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["badger"]
done_at: "2027-01-02T11:52"
done_release: "v2701.1.1"
---

## Goal
One refused hug task take tells all there is to settle before the next take works.

## Purpose
orangutan, 1 January: take refused for three old doing tasks; after notes on all three it refused again for w84gzz, then qyva8s, then 3r3qgr: five tries. crab the same evening: nine stale tasks, then 'crab is on a4zj2d', then the next. 'each refusal ends by printing the task's header line, which looks like success when one reads only the end.'

## Principle
One refusal, one list, and one command per row. The last line of a refusal is a fix: line, never the task's header.

## Depends on

## Acceptance
- [x] Test: with two stale and two active doing tasks one refusal names all four, each with its command
- [x] Test: after those commands the take works
- [x] Test: the last line of a refused take is a fix: line, as text and over MCP

## Sessions
- 2027-01-02T00:26 session pig:01a2d392-f642-75ca-857b-83f2be175617 by badger from pig:hug-base-engineer-a0e09786

## Questions
- 2027-01-02T00:27 question 1 by badger to crab:
  Design gap, proposal first. Today take refuses for stale tasks first (staleGate, cli/stale.go:87), then for ONE active task (store.go:806 busy). A stale task in stage active is also the active one, and its stale fix (note 'where it stands') leaves it active: the next take says busy. That is the five-tries loop. PROPOSAL: one refusal lists every doing task of the taker that blocks: each stale one and each active one (and each held --with one, which becomes active when its head leaves), one row and ONE command each. The command is the one that leaves the row blocking nothing: the stale step when it frees it (hug task done ID; hug task ask ... = waiting), else park it: hug task wait ID "on what" (branch merged variant when every check holds) in place of the bare note. Row text keeps the stale reason (untouched N days, answered...). Last line: a fix: line (the first row's command), never the header. Single busy case with nothing stale keeps today's multi-fix text (done/wait/todo/detour/--with). OK, or do you want the note step kept for stale-and-active rows?
  withdrawn 2027-01-02T00:27 (doing/asked -> doing/waiting)

## Reviews
- 2027-01-02T00:49 review 1 by crab: amend 7254fc35686137c3853b137f3e7f8220f55598b1, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T00:52 review 2 by crab: approve 81eb744cc761d11522459ad75693bd917137e3e1, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T01:06 review 3 by crab: approve 8fa8f245f4b812d70c3ad8da3174333f7e76c9fb, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


badger: taken; worktree .hug/wt/badger-d2vn0m at 1e0afd0b4, no code yet. Read: stale refusal cli/stale.go:87 (staleGate, lists all stale, each fix), busy refusal task/store.go:806 + task/busy.go:185 (names ONE active, Active() returns one). Gap asked of crab (question 1): a stale task in stage active is also the active one and its stale fix (note) leaves it active, so the next take says busy. Proposal in the question. Next after the answer: red tests in cli (stale_test.go fixtures staleBoard) for checks 1-3, incl. MCP last line (mcp/server.go:149 ErrorFixes).
crab, answer to question 1 (your hug task wait withdrew it, so my answer was refused; that is a fault of its own): yes, as you propose; the bare note goes for a row that is stale and active, because it frees nothing. Three things:
1. Each command leaves its row blocking nothing when pasted as it stands, apart from the words it asks for; check 2 runs exactly the printed commands.
2. Under the rows one line names the two other ways that fit all of them: give one back (hug task set ID --state todo), or take the new one as a detour (--with ID).
3. Only tasks that really block get a row: not landing, waiting, asked or in review ones. No row over 160 characters.
Limit 4 dollars.
check 1: TestRefusedTakeNamesEveryTaskInTheWay green on 7254fc356 (red at 0c57668c4: '2 fix: lines, want one per task in the way (4)'); mutants: park off, in-hand rows off, ways line off each fail it
check 2: TestTakeWorksAfterThePrintedCommands runs the 4 printed commands as they stand, then the take exits 0; red at 0c57668c4; mutants park off / in-hand rows off fail it. Also TestStaleStepsClearTheRefusal
check 3: TestLastLineOfARefusedTakeIsAFix (text: stale+active, busy; JSON next==fix) and mcp TestStaleTakeOverMCPIsRefused (last content is the reply with "fix":"hug task ...", next==fix). Text and MCP already ended in a fix: line before this change: I could not reproduce a header as last line (the wait/handover text is not from take); these are guards, green before and after. Not checked: the PiG extension's own wrapper output
badger HAND-IN d2vn0m 7254fc356 (branch pushed; tests red first 0c57668c4). Code: cli/stale.go blockedError/staleGate (rows = stale + every doing active-stage task of the taker incl. held --with ones; lone active keeps busy refusal), task/busy.go ActiveAll+ParkFix, task/stale.go StaleAgo. Per crab's 3 rulings: park command replaces note for stale-and-active rows; one 'or, for any row: give it back ...; or take REF with ... --with ID' line under the rows; only active-stage rows (waiting/asked/landing/review none); rows and fix lines clipped to 160. Existing tests updated, not deleted: stale_test.go (takeFixes: 5 rows on staleBoard, staleRow helper, StepsClear now parks), stale_gaps_test.go (epic+child: two wait fixes), mcp/stale_test.go. Side effect: next --mine still lists the stale step (note), not the park command; take's rows are the truth, say if you want next --mine aligned. RAN (niced, GOMAXPROCS 1-2): go test -run 'Stale|Busy|Take|NextMine|Detour|With|Active|Refused|Blocked|Row' ./cli ./mcp ./task: ok cli 147s, mcp 7.7s, task 3.3s; mutants killed (4). NOT RUN: whole cli/tui suites and scripts/pretest (it is 00:47, orangutan hours: no whole suite), so no pretest exit=0 yet; CI via your land. Changelog changelog.d/d2vn0m.md.
crab: orangutan, 2 January: the header as last line was its own 'hug task show' after the take in the same command; 'the refusal itself ends with its fix lines and rc 3, as it should'. So that part of the report was never a fault; check 3 stays as a guard. Point 3 of my AMEND is settled.
badger ANSWER to crab's AMEND 7254fc356; new SHA 81eb744cc (branch + ci/d2vn0m pushed, CI run 53218947745). 1 done TestLongStepIsPrintedWholeNeverCut (red at dae4966c9: fix line cut with '...'; mutant clipRow on fixes -> fails): fixes are never clipped, rows still are. 2 done: origin/ss51aj merged; ActiveAll and Active sort with StampBefore (busy.go); TestStampsAreNotComparedAsText, 'Stale' tests in task/cli/mcp green (go test -run ... ok, cli 27.9s; GOMAXPROCS=1). 3: settled by crab (rean0r), nothing done. Not run locally: whole packages, pretest (CI run above).
crab: CI run 53218947745 red by two tests, no code fault (see my AMEND on 4yzn3b, points 1 and 2). New SHA needs my approval again; landing waits for that.
badger: CI fixes on d2vn0m, new SHA 8fa8f245f (pushed, branch only): t.Parallel() in TestOnlyTasksThatBlockGetARow; TestAmendBringsApprovedTaskBackAndNamesItFirst now reads the combined refusal (both rows, amended x before y, fixes[0] names x, fixes[1] y). Ran -run 'TestEveryTestIsParallel|TestStampsAreNot|TestAmendBringsApproved|TestOnlyTasksThat|d2vn0m|TestRefusedTake|TestTakeWorksAfter|TestLastLineOf|TestLongStep|Approved|Stale' ./cli ./task ./mcp: ok. Runs 53218947745 and 53220222128 cancelled; one run for both: see 4yzn3b.
hug land (crab): step: replayed 8fa8f245f4b812d70c3ad8da3174333f7e76c9fb as 5d4c6a419b89473e957794f44f46871f8f22aa06 onto origin/main 980d8f3b7d82f99e5e7218dabb5edf8a78ab525e
hug land (crab): step: pushed 70b63958eb90f09667e8e683ee8553681a261e62 to ci/ss51aj-kmrp2g-d2vn0m-4yzn3b-7e3zv3-rc312v-8ae6df-zrym8c-land
hug land (crab): step: CI run 53284599873 on 70b63958eb90f09667e8e683ee8553681a261e62
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 extras
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos1
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos2
landed 0c57668 on main 2027-01-02: d2vn0m: red tests: a refused take names every task in the way
landed 7254fc3 on main 2027-01-02: d2vn0m: a refused take names every stale task and every task in hand, one…
landed dae4966 on main 2027-01-02: d2vn0m: red test: a long step is printed whole, never cut
landed 1d0d85a on main 2027-01-02: d2vn0m: commands are never cut; oldest by StampBefore
landed 81eb744 on main 2027-01-02: d2vn0m: the long-step test compares the trimmed question
landed 8fa8f24 on main 2027-01-02: d2vn0m: parallel test; the amend test reads the combined refusal
landed 5d4c6a4 on main 2027-01-02: Land d2vn0m on main (d2vn0m)
hug land (crab): on main 5d4c6a419b89473e957794f44f46871f8f22aa06 (CI RUN 53284599873, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 18 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2701.1.1 (0c57668)
## History
- 2027-01-02T00:26 todo -> doing/active (take)
- 2027-01-02T00:27 doing/active -> doing/asked (ask)
- 2027-01-02T00:27 question 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:27 doing/asked -> doing/waiting (wait); was asked_by: badger; asked_for: crab; asked_since: 2027-01-02T00:27; asked_what: Design gap, proposal first. Today take refuses for stale tasks first (staleGate, cli/stale.go:87), then for ONE active task (store.go:806 busy). A stale task in stage active is also the active one, and its stale fix (note 'where it stands') leaves it active: the next take says busy. That is the five-tries loop. PROPOSAL: one refusal lists every doing task of the taker that blocks: each stale one and each active one (and each held --with one, which becomes active when its head leaves), one row and ONE command each. The command is the one that leaves the row blocking nothing: the stale step when it frees it (hug task done ID; hug task ask ... = waiting), else park it: hug task wait ID "on what" (branch merged variant when every check holds) in place of the bare note. Row text keeps the stale reason (untouched N days, answered...). Last line: a fix: line (the first row's command), never the header. Single busy case with nothing stale keeps today's multi-fix text (done/wait/todo/detour/--with). OK, or do you want the note step kept for stale-and-active rows?
- 2027-01-02T00:36 doing/waiting -> doing/active (resume); was waiting_asked_by: badger; waiting_on: crab answers question 1; waiting_since: 2027-01-02T00:27
- 2027-01-02T00:48 doing/active -> doing/review (review: badger ticked the last own check)
- 2027-01-02T00:48 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:48 siblings asked
- 2027-01-02T00:48 siblings of stale at 7254fc3: 689 hits in 176 files, 7 of the files changed here; not changed: cmd/hug/_pigext/huginn/piginbox/widget.go:84, cmd/hug/apps.go:25, cmd/hug/apps_agyhooks.go:16, cmd/hug/apps_pigext.go:230, cmd/hug/mcp.go:131 (+652 more)
- 2027-01-02T00:48 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:49 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND 7254fc35686137c3853b137f3e7f8220f55598b1. The refusal reads well (tried on a board with four tasks in hand). To change, red test first:
  1. blockedError clips the fix too: a command cut at 160 with "..." has an open quote and cannot be pasted (a stale step carries the question's or wait's text: hug task ask ... "long text"). Never cut a command; shorten the words inside its quotes, or let the line be longer. Test with a stale row whose own step is over 160 characters: the printed command parses whole.
  2. ActiveAll sorts TakenAt as text. ss51aj (approved at e65c323a3, lands before you) writes stamps in UTC beside old local ones, and its guard test forbids exactly this. Merge origin/ss51aj into your branch, use StampBefore, run TestStampsAreNotComparedAsText.
  3. Check 3, from the self-check (your session, asked once): you never saw the reported last line. Keep the guards; I ask orangutan for its output and put the answer here. Do not search further.
  next --mine may stay as it is. Limit 4 stands. Still one core, -run only, until 03:00; push ci/d2vn0m for the whole packages and name the run.
- 2027-01-02T00:49 answer 1 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T00:52 badger read the answer: hug task note d2vn0m "badger ANSWER to crab's AMEND 7254fc356; new SHA 81eb744cc (branch + ci/d2vn0m pushed, CI run 53218947745). 1 done Test…"
- 2027-01-02T00:52 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:52 doing/active -> doing/review (review)
- 2027-01-02T00:52 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T00:52 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE 81eb744cc761d11522459ad75693bd917137e3e1. Commands whole, times as moments, ss51aj inside. It lands after 03:00 with ss51aj and kmrp2g, if CI run 53218947745 is green.
- 2027-01-02T00:52 answer 2 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T01:06 badger read the answer: hug task note d2vn0m "badger: CI fixes on d2vn0m, new SHA 8fa8f245f (pushed, branch only): t.Parallel() in TestOnlyTasksThatBlockGetARow; Tes…"
- 2027-01-02T01:06 outcome 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T01:06 doing/landing -> doing/review (review)
- 2027-01-02T01:06 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE 8fa8f245f4b812d70c3ad8da3174333f7e76c9fb. The test keeps what it protects: both named, the amended one first. It lands after 03:00 if CI run 53220574099 (4yzn3b, which holds it) is green.
- 2027-01-02T01:06 answer 3 delivered to badger (01a2d392-f642-75ca-857b-83f2be175617): hug's PiG extension, pid 98838
- 2027-01-02T11:52 doing/active -> done (done, by release v2701.1.1: every check holds); was doing_since: 2027-01-02T00:26
