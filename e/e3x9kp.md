---
id: e3x9kp
title: "A member on another task still hears that its CI run ended"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "000000000005"
created: 2027-01-01
updated: 2027-01-01
budget: "3.00"
---

## Goal
When a CI run ends, the member that waits on it is told the result, also when it has taken another task meanwhile.

## Purpose
On 1 January sheep heard nothing of two finished runs, one of them red; the foreman got the error messages instead.

## Principle
The one who can act is told. Parking a task and taking the next is the right thing to do, never an error.

## Details
Seen 1 January 10:31 CET, twice. sheep had 7df33r and r6ksdf parked on CI runs 53098178484 and 53098600446, and took 0rj6k2, as it should. Both runs ended. hug team run tried to resume each task for it:

    hug team run: could not wake sheep after CI run 53098600446 finished (task r6ksdf): hug task resume r6ksdf: exit 3: not taking r6ksdf: sheep is on 0rj6k2: one ticket in doing at a time

The foreman got the two messages (46fwr1, n8xk43); sheep got none, and one run was red.

Wanted: the member is told of each run that ends (task, run, green or the red jobs), whatever it is on. Is it on another task: the finished one goes back to ready for it (its wait is over), and the message says: finish or park ID, then hug task resume ID2. The foreman hears nothing unless the member is gone.

Code: where hug team run resumes after a run (huginn/internal/team, 'could not wake').

## Depends on

## Acceptance
- [ ] Test: a member with A parked on a run and B active: the run ends, the member gets one message with the task, the run and its result, and B stays active
- [ ] Test: the foreman gets no message in that case; it does when the member is gone
- [ ] Test: with no other task active the parked task is resumed as today

## Notes
