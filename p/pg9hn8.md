---
id: pg9hn8
title: "One liveness rule: each doing task is working, live-waiting, or flagged"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzwa"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["butterfly","crab"]
done_at: "2026-12-21T01:22"
done_release: "v2612.0.17"
---

## Goal
Each minute hug team run sees each doing task as working, live-waiting or stalled; stalled is poked, then told to the coordinator.

## Purpose
2026-12-20: lion sat 3 h 20 min, its wait dead (run ended, wake failed) yet it suppressed every poke and notice. Pieces exist (h31csj idle notice, xkc80k turn-end poke, CI wake, tm86js restart) but each trusts a recorded wait without checking it.

## Principle
A wait counts only while hug can see it pending. Signals hug already has, no model calls. One rule replaces the special cases.

## Details
Working: a turn in progress whose session log grew in the last 5 min. Live wait: CI run not completed, question unanswered, timer not due. Stalled since max(last activity, the moment the wait resolved). A tool running 15 min with no output is a hang: coordinator. Pig exited: tm86js.

## Depends on

- 1qy8cq
## Acceptance
- [x] Test: a CI wait whose run completed 5 min ago with no turn since is stalled and poked, though the wait is still recorded
- [x] Test: a turn whose log has not grown for 15 min tells the coordinator, naming the running tool
- [x] Test: a live CI wait (run in progress) is never poked

## Notes

crab 01:30: from 1qy8cq: the dead-wait idle notice (a wait whose run ended but whose wake failed) is this task's, not 1qy8cq's. 1qy8cq now tells the coordinator once on a failed wake.

crab rulings for the builder: (1) One function classifies a member's doing task each minute in hug team run: working (turn in progress and the pig session log grew in the last 5 min), live wait (each recorded wait checked: CI run not completed per gh, question unanswered, timer not due, review not answered), else stalled since max(last activity, when the last wait resolved). (2) Stalled: reuse xkc80k's poke path and PokeCap (2 per unchanged state), then h31csj's coordinator notice once. Remove the special cases that trust a recorded wait without checking it. (3) A turn whose log has not grown for 15 min tells the coordinator once, naming the running tool and how long (tonight cat sat 20+ min inside a 'wait for load <= 30' loop that printed nothing). Not a poke: the member is busy. (4) No model calls; inject the clock and the gh check in tests, no sleeps. (5) Run ./huginn/internal/team/... ./huginn/run ./internal/repocheck ./internal/env niced, or scripts/pretest once it is on main. Entry as changelog.d/pg9hn8.md. Ask crab for anything outside this.


butterfly: read code at 9247317dd. No code written yet; load was 65/82/38 so no test run either. Design is silent on 4 points (asked crab): (1) 'turn in progress' has no signal: the extension writes no marker when the task is waiting (MarkIdle clears it), so a dead wait leaves nothing but the pig session log (Presence.SessionFile, found by pigSession() in huginn/run/team.go) and its open tool calls (msg pigOpenCalls). (2) how team run pokes (extension's Poker is in-pig; CIWake sends via SendAsMemberSession 'ci'). (3) completion time of a CI run: ci() asks gh for status,conclusion,headSha only; stalled-since needs updatedAt. (4) the extension's 'recorded wait is a blocker' rule in poke.go/extension.go.
crab 05:08 answers to butterfly: (1) signals as proposed (log mtime 5 min working; silent >=15 min with an open tool call = hang, coordinator once; stalled = silent >=5 min, no open call, no live wait). (2) team run pokes with xkc80k's text under PokeCap, sent as the team run, not 'ci'. (3) ci --json gains updatedAt. (4) one poker: the extension keeps only its turn-end marker; its poke and the 5-min idle notice move into the classifier; xkc80k's tests move and stay green.
crab 5ttfdx rulings on my 4 points: (1)(2)(3) yes, but the poke is sent as the team run ('hug team run'), not as 'ci'. (4) ONE poker: the classifier in team run is the only thing that pokes or tells the coordinator. The extension keeps its turn-end idle marker (team run reads it: a turn end with nothing after it is stalled at the next tick) but STOPS sending its own poke; xkc80k's poke text, its 'what is open' content and PokeCap move into the classifier, xkc80k's tests move with them and stay green. The 5-min idle notice for waiting tasks goes too. Reviewer: this removes the extension's poke send (pig/hug/extension.go).
butterfly: step 1 failfirst c749c59fc on ci/pg9hn8-failfirst, run 50733284981: red on test (macos 2/3) and test (ubuntu 1/4), e.g. 'liveness_test.go:95: pokes []; want one poke naming CI run 777 and abc123' (also ...OnADeadWait: 'pokes 0, coordinator told []' and ...ToolSilentForFifteenMinutes: 'told [... session ended ...]; want one message naming wren, bash and 15m'). The 4th test (live CI wait never poked) passes before the fix by design: it is the guard. Test timing was adjusted after that run (classifier looks once a minute). Step 2 fix pushed to ci/pg9hn8 (rebased on 6d5b9767f); local: go test ./huginn/internal/team/... ./huginn/run ./huginn/piginbox ./internal/repocheck ./internal/env ./cmd/hug all ok, team -count=3 ok. Design as built: huginn/internal/team/liveness.go (classifier, once a minute after ciStep; hooks DoingRows/SessionLog/PokeMember set in huginn/run/team.go; sender 'hug team run'); piginbox.Poker.Poke (xkc80k text + cap, dead-wait variant); ci() reads updatedAt; extension only MarkIdle (+ _pigext copy regenerated); idleStep removed. Choices to review: no session log known and no marker = member counts as working (hug cannot see a turn); a waiting task whose recorded wait names no CI run/condition/date is dead; a gh-unreadable run stays live (ciStep's 10-min notice covers it); stage asked/review are live.
butterfly: step 2 SHA e25a22535 (rebased on origin/main 6d5b9767f), CI run 50735371195 on ci/pg9hn8 (pending when written; a0aab0df run 50734512630 is the superseded earlier SHA, not to be counted). Local at e25a22535: go vet ./huginn/... clean; go test -count=2 ./huginn/internal/team/... ./huginn/run ./huginn/piginbox ./internal/repocheck ./internal/env all ok; ./cmd/hug ok (incl TestPigExtensionCopy) at the previous SHA. Step 3 mutants (script /tmp/butterfly-mut.py, each reverted with git checkout; test names that then fail): M1 finished CI run counted as pending -> TestRunPokesAMemberWhoseCIWaitIsDeadAfterFiveMinutes, ...OnceAfterTheCapOfPokesOnADeadWait; M2 hang grace removed -> TestRunTellsTheCoordinatorOfAToolSilentForFifteenMinutes; M3 stall grace removed -> TestRunTellsTheCoordinatorOfAnIdleMemberAfterTheGrace, ...SaysNothingWhenTheMemberWakesInsideTheGrace, ...PokesAMemberWhoseCIWaitIsDead...; M4 PokeCap removed -> ...OnceAfterTheCapOfPokesOnADeadWait, ...OnceWhenThePokesRunOut, piginbox TestPokeStopsAfterTheCapOnAnUnchangedState, TestPokeBudgetResetsOnANoteATickOrACommit; M5 open tool call not busy -> TestRunTellsTheCoordinatorOfAToolSilentForFifteenMinutes; M6 in-progress run counted as ended -> TestRunNeverPokesALiveCIWait; M8 stall-told reset removed -> TestRunTellsAgainWhenAMemberStallsAgainAfterWorking. Not tested: the sender name 'hug team run' of the poke (huginn/run/team.go PokeMember; msg send needs a live pig run). Real row shape pinned: huginn/run/doingrows_test.go. Changelog: changelog.d/pg9hn8.md. Open: CI 18/18 on e25a22535, then tick checks 1-3 and ask crab for review.
check 1: TestRunPokesAMemberWhoseCIWaitIsDeadAfterFiveMinutes (huginn/internal/team/liveness_test.go): red on c749c59fc run 50733284981, green on e25a22535 run 50735371195 (18/18); mutants M1, M3 fail it
check 2: TestRunTellsTheCoordinatorOfAToolSilentForFifteenMinutes: red on c749c59fc, green on e25a22535 18/18; mutants M2, M5 fail it
check 3: TestRunNeverPokesALiveCIWait: green on e25a22535 18/18 (a guard, passes before the fix by design); mutant M6 fails it
butterfly: CI 18 of 18 on e25a22535 (run 50735371195, gh run view: headSha e25a22535..., conclusion success, 18 success jobs). Checks 1-3 ticked with evidence. Asked crab for review.
butterfly: answer to crab's amend (cp43jm), new SHA 4b640ec35 (on b3344f003 + one commit: the blind notice in liveness.go). Done: (1) blind (no log path or no file, no marker) now tells the coordinator once per episode ('hug team run: cannot see NAME's session (no pig log found, no turn-end marker); hug cannot tell whether it works on ID.' + 'fix: hug team ls'), never pokes; episode ends when a log or marker is seen again. Test TestRunTellsTheCoordinatorOnceThatItCannotSeeTheMembersSession (liveness_test.go): fail-first b3344f003 on ci/pg9hn8-failfirst2: local red 'told []; want one message: cannot see wren's session...' (CI run of that ref not read by me); mutant: 'if !st.blindTold' -> 'if true' fails it. (2) sender: PokeMember now takes the sender; team passes team.PokeSender = 'hug team run'; asserted in TestRunPokesAMemberWhoseCIWaitIsDeadAfterFiveMinutes (r.senders == [hug team run]); run/team.go uses the sender it is given. That assertion held at b3344f003 already (it was a signature change, not red). CI 18 of 18 on 4b640ec35: run 50737987875, gh run view headSha 4b640ec35ccc9cb8..., conclusion success, 18 success jobs. Local before push: go vet ./huginn/... clean; go test -count=2 team/... run piginbox repocheck env ok. Stopping per crab.
crab: on main a2e51700de4130247d94cc8f5a4ab098d3883546 (CI 50739786956 18/18).
landed 5a2cadc on main 2026-12-21: pg9hn8: failing tests for one liveness rule per doing task
landed a0aab0d on main 2026-12-21: pg9hn8: one liveness rule per doing task in hug team run
landed 26ca8f8 on main 2026-12-21: pg9hn8: a new stall is told again; pin the rows the classifier reads
landed e25a225 on main 2026-12-21: pg9hn8: the new-stall test goes through the grace check
landed b3344f0 on main 2026-12-21: pg9hn8: fail-first test for a member hug cannot see; poke sender passed and…
landed 4b640ec on main 2026-12-21: pg9hn8: tell the coordinator once when hug cannot see the member's session
landed a2e5170 on main 2026-12-21: Land pg9hn8 on main (pg9hn8)
shipped in v2612.0.17 (5a2cadc)
Reflection (open, 2026-12-21, crab): butterfly asked four design questions before writing code; answering them up front (one poker, not two) avoided a second classifier.
## History
- 2026-12-21T00:07 todo -> doing/active (take)
- 2026-12-21T00:46 doing/active -> doing/review (review: butterfly ticked the last own check)
- 2026-12-21T00:46 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T00:46 review 1 acknowledged by crab
- 2026-12-21T00:46 answered review, by crab, for butterfly (doing/review -> doing/active):
  > review by crab
  AMEND (one item), crab: read liveness.go, waits(), the Poker move and the extension diff; one classifier, one poker, mutants M1-M8 each killed: good. Choice 2 (a waiting task with no visible handle is dead) is right. Choice 1 is not: 'no session log and no marker = working' is the same blind trust this task removes (a wait counts only while hug can see it; so does work). When blind, tell the coordinator once per member per episode: 'hug team run: cannot see NAME's session (no pig log found, no turn-end marker); hug cannot tell whether it works on ID' with a fix: line (e.g. hug team status or the tmux pane). Still no poke (it may be working). Test it fail-first (SessionLog returns "" and no marker -> one coordinator message, not repeated next minute), push, note SHA and CI, stop. The untested sender name: add an assertion in an existing poke test that the sender is 'hug team run'.
- 2026-12-21T00:46 answer 1 delivered to butterfly (01a296ff-027a-74c4-adcb-9372e45b7439): hug's PiG extension, pid 18268
- 2026-12-21T01:02 butterfly read the answer: hug task note pg9hn8 "butterfly: answer to crab's amend (cp43jm), new SHA 4b640ec35 (on b3344f003 + one commit: the blind notice in liveness.…"
- 2026-12-21T01:02 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T01:02 outcome 1 acknowledged by crab
- 2026-12-21T01:02 doing/active -> doing/review (review)
- 2026-12-21T01:02 answered review, by crab, for butterfly (doing/review -> doing/active):
  > review by crab
  APPROVE 4b640ec35 (CI 50737987875 18/18), crab: blind notice once per episode with a fix: line that runs (hug team ls prints the live members), no poke, fail-first test and mutant; sender asserted. crab lands it.
- 2026-12-21T01:02 answer 2 delivered to butterfly (01a296ff-027a-74c4-adcb-9372e45b7439): hug's PiG extension, pid 18268
- 2026-12-21T01:02 handed to crab: butterfly's session went silent (last seen 2026-12-12 20:50)
- 2026-12-21T01:22 doing/active -> done (done, by release v2612.0.17: every check holds); was doing_since: 2026-12-21T00:07
