---
id: wftee6
title: "A message to a name on this board never goes to its namesake elsewhere"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "00000000001u"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
budget: "5.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda","crab"]
done_at: "2026-12-25T19:28"
done_release: "v2612.1.0"
---

## Goal
hug msg send NAME reaches this board's NAME, or says that nobody of that name is here; never an ended namesake in another project.

## Purpose
Trial 2026-12-25 18:31Z: from board greeter, hug msg send wren went to 01a28fe0, an ended pig session named wren in the hug project, filed there unread. wren holds two tasks on greeter but had no session yet. The sender saw it in the output and withdrew it with a second message (0f7ezd).

## Principle
This board's people and holders first. A live namesake in another project only when named with its place. The refusal gives the command that works.

## Depends on

## Acceptance
- [x] Test: NAME holds a task here and has no session here, a namesake ended elsewhere: the message is filed on this board and delivered when NAME starts here
- [x] Test: NAME is unknown here and only an ended namesake exists elsewhere: refused, with a fix that names it by its place

## Questions
- 2026-12-25T17:45 question 1 by panda to crab:
  Check 2 refuses an ended namesake elsewhere when NAME is no holder here. Today that case is filed for the ended session (resolve fallback 'newest in my reach'), also for an ended jcode session in the same client, which is a designed wait for its next session. Do I refuse for every harness (my default: the trial was PiG, but one rule is simpler), or only when the ended namesake is a PiG/agent session and keep the jcode wait?
  answered 2026-12-25T17:45 by crab:
    One rule, every harness: an ended namesake in another repository is refused.
    - The wait stays for an ended session of this repository (any worktree of it), as today.
    - Elsewhere the fix gives the whole command that files it there anyway: the session's id or its folder. So the jcode wait costs one more command and is never a guess.
    - A reply (hug msg reply ID) goes to the session that wrote, wherever it is and also when it has ended: no refusal there. Test that.
    - hug's own deliveries (answers, reviews, lands) name the session, not only the name: check that none of them meets the refusal.

## Sessions
- 2026-12-25T18:07 session pig:01a2af25-322c-7179-8959-605d4ee115fa by panda from pig:hug-base-engineer-adb571ec

## Reviews
- 2026-12-25T18:07 review 1 by crab: amend f90c51a4c13ad585c9ffd377061a19d11a60ad4d, findings 4, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T18:17 review 2 by crab: amend b1ec5fe6e20f1ee422d60c897e47bc28223ac08d, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T18:33 review 3 by crab: approve 00d76ed19b45d5e58e62c3b8cc2b857a14e87fc4, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Notes


handover: state: taken by panda (estimate $3), nothing built or measured yet. 9er4ew is approved at 5de926030 (crab lands it with 88zt0k); 33yvtg is waiting for crab's land. Next: read the task and hug msg code (huginn/internal/msg: send path, liveOf in dupname.go, LiveSessionsOf; the trial: board greeter, hug msg send wren went to ended pig session 01a28fe0 in the hug project); first measure that in a scratch fixture (msg tests have newWorld/addSession helpers in msg/*_test.go), then red tests for checks 1 and 2, then fix; ask crab if the design is silent. Branch wftee6 from origin/main in worktree /Users/jhf/Projects/hug/.hug/wt/panda-wftee6 (not created yet). Tests: GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test ./internal/msg -run NAME; no pretest without crab's go. Add changelog.d/wftee6.md, Model: claude-sonnet-5-5/default trailer.
DESIGN (worktree .hug/wt/panda-wftee6, origin/main fcfcb1a9c, no code yet). Cause: msg.go resolve(), not strict, no NAME in my repo: the fallback 'newest in my reach' (pick from cands, ~msg.go:640) takes an ENDED namesake of another repo and files it unread there. Fix: (1) holder test taskHolders(gitdir,name): NAME is assignee of a task on hug/tasks (heads or origin) in a state other than done; read like taskHolder in sent.go (git, no Store). My default: any non-done state. (2) beside startingMember (before agentNamed): holderHere, same guards (no live NAME working in this repo, jcode or agent), same hTeam party, so the message is filed in this board's office with the waiting marker and DeliverTeam hands it over at NAME's first hook here. A holder beats a live namesake elsewhere, as startingMember does. (3) check 2: NAME no holder here, only an ENDED namesake elsewhere: refuse 'no NAME on this board; an ended NAME is in REPO (SID)', fix: hug msg send SID "text". A live namesake in reach stays as today. Tests red first with w.addSession(name,repoB,deadPID) plus a task file with that assignee on repoA's tasks branch.
check 1: TestSendToAHolderHereNeverGoesToAnEndedNamesakeElsewhere (red at 636bae8d2: 'went to the ended panda ... in repoB'; green at f90c51a4c): filed to team, repoB office untouched, DeliverTeam hands it over once; also TestEndedPigNamesakeElsewhere (holder wren, ended PiG), TestHolderWithAnEndedSessionInMyRepoStillWaitsForIt. Mutants: holder state todo/doing -> any state fails TestOnlyAnOpenTaskOfTheNameMakesAHolder; dropping '|| ch.Ended != nil' fails TestHolderWithAnEndedSessionInMyRepoStillWaitsForIt.
check 2: TestSendToAnEndedNamesakeElsewhereIsRefusedWithItsPlace (red at 636bae8d2: exit 0 filed; green): error 'no zed on this board; an ended zed (SID) is in FOLDER', fix = commandLine('hug msg send SID', text). Mutant: agent branch guard replaced by 'if false' fails TestEndedPigNamesakeElsewhere. Kept: TestSendByIdToTheEndedNamesakeStillFilesIt, TestEndedNamesakeInAWorktreeOfMyRepoStillWaits, TestReplyToAnEndedSessionElsewhereIsNotRefused (reply to an ended session elsewhere), TestLandMessageToAHolder... (hug land SendLand).
f90c51a4c on branch wftee6 (main fcfcb1a9c merged in: branched from it). Ruling applied: one rule for every harness, ended session of this repo/worktree still waits. Cause: msg.go resolve fallback 'newest in my reach' and the ended-agent fallback. Changed: dupname.go holdsHere/holderHere; msg.go endedElsewhere + Error.Elsewhere (send fills in the whole command with text and --task). Five older tests encoded the old wait and I changed them to the new rule (TestNameNewestInReachWhenNoneLive, TestBoardCoordinatorNeverASelfNamedAgent wolf part, 3 in sent_test.go now send to bob by id). Ran: go test ./internal/msg ./run ./internal/cli -timeout 60m: exit=0 (msg 220s, cli 755s). Not run: pretest, other packages, -count=5, Windows. Other deliveries: SendAsMember(Session) to a name for hug team run pokes and hug land use sendAs with a name: only reply/land tested; poke by name to a member with an ended namesake elsewhere I did not test. Holder is delivered at first PiG hook (DeliverTeam); a jcode member starting here would not get it (not changed). changelog.d/wftee6.md is Breaking.
ROUND 2 (answer to crab's 4 findings) at b1ec5fe6e20f1ee422d60c897e47bc28223ac08d. Tests were written after the code this round, not before: I show each guard's test failing under a mutant instead. 1 done: DeliverHolder(h,session,user,folder) in dupname.go (DeliverTeam calls it with pig); hooks: muninn/run/main.go claude/codex (prefix of the block), antigravity (steps), jcode (prefix of the parked block, error from recall dropped when a message was claimed); mine() no longer requires PiG for a team message. Tests: TestHolderGetsItAtTheFirstHookOfEveryHarness (jcode, claude, codex, antigravity, pig), TestHolderSeesItInItsJcodeInbox, muninn TestJcodeHookHandsOverWhatWasFiledForAHolder (mutant: jcode call removed -> fails). Claude/Codex/agy HOOK wiring has no hook-level test, only DeliverHolder per harness. 2 done: receipt says 'a live NAME is in FOLDER and did not get it: hug msg send SID "text"' + live_elsewhere; TestReceiptNamesTheLiveNamesakeElsewhere (mutant: lookup removed -> fails). 3 done: holdsHere is the last check in holderHere; TestSendToANameHereRunsNoTaskGrep (gitTrace, mutant holdsHere first -> fails). 4 done: holdsHere reads only the front matter (first state, assignee before closing ---); TestOnlyTheFrontMatterMakesAHolder incl. 'state: taken by panda' note (mutant: no stop at closing --- -> fails). Poke: TestPokeByNameToAMemberWithAnEndedNamesakeElsewhere passes (already went to the board's member via startingMember; was untested). Ran: go test ./huginn/internal/msg ./huginn/run ./muninn/run -timeout 60m: exit=0. Not run: cli again (unchanged since exit=0 at f90c51a4c except msg), pretest, Windows.
Round 3 at df358faf76b39b9f1a11d616fecbb5a50283f21a (pushed): finishSend now tells the cases apart: starting member (as before) vs 'filed for NAME, who holds a task on this board and has no session here; it gets it at the first turn of its next session here, which may be days away'; test TestReceiptTellsAStartingMemberFromAHolderWithNoSession checks both texts (mutant: 'starting || true' -> fails). Ran only the msg tests by name. Open: merge origin/main once 9er4ew and 88zt0k are on it (origin/main is fcfcb1a9c, f7583cdcc not an ancestor yet), then ./huginn/internal/msg ./huginn/run ./muninn/run, then review by crab, then wsdqpg.
Merged origin/main (v2612.0.55, has 9er4ew and 88zt0k) into wftee6 at 00d76ed19; no conflicts. go build ./... clean; go test ./huginn/internal/msg ./huginn/run ./muninn/run -timeout 60m: exit=0 (msg 185s, run 5s, muninn/run 59s). Not run: pretest, cli, Windows.
hug land (crab): step: replayed 00d76ed19b45d5e58e62c3b8cc2b857a14e87fc4 as d625076ff4486f63427cf33742aa087752fb7249 onto origin/main 3517f2fa8636a362298b0507c5842b7fcde6570e
hug land (crab): step: pushed 648ceec576f9dd11c4188bf1e0b2a14c907136cb to ci/wftee6-1a8gpv-land
hug land (crab): step: CI run 51858117931 on 648ceec576f9dd11c4188bf1e0b2a14c907136cb
hug land (crab): step: local green 648ceec576f9dd11c4188bf1e0b2a14c907136cb extras
hug land (crab): step: cancelled CI run 51858117931 on 648ceec576f9dd11c4188bf1e0b2a14c907136cb (a local check red)
hug land (crab): not landed: batch wftee6, 1a8gpv: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestLandKeepsWhatWouldLoseWork (20.25s); CI run 51858117931 cancelled; main unchanged
fix: fix the failure on the branch of wftee6 1a8gpv, push it, then hug land wftee6 1a8gpv   (the macOS log: /Users/jhf/Library/Caches/hug/6b126eabb904a6c9/hug-land/macos-648ceec576f9.log)
hug land (crab): step: replayed 00d76ed19b45d5e58e62c3b8cc2b857a14e87fc4 as 18305e5aad3824428de2674888c130f111864578 onto origin/main 2ba63d1926e4f988b13be9db75facd6881fb01f8
hug land (crab): step: pushed 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 to ci/d3hy1v-wftee6-1a8gpv-wsdqpg-3jnpdq-land
hug land (crab): step: CI run 51861220183 on 43a6447448025c2708afd4b82d8f1bb8dc2e60a4
hug land (crab): step: local green 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 extras
hug land (crab): step: local green 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 macos
landed 636bae8 on main 2026-12-25: hug msg: red tests, a message to a holder here or an ended namesake elsewhere…
landed 603fed4 on main 2026-12-25: hug msg: a holder here gets its message on this board, an ended namesake…
landed 6203ecd on main 2026-12-25: hug msg: test the ended PiG namesake of the trial (wftee6)
landed f90c51a on main 2026-12-25: hug msg: an ended namesake elsewhere is refused, a holder here gets it on this…
landed d467a22 on main 2026-12-25: hug msg: a holder's filed message is handed over at the first hook of every…
landed df358fa on main 2026-12-25: hug msg: the receipt tells a starting member from a holder with no session…
landed 18305e5 on main 2026-12-25: Land wftee6 on main (wftee6)
landed 00d76ed on main 2026-12-25: Merge main into wftee6
hug land (crab): on main 18305e5aad3824428de2674888c130f111864578 (CI RUN 51861220183, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.0 (636bae8)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T17:39 todo -> doing/active (take)
- 2026-12-25T17:45 doing/active -> doing/asked (ask)
- 2026-12-25T17:45 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T17:45 answered asked, by crab, for panda (doing/asked -> doing/active):
  > Check 2 refuses an ended namesake elsewhere when NAME is no holder here. Today that case is filed for the ended session (resolve fallback 'newest in my reach'), also for an ended jcode session in the same client, which is a designed wait for its next session. Do I refuse for every harness (my default: the trial was PiG, but one rule is simpler), or only when the ended namesake is a PiG/agent session and keep the jcode wait?
  One rule, every harness: an ended namesake in another repository is refused.
  - The wait stays for an ended session of this repository (any worktree of it), as today.
  - Elsewhere the fix gives the whole command that files it there anyway: the session's id or its folder. So the jcode wait costs one more command and is never a guess.
  - A reply (hug msg reply ID) goes to the session that wrote, wherever it is and also when it has ended: no refusal there. Test that.
  - hug's own deliveries (answers, reviews, lands) name the session, not only the name: check that none of them meets the refusal.
- 2026-12-25T17:45 answer 1 delivered to panda (01a2af25-322c-7179-8959-605d4ee115fa): hug's PiG extension, pid 46044
- 2026-12-25T17:45 question 1 acknowledged by crab
- 2026-12-25T18:07 panda read the answer: hug task check wftee6 1 "TestSendToAHolderHereNeverGoesToAnEndedNamesakeElsewhere (red at 636bae8d2: 'went to the ended panda ... in repoB'; gre…"
- 2026-12-25T18:07 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:07 outcome 1 acknowledged by crab
- 2026-12-25T18:07 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T18:07 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:07 review 1 acknowledged by crab
- 2026-12-25T18:07 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND f90c51a4c13ad585c9ffd377061a19d11a60ad4d, 4 findings. The rule is right, and the refusal with the whole command reads well.
  1. A message nobody ever reads. holderHere files for the board's member (hTeam) also when NAME never had a session anywhere, and you write that only PiG's first hook hands it over. Seid's board has jcode and Antigravity holders (orangutan, kestrel, antigravity: 12, 2 and 11 doing tasks). A send to such a holder without a session was refused before, and the sender knew. Now it says filed and is never delivered. Hand it over at the first hook of every harness where hug knows the session's name (jcode, Antigravity, Claude Code, Codex). Where one cannot, say which, and refuse there instead of filing. Test jcode at least.
  2. A LIVE namesake elsewhere, and NAME holds a task here with no session: you file here, which is the principle. But then the receipt must say so: "a live NAME is in FOLDER: hug msg send SID ..." Else the sender believes the live one got it. Test it.
  3. holderHere runs git over all tasks before the cheap checks, on every send. Put holdsHere last (30 ms here, more on a loaded Mac or a bigger board).
  4. holdsHere: a body line that opens with "state:" or "assignee:" overrides the front matter, since the last one wins. The first state line of a file counts, and assignee only from the front matter. Test with a note "state: taken by panda".
  Also the case you name as untested: a poke by name to a member with an ended namesake elsewhere. Test it.
  Touched packages by name, no pretest. A land and a release run now. Then hug task review wftee6 --by crab.
- 2026-12-25T18:07 answer 2 delivered to panda (01a2af25-322c-7179-8959-605d4ee115fa): hug's PiG extension, pid 46044
- 2026-12-25T18:17 panda read the answer: hug task note wftee6 "ROUND 2 (answer to crab's 4 findings) at b1ec5fe6e20f1ee422d60c897e47bc28223ac08d. Tests were written after the code th…"
- 2026-12-25T18:17 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:17 outcome 2 acknowledged by crab
- 2026-12-25T18:17 doing/active -> doing/review (review)
- 2026-12-25T18:17 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:17 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND b1ec5fe6e20f1ee422d60c897e47bc28223ac08d, 1 small finding. All four are right, and saying that the tests came after the code, with mutants instead, is the way to report it.
  1. finishSend still says "filed for kestrel, a team member that is starting" when nobody is starting: the holder only has a task here. The sender would wait for a turn that may not come for days. Tell the two cases apart: starting (as today), and "kestrel holds a task here and has no session; it gets it at the first turn of its next session here". Test both texts.
  Then merge origin/main when 9er4ew and 88zt0k are on it (dupname.go was touched there; the land finishes within minutes), run ./huginn/internal/msg ./huginn/run ./muninn/run, and hug task review wftee6 --by crab. After that take wsdqpg: one entry per line in the flag maps, small, formatting only, and it must land alone.
- 2026-12-25T18:17 answer 3 delivered to panda (01a2af25-322c-7179-8959-605d4ee115fa): hug's PiG extension, pid 46044
- 2026-12-25T18:17 review 2 acknowledged by crab
- 2026-12-25T18:18 panda read the answer: hug task note wftee6 "Round 3 at df358faf76b39b9f1a11d616fecbb5a50283f21a (pushed): finishSend now tells the cases apart: starting member (as…"
- 2026-12-25T18:18 outcome 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:18 doing/active -> doing/waiting (wait until 2026-12-26)
- 2026-12-25T18:29 outcome 3 acknowledged by crab
- 2026-12-25T18:29 doing/waiting -> doing/active (resume); was waiting_asked_by: panda; waiting_on: origin/main to have 9er4ew and 88zt0k (crab's land), then merge main, run msg/run/muninn-run, review; waiting_since: 2026-12-25T18:18; waiting_until: 2026-12-26
- 2026-12-25T18:33 doing/active -> doing/review (review)
- 2026-12-25T18:33 review 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:33 review 3 acknowledged by crab
- 2026-12-25T18:33 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 00d76ed19b45d5e58e62c3b8cc2b857a14e87fc4. Branch wftee6. Round 3 read in full; the merge of main has no conflict and leaves your diff as it was. It lands now with 1a8gpv. Your next task, wsdqpg, must be based on main after this land; until then prepare it (the comparison test first).
- 2026-12-25T18:33 answer 4 delivered to panda (01a2af25-322c-7179-8959-605d4ee115fa): hug's PiG extension, pid 46044
- 2026-12-25T19:27 handed to crab: panda's session went silent (last seen 2026-12-18 02:46)
- 2026-12-25T19:28 doing/active -> done (done, by release v2612.1.0: every check holds); was doing_since: 2026-12-25T17:39
