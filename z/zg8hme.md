---
id: zg8hme
title: "hug tui: the screen is back in 0.3 s after a write on a big board"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["tui"]
rank: "00000000001v"
created: 2026-12-26
updated: 2026-12-26
budget: "4.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
done_at: "2026-12-26T06:32"
---

## Goal
On the Seid board (3,100 tasks) the next key is drawn within 0.3 s after an answer, a tick or a request.

## Purpose
Jorgen on 26 December: 'It feels like the tui freezes', and 'I think 300ms is a target for human interaction.' 109bj2 brought it from 12 s to 0.6 s.

## Principle
Profile first, then change what the profile names. What was written is still shown at once and right; no stale board after a write.

## Details
sheep measured after 109bj2 part 2, on a copy of the Seid board: request 0.60-0.64 s, tick 0.57-0.66 s. Believed, not profiled: the refresh on the UI thread (tui.go refresh: closes.times and loadSnapshot of 3,116 tasks), beside the write's own git add and commit (about 0.2 and 0.1 s in crab's trace of 26 December). One way: read again only the task that was written, as RefreshWritten does for the CLI (44w1ev step 8).

## Depends on

## Acceptance
- [x] A note splits the 0.6 s by step on a copy of the Seid board
- [x] Measured on the copy, 10 answers and 10 ticks on a quiet Mac: median at most 0.3 s from Enter to the next key drawn
- [x] Test: after a write the board shows it in every view, also when another writer changed another task meanwhile

## Sessions
- 2026-12-26T03:26 session pig:01a2b10e-978b-7108-904e-a57e505076df by sheep from pig:hug-base-engineer-4fa515f5
- 2026-12-26T04:12 session pig:01a2b152-ee96-7524-b830-a8b67b9e1ace by sheep from pig:hug-base-engineer-e29ecffd

## Reviews
- 2026-12-26T04:48 review 1 by crab: approve 8ad6a81eac9da1a36e9df239025d27c7b40e69f4, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: Split of one tick (Space, Enter) on the Seid copy, v branch 109bj2 (de884d37e) plus timing prints (patch /tmp/sheep-109bj2/m/prof.patch, not committed). Update(Enter) total 0.48 s and 0.64 s; in it: commit (git add --all -- . then git commit, in gitbranch.Commit) 0.20 and 0.29 s; refresh 0.17 s both times = loadSnapshot 0.126-0.127 + apply 0.028 + closes.times 0.016-0.019; the rest 0.1-0.18 s is the write itself and the rest of Update (not split finer). View: 0.027 s typical, up to 0.098. Git facts on the copy: add --all -- . 0.10-0.13 s, add --all -- <the one file> 0.03 s (3 runs each); commit 0.07-0.09 s. PATH-shim trace of one tick: add, commit, rev-parse HEAD on the UI thread, then refresh's rev-parse toplevel, log -p -n 500 (cache), diff --name-status, rev-list, and a 0.24 s gap with no git (in-process load of 3116 tasks).
crab ruled: (a) dropped (17 write places for 0.09 s, a forgotten path is silent), (c) yes: the commit off the screen's thread, after the file is written, with the turn held from the file to the commit. The seven rules are in crab's reply to msg zrr7a4.
(b) done at 260149d75c5c33767ae62ee47c5844b6a8a339d1 (branch zg8hme, from 109bj2's tip 576fe0b4a): after an own write (finish) only the written task's attachments are read again (loadSnapshotKeeping/refreshWritten, tui.go). Tests: TestOwnWriteReadsTheAttachmentsOfTheWrittenTaskOnly (red with finish on refresh: 'B's attachments after A's write: []; they were read again'), TestOwnWriteShowsAnotherWritersTaskToo (check 3, list/board/overview). ./huginn/internal/tui whole ok 225.3s. Tick Enter->next key 0.51-0.52 s (was 0.57-0.62, same session, idle CPU 34%). Update(Enter) 0.41-0.46 s: store.Check 0.054, AfterTick 0.013, StartReview 0.012, commit 0.19-0.21 (git add --all -- . 0.11-0.13, git commit ~0.08), refreshWritten ~0.09. Seid copy: 28,462 tracked files, 1,901 folders; core.untrackedCache=true does not speed add. (a) dropped by crab (0rmysy).
handover: sheep: (b) is committed and pushed at 260149d75 (branch zg8hme in worktree /Users/jhf/Projects/hug/.hug/wt/sheep-109bj2, from 109bj2's tip; 109bj2 itself is approved, do not touch it). NEXT: (c) per crab's seven rules in his message 0rmysy (read: hug msg read 0rmysy): commit off the UI thread, a red test per rule, -race -count=5, then measure 10 answers + 10 ticks on the Seid copy (median, slowest), ask before going further. (a) is dropped. MY DESIGN, not coded yet. Facts: every TUI write site does 'defer m.hold()()' (or release := m.hold()) then a store write then finish() (actions.go:289, calls m.opts.Commit at :308 and refreshWritten) ; other sites call m.opts.Commit directly (actions.go:621, capture.go:342, checkgrab.go:158, files.go:260/317, markedrequest.go:71, marks.go:380/382/556, picture.go:374, tui.go:1692). hold() is actions.go:~561 (opts.Turn; the real turn is cli session.turn, a flock, not reentrant in one process). Plan: (1) a shared pointer 'committer' in the model beside deliveries (delivery.go has deliveryQueue with wg, pending, started; startDelivery runs in its own goroutine, counted in wg, command only waits for the result: copy that shape). (2) hold() records the release func in the committer; its returned release does nothing if finish() handed the release to a commit goroutine ('deferred'), else releases. (3) finish(): when inside a hold, start goroutine: defer release (also on panic via recover -> error), run opts.Commit, send commitDoneMsg{id,err} through a channel/cmd; mark inflight (a chan closed at end). Outside a hold or for the other sites: first wait for an inflight commit (a wait method m.commit(msg) used by ALL opts.Commit call sites, so two commits never race on index.lock), then commit synchronously as today. (4) delivery (afterUpdate startDelivery) must wait for the inflight commit and skip when it failed (rule 6: never tell an agent of an answer git lacks). (5) refresh() calls m.closes.times (git log, reads HEAD) on the UI thread: move it to a command that waits for the commit first (readCloses in closed.go:120 exists; set a closesDue flag like agesDue). (6) commit failure: commitDoneMsg sets m.message = 'commit of ID failed: ERR' + a 'fix:' line, and it must survive clearStaleMessage until a key (check tui.go clearStaleMessage). (7) quit (Run: waitDeliveries defers in tui.go), reload into a new hug (before reloadInto), and the editor open (editorMsg / tea.ExecProcess site) wait on the committer's wg. (8) Tests (new file tui/zg8hme_commit_test.go, helpers in 109bj2_test.go: press0, upThread, stageBoard, key, messagesOf, settleDeliveries in tui_test.go): R1 failed file write -> no commit started, message as today; R2 commit blocked on a channel: Update returns, turn still held until released, released also after a panicking Commit; R3 three writes in a row -> three commits in order with their own messages (Commit hook records them); R4 failing Commit -> message has id + 'fix:' and survives a non-key message, stays until a key; R5 Run/waitX waits for the commit, and cli test: write without commit then a CLI write -> git status clean (cli package, look at cli/tuideliver_109bj2_test.go for the fake-board helpers deliveryBoard); R6 Deliver is called after Commit ended, never when it failed, closes read after commit. Measure with /tmp/sheep-109bj2/m: run3.py (tick), run2.py (request), hug builds hug-after/hug-b; Seid copy /tmp/sheep-109bj2/m/seid; profile patch /tmp/sheep-109bj2/m/prof.patch (env SHEEP_PROF, not HUG_*). Windows: close what you open (t.Cleanup session close like deliveryBoard). Whole tui package takes ~225 s; tests touched: tui by name + whole once at the end, cli by name.
check 3: TestOwnWriteShowsAnotherWritersTaskToo (list/board/overview, commit 260149d75) still green in the whole ./huginn/internal/tui run at 287340b77+ (ok 298.268s, -count=1) with (c) on top
(c) done at 8ad6a81ea on branch zg8hme (pushed; main merged at a74c80650; changelog.d/zg8hme.md). Code: huginn/internal/tui/commitjob.go (committer shared pointer: hold() waits for earlier commits, records the turn; finish()->commitWrite starts the commit in a goroutine that gives the turn back also on panic (recover), commitDoneMsg shows a failure 'commit of ID failed: ERR + fix:'; other opts.Commit sites go through commitNow which waits first; Run's quit, reload and the three editor sites waitCommits; delivery goroutine waits for the commit and is skipped when it failed; closes/ages cmds wait for the commit, refreshWritten does not read closes on the UI thread while a commit is in flight). Async only when opts.Turn is set (tests without Turn stay synchronous). Tests (tui/zg8hme_commit_test.go; each rule): R1 TestFailedWriteStartsNoCommit, R2 TestCommitRunsOffTheStepAndHoldsTheTurn + TestPanickingCommitGivesTheTurnBack, R3 TestThreeWritesCommitInOrderEachWithItsOwnMessage + TestSecondWriteWaitsForTheFirstCommit, R4 TestFailedCommitIsShownWhereverTheReaderIs, R5 TestQuitAndEditorWaitForTheCommit + TestEditorOpensAfterTheCommit + cli TestFileWrittenWithoutItsCommitIsCommittedByTheNextWrite (pins existing add --all behaviour: no mutant), R6 TestDeliveryStartsAfterTheCommitAndNotWhenItFailed + TestCloseTimesAreReadAfterTheCommit. Waits are proven by a hook (commitWaiting), no sleeps. Run: -race -count=5 on the 10 new tests ok 8.138s; whole ./huginn/internal/tui -count=1 ok 298.3s (before merging main; after: 'Commit|Deliver|Own|Quit|Age' ok 8.3s, ./internal/gitquiet and ./internal/repocheck ok); no whole cli, no pretest. Mutants, each red: turn given back at step end (FAIL, double unlock), step waits for commit (5 tests time out), delivery not waiting (TestDeliveryStartsAfter...), delivery after failed commit, closes cmd without waiting (TestCloseTimesAreReadAfterTheCommit), closes never asked after a write (same), closes read on the step (same), quit/editor not waiting (4 tests), failure not shown / no fix line / panic not reported (TestPanicking..., TestFailedCommitIsShown...), hold() not waiting (TestSecondWriteWaitsForTheFirstCommit). I wrote the code before the red tests, not after: the mutants stand for the red run. Measure (Seid copy, hug-c = this branch, idle CPU 50-69%, tmux server sheep-109bj2): request Enter->next key drawn, 10 runs: 0.28 0.29 0.31 0.31 0.31 0.33 0.33 0.35 0.38 0.39, median 0.32, slowest 0.39. Tick (Space, Enter), 10 runs: 0.28 0.30 0.30 0.30 0.31 0.33 0.36 0.36 0.38 0.38, median 0.32, slowest 0.38. Before (b)+(c): tick 0.57-0.66, after (b) 0.51-0.52. Check 2 NOT met (median 0.32 > 0.30). Left, from the earlier split (not profiled again): in-process refreshWritten ~0.09 (load of 3,116 tasks ~0.13 before (b)), store.Check 0.054, AfterTick+StartReview 0.025, View 0.03. The answer-in-detail case was not measured separately (the request run is the same write path).
pretest on 8ad6a81ea: scripts/pretest > /tmp/sheep-pretest.out; exit=0 (cli and tui lines above). A plain 'go test ./huginn/internal/cli' hit go's default 10m package timeout on this loaded Mac (TestLintFlagsGroupAsOldLayout still running), so the whole cli ran only inside pretest.
hug land (crab): step: replayed 8ad6a81eac9da1a36e9df239025d27c7b40e69f4 as 30672d586b8635a6982e9982be7d02801a31f306 onto origin/main 5aab67880becfda1fbc181bcf0f0a8a13b3121c5
hug land (crab): step: pushed 30672d586b8635a6982e9982be7d02801a31f306 to ci/6729a8-gjkmzc-zg8hme-land
hug land (crab): step: CI run 51924021227 on 30672d586b8635a6982e9982be7d02801a31f306
hug land (crab): step: local green 30672d586b8635a6982e9982be7d02801a31f306 extras
hug land (crab): step: local green 30672d586b8635a6982e9982be7d02801a31f306 macos2
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme: CI run 51924021227 is red: test (windows 2/8)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme, push it, then hug land 6729a8 gjkmzc zg8hme   (a red job is never rerun)
hug land (crab): step: replayed 8ad6a81eac9da1a36e9df239025d27c7b40e69f4 as 449d4efc2c96e36a939a1d495e737e66352958e9 onto origin/main 5596425adf27a2c73fe88b4669210811d7b8c3d4
hug land (crab): step: pushed 14c16a882540513554aceb25265db38dc643c2b2 to ci/6729a8-gjkmzc-zg8hme-29zwey-land
hug land (crab): step: CI run 51927129958 on 14c16a882540513554aceb25265db38dc643c2b2
hug land (crab): step: local green 14c16a882540513554aceb25265db38dc643c2b2 extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey: CI run 51927129958 is red: test (ubuntu 2/4)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey   (a red job is never rerun)
hug land (crab): step: replayed 8ad6a81eac9da1a36e9df239025d27c7b40e69f4 as b55ae90ef1d08d38a278c775ec5fbfc7f7e97d0d onto origin/main 69a6b5e85fb2bf943349be5d989f4a95f501031b
hug land (crab): step: pushed ed63e74b420ad9de430d2382f814899da3c88a74 to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-land
hug land (crab): step: CI run 51929578271 on ed63e74b420ad9de430d2382f814899da3c88a74
hug land (crab): step: local green ed63e74b420ad9de430d2382f814899da3c88a74 extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb: CI run 51929578271 is red: test (windows 4/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb   (a red job is never rerun)
hug land (crab): step: replayed 8ad6a81eac9da1a36e9df239025d27c7b40e69f4 as ffab7d8a951aeb8f8a978e21159d1195bc5bb735 onto origin/main 59c6a7aec765c5bcbcf4169cc40824d81504bfa6
hug land (crab): step: pushed f054aaddc046fa6aa012a196797fd879c10f622e to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-tyc8f8-land
hug land (crab): step: CI run 51931017819 on f054aaddc046fa6aa012a196797fd879c10f622e
hug land (crab): step: local green f054aaddc046fa6aa012a196797fd879c10f622e extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb, tyc8f8: CI run 51931017819 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8   (a red job is never rerun)
hug land (crab): step: replayed 8ad6a81eac9da1a36e9df239025d27c7b40e69f4 as 7a534ba238d2feaaf71e38cf1d476bc171c4b0fb onto origin/main e862f9fb66edfc42d6b1f727f778cf6fb4c6f462
hug land (crab): step: pushed e053774a1f2faa737705b10e6ed9d47ad925e8e8 to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-land
hug land (crab): step: CI run 51931818842 on e053774a1f2faa737705b10e6ed9d47ad925e8e8
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 extras
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 macos1
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 macos2
landed 8ad6a81 on main 2026-12-26: zg8hme: changelog fragment
landed 7a534ba on main 2026-12-26: Land zg8hme on main (zg8hme)
hug land (crab): on main 7a534ba238d2feaaf71e38cf1d476bc171c4b0fb (CI RUN 51931818842, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.7 (8ad6a81)
check 2: crab, released v2612.1.7 on a Seid copy (3,100 tasks), Mac 60-72% idle, a real pty 160x50, from Enter to the next key (r) drawn: 10 answers 0.23-0.25 s, 10 ticks 0.21-0.26 s; median of all 0.24, slowest 0.26. All 20 writes are in git, each with its own commit. The first series of requests: median 0.25, slowest 0.28.
Reflection (unanswered, 2026-12-26, crab)
## History
- 2026-12-26T03:26 todo -> doing/active (take)
- 2026-12-26T03:48 handover by sheep
- 2026-12-26T04:37 doing/active -> doing/review (review)
- 2026-12-26T04:37 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T04:48 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 8ad6a81eac9da1a36e9df239025d27c7b40e69f4. Read whole against the seven rules: the write is complete before its commit starts, the turn comes back also on a panic, an agent is told nothing git does not have, quit, reload and editor wait. Merged with main, 6729a8 and gjkmzc: vet, ./internal/..., whole tui (256 s) and whole cli (574 s) ok. Check 2 (0.3 s) stays open: 0.32 s median, I measure the release on a quiet Mac.
- 2026-12-26T04:48 answer 1 delivered to sheep (01a2b152-ee96-7524-b830-a8b67b9e1ace): hug's PiG extension, pid 20794
- 2026-12-26T06:25 doing/active -> doing/waiting (wait)
- 2026-12-26T06:25 sheep read the answer: hug task wait zg8hme "crab measures check 2 on the released v2612.1.7"
- 2026-12-26T06:25 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T06:32 doing/waiting -> done (done); was doing_since: 2026-12-26T03:26; waiting_asked_by: sheep; waiting_on: crab measures check 2 on the released v2612.1.7; waiting_since: 2026-12-26T06:25
