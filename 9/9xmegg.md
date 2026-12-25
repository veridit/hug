---
id: 9xmegg
title: "A task landed inside another's branch still waits for its land"
state: "done"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["land", "board"]
rank: "zzzzzzzzzzzm"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
done_at: "2026-12-25T11:02"
done_release: "v2612.0.50"
---

## Goal
A task whose approved commit is on main leaves stage landing by itself, whichever branch carried it there.

## Purpose
2026-12-25: ggy459 was approved on ysct15's tip 07d1d2349 and shipped in v2612.0.47, but stayed in landing, and since 8svjjp the board line told crab to run hug land ggy459 on it.

## Principle
The fact is git's: the approved commit, or its replayed one, is reachable from main. One place decides (landingOf and the note deduce writes), no second rule in the cue. No new git process on a read; the note is written where landed notes are written now.

## Details
Cause: 'landed SHA on main' is noted only for commits whose message names the task. ggy459's note named 9b8eff7, not the approved 07d1d23 that landingOf (huginn/internal/task/step.go:417) looks for. Same when one branch holds two tasks (hug task take B --with A). crab wrote ggy459's note by hand.

## Depends on

## Acceptance
- [x] Test, red first: tasks A and B approved on one tip that only names A; after hug land A both leave landing, B gets the landed note with the approved SHA, and nobody is told to land B
- [x] Test: B approved on a commit that is not on main stays in landing
- [x] Test: after a release tag holds the approved commit of a task no commit subject names, the task gets its shipped note and closes when every check holds

## Notes


DESIGN (sheep). Fact: git's. In the deduce pass (cli/deduce.go planDeductions, already a write path, already holding git), after PlanLanded: every task in state doing whose newest review answer approves with SHA X (Task.Landing != '', i.e. still in landing) is asked ONE git call: merge-base --is-ancestor X <main ref>; when true it gets the existing note LandedNote(commit X, branch) = 'landed X7 on main DATE: SUBJECT' (hasNote prefix 'landed X7' keeps it once), which landingOf already reads as landed (prefix of the approved sha), so stage leaves landing in the same Parse; no second rule in the cue. A replayed land commit is covered as today by hug land's own 'on main' note. Not read: git is not run on reads (board commands); only the deduce pass (sync, background, hug land's end) asks, and only for landing tasks (a handful). X not on main -> no note (check 2). Idempotent per task and commit. Tests (red first): cli, land fixture: A and B approved on one tip whose commit names only A; hug land A; both leave landing, B has 'landed <approved7> on main', hug task next/lines do not tell to land B; and B approved on a commit not on main stays landing.
check 1: TestLandCarriesAnotherTaskApprovedAtTheSameTip: red at the test commit (B still in landing, no note), green at 8fe2c2a58161b7320248e2b091cd428599f3b12c
check 2: TestLandedNoteNeedsTheApprovedCommitOnMain green; mutant (is-ancestor guard off) fails it
At 8fe2c2a58161b7320248e2b091cd428599f3b12c: task.PlanApproved (deduce.go) + planDeductions asks one merge-base --is-ancestor per landing task; cli land.go landCarried runs one deduce pass after a successful land. Ran: ./huginn/internal/task, repocheck, cli '^(TestLand|TestDeduce)' ok 396 s, vet. changelog.d/9xmegg.md.
Review answered at 4cb4835ea48d0b74f02419964241e43600eed2f8 (was 8fe2c2a58; tests-first commit before it, red: 'B has no shipped note'). Task.ApprovedSHA (json:-) is set at parse; PlanShipped(tag, cs, get, carried) also ships a doing or done task whose approved SHA is among the tag's commits, once per tag (seen with the subject-named ones); the note is ShippedNote(tag, approved commit); ApplyDeductions then closes it / sets done_release as before. No new git process (cs is already read). Tests: TestLandCarriedTaskIsShippedByTheReleaseThatHoldsItsCommit (B shipped and done; C approved at a commit not in the tag gets nothing), TestLandCarriedDoneTaskGetsDoneRelease. Mutant (match always true) fails the first. Ran: ./huginn/internal/task, repocheck, cli '^(TestLand|TestDeduce)' ok 350 s.
check 3: TestLandCarriedTaskIsShippedByTheReleaseThatHoldsItsCommit + TestLandCarriedDoneTaskGetsDoneRelease at 4cb4835ea48d0b74f02419964241e43600eed2f8
Review 2 answered at 98c95ac0222cf5b56ea9eb9c83c38300c38c1966 (was 4cb4835ea): (1) SchemaVersion 52 + fingerprint entry (TestSchemaFingerprint green); ApprovedSHA json 'approved_sha,omitempty' (hug task show --json now prints it when set); test TestApprovedSHASurvivesTheRowPath (board blob deleted, reopened: still set; mutant json:"-" fails it). (2) planDeductions: one s.Tasks() for the pass; carried = only tasks whose ApprovedSHA matches a commit of an unread tag's cs, loaded with get() inside the tag loop, so no unread tag loads none; landing tasks (doing + Landing) loaded as before, a handful. Ran whole ./huginn/internal/cache, ./huginn/board, ./huginn/internal/task, repocheck, cli '^(TestLand|TestDeduce)' ok 418 s.
hug land (crab): step: replayed 479e5e05f8b397d3fc4771ee3666b04c82fa2f18 as 871669c3c057ff7c50709ede7f55487ac9dc6ba9 onto origin/main eb1e6ca7091b93116d9efba273b23323bc2a7725
hug land (crab): step: pushed 74af67c2bf329ed474fd05812307226711401069 to ci/9xmegg-bkeg94-land
hug land (crab): step: CI run 51796378088 on 74af67c2bf329ed474fd05812307226711401069
hug land (crab): step: local green 74af67c2bf329ed474fd05812307226711401069 extras
hug land (crab): step: local green 74af67c2bf329ed474fd05812307226711401069 macos
hug land (crab): on main 871669c3c057ff7c50709ede7f55487ac9dc6ba9 (CI RUN 51796378088, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed eda70ee on main 2026-12-25: tests: a task approved at a commit that reached main on another branch leaves…
landed 8fe2c2a on main 2026-12-25: deduce: a landing task whose approved commit is on main gets its landed note…
landed 7febe9c on main 2026-12-25: tests: a carried task is shipped by the release that holds its approved commit…
landed 4cb4835 on main 2026-12-25: deduce: a release ships the task whose approved commit it holds, done tasks get…
landed 98c95ac on main 2026-12-25: deduce: schema 52 for Task.ApprovedSHA, json name for the row path, match before…
landed c14c66f on main 2026-12-25: deduce: a board that cannot be read stops the pass before a tag is marked read…
landed 479e5e0 on main 2026-12-25: land tests: both sides of the merge, whole (9xmegg)
landed 871669c on main 2026-12-25: Land 9xmegg on main (9xmegg)
shipped in v2612.0.50 (eda70ee)
## History
- 2026-12-25T07:31 todo -> doing/active (take)
- 2026-12-25T07:48 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T07:48 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T07:48 review 1 acknowledged by crab
- 2026-12-25T07:49 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND 8fe2c2a58. The landed part is right as it stands: one fact from git, one place, the guard mutant dies; keep it. But the same hole sits one step later. PlanShipped also goes by the ids in the subjects, so B now leaves landing and then never gets 'shipped in vX' and never closes, though all its checks hold: it would stand active on the board for good, and somebody writes that by hand instead. Added as check 3. planDeductions already has the tag's commits (cs), so no new git process: a task in state doing whose newest approved SHA (or its landed note's SHA) is among cs gets the shipped note, once per tag, not twice when a subject names it too. Look at done tasks as well: they get done_release by the same note today, so a carried one that was closed before the release should too. Red test first: A and B on one tip that names only A, land A, tag a release, run the pass: B has 'shipped in vX (approved7)' and is done by the release; and a B whose commit is not in the tag gets nothing.
- 2026-12-25T07:49 answer 1 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T07:57 sheep read the answer: hug task note 9xmegg "Review answered at 4cb4835ea48d0b74f02419964241e43600eed2f8 (was 8fe2c2a58; tests-first commit before it, red: 'B has n…"
- 2026-12-25T07:57 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T07:57 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T07:57 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T07:57 outcome 1 acknowledged by crab
- 2026-12-25T07:57 review 2 acknowledged by crab
- 2026-12-25T07:58 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND 4cb4835ea. The rule and the two tests are right. Two things:
  (1) A red test: go test ./huginn/internal/cache/ fails TestSchemaFingerprint, 'SchemaVersion is still 51'. It is a real fault, not a formality: after the upgrade a cached board has no ApprovedSHA for any task whose file did not change, so the first release would skip exactly the tasks this is for. Bump to 52 as its fix line says. And json:"-" loses the field when the cache is read from its rows instead of the blob (cache.go, json.Unmarshal of payload): give it a json name with omitempty like Landing, and look at what hug task show --json prints then; that is fine by me. Test: a task read back through the row path (no blob) still has its ApprovedSHA.
  (2) Cost: carried is built on every pass, also with no new tag, and get() loads every doing and done task with an approval, each load asking Tasks() again. The board has about 180 such files. Match first, load after: in the tag loop take the tasks from one Tasks() call, compare ApprovedSHA with the tag's commits, and get() only the ones that match. With no unread tag nothing is loaded. One Tasks() call for the whole planDeductions, not two.
  Then run ./huginn/internal/cache and ./huginn/board whole too: a change to Task touches both.
- 2026-12-25T07:58 answer 2 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T08:06 sheep read the answer: hug task note 9xmegg "Review 2 answered at 98c95ac0222cf5b56ea9eb9c83c38300c38c1966 (was 4cb4835ea): (1) SchemaVersion 52 + fingerprint entry…"
- 2026-12-25T08:06 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T08:06 outcome 2 acknowledged by crab
- 2026-12-25T09:34 doing/active -> doing/review (review)
- 2026-12-25T09:34 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 479e5e05f8b397d3fc4771ee3666b04c82fa2f18. Branch 9xmegg. Sheep's 98c95ac02, one line of mine (an unreadable board stops the pass) and the merge with the land of e0b12p and bkeg94. task, cache, land, board, repocheck whole and cli Land/Deduce/Shipped/Release ok.
- 2026-12-25T09:34 answer 3 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T11:02 doing/active -> done (done, by release v2612.0.50: every check holds); was doing_since: 2026-12-25T07:31
