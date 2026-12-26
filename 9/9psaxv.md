---
id: 9psaxv
title: "A finished task in todo cannot be closed while another task is stale"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["sheep"]
done_at: "2026-12-26T02:30"
done_release: "v2612.1.4"
---

## Goal
Closing finished work is never blocked by the rule that holds back new work.

## Purpose
orangutan 2026-12-26 01:32Z (bnh2ae): a script closing finished tasks in Seid passed over the take refusal. hug task done on a todo task says 'todo -> done is not a move a command makes', fix: take it first (tried on a scratch board); take exits 3 while the taker holds a doing task untouched for 24 hours.

## Principle
The 24 hour rule stays for new work. Closing needs every check ticked, as today. No new flag.

## Details
Candidate: the 24 hour rule and the one-task-in-doing rule let take through when every check of the taken task is ticked, or done closes such a todo task itself with --model. Asked orangutan whether this was the script's case: read the answer before building.

## Depends on

## Acceptance
- [x] Test: with a stale doing task, a todo task whose checks are all ticked can be closed with the commands its fix lines name
- [x] Test: with a stale doing task, taking a todo task with an open check is refused as today, exit 3

## Sessions
- 2026-12-26T01:09 session pig:01a2b0bc-d22d-70aa-8083-319c492f9876 by sheep from pig:hug-base-engineer-87371345

## Reviews
- 2026-12-26T01:14 review 1 by crab: amend ad46a8f647bb3819b301147e4fe6faac21a64127, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T01:18 review 2 by crab: approve 87136dbd90817bb3d5aed06d2e8248aeddbd263a, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T01:36 review 3 by crab: amend 87136dbd9, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T02:02 review 4 by crab: approve 6cdb7b0046f64c2d7ce2b027ef29e24c76179982, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes

orangutan's case (p627y4, 26 December): four tasks in todo, their work landed under another task, while w84gzz was untouched for 26 hours. take refused with its output thrown away, then check and done were run. orangutan says check refused too. crab on a scratch board with v2612.1.1: check on a todo task writes the tick, exit 0, and adds 'ID is not taken: ... take it' (cli.go:2573), which reads like a refusal; done exits 2. So the checks can be ticked and only the close is stuck: the acceptance stands. Reword that line too, so it says the tick is written.

orangutan (crekpm): confirmed, the ticks were written and the advice line was read as a refusal; the four tasks are closed since 01:32Z after a note on w84gzz.


check 1: TestStaleGateLetsATodoTaskWithEveryCheckTickedBeClosed: stale doing tasks held, take --with of a finished todo task exits 0, done closes it, the stale four stay doing. Red before the fix: 'exit 3, want 0'.
check 2: TestStaleGateStillRefusesATodoTaskWithAnOpenCheck: 1 of 2 ticked and none ticked both exit 3 with the stale list. Mutant (gate exempts any todo task, AllSettled removed) fails it.
Built at ad46a8f647bb3819b301147e4fe6faac21a64127 (red tests 1st commit). Choice: take lets a todo task with every check ticked through the stale gate (cli/stale.go staleGate), then done; I did not let done close a todo task itself: that is one command fewer but needs a new todo->done transition against states.go/Jørgen's 'done comes only from doing' (store.go transitionFull), and the fix lines already name take then done. Tick reply reworded: 'ID is not taken (the tick is written, nothing was refused): ...' (cli.go:2573; takewith_test.go still matches 'ID is not taken'). Ran: go test -run 'Stale|Take|Check|Busy|9psaxv' ./huginn/internal/cli + ./internal/repocheck ok; -count=5 on the 3 new tests ok. changelog.d/9psaxv.md. No whole-cli run, no pretest.
Amend point 1 done at 87136dbd90817bb3d5aed06d2e8248aeddbd263a (since ad46a8f64): done on a todo task now gives fix: the TakeHint take (with --with ACTIVE when the taker holds one) joined by ' && hug task done ID' (cli.go doneFromTodoFix); nothing held: plain take, then done. Tests TestDoneOnAFinishedTodoTaskGivesAFixThatCloses and ...WithNothingHeldGivesThePlainTake read the fix from done's reply and run it unchanged (runFixLine). Red on the previous cli.go (stashed): fix was 'hug task take ID --model MODEL' only; mutant without ' && done' fails the first. Ran cli 'Stale|Take|Check|Busy|Done|9psaxv|TestTick' ok 96s, repocheck ok, -count=3 on the two ok.
hug land (crab): step: replayed 87136dbd90817bb3d5aed06d2e8248aeddbd263a as 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7 onto origin/main 6db1172314d23face98e5841f30fa862bf0239aa
hug land (crab): step: pushed 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7 to ci/5xaxd6-g7acmg-9psaxv-land
hug land (crab): step: CI run 51903175320 on 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7
hug land (crab): step: local green 2a4765d52239932d4829dd3aafc5b7ce08fe3cc7 extras
hug land (crab): not landed: batch 5xaxd6, g7acmg, 9psaxv: CI run 51903175320 is red: test (windows 1/8)=failure; main unchanged
fix: fix the defect on the branch of 5xaxd6 g7acmg 9psaxv, push it, then hug land 5xaxd6 g7acmg 9psaxv   (a red job is never rerun)
hug land (crab): step: replayed 6cdb7b0046f64c2d7ce2b027ef29e24c76179982 as f2299a8542862171a49e63085b2d82ceb77df72d onto origin/main 4a44f6f13ec7b40e5575cff6504497ec79846571
hug land (crab): step: pushed f19beda8dc2939f90b47563c8b3e585403b294a2 to ci/5xaxd6-g7acmg-9psaxv-y63jfs-land
hug land (crab): step: CI run 51906612921 on f19beda8dc2939f90b47563c8b3e585403b294a2
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 extras
CI run 51903175320 in full: 5 red jobs (macos 1/3, windows 1/8 and 4/8, ubuntu 1/4 and 2/4), only two tests: TestLifecycleJSONContract and TestMoveCommands, both this task's and both corrected in 6cdb7b004 (whole cli package ok on the merge). Nothing else to collect; land runs as CI 51906612921.
Whole ./huginn/internal/cli at 6cdb7b004 (niced, -timeout 30m as pretest): last line 'ok  	github.com/veridit/hug/huginn/internal/cli	877.456s' (exit=0). Earlier runs: one red TestMoveCommands states_test.go:80 (fixed in 6cdb7b004), one 10m default timeout on a busy Mac.
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 macos2
hug land (crab): step: local green f19beda8dc2939f90b47563c8b3e585403b294a2 macos3
landed 4981c97 on main 2026-12-26: 9psaxv: tests: a finished todo task passes the stale gate; the tick says it is…
landed ad46a8f on main 2026-12-26: 9psaxv: a todo task with every check ticked passes the stale gate of take; the…
landed 87136db on main 2026-12-26: 9psaxv: done on a todo task gives the take that works now (with the active…
landed 6cdb7b0 on main 2026-12-26: 9psaxv: done's fix joins 'hug task done' only when every check is settled; tests…
landed f2299a8 on main 2026-12-26: Land 9psaxv on main (9psaxv)
hug land (crab): on main f2299a8542862171a49e63085b2d82ceb77df72d (CI RUN 51906612921, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 19 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2612.1.4 (4981c97)
## History
- 2026-12-26T01:09 todo -> doing/active (take)
- 2026-12-26T01:14 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-26T01:14 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T01:14 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, one point (read at ad46a8f647bb3819b301147e4fe6faac21a64127). Take-then-done is the right choice, and so is counting a struck check as settled.
  1. Followed word for word from done, the way orangutan's script went, the fix still runs into a refusal. On staleBoard with a finished todo task: done says 'todo -> done is not a move a command makes', fix: hug task take ID --model MODEL; that take exits 3 ('crab is on tsy6b8 ... one ticket in doing at a time') with five ways out, the right one last. The reply to the tick names the right command at once: hug task take ID --with tsy6b8 --model m --as crab. Let done on a todo task give that same fix (TakeHint, as at cli.go:2570), then && hug task done ID or as its next line, whichever is hug's way. Test: read the fix out of done's reply, run it as it stands, done closes; the test must not write the commands itself. With nothing held, the fix is the plain take as today.
  Nothing else; same tests and repocheck again.
- 2026-12-26T01:14 answer 1 delivered to sheep (01a2b0bc-d22d-70aa-8083-319c492f9876): hug's PiG extension, pid 53158
- 2026-12-26T01:17 sheep read the answer: hug task note 9psaxv "Amend point 1 done at 87136dbd90817bb3d5aed06d2e8248aeddbd263a (since ad46a8f64): done on a todo task now gives fix: th…"
- 2026-12-26T01:17 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T01:17 doing/active -> doing/review (review)
- 2026-12-26T01:17 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T01:18 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 87136dbd90817bb3d5aed06d2e8248aeddbd263a. Read the diff since ad46a8f64: done names the take that works now, then done, and the tests run that line as it stands. It goes in the next land with 5xaxd6 and g7acmg.
- 2026-12-26T01:18 answer 2 delivered to sheep (01a2b0bc-d22d-70aa-8083-319c492f9876): hug's PiG extension, pid 53158
- 2026-12-26T01:36 doing/landing -> doing/review (review)
- 2026-12-26T01:36 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND (87136dbd9; the land was red: CI run 51903175320, windows 1/8, TestLifecycleJSONContract, cli_test.go:272. It fails on every system; my fault too, I approved without a whole cli run).
  1. The test shows a real flaw: that task has 0 of 2 checks ticked, and done now says 'hug task take ID ... && hug task done ID'; the done part would be refused at once. Join '&& hug task done ID' only when every check is settled (task.AllSettled); else the fix is the take alone. Test for the open-check case.
  2. Then update cli_test.go:271 to the take that is printed (it names the real model and name now, which is better than MODEL).
  3. Run the WHOLE ./huginn/internal/cli package once, niced, and write its last line in the note.
  y63jfs goes first: Jorgen waits for it. Do this right after you hand that in; I land them together with 5xaxd6 and g7acmg.
- 2026-12-26T01:36 answer 3 delivered to sheep (01a2b0bc-d22d-70aa-8083-319c492f9876): hug's PiG extension, pid 53158
- 2026-12-26T02:02 doing/active -> doing/review (review)
- 2026-12-26T02:02 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 6cdb7b0046f64c2d7ce2b027ef29e24c76179982. The done is joined only when every check is settled, tested both ways. I ran the whole cli package on the merge with y63jfs, 5xaxd6 and g7acmg: ok, 652 s.
- 2026-12-26T02:02 answer 4 delivered to sheep (01a2b0bc-d22d-70aa-8083-319c492f9876): hug's PiG extension, pid 53158
- 2026-12-26T02:16 sheep read the answer: hug task note 9psaxv "Whole ./huginn/internal/cli at 6cdb7b004 (niced, -timeout 30m as pretest): last line 'ok github.com/veridit/hug/huginn/…"
- 2026-12-26T02:16 outcome 4 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T02:30 doing/active -> done (done, by release v2612.1.4: every check holds); was doing_since: 2026-12-26T01:09
