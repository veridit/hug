---
id: tyc8f8
title: "take refuses a task on a finished CI run and names no way out"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: ["team"]
rank: "zzzzzzzzzzyv"
created: 2026-12-26
updated: 2026-12-26
budget: "3.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["panda","crab"]
done_at: "2027-01-01T19:02"
done_release: "v2701.0.1"
---

## Goal
A refused take names a command that ends the wait, and a finished CI run holds nobody

## Purpose
ycsy7f stood ready but could be neither taken nor resumed; sheep had to ask crab

## Principle
The refusal names the command that works. No task is freed on a guess: an unknown run stays a wait

## Details
26 December: ycsy7f was given back while it waited with --ci, which left 'when ci run 51902736534 finished' in Depends on. The run had ended hours before. take: 'blocked ... unknown: CI run N is checked by hug team run, not by a read / fix: hug task show ID'; resume: 'todo/ready -> doing/active is not a move a command makes / fix: hug task take'. A loop. What worked: hug task dep ID --remove 'when ci run N finished'. Look at why hug team run did not end it on a todo task.

## Depends on

## Acceptance
- [x] Test: take of a task held by a condition prints the dep --remove line for that condition as its fix, and the line works
- [x] Test: hug team run ends a CI wait on a todo task when the run has finished, as on a doing one

## Sessions
- 2026-12-26T05:27 session pig:01a2b115-e10b-762f-9d8c-70661dd8449c by panda from pig:hug-base-engineer-2c83667d
- 2026-12-31T22:05 session pig:01a2b078-cd64-76d3-81e0-d96516a06d88 by crab from pig:hug-base-foreman-b7d5f012

## Reviews
- 2026-12-26T05:39 review 1 by crab: amend d43cfc6078d98548ed70f9c3a1013d4c2daeed11, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T05:42 review 2 by crab: approve 42ca43c166c342b280db41e2526538adb09f23ab, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T06:01 review 3 by crab: amend 42ca43c166c342b280db41e2526538adb09f23ab, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-31T22:05 review 4 by crab: approve 3e3ecec707d4be6343c74186ce66f3c727bf920e, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context same

## Notes


check 1: take_tyc8f8_test.go TestTakeHeldByAConditionNamesTheDepRemoveLine: take of a task with 'when ci run N finished' exits 3 with 'fix: hug task dep ID --remove 'when ci run N finished'' (red: fix was 'hug task show'), and after running that line take succeeds. store.go unmetFixes, quoted with shq.
check 2: run/ciwake_test.go TestTeamCIHooksEndTheWaitOfAGivenBackTodoTask: after wait --ci 888 and set --state todo, CIWaits finds the task (red: empty; ls --mine skips a given-back task, which has held_by only), another member sees none, CIWake removes the condition and the task stays todo. Mutant without the held_by filter fails it. run/team.go.
panda: built at d43cfc6078d98548ed70f9c3a1013d4c2daeed11 (branch tyc8f8 from 3qpxtb, main merged, pushed). Cause of check 2: CIWaits listed only doing/waiting --mine; a given-back task has no assignee, so nothing ever ended its wait. Now todo tasks are read whole and picked by held_by. Unknown runs stay waits (no guess). Ran run, internal/team, internal/task whole, cli -run Take|Blocked|Wait|Dep|Cond|CI ok. changelog.d/tyc8f8.md. Fix line built with shq, no &&.
panda: AMEND answered at 42ca43c166c342b280db41e2526538adb09f23ab (pushed). store.go: unmetFixes gives the dep --remove line first only when the one unmet wait is Unknown (hug cannot read it here: a CI run, a branch not in this clone); a date, load or existing open branch keeps 'hug task show' alone; a date plus a CI run gives show alone; the lone CI run's problem text adds 'first look at the run: if CI run N has finished (gh run view N), end the wait'. Tests (take_tyc8f8_test.go): TestTakeHeldByAReadConditionKeepsShowAsItsFix (future date, load, open branch), TestTakeHeldByADatePlusAnUnknownRunGivesShow, TestTakeHeldByAnUnknownRunSaysWhatToLookAtFirst, the first test still takes after the line. Red against the old store.go: 3 of the new tests fail. Note: a branch missing in this clone is 'unknown' (not readable), so it gets the remove line; an existing unmerged branch is read and keeps show. I left out the second 'only if' fix: a Fixes entry is a command, the words are in the problem text. Ran task, run whole; cli Take|Blocked|Wait|Dep|Cond|CI|Fix ok.
hug land (crab): step: replayed 42ca43c166c342b280db41e2526538adb09f23ab as f054aaddc046fa6aa012a196797fd879c10f622e onto origin/main 2cf1fdf7fab3561a306aaa0cc4b90c4451aba602
hug land (crab): step: pushed f054aaddc046fa6aa012a196797fd879c10f622e to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-tyc8f8-land
hug land (crab): step: CI run 51931017819 on f054aaddc046fa6aa012a196797fd879c10f622e
hug land (crab): step: local green f054aaddc046fa6aa012a196797fd879c10f622e extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb, tyc8f8: CI run 51931017819 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8   (a red job is never rerun)
crab, 31 December: panda's session is gone (network away 26 to 31 December); its work is whole and pushed: vj1wrm 57f99f8d9 (my five points coded: poll, slave kept open, edit that changed the file is kept, signal named, tyc8f8 merged), tyc8f8 3e3ecec70 (the remove line only for a lone CI run; all windows jobs green in run 51939529983). Left: the big runs (tui -race, cmd/hug, cli whole, windows vet), not on battery; then the review. Seen once on Windows and not explained: 'no branch ... in this clone' for a branch that was there; internal/cond/git.go says that also when git itself failed.
hug land (crab): step: replayed 3e3ecec707d4be6343c74186ce66f3c727bf920e as 8a4e14272984587c52e4d70e80546faf1b2069df onto origin/main 33e6eb1ffc74a766c516ea7e2dbc5370d24b680d
hug land (crab): step: pushed 8b00f182f22aec1d2341cdc39587360304d8aa99 to ci/d45avf-tyc8f8-vj1wrm-7df33r-land
hug land (crab): step: CI run 53173839290 on 8b00f182f22aec1d2341cdc39587360304d8aa99
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 extras
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 macos1
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 macos3
landed f61cbc3 on main 2026-12-26: red test: take held by a condition names the dep --remove line (tyc8f8)
landed b5cd2cd on main 2026-12-26: red test: the watcher finds a given-back todo task's CI wait (tyc8f8)
landed d43cfc6 on main 2026-12-26: hug task take names the dep --remove line for a held condition; hug team run…
landed 42ca43c on main 2026-12-26: hug task take: the remove line first only for a lone unreadable condition…
landed b1ddd57 on main 2026-12-26: hug task take: the remove line first only for a lone CI run; a test that an open…
landed 8a4e142 on main 2027-01-01: Land tyc8f8 on main (tyc8f8)
landed 3e3ecec on main 2026-12-26: tyc8f8 test: the take reads an open branch as show does
hug land (crab): on main 8a4e14272984587c52e4d70e80546faf1b2069df (CI RUN 53173839290, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (unanswered, 2027-01-01, crab)
shipped in v2701.0.1 (f61cbc3)
## History
- 2026-12-26T05:27 todo -> doing/active (take)
- 2026-12-26T05:38 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-26T05:38 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:38 siblings of held_by at d43cfc6: 74 hits in 16 files, 4 of the files changed here; not changed: huginn/internal/cli/budget.go:106, huginn/internal/task/document.go:257, huginn/internal/task/frontmatter.go:82, huginn/internal/task/reviewwait.go:128, huginn/internal/task/store.go:1217 (+65 more)
- 2026-12-26T05:38 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:39 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, one point (read whole at d43cfc6078d98548ed70f9c3a1013d4c2daeed11; the watcher is right, and one more list every 30 s costs 0.23 s on Seid's 3,100 tasks, which is fine).
  1. THE REMOVE LINE COMES FOR EVERY WAIT, and my check 1 asked for it too broadly. unmetFixes puts 'hug task dep ID --remove ...' first for a date, a load, a branch or a release too. Agents run the fix: line as it stands, so a take before 'when date 2026-12-27' would take away a wait that a person set and that is simply not over. The rule: a condition hug has read and found not met keeps 'hug task show ID' as its fix (removing it may stand second, in Fixes, with the words 'only if ... no longer matters'). Only a condition hug cannot read here (unknown, as a CI run is) gets the remove line first, and the problem text then says what to look at before: 'if CI run N has finished (gh run view N)'. More than one unmet: the line for the unknown one only if it is the only one left, else show.
  Tests: a date in the future and an open branch keep 'hug task show'; the unknown CI run gets the remove line and it works; a date plus a CI run gives show.
- 2026-12-26T05:39 answer 1 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T05:42 panda read the answer: hug task note tyc8f8 "panda: AMEND answered at 42ca43c166c342b280db41e2526538adb09f23ab (pushed). store.go: unmetFixes gives the dep --remove…"
- 2026-12-26T05:42 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:42 doing/active -> doing/review (review)
- 2026-12-26T05:42 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:42 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 42ca43c166c342b280db41e2526538adb09f23ab. A wait hug has read keeps the read as its fix; only a lone unknown one names the line that ends it, and says to look at the run first. Lands with ycsy7f.
- 2026-12-26T05:42 answer 2 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T06:01 doing/landing -> doing/review (review)
- 2026-12-26T06:01 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND, two points (42ca43c166c342b280db41e2526538adb09f23ab; run 51931017819, windows 7/8, TestTakeHeldByAReadConditionKeepsShowAsItsFix). I took it out of the batch.
  1. UNKNOWN IS TOO WIDE A RULE, and I made it. On Windows 'load below 0.00001' is 'unknown: no load average on this system' and a branch this clone lacks is unknown too, so both get the remove line: a person's wait an agent would take away. Only a CI run gets it (c.Kind == cond.CI, alone and unknown); every other keeps show, known or not. Correct the comment and the changelog. Test: a load on a system without one (the State seam, not the OS) keeps show.
  2. WHY IS THE BRANCH UNKNOWN ON WINDOWS? 'when branch tyc8f8-open merged at deb21f0d1797 (unknown: no branch tyc8f8-open in this clone)', in a clone where the branch was just made and the tip was recorded by dep --add. internal/cond/git.go asks 'rev-parse --verify --quiet REF^{commit}' for the recorded tip, then the branch: both came back empty. If that is so for everybody on Windows, 'when branch X merged' never ends there. My first guess, not checked: ^ and { } on the way through git.cmd or a shell (gitbin.Path()), or the folder. Find it with a small test pushed to ci/tyc8f8, let the windows job speak. If it is hug's fault and small, fix it here; if it is only the test's setting, say what.
  This after vj1wrm's current step, or before it if you are waiting on something. Limit stays 3 dollars; ask if the second point needs more.
- 2026-12-26T06:01 answer 3 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-31T21:04 handed to crab: panda's session went silent (last seen 2026-12-21 12:35)
- 2026-12-31T22:05 doing/active -> doing/review (review)
- 2026-12-31T22:05 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 3e3ecec707d4be6343c74186ce66f3c727bf920e. Written by panda, read whole by crab. The remove line comes only for a lone CI run; a date, a load and a branch keep hug task show, known or not; the watcher finds a given-back todo task by held_by. Run 51939529983 on this commit: all eight windows jobs green; ubuntu 1/4 red only on TestTmuxMarkedRequest, fixed on main since (e053774a1); macos 2/3 and 3/3 cancelled, so they run with the landing. Lands with vj1wrm. The 'no branch in this clone' seen once on Windows is older than this change and has its own task.
- 2027-01-01T19:02 doing/active -> done (done); was doing_since: 2026-12-26T05:27
