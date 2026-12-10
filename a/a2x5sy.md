---
id: a2x5sy
title: "How a reviewer approves: plain words or hug task approve"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzs3"
created: 2026-11-27
updated: 2026-11-27
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-08T21:34"
---

## Goal
Jørgen decides how a reviewer tells hug a task is approved: plain words in the answer, or a command.

## Purpose
After an approval hug tells the coordinator to ship, so a wrong reading ships unreviewed work or stalls approved work.

## Principle
The question is about review, not releasing; the release grouping is 75mxf3.

## Details
WHAT THIS IS ABOUT (Jørgen 2026-12-08: unclear)
It is about review, not about releasing hug. When a reviewer answers a task, hug reads the answer and decides: approved (it then tells the coordinator 'ship it') or changes wanted.
Today: an answer is an approval only when every part of it is one of: looks right, looks good, approved, approve, lgtm, ok, okay, yes, ship it.
Example: 'looks right' approves. 'looks right, but rename X' asks for a change. 'fine by me' asks for a change, because 'fine' is not on the list.
The alternative: the reviewer runs hug task approve ID to approve; any written answer is a change request.

WHY THIS TICKET IS CALLED A RELEASE TICKET
Until 75mxf3 lands, crab asks one question per release on a ticket named after the release. Jørgen's point (a release should be an automatic group of its done tickets) is recorded on 75mxf3: hug already stamps done_release on each done ticket from the git tag (103 tickets have it), and 75mxf3 now shows that as the group instead of a hand-made ticket.

Shipped: erv680 in v0.7.117 (main c54b3324).

## Depends on

## Acceptance
- [x] Jørgen chooses how a reviewer approves: the answer words as today, or an explicit hug task approve ID

## Questions
- 2026-11-27T06:43 question 1 by crab to jhf (check 1):
  v0.7.117 is installed. After a review, hug now tells the coordinator to ship once the reviewer's answer approves. Today an answer approves when all it says is 'looks right', 'ok', 'lgtm', 'yes' or similar; anything more ('looks right, but rename X') counts as a change request. Keep it like that, or have reviewers type an explicit 'hug task approve ID'? Reply 'words' or 'approve'.
  answered 2026-12-08T10:57 by jhf:
    I don't understand this ticket entirely - this is about the process of releasing hug? And are you suggesting a changelog of sorts, in a ticket, in addition to the done tickets? Isn't this truly a tag on the doen items of a release, so it becomes an auto group?
- 2026-12-08T11:09 question 2 by crab to jhf (check 1):
  When a reviewer answers a task, should plain words approve it (today: 'looks right', 'ok', 'lgtm' approve; 'looks right, but rename X' asks for a change), or only an explicit command, hug task approve ID? Reply 'words' or 'command'.
  answered 2026-12-08T21:34 by jhf:
    Who is this for - agents or humans - an AI reviewer probably changes the whole ticket appropriately, i.e. check of the review acceptance test? Don't need a special concept for that?

## Notes


check 1: Jørgen 2026-12-08: no special concept. The question was for both humans and agents. An agent reviewer changes the ticket itself (ticks a check, edits, notes), and a person answers in words as today. So there is no hug task approve; the approval words stay as v0.7.117 shipped them (huginn/internal/task/step.go:220).
check 1: Jørgen 2026-12-08: no special concept. The question was for both humans and agents. An agent reviewer changes the ticket itself (ticks a check, edits, notes), and a person answers in words as today. So there is no hug task approve; the approval words stay as v0.7.117 shipped them (huginn/internal/task/step.go:220).
check 1: Jørgen 2026-12-08: no special concept. The question was for both humans and agents. An agent reviewer changes the ticket itself (ticks a check, edits, notes), and a person answers in words as today. So there is no hug task approve; the approval words stay as v0.7.117 shipped them (huginn/internal/task/step.go:220).
Reflection (open, 2026-12-08, crab): Asking 'words or command' hid the real question of who reviews. Jørgen answered by rejecting the new concept: ask from the outcome, not the mechanism.
## History
- 2026-11-27T06:43 todo -> todo/design (ask)
- 2026-12-08T10:57 answered design (check 1), by jhf, for crab (todo/design -> todo/ready):
  > v0.7.117 is installed. After a review, hug now tells the coordinator to ship once the reviewer's answer approves. Today an answer approves when all it says is 'looks right', 'ok', 'lgtm', 'yes' or similar; anything more ('looks right, but rename X') counts as a change request. Keep it like that, or have reviewers type an explicit 'hug task approve ID'? Reply 'words' or 'approve'.
  I don't understand this ticket entirely - this is about the process of releasing hug? And are you suggesting a changelog of sorts, in a ticket, in addition to the done tickets? Isn't this truly a tag on the doen items of a release, so it becomes an auto group?
- 2026-12-08T10:57 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T10:57 answer 1 acknowledged by crab
- 2026-12-08T11:09 crab read the answer: hug task set a2x5sy
- 2026-12-08T11:09 todo/ready -> todo/design (ask)
- 2026-12-08T21:34 answered design (question 2, check 1), by jhf, for crab (todo/design -> todo/ready):
  > When a reviewer answers a task, should plain words approve it (today: 'looks right', 'ok', 'lgtm' approve; 'looks right, but rename X' asks for a change), or only an explicit command, hug task approve ID? Reply 'words' or 'command'.
  Who is this for - agents or humans - an AI reviewer probably changes the whole ticket appropriately, i.e. check of the review acceptance test? Don't need a special concept for that?
- 2026-12-08T21:34 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T21:34 answer 2 acknowledged by crab
- 2026-12-08T21:34 crab read the answer: hug task check a2x5sy 1 "Jørgen 2026-12-08: no special concept. The question was for both humans and agents. An agent reviewer changes the ticke…"
- 2026-12-08T21:34 todo/ready -> doing/active (take with n7jbmx)
- 2026-12-08T21:34 doing/active -> doing/review (review)
- 2026-12-08T21:34 doing/review -> done (done); was doing_since: 2026-12-08T21:34; doing_with: n7jbmx; review_by: crab; review_since: 2026-12-08T21:34
