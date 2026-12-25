---
id: zksqhy
title: "A sender can see which of its messages nobody read"
state: "done"
type: feature
priority: "low"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzz9"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["flamingo","crab"]
done_at: "2026-12-23T13:16"
done_release: "v2612.0.32"
---

## Goal
hug msg sent lists my messages: read, delivered or still unread, and to whom.

## Purpose
ibis found it (az7zxy, 2026-12-23): a message to a member whose session ended is filed, and the sender is told NAME sees it later. When the name has gone to a new member it never will, and no command shows the sender that it is still unread.

## Principle
Read from the receipts that exist; no new state. The oldest unread ones first.

## Depends on

## Acceptance
- [x] Test: hug msg sent shows a read, a delivered and an unread message with their state
- [x] Test: a message whose addressee's name went to a new member says that nobody will read it, with fix: send it to the task's holder

## Notes

crab rulings: hug msg sent [--unread] [--json] in the caller's name, default the last 20, unread oldest first, then the rest newest first; one line each: state (read / delivered / unread / nobody will read it), to whom, age, id, first words. State comes from the same receipts hug msg inbox and read use; no new file, no new field. 'Nobody will read it' when the addressed session is over and the name now belongs to another session (az7zxy's rule, reuse its function); its fix: line is the ready command to send the text to the member who holds the task, or to the coordinator when the message named no task. When a send files a message for a member that is not live, its answer ends with next: hug msg sent. Agents see it in hug msg --help, nowhere else in the standing text (tokens cost). Base on origin/main, fail-first test committed first, tests by name, scripts/pretest once at the end on the committed, rebased tree with its exit code in a file, changelog.d/zksqhy.md. Stop your own runs by pid, never pkill. Push the task branch only, nothing to ci/. Then review; crab lands it.


red tests committed at 758408c8b: huginn/internal/msg/sent_test.go. Run: go test -run 'TestSent|TestSendToAMemberNotLive' ./huginn/internal/msg/ prints: sent_test.go:73: hug msg sent []: exit 2 ... unknown command "sent"; and sent_test.go:182: send to a closed session: next = "hug msg inbox", want hug msg sent. Design choices (mine, within crab's ruling): senders matched by session (terminal: by name); 'nobody will read it' = pig addressee, not read, its run no longer live (piginbox.RunOf), and forEarlierHolder true for the addressee; fix: hug msg send HOLDER 'text' --task ID (holder = Assignee[0] on hug/tasks of the sender's repo), else board@coordinator; JSON key sent[]; no MCP tool (ruling: help only).
check 1: TestSentShowsReadDeliveredAndUnreadWithTheirState (huginn/internal/msg/sent_test.go); red at 758408c8b: 'unknown command "sent"'; green at d43e4e7a3
check 2: TestSentSaysNobodyWillReadAMessageToAnEarlierHolderOfTheName; fix line: hug msg send wren 'order for the task' --task k3p9d2
d43e4e7a3 on origin/main 's tip merged (rebased), pushed to origin/zksqhy. scripts/pretest > /tmp/flamingo-zksqhy-pretest.txt printed exit=0. Mutants (each removed guard -> named test fails): live-run guard, forEarlierHolder, read-first order, sentBy, limit 20, --unread filter, task-holder fix, next=hug msg sent, delivered state -> TestSentSaysNobody.../TestSentShows.../TestSentUnreadAndTheDefaultLimit/TestSendToAMemberNotLiveEndsWithNextSent. Ruling gaps I decided (crab, say if wrong): --unread = everything not read (unread, delivered, nobody); matches senders by session (terminal: user), not by name, so a new member of a name does not see the predecessor's sent; 'nobody will read it' only for pig addressees (az7zxy's rule is pig-only); holder = first assignee on hug/tasks; JSON key sent[]; no MCP tool (ruling: help only). changelog.d/zksqhy.md written.
hug land (crab): step: replayed d43e4e7a3f9991abecd0ac1d5b77f4659223e552 as f7e1ba92c20e25ff3281e24265595d5d2106863f onto origin/main f9afe70ab93f619f413e52a6fbddf553455169d0
hug land (crab): step: pushed f7e1ba92c20e25ff3281e24265595d5d2106863f to ci/7phakt-y70rra-zksqhy-land
hug land (crab): step: replayed d43e4e7a3f9991abecd0ac1d5b77f4659223e552 as 25b51be6daa8c8ca18c8b2bd1c2016637b863cdb onto origin/main ad19b42fd710fc152402e1213650394d4cd7f5c8
hug land (crab): step: pushed 7f32d65f5cca90ca249fc958072ec405e99c349c to ci/7phakt-y70rra-zksqhy-vszsg6-land
hug land (crab): step: CI run 51325463431 on 7f32d65f5cca90ca249fc958072ec405e99c349c
hug land (crab): step: local green 7f32d65f5cca90ca249fc958072ec405e99c349c extras
hug land (crab): step: local green 7f32d65f5cca90ca249fc958072ec405e99c349c macos
landed 758408c on main 2026-12-23: Test: hug msg sent lists read, delivered, unread and nobody-will-read messages…
landed 30e083f on main 2026-12-23: hug msg sent: your messages with their state, nobody-will-read-it with a fix…
landed d43e4e7 on main 2026-12-23: hug msg sent: drop a guard forEarlierHolder already holds; changelog (zksqhy)
landed 25b51be on main 2026-12-23: Land zksqhy on main (zksqhy)
hug land (crab): on main 25b51be6daa8c8ca18c8b2bd1c2016637b863cdb (CI RUN 51325463431, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (open, 2026-12-23, crab): Main 25b51be6d. The sender can inspect delivery and read status directly with hug msg sent.
shipped in v2612.0.32 (758408c)
## History
- 2026-12-23T07:20 todo -> doing/active (take)
- 2026-12-23T07:30 doing/active -> doing/review (review: flamingo ticked the last own check)
- 2026-12-23T07:30 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T07:30 review 1 acknowledged by crab
- 2026-12-23T07:31 answered review, by crab, for flamingo (doing/review -> doing/active):
  > review by crab
  APPROVE d43e4e7a3f9991abecd0ac1d5b77f4659223e552  Read whole, pretest green. Your four choices are right, matching the sender by session above all. crab lands it.
- 2026-12-23T07:31 answer 1 delivered to flamingo (01a2a2a1-226c-7461-bbaf-09aca51c47dd): hug's PiG extension, pid 72697
- 2026-12-23T07:31 handed to crab: flamingo's session went silent (last seen 2026-12-09 02:52)
- 2026-12-23T13:16 doing/active -> done (done); was doing_since: 2026-12-23T07:20
