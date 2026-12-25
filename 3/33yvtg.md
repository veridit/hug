---
id: 33yvtg
title: "Finished work without a review marker is poked to a review"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
---

## Goal
When the last piece of a task is done, hug asks for a review, unless the task clearly shows that one was made of this work.

## Purpose
Jørgen 2026-12-25 16:22Z: 'And certianly some poke's should be about code review or review in general - after the last piece of the task is done, unless there is a clear marker in the task review was done.'

## Principle
The marker is a fact on the task, read without a model: who reviewed, which commit, the verdict. The one who did the work cannot set it for their own work. A poke names the task, the commit and the next command. Reuse the review and answer commands; no second kind of review.

## Details
Exists: ticking the last own check moves a member's task to review by the coordinator (5yh7hr, autoreview.go), and an answer APPROVE SHA is the marker. Gaps: the coordinator's own tasks never enter review; a board without a coordinator has no reviewer; done does not ask for a marker; a commit made after the approval is not covered by it. Counted read-only 2026-12-25, tasks closed in December with no sign of a review in their text: hug 30 of 217 (23 of them with commits on main), Seid 25 of 203; a generous count, since any answered question counted as a sign. Proposal: (1) marker = the newest APPROVE, by another name than the assignee, naming a commit that contains the task's last code commit; for work without code, an answer by another name after the last tick. (2) Trigger: the last own check is ticked, or done is run, and the marker is missing or older than the work. (3) To whom: the coordinator; for the coordinator's own work another live member, else a fresh session that sees the goal, the checks and the diff, not the author's reasoning. (4) done by the owner of the board counts as the review. (5) What the reviewer is asked: is each check really met, what was passed over, are there sibling cases (d4tcja), is anything waived (8vw5fy).

## Depends on

## Acceptance
- [ ] A design note settles what the marker is, who reviews the coordinator's own work, and whether done refuses or only pokes; approved by the board's owner
- [ ] Test: last check ticked with no marker, one poke to the reviewer with task, commit and command; with a marker covering the last commit, none
- [ ] Test: a commit after the approval makes the marker too old, and the poke says so; the author's own approval does not count
- [ ] Live: a coordinator's own finished task got a review by another session through the poke

## Notes
