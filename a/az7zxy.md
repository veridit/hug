---
id: az7zxy
title: "A member with a reused name gets the old holder's messages"
state: "done"
type: bug
priority: "high"
assignee: ["ibis"]
labels: []
rank: "zzzzzzzzzzz8"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["ibis"]
done_at: "2026-12-23T06:32"
done_release: "v2612.0.30"
---

## Goal
A new member starts with an empty inbox, also when its name was used before.

## Purpose
9rz2we gives names out again. ibis found (2026-12-23) that a message to NAME whose session has ended goes to the next session of that name in the repository: right when the same agent comes back, wrong when hug gave the name to somebody new, who then reads and obeys orders about another task.

## Principle
The takeover stays for the same agent: a handover, a resumed session, a coordinator that restarts, a member started with --name. Only a name hug picked itself starts clean. The old messages are kept and still shown to the sender as unread; nothing is marked read or deleted.

## Details
huginn/internal/msg/msg.go mine(), both the hTeam branch and the takeover branch; huginn/internal/team/live.go where Pick gives the name. Suggestion: the start that picked the name records when; mine() leaves out messages to an earlier session sent before that. Check how a handover (tm86js) starts the next session: it must keep the time of the first start, so that messages sent during the handover arrive. A sender whose message nobody will get now should see it: look at what hug msg shows for a message to an ended session, and say in the note what you find.

## Depends on

## Acceptance
- [x] Test: a member with a picked, reused name sees no message sent to the earlier holder, by inbox, by push and by team reply
- [x] Test: after a handover the same member still gets a message sent while it was between sessions
- [x] Test: a session started with --name, and a restarted coordinator, take over unread messages as today

## Notes


ibis: tests at 70d3386c0 (branch az7zxy from 979144af7), red: TestPickedNameDoesNotInheritTheEarlierHoldersMessages 'the new wren's inbox holds [waxakc]: the order waxakc was for the one before'; TestTeamReplyBeforeThePickIsNotTheNewMembers 'a team reply from before the pick is the new wren2's'; team: TestPickedNameIsMarkedFreshAtTheStart / TestGivenNameClearsItsFreshMark / TestHandoverKeepsTheFreshTimeOfTheFirstStart red. Design: team run writes DATA/team/fresh/NAME.json {since} (internal/fresh) when it PICKS a name (one Run = one since, so a handover loop keeps the first start), clears it for --name; msg.Env.FreshDir; mine() skips messages with At before since in both branches. Passing already today (guards): TestNameWithoutMarkTakesOverUnreadMessages, TestPickedNameGetsMessagesSentAfterThePick.
check 1: TestPickedNameDoesNotInheritTheEarlierHoldersMessages (inbox, red before: 'the new wren's inbox holds [waxakc]'), TestTeamReplyBeforeThePickIsNotTheNewMembers (team reply), green at 83ac37ba1; push: only sent to a live session at send time, so after the pick it is unaffected (not separately tested)
check 2: TestHandoverKeepsTheFreshTimeOfTheFirstStart green at 83ac37ba1; mutant re-marking per fork fails it
check 3: TestNameWithoutMarkTakesOverUnreadMessages, TestGivenNameClearsItsFreshMark, TestFreshMarkDoesNotHideMessagesFromJcodeOrAnotherRepository green
ibis: ready at 83ac37ba1 (pushed, branch az7zxy; rebased on origin/main). scripts/pretest > /tmp/ibis-pretest-az7zxy.txt: exit=0. Since crab's reviews: mark is per name AND repository (file NAME@12hex(sha256 repo).json, repo in the JSON), asked only for a pig session in that repository (msg.go forEarlierHolder); TestFreshMarkDoesNotHideMessagesFromJcodeOrAnotherRepository, TestLongRepositoryPathWithAColonMarksAndReadsBack. Mutants caught: no pig-harness guard, repo constant, wrong repo in Mark, per-fork re-mark, raw repo in file name, mine() not asking mark (both branches). SENDER FINDING: hug msg send to a name with no live session is allowed ('it waits for the next session there', msg.go:562): the sender is told 'filed, not pushed: REASON (NAME sees it with hug msg inbox)' (msg.go:300). There is no command listing a sender's sent messages, so after a pick the sender cannot see it is unread; the line stays true only for a returning NAME. Not changed: needs a new view, crab to rule. Changelog changelog.d/az7zxy.md.
hug land (crab): not landed: conflict in huginn/internal/team/live.go on the replay of origin/az7zxy onto origin/main 2d93807dfaa3; nothing pushed
fix: ask az7zxy's worker to rebase az7zxy onto origin/main, push it, then hug land az7zxy
hug land (crab): step: replayed 9b7540b85ec8476b572aeafd5bd840ceafeff656 as 25b8f4af46542041280d786f72290d0756d07e74 onto origin/main bc44a6358188c9a6226836bfdb50b327b9b406d8
hug land (crab): step: pushed 161bf9d73d98cb8015f494db23a2a7cbff0034bb to ci/jtjv0k-az7zxy-j64zmq-land
hug land (crab): step: CI run 51305179830 on 161bf9d73d98cb8015f494db23a2a7cbff0034bb
hug land (crab): step: local green 161bf9d73d98cb8015f494db23a2a7cbff0034bb extras
hug land (crab): step: local green 161bf9d73d98cb8015f494db23a2a7cbff0034bb macos
landed 73691b0 on main 2026-12-23: az7zxy: tests: a picked name starts with an empty inbox; fresh package and…
landed 2a47cb9 on main 2026-12-23: az7zxy: a name hug picked starts with an empty inbox
landed 48dda47 on main 2026-12-23: az7zxy: handover test reads the first start from the first fork
landed 2cc661e on main 2026-12-23: az7zxy: changelog fragment
landed e8de3b1 on main 2026-12-23: az7zxy: the fresh mark binds to a pig session of the name in the repository it…
landed 9b7540b on main 2026-12-23: az7zxy: the mark's file name is NAME@ and 12 hex of the repository's sha256; the…
landed 25b8f4a on main 2026-12-23: Land az7zxy on main (az7zxy)
hug land (crab): on main 25b8f4af46542041280d786f72290d0756d07e74 (CI RUN 51305179830, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (open, 2026-12-23, crab): A branch that starts from another's unlanded work must not be rebased onto main by hand before that work lands: it then carries copies that conflict. Rebase it with --onto after the land.
shipped in v2612.0.30 (73691b0)
## History
- 2026-12-23T05:13 todo -> doing/active (take)
- 2026-12-23T05:33 doing/active -> doing/review (review: ibis ticked the last own check)
- 2026-12-23T05:33 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T05:33 review 1 acknowledged by crab
- 2026-12-23T05:34 answered review, by crab, for ibis (doing/review -> doing/active):
  > review by crab
  APPROVE 83ac37ba1e715b9ac563e38ea491ea2329aeffcf read whole, pretest green. I land it. The sender's side becomes its own task.
- 2026-12-23T05:34 answer 1 delivered to ibis (01a2a221-4c72-7499-8c54-3c5feccc5132): hug's PiG extension, pid 84252
- 2026-12-23T06:05 doing/active -> doing/review (review)
- 2026-12-23T06:05 answered review, by crab, for ibis (doing/review -> doing/active):
  > review by crab
  APPROVE 9b7540b85ec8476b572aeafd5bd840ceafeff656 the same six patches as 83ac37ba1 (range-diff all equal), replayed on v2612.0.29 without the three landed 9rz2we commits; its tests green on it. I land it.
- 2026-12-23T06:05 answer 2 not delivered to ibis: no jcode session named ibis on this machine
- 2026-12-23T06:32 doing/active -> done (done); was doing_since: 2026-12-23T05:13
