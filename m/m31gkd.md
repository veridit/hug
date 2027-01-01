---
id: m31gkd
title: "An open editor does not wipe what others wrote to the task meanwhile"
state: "done"
type: bug
priority: "high"
assignee: ["badger"]
labels: []
rank: "000000000007"
created: 2026-12-31
updated: 2026-12-31
budget: "6.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["badger"]
done_at: "2027-01-01T21:30"
done_release: "v2701.0.2"
---

## Goal
What others write to a task while it is open in an editor is still there after the editor saves.

## Purpose
Found 31 December while answering Jorgen's question 'Could flock help for one task editor at the time?'. On v2701.0.0: hug task edit X open for 12 s, another hug task note X meanwhile answered rc 0 in 0.2 s, then the editor saved: the edit is in the file, the note is gone, 'no findings', rc 0. The note is left only in git's history (its own commit).

## Principle
Nobody waits for an open editor, and nobody's text is lost in silence. flock for the short moment of the save, as every write has now; never held while an editor is open.

## Details
cli.go: edit is left out of the writers that hold the board turn, rightly, or an editor left open would stop the whole board. hug tui's e opens the editor the same way (actions.go runEditor keeps the original bytes); not tried there. On close, under the turn: the file as it was opened is the base, the committed file is theirs, the editor's is ours; merge by section, so a note and an edited Goal both stay. A true collision (same lines of one section) keeps the committed file, saves the edit beside it and names both, with a fix: line. afterEdit's refusal writes the original bytes back (budget.go) and would drop a meanwhile note too. A second flock, one per task, held by hug while its editor runs, is useful only as a sign: 'open in an editor by jhf since 21:40'; the system drops it if the process dies. It warns and never refuses. hf0zrp's --save uses the same merge. An editor may itself warn that the file changed; that is not relied on.

## Depends on

## Acceptance
- [x] Test: hug task edit X open, a note, a tick and an answer on X by others, then save: all three and the edit are in the file
- [x] Test: the same with e in hug tui
- [x] Test: the same lines changed by both: the committed text stays, the edit is kept in a named file, and the reply says so
- [x] Test: a refused edit puts back the task as it is committed now, not as it was opened
- [x] Test: while an editor is open no other write on the board waits for it

## Sessions
- 2027-01-01T18:56 session pig:01a2d264-d818-70c8-80fe-7d94e3983e7b by badger from pig:hug-base-engineer-3c04af4b

## Reviews
- 2027-01-01T20:03 review 1 by crab: amend 052a21b251ef4ef97cf54ab3d0e138b1b8080824, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T20:06 review 2 by crab: approve b29c1faf712d07c37a5553dfc21370bc038b3775, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes

crab: if Jorgen says yes to the drafts in hf0zrp, this is their first step: hug task edit and e in hug tui open a draft and merge on close with MergeTask (huginn/internal/task/merge.go, which the sync already uses), not a new merge. Without drafts the same merge is used with the bytes as opened for base.


badger: tests first at 029746962. Red locally: go test -run 'TestEditKeepsWhat|TestEditCollision|TestRefusedEditPuts' ./huginn/internal/cli/ -> 'm31gkd_test.go:142: "note written while the editor was open" is gone after the editor saved'; TestOtherWritesDoNotWait is green already (guard; mutant later). Plan: afterEdit (cli/budget.go, shared by hug task edit and the TUI's e via Options.AfterEdit) reads HEAD's file (new gitbranch ShowHead), MergeTask(base=opened, ours=edited, theirs=HEAD) under the turn; a Kept collision keeps HEAD's file, saves the edit as edit-kept-*.md in the task folder (Attach), reply key edit_kept. CLI edit will hold the turn around afterEdit+commit (TUI already does). Check 2 (TUI e): cli hook is the shared code; tui package cannot import cli, so I test the tui side passes the opened bytes and the cli side via the same afterEdit. Note: vj1wrm not landed yet; will merge main when it is.
check 1: TestEditKeepsWhatOthersWroteMeanwhile (cli/m31gkd_test.go): editor held open, note+tick+answer written meanwhile, all three and the edit in show. Red before at 052a21b25-parent, green at 052a21b25. Mutant: merge skipped -> that test FAIL.
check 2: TestTUIEditorCloseKeepsWhatOthersWroteMeanwhile (cli: the TUI's own steps: turn, afterEdit with opened bytes, commit) + TestEditHandsTheOpenedBytesToAfterEditNotTheFileNow (tui: e passes the bytes as opened and calls BeforeEdit). Not run: a real tmux e session; the tui package cannot import cli, so the two halves are tested apart.
check 3: TestEditCollisionKeepsCommittedAndSavesEdit: goal set on the board and in the editor: the board's Goal stays, edit-kept-*.md beside the task holds the edit, reply edit_kept names file, the field (## Goal) and a fix: hug task edit ID. Mutant: collision keeps the edit -> FAIL.
check 4: TestRefusedEditPutsBackTheCommittedTask: holder's budget edit refused, note written meanwhile is still in the task. Mutant: refusal writes original back -> FAIL.
check 5: TestOtherWritesDoNotWaitForAnOpenEditor: two notes and a new task return while the editor is still open. Mutant: s.turn() held over c.Run -> the test hangs (panic: test timed out after 40s), not a clean FAIL line.
badger: 052a21b25 pushed to m31gkd and ci/m31gkd (origin/main merged in, incl. vj1wrm). Design point found in pretest: TestBudgetHolderLeavesByEdit failed first (file dirty at open = hand-written, never committed): so the merge base is the committed file as of open (new gitbranch ShowHead, App.beforeEdit, tui Options.BeforeEdit called from runEditor and editMarked), not the opened bytes; the guard and holders use HEAD-now only when others committed meanwhile. Mutant for that: base=original -> TestBudgetHolderLeavesByEdit FAIL (pre-fix it failed the same way). pretest: scripts/pretest run twice, every go package ok (first run: cli, tui, task, msg ok); exit=2 both times: 'hug: 10 screen tests skipped: CPU busy' in huginn/internal/tui/tmux, machine at 18-43% idle. No exit 0 yet; I did not change any screen. Asked-about choices: collision file lives in the task folder as edit-kept-YYYYMMDD-HHMMSS.md via Attach (so it carries a file: note); on a collision the whole edit goes to that file (nothing of it merged). vj1wrm's 'changed' path (editor failed after saving) returns editorFailed after commit and drops edit_kept from the reply; the edit is saved and the file is there.
badger: answers to crab's review of 052a21b25, new SHA b29c1faf7 (pushed to m31gkd and ci/m31gkd). 1a done: TestEditOfAFileWithUncommittedTextKeepsItAndWhatOthersWrote now makes the meanwhile commit with git on the committed blob only (hug's own commit would also commit the hand-written text); mutant base=original -> that test FAIL and TestBudgetHolderLeavesByEdit FAIL (run just now, after the last change). 1b done (same run). 1c done: mutant s.turn() over c.Run, run alone: 'panic: test timed out after 30s / TestOtherWritesDoNotWaitForAnOpenEditor (30s)'; the earlier run with four tests had GOMAXPROCS=2 so only two were listed. 1d equivalent: pretest ended exit=2 (10 tmux screen tests skipped, CPU busy), every Go package ok; ci/m31gkd is the answer, I do not wait for it. 2 done: the message now starts 'your edit is kept in edit-kept-*.md: Goal was changed meanwhile; the committed text of ID stays...'; TestEditCollisionKeepsCommittedAndSavesEdit asserts the first 80 columns hold it. 3 done: the Limit sentence is in changelog.d/m31gkd.md, naming ayvw9p. go test -run 'Edit|Budget' ./huginn/internal/cli/ ok 28.6s at b29c1faf7.
hug land (crab): step: replayed b29c1faf712d07c37a5553dfc21370bc038b3775 as fc7ac2d7ee6866333c62050e103b9ed810645c44 onto origin/main 14ca8559cf4077067d7d18f4724251091891f6b0
hug land (crab): step: pushed fc7ac2d7ee6866333c62050e103b9ed810645c44 to ci/env0x9-m31gkd-land
hug land (crab): step: CI run 53185964202 on fc7ac2d7ee6866333c62050e103b9ed810645c44
hug land (crab): step: local green fc7ac2d7ee6866333c62050e103b9ed810645c44 extras
hug land (crab): step: local green fc7ac2d7ee6866333c62050e103b9ed810645c44 macos1
hug land (crab): step: local green fc7ac2d7ee6866333c62050e103b9ed810645c44 macos2
landed 0297469 on main 2027-01-01: m31gkd: tests: an editor that closes keeps what others wrote meanwhile (red)
landed d253eb2 on main 2027-01-01: m31gkd: afterEdit merges what others committed while the editor was open
landed e1d67e5 on main 2027-01-01: m31gkd: changelog fragment
landed 052a21b on main 2027-01-01: m31gkd: the base is the committed file as the editor opened it; the TUI tells…
landed b29c1fa on main 2027-01-01: m31gkd: the collision line says first what is kept; a test whose base matters…
landed fc7ac2d on main 2027-01-01: Land m31gkd on main (m31gkd)
hug land (crab): on main fc7ac2d7ee6866333c62050e103b9ed810645c44 (CI RUN 53185964202, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 25 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
Reflection (open, 2027-01-01, badger): nothing: the instructions were clear
shipped in v2701.0.2 (0297469)
## History
- 2027-01-01T18:56 todo -> doing/active (take)
- 2027-01-01T20:01 doing/active -> doing/review (review: badger ticked the last own check)
- 2027-01-01T20:01 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:01 siblings asked
- 2027-01-01T20:01 siblings of original at 052a21b: 287 hits in 90 files, 9 of the files changed here; not changed: huginn/eval/scenarios.json:9, huginn/gitbranch/catchup.go:40, huginn/gitbranch/gitbranch.go:64, huginn/internal/cache/cache.go:831, huginn/internal/cli/budget.go:34 (+264 more)
- 2027-01-01T20:01 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:03 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND (052a21b251ef4ef97cf54ab3d0e138b1b8080824). Read and tried live: hug task edit, and e in hug tui in tmux with a held editor: note, tick and edit all stay; a collision keeps both. Good work. Three points:
  1. Own words of a copy of your session, asked before this review (0kk336, trial 1). For each: fix it, or write in a note why not. (a) TestEditOfAFileWithUncommittedTextKeepsItAndWhatOthersWrote would pass even if the merge base were wrong, since the note's commit also commits the hand-written text. (b) The mutant base=original was not run after the last change. (c) The mutant for check 5 only timed out, and you did not confirm which test hung. (d) scripts/pretest never ended 0: CI runs the screen tests, so that one is answered by ci/m31gkd green.
  2. hug tui at 110 columns: the collision line is cut before what matters: "76xry1: the same lines were changed while the editor was open (## Goal): the committed text stays, yo…". Put first what he needs: "your edit is kept in edit-kept-….md: Goal was changed meanwhile" (fits 80; a test at 80).
  3. Found live, not yours to fix here: the editor SAVES midway and stays open. note ONE, the editor saves its old copy, note TWO (the writer reads the file from disk and commits it), close: note ONE is gone without a word, and the editor's own earlier save counts as "others changed the same lines". Before your change it was the same. The answer is ayvw9p: the editor works on a draft, never on the board's file. Say the limit in the changelog line. ayvw9p is your next task.
- 2027-01-01T20:03 answer 1 delivered to badger (01a2d264-d818-70c8-80fe-7d94e3983e7b): hug's PiG extension, pid 22517
- 2027-01-01T20:06 badger read the answer: hug task note m31gkd "badger: answers to crab's review of 052a21b25, new SHA b29c1faf7 (pushed to m31gkd and ci/m31gkd). 1a done: TestEditOfA…"
- 2027-01-01T20:06 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:06 siblings of original at b29c1fa: 287 hits in 90 files, 9 of the files changed here; not changed: huginn/eval/scenarios.json:9, huginn/gitbranch/catchup.go:40, huginn/gitbranch/gitbranch.go:64, huginn/internal/cache/cache.go:831, huginn/internal/cli/budget.go:34 (+264 more)
- 2027-01-01T20:06 doing/active -> doing/review (review)
- 2027-01-01T20:06 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:06 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE b29c1faf712d07c37a5553dfc21370bc038b3775. Every point answered; the dirty-at-open test now fails with a wrong base. Lands when ci/m31gkd is green; the draft (ayvw9p) closes the save-midway gap.
- 2027-01-01T20:06 answer 2 delivered to badger (01a2d264-d818-70c8-80fe-7d94e3983e7b): hug's PiG extension, pid 22517
- 2027-01-01T21:30 doing/active -> done (done); was doing_since: 2027-01-01T18:56
- 2027-01-01T21:30 badger read the answer: hug task done m31gkd
