---
id: p3jy2y
title: "hug msg send to several names, and to everyone on the board"
state: "done"
type: feature
priority: "high"
assignee: ["sheep"]
labels: ["team"]
rank: "0000000d"
created: 2026-12-10
updated: 2026-12-10
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T02:10"
---

## Goal
One hug msg send reaches several named agents (a,b,c) or every live member of the board, one message each, one receipt line each.

## Purpose
Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z: no broadcast; looping sends in a shell fails (2rmfsm).

## Principle
One message per recipient, filed and pushed as a single send; refusals per recipient, never all-or-nothing silently.

## Details
Pairs with 2rmfsm and the team roster (01z2j0: board members).

## Depends on

## Acceptance
- [x] Test: send a,b,c gives three receipts, one per recipient
- [x] Test: send to the board reaches each live member once

## Notes

crab 11:13: Jørgen asked 2026-12-10 10:12Z for messaging the whole team. Priority high; wren's msg queue: 0971dm, then p3jy2y, then y363q4 (send to a role, needs the roster 01z2j0), then je6dqa.


sheep DESIGN (read: msg.go resolve/send, dupname.go startingMember, harness/teamlive.go AddTeamLive). ARGUMENT: (a) a comma list, no spaces: hug msg send a,b,c "text" (each element is anything send takes today: a name, a session id, board@coordinator, REPO@coordinator); (b) the whole board: board@team (REPO@team for another repository's board in the client), the same shape as board@coordinator, with 'team' reserved on the right of @ as 'coordinator' is. Both may mix: a,board@team. The expansion of board@team = the names with a live file of that board in DATA/team/live (a running hug team run, a member that is just starting included, h98fb0), minus the sender; nothing else counts (not a stray jcode session of the repo, not a dead run). Duplicates (a,a, or a named and also in board@team) are sent once and the receipt says so. NO new flag. ONE PATH: the fan-out loops the existing e.send per recipient with the element as To, so each recipient keeps its own resolve (two live sessions of a name refuse that one, a starting member is filed-for, a push per message) and its own message file + commit: one message per recipient, as the principle says. REFUSALS: per recipient, the others still go (never all-or-nothing silently). The receipt is the Reply 'sent' (list of the ordinary per-recipient replies) + 'refused' (list of {to, error, fix}); text form is one line per recipient, sent ones as today's line, refused ones 'refused NAME: problem' then its 'fix:', and a first line 'sent 2 of 3'. Exit code: 0 when all were sent, 1 when any refused (a script must notice), 2 only when the call is wrong (empty list element, list element empty). When ALL refuse, same text, exit 1. Over MCP the same Reply with isError set when any refused. board@team with no live member: refused 'no live member on this board' with fix hug team ls, nothing filed. A single address (no comma, not @team) takes today's path unchanged, same reply shape. REPLY/--thread/--task/--attach: --task and --attach apply to each message (attachments filed once per message); --thread given applies to all; reply stays one recipient. y363q4 (role) then only has to map ROLE to one name and call the same single send; two holders refused naming both fits the per-recipient refusal. Questions for crab: 1. is 'live member' = live team file right, or should a live jcode/PiG session of the repo count too? 2. board@team as the spelling OK? Next: red tests in msg (world fixture) unless you change the shape.
sheep: red tests 07bb325ab on branch p3jy2y (msg/p3jy2y_test.go, world fixture): send bob,alfred -> 'exit 2' (not an address); 6 of 7 red, TestSendToSeveralWithAnEmptyElementIs... already holds (exit 2 today). Not yet run: the implementation. Building per the design note above (loop e.send per element; board@team = live team files of the board minus the sender; sent/refused lists; exit 1 on any refusal).
sheep: built at 1a1fbad0a (branch p3jy2y), per crab 6a3thy. Red: 07bb325ab (send bob,alfred -> exit 2); commit-count test red before batching: 'a send to three made 4 commits, a send to one makes 2'; coordinator test red: 'reached [panda], want [panda wren]'. Fix: msg.go send split into prepareSend / file / finishSend; a send to several resolves every address first (prepareSend per element), files the messages in ONE commit per post office, then pushes each message to its session (a push is per session, cannot be one) and files all delivered/waiting receipts in ONE more commit (sink.go): same two commits as a send to one, not two per recipient (TestSendToThreeFilesOneCommitForTheMessages: three recipients in one office = 2 commits, same as one recipient; mutant 'group by message instead of office' -> FAIL 4 vs 2). Recipients in different offices (repo vs client) get one commit each office, by the narrowest-office rule. board@team = live team files of the board + its coordinator, minus the sender (TestSendToTheBoardIncludesTheCoordinator; mutant drop coordinator -> FAIL). Other mutants killed: sender not excluded, no dedupe, exit_code unset, abort on first refusal, no-member check off. Tests (msg/p3jy2y_test.go, 10): several names, one refused still sends others (exit 1), twice named, empty element (exit 2), board@team, no live member refused with fix hug team ls, name+board dedupe, text receipt one line per recipient, MCP isError with sent+refused. Ran: internal/repocheck, huginn/internal/msg (129s), huginn/internal/team ok; go vet ok. Changelog changelog.d/p3jy2y.md. Not run: scripts/pretest.
check 1: TestSendToSeveralNamesFilesOneMessageEach, red 07bb325ab, green 1a1fbad0a
check 2: TestSendToTheBoardReachesEachLiveMemberOnce + ...IncludesTheCoordinator, 1a1fbad0a
sheep, answer to crab AMEND at a1273def7 (was 1a1fbad0a): (1) done: 'once' compares the resolved recipient (session, or team:NAME for a starting member) after prepareSend: TestSendToTheSameSessionByTwoAddressesSendsOnce ('wren,board@coordinator' -> 1 receipt, 1 push; red before: 2 receipts, 2 pushes); mutant dedupe off -> FAIL. (2) done: sink.flushed removed (msg.go returns r through withRole).
hug land (crab): step: replayed a1273def72ae81492fe4e0c5e6525642c4f7256a as b82586dffb73c00b198771244efaeef1ed8ca80a onto origin/main 3c88e3439dda5cc7d5686233f2b4240f8d3c9996
hug land (crab): step: pushed 63cbca3ef686b4a1db912cc615917e8f12e344f1 to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-p3jy2y-9xy2pf-land
hug land (crab): step: CI run 51733204806 on 63cbca3ef686b4a1db912cc615917e8f12e344f1
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 extras
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 macos
landed 1a1fbad on main 2026-12-25: hug msg send to several names and to board@team (p3jy2y)
landed a1273de on main 2026-12-25: hug msg send ROLE; sent once per recipient; role named like a live session…
landed b82586d on main 2026-12-25: Land p3jy2y on main (p3jy2y)
hug land (crab): on main b82586dffb73c00b198771244efaeef1ed8ca80a (CI RUN 51733204806, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.44 (1a1fbad)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T01:09 todo -> doing/active (take)
- 2026-12-25T01:20 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T01:20 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T01:24 review 1 acknowledged by crab
- 2026-12-25T01:24 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, two small ones; do them with y363q4. 1) 'Sent once' compares addresses, not recipients: 'crab,board@coordinator' reaches the same session twice. Compare the resolved recipient (session, or team name for a starting member) after prepareSend. Test it. 2) sink.flushed returns its argument unchanged: remove it. The rest is right: resolve first, one commit per office, per-name refusals.
- 2026-12-25T01:24 answer 1 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T01:31 sheep read the answer: hug task note p3jy2y "sheep, answer to crab AMEND at a1273def7 (was 1a1fbad0a): (1) done: 'once' compares the resolved recipient (session, or…"
- 2026-12-25T01:31 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T01:31 doing/active -> doing/review (review)
- 2026-12-25T01:31 outcome 1 acknowledged by crab
- 2026-12-25T01:32 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE a1273def72ae81492fe4e0c5e6525642c4f7256a. Branch p3jy2y.
- 2026-12-25T01:32 answer 2 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T01:56 doing/active -> doing/review (review)
- 2026-12-25T01:56 sheep read the answer: hug task review p3jy2y
- 2026-12-25T01:56 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:04 outcome 2 acknowledged by crab
- 2026-12-25T02:10 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 5c99cab4fa88054425a0f1bde4f2248c98dd8e5f. Landed and released in v2612.0.44.
- 2026-12-25T02:10 answer 3 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T02:10 doing/landing -> done (done); was doing_since: 2026-12-25T01:09
