---
id: xgnv9c
title: "An acknowledged answer is announced again, weeks later"
state: todo
type: feature
priority: "medium"
assignee: []
labels: []
rank: "zzzzzzzzzzzt"
created: 2026-12-22
updated: 2026-12-22
---

## Goal
An answer is announced until its asker has it, and never after they acknowledged it or the task is done.

## Purpose
crab 2026-12-22 17:36Z: 'jhf answered your question on q2adr8' arrived as news. He answered on 2026-11-20, the answer was delivered and acknowledged that minute, and the task closed. It cost a lookup, and old news hides new answers.

## Principle
One notion of 'seen' for every kind of item: the receipt. No second rule that disagrees with it. An answer nobody acknowledged is still announced, however old.

## Details
Cause (origin/main e36db35e3): scanAnswers (huginn/internal/task/answer.go) clears an answer only on 'NAME read the answer' (readLine, written by markRead when the asker writes on the task). It ignores 'answer N acknowledged by NAME' (receipt.go), so show --json has receipt.state acknowledged and answer still set. boardcue.go says it again once RepeatEvery (24 h) has passed. Count on hug's board by scratch/crab-ans.py: 62 tasks whose newest answer to someone else has no read line, 21 of them acknowledged. Check that Outcome (what the asker did with the answer) still works when the acknowledgement comes first, and that requests, reviews and outcomes do not have the same split.

## Depends on

## Acceptance
- [ ] Test, failing first: q2adr8's History (answered, delivered, acknowledged, done) gives no unread answer and no recall cue
- [ ] Test: an answer that is delivered but not acknowledged is still announced; a later answer on the same task is announced
- [ ] Test: the coordinator still hears the outcome when the asker acknowledged first and acted afterwards

## Notes

crab 17:44Z: two more in ten minutes: byj479 (jhf's tick, task done) and an OUTCOME, 'iwazaru acted on jhf's answer on 34r1ft', also from November. So the family is answers and outcomes; boardcue's 'answered' line needs the same end as 'answer'.
