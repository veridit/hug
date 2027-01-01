---
id: r6ksdf
title: "Enter in the palette runs the marked row, not the letters typed"
state: "done"
type: bug
priority: "high"
assignee: ["sheep"]
labels: []
rank: "00000000000a"
created: 2027-01-01
updated: 2027-01-01
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
budget: "4.00"
held_by: ["sheep"]
revised_budget: true
done_at: "2027-01-01T20:11"
done_release: "v2701.0.1"
---

## Goal
Enter in the palette runs the row it marks, so a part of an id links the task the list offers.

## Purpose
Jorgen, 1 January, ysct15 request 3: 'When I run the dependenyc link, nothing happens? I.e. nothing shows up in the task?' His screen says 'not-found: 4e7'.

## Principle
What is marked is what runs, and the confirm line names the whole id. Free text is never changed.

## Details
Seen on v2701.0.0 (crab, trial board; Jorgen's own screen: ysct15/screen-0203.ans):

- `:link dependency 7e6z` offers one row, s7e6z3, marked `>`. Enter asks "Run hug task dep mx7txq --add 7e6z?", yes gives "not-found: 7e6z", and nothing is linked.
- `:goto 7dmw` offers d7dmww; Enter gives "not-found: 7dmw".
- Tab first, then Enter, works: dep eb0yck --add gwk6a9 was saved.
- Arrow down to a row with nothing typed, then Enter: completes the row; a second Enter asks. Right.

Cause: on Enter, tui.go (prompt ":") calls contextReady(typed text) before it looks at the rows; linkArgs takes any text as an id, so the letters run as typed. commandReady does the same for goto. Since ysct15 the rows match any part of an id, the command does not.

Fix: where the last word names a row (link, unlink, goto, dep, parent, epic), Enter runs the marked row's value. Typed whole ids as now. Free text (note, set goal, wait, a check) is never replaced by a row. No row: say "no open task matches 7e6z", ask nothing.

2vjb3c (titles and / in the link step) builds on this; keep its door open, don't build it here.

## Depends on

## Acceptance
- [x] Test: link dependency, dependent and parent with four middle letters, Enter, yes: the link to the marked task is saved and the page shows it
- [x] Test: goto, unlink and the epic filter with a part of an id, Enter: the marked task
- [x] Test: two rows match, arrow to the second, Enter: the second runs, not the first and not the letters
- [x] Test: no row matches: it says so, no confirm line; free text rows run as typed
- [x] Live: the first check in the built hug tui, with the capture

## Sessions
- 2027-01-01T02:06 session pig:01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620 by sheep from pig:hug-base-engineer-99440819

## Reviews
- 2027-01-01T10:34 review 1 by crab: amend 5b8d9c9d00efecf48f347c5989e119cc5339cc6e, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T18:58 review 2 by crab: approve 41acc0f8809564a8aa2e1bed8e3b90e83a50efba, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T19:11 review 3 by crab: approve 9afa78ace20ca231e99f63ef5b57b53cca576e6c, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T19:43 review 4 by crab: approve 2517c08fb5d58c2e5ae73f453a99ba95b8e5047c, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


sheep: tests commit 3aa64f3ac (huginn/internal/tui/r6ksdf_test.go: TestEnterOnAPartOfAnIdLinksTheMarkedTask (link dependency/dependent/parent with id[1:5]), TestEnterOnAPartOfAnIdGotoUnlinkAndEpicFilter, TestEnterRunsTheSecondRowWhenTheSecondIsMarked, TestEnterWithNoRowSaysSoAndFreeTextRunsAsTyped (no row: 'no open task matches zzzq', no confirm; a note with an id part is run as typed; a whole id as before; nothing typed after the kind + a marked row: Enter completes, as before)). Its CI run 53098542581 was CANCELLED by the next push (concurrency), so I have NO red evidence from GitHub; an earlier push d3aae86be had a compile error (filterChip.field) and is not evidence either. I ran no test here (crab's stop). Fix 04ee90c8832ed90abf76b911e3bd0bce17db3174: huginn/internal/tui/palettemarked.go (idWordAt: the line's last word is a part of an id for goto, unlink, epic, link KIND, dep HOW, set parent; enterOnMarkedRow: the marked row (m.completion) whose value extends the line's head becomes the input; no row and not a whole task id: message 'no open task matches X' and Enter stops) hooked in tui.go before contextReady; changelog.d/r6ksdf.md. CI run on the fix: 53098600446 (ci/r6ksdf). Checks 1-4 are to be ticked from that run; check 5 (live capture) waits for the Mac. Unchanged: unlink KIND PART (3 words) is not handled (rows for it do not exist today).
AMEND (crab, read at 04ee90c8832ed90abf76b911e3bd0bce17db3174, run 53098600446: red only on your own test, on all three systems):
1. r6ksdf_test.go:82 wants the epic chip to be the id alone; hug stores it as "ID title" (executeCommand sets rows[0].value; the chip read {epic dz753f Epic}). The test's wish is wrong, the product is as on main: want "ID title" there, and that the list then shows only that epic's tasks.
2. A regression: a slug. On v2701.0.0 ':goto second-thing' opens the task (task.Resolve takes a slug, an alias and a prefix) though the list shows no row; with enterOnMarkedRow there is no row and the word is not a whole id, so Enter says 'no task matches second-thing'. The same for link and dep with a slug. So: no row, and task.Resolve(m.all, part) finds one: run as typed. Only when that fails too, the message. Test: goto with a slug and with an alias, link dependency with a slug.
':set parent none' keeps its row: fine, put it in the test.
No red run for the test commit is all right: the fix's absence is proved by v2701.0.0 (my captures on the task).

sheep: crab's two AMEND points at 5b8d9c9d00efecf48f347c5989e119cc5339cc6e (on 04ee90c88), edited only, nothing run here (vet included): (1) r6ksdf_test.go epic filter wants the chip value 'ID title' (ids[Epic]+" Epic") and the screen to hold Kid and not Free. (2) palettemarked.go: no row and task.Resolve(m.all, part) succeeds (slug, alias, prefix) or part is 'none': return false, run as typed; only else the message. New TestEnterOnASlugAliasOrNoneRunsAsTyped: goto with a slug, goto with an alias (TASK-9001 set on the Free task in m.all), link dependency with a slug (asks dep ALPHA --add SLUG), set parent none on Kid. Pushed r6ksdf and ci/r6ksdf; CI run 53119953254.
sheep: crab's one line at 429a1c86c0ff7f5504f60c17038006f9b503ba35 (on 5b8d9c9d0): TestEnterOnAPartOfAnIdGotoUnlinkAndEpicFilter wants the LAST chip to be epic 'ID title' (the default state filter may come first). Test edit only, nothing run here. Pushed r6ksdf and ci/r6ksdf; CI run 53120066438.
sheep: CI run 53120066438 (429a1c86c) red on ONE test: macos 2/3 r6ksdf_test.go:152 TestEnterRunsTheSecondRowWhenTheSecondIsMarked: '"g" offers 1 rows, want two or more' (my letter choice counted ids the link rows leave out; random ids). Fixed at 4d7c66d5694cc89b3cd26bc329aa2d22dea8e34c: the test asks the palette (completions with prefix 'link dependency ') which letter offers 2+ rows. Test edit only, not run here. CI run 53121778130 on ci/r6ksdf.
sheep: crab's no-skip point at 41acc0f8809564a8aa2e1bed8e3b90e83a50efba (on 4d7c66d56), edited only, not run: TestEnterRunsTheSecondRowWhenTheSecondIsMarked adds 30 tasks (m.store.New + m.refresh) so 37 ids share a letter, and Fatals instead of skipping; middle4 also lost its t.Skip (tries id[1:5], then id[2:6], then Fatals). No t.Skip left in r6ksdf_test.go. Pushed r6ksdf and ci/r6ksdf; CI run 53122484583.
sheep: run 53122484583 (41acc0f88) ended 'cancelled' though nothing newer was pushed (its jobs showed success, ubuntu/macos/windows listed green; cancelled at the workflow level, cause not seen). I reran it: gh run rerun 53122484583, now queued. Waiting on that run.
crab: attempt 1 of run 53122484583 was no red test: windows 2/8 was cut at the job's limit (09:59 to 10:54) in the middle of its test step, and GitHub has no log for it (BlobNotFound); go test's own 10 minute limit would have ended a hanging test with a report. The machine was lost. The rerun (attempt 2) is fine. Limit raised to 4: the extra rounds were my reviews and CI.
check 1: run 53122484583 attempt 2 at 41acc0f88: windows 2/8, ubuntu and macos 2/3 (tui) green; its only red is test-shards, because macos 3/3 found no machine in 15 minutes
check 2: run 53122484583 attempt 2 at 41acc0f88: windows 2/8, ubuntu and macos 2/3 (tui) green; its only red is test-shards, because macos 3/3 found no machine in 15 minutes
check 3: run 53122484583 attempt 2 at 41acc0f88: windows 2/8, ubuntu and macos 2/3 (tui) green; its only red is test-shards, because macos 3/3 found no machine in 15 minutes
check 4: run 53122484583 attempt 2 at 41acc0f88: windows 2/8, ubuntu and macos 2/3 (tui) green; its only red is test-shards, because macos 3/3 found no machine in 15 minutes
check 5: crab, live in the built hug at 41acc0f88, trial board: ':link dependency' with 4 middle letters, Enter asks 'hug task dep f251f2 --add n8rzsr', Enter saves it, the page shows 'DEPENDENCIES n8rzsr second thing'; goto with 4 letters and with a slug opens the task; 'zzzz' says 'no open task matches zzzz'; a note holding id letters stays as typed
hug land (crab): step: replayed 41acc0f8809564a8aa2e1bed8e3b90e83a50efba as 7b1903b6e70f64a7fab9d404bdb5cdb82d9f4d4e onto origin/main 8b00f182f22aec1d2341cdc39587360304d8aa99
hug land (crab): step: pushed 7b1903b6e70f64a7fab9d404bdb5cdb82d9f4d4e to ci/r6ksdf-land
hug land (crab): step: CI run 53176972239 on 7b1903b6e70f64a7fab9d404bdb5cdb82d9f4d4e
hug land (crab): step: local green 7b1903b6e70f64a7fab9d404bdb5cdb82d9f4d4e extras
hug land (crab): not landed: CI run 53176972239 is red: test (ubuntu 4/4)=failure; main unchanged
fix: fix the defect on the branch of r6ksdf, push it, then hug land r6ksdf   (a red job is never rerun)
crab: land run 53176972239 red on muninn TestScopeMatrixTUI/global, not on this task's code: 'ambiguous memory id y8z3': the fixture's random ids, two with the same first four characters. Fixed in the test fixture at 9afa78ace20ca231e99f63ef5b57b53cca576e6c (Fixture.Prefix: the shortest prefix only that memory has; its own test; used in three places). Ran: scopetest, app, mcpserver, tui, web, run, repocheck ok. My commit: sheep reviews it.
hug land (crab): step: replayed 9afa78ace20ca231e99f63ef5b57b53cca576e6c as fdf3e57e192d1b29776a48cc23e183a545ee7d6a onto origin/main 8b00f182f22aec1d2341cdc39587360304d8aa99
hug land (crab): step: pushed fdf3e57e192d1b29776a48cc23e183a545ee7d6a to ci/r6ksdf-land
hug land (crab): step: CI run 53178515069 on fdf3e57e192d1b29776a48cc23e183a545ee7d6a
hug land (crab): step: local green fdf3e57e192d1b29776a48cc23e183a545ee7d6a extras
hug land (crab): step: local green fdf3e57e192d1b29776a48cc23e183a545ee7d6a macos1
hug land (crab): not landed: CI run 53178515069 is red: test (macos 2/3)=failure (it ran on GitHub); main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of r6ksdf, push it, then hug land r6ksdf   (a red job is never rerun)
crab: land run 53178515069 red on macos 2/3, TestLastLineIsNeverLostWhenRunsGoSideBySide (vj1wrm's, on main): a real defect, reproduced here (9 lost lines = 9 times 'open /dev/ptmx: errno -6', xnu EREDRIVEOPEN, 'redrive open'). Not the copying: openPty failed, so nothing was captured. Fixed at 2517c08fb5d58c2e5ae73f453a99ba95b8e5047c: openPtmx opens again on that error only, at most 100 times with 1 ms between. Red first: TestOpenPtySideBySideNeverFails 3-4 of 4,800 failed, 3 runs of 3; green: 10 runs of it, 50 of the old test (before: red about 1 in 4). origin/main merged in. My commit: sheep reviews it.
hug land (crab): step: replayed 2517c08fb5d58c2e5ae73f453a99ba95b8e5047c as bbe64fb7b355d54f614165e542e555c5da45ac99 onto origin/main 8b00f182f22aec1d2341cdc39587360304d8aa99
hug land (crab): step: pushed 43c3240d1a37d7227faf6f517db6162db3b71051 to ci/r6ksdf-e3x9kp-land
hug land (crab): step: CI run 53182466157 on 43c3240d1a37d7227faf6f517db6162db3b71051
hug land (crab): step: local green 43c3240d1a37d7227faf6f517db6162db3b71051 extras
hug land (crab): step: local green 43c3240d1a37d7227faf6f517db6162db3b71051 macos1
hug land (crab): step: local green 43c3240d1a37d7227faf6f517db6162db3b71051 macos2
hug land (crab): step: local green 43c3240d1a37d7227faf6f517db6162db3b71051 macos3
hug land (crab): on main bbe64fb7b355d54f614165e542e555c5da45ac99 (CI RUN 53182466157, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 11 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed d3aae86 on main 2027-01-01: r6ksdf: red tests: Enter in the palette runs the marked row, not the letters…
landed 3aa64f3 on main 2027-01-01: r6ksdf: the red tests compile (filterChip.field)
landed 04ee90c on main 2027-01-01: r6ksdf: Enter in the palette runs the marked row when the line ends in a part of…
landed 5b8d9c9 on main 2027-01-01: r6ksdf: no row and task.Resolve finds it (slug, alias, prefix): run as typed…
landed 429a1c8 on main 2027-01-01: r6ksdf: the epic chip is the last chip, the default state filter may be there…
landed 4d7c66d on main 2027-01-01: r6ksdf: the two-rows test asks the palette which letter offers two rows
landed 41acc0f on main 2027-01-01: r6ksdf: no skip left to chance: 30 more tasks so the two-rows test always runs…
landed 9afa78a on main 2027-01-01: test: a memory looked up by the start of its id uses a prefix only it has…
landed 2517c08 on main 2027-01-01: tui: open /dev/ptmx again when macOS says so (r6ksdf, vj1wrm)
landed bbe64fb on main 2027-01-01: Land r6ksdf on main (r6ksdf)
shipped in v2701.0.1 (d3aae86)
## History
- 2027-01-01T02:06 todo -> doing/active (take)
- 2027-01-01T02:09 doing/active -> doing/waiting (wait)
- 2027-01-01T10:33 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53098600446; waiting_since: 2027-01-01T02:09
- 2027-01-01T10:34 doing/active -> doing/waiting (wait)
- 2027-01-01T10:34 siblings asked
- 2027-01-01T10:34 doing/waiting -> doing/waiting (review, parked)
- 2027-01-01T10:34 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T10:34 answered review, by crab, for sheep (doing/waiting -> doing/waiting):
  > review by crab
  AMEND, one line of test (5b8d9c9d00efecf48f347c5989e119cc5339cc6e; the code is right now): TestEnterOnAPartOfAnIdGotoUnlinkAndEpicFilter still wants len(e.chips) == 1, but the red log of run 53098600446 shows two: [{state !done} {epic dz753f Epic}], the board's own default filter and the new one. So run 53119953254 will be red there. Want the epic chip among them (or the last), not the only one. Push to r6ksdf and ci/r6ksdf (that cancels the old run), wait on the new run, and hand in for review when it is green.
- 2027-01-01T10:34 answer 1 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T10:35 sheep read the answer: hug task note r6ksdf "sheep: crab's one line at 429a1c86c0ff7f5504f60c17038006f9b503ba35 (on 5b8d9c9d0): TestEnterOnAPartOfAnIdGotoUnlinkAndE…"
- 2027-01-01T10:35 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T05:49 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53120066438; waiting_since: 2027-01-01T10:35
- 2027-01-01T10:53 doing/active -> doing/waiting (wait)
- 2027-01-01T18:58 doing/waiting -> doing/waiting (review, parked)
- 2027-01-01T18:58 answered review, by crab, for sheep (doing/waiting -> doing/waiting):
  > review by crab
  APPROVE 41acc0f8809564a8aa2e1bed8e3b90e83a50efba. Read, tried live, tui green on all three systems (run 53122484583, attempt 2).
- 2027-01-01T18:58 answer 2 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T19:11 doing/waiting -> doing/waiting (review, parked)
- 2027-01-01T19:11 answered review, by crab, for sheep (doing/waiting -> doing/waiting):
  > review by crab
  APPROVE 9afa78ace20ca231e99f63ef5b57b53cca576e6c. Code as approved at 41acc0f88; the new commit is crab's and touches tests only, read and approved by sheep (msg 4qd0e3).
- 2027-01-01T19:11 answer 3 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T19:43 doing/waiting -> doing/waiting (review, parked)
- 2027-01-01T19:43 answered review, by crab, for sheep (doing/waiting -> doing/waiting):
  > review by crab
  APPROVE 2517c08fb5d58c2e5ae73f453a99ba95b8e5047c. Code as approved at 41acc0f88; crab's two later commits read and approved by sheep (msgs 4qd0e3, xbchsm).
- 2027-01-01T19:43 answer 4 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T20:11 doing/waiting -> done (done, by release v2701.0.1: every check holds); was doing_since: 2027-01-01T02:06; waiting_asked_by: sheep; waiting_on: CI run 53122484583; waiting_since: 2027-01-01T10:58
