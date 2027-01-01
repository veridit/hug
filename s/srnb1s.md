---
id: srnb1s
title: "hug team run sleeps when nothing happens"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzw"
created: 2027-01-01
updated: 2027-01-01
budget: "5.00"
---

## Goal
A hug team run with an idle or busy member uses next to no processor while nothing on the board changes.

## Purpose
Measured 31 December on Jorgen's Mac on battery: each of two hug team run processes used 11.6 s of processor time in 150 s (a burst of about 2.3 s every 30 s), 226 and 230 minutes in six days, with nobody writing. The Mac was losing 24 W at the time; every team member adds one more such process.

## Principle
Ask only when something has changed: the board's tip, a file's time. Waking a member as quickly as today stays.

## Details
The 30 s beat is CIPoll (huginn/internal/team/ci.go:18), others in that loop not ruled out. What the 2.3 s goes to is NOT known: the running processes are from before v2612.1.4, the binary has no symbols, and 'hug task ls --state doing --mine --jsonl' as a command of its own costs 0.1 s (once 2.4 s, the first time, not repeated). So first: a profile of the current version, then the fix. tyc8f8 adds a read of the todo list to the same beat (0.09 s as a command). Look also at what child processes it starts (git).

## Depends on

## Acceptance
- [ ] A note says what each pass spends its time on, from a profile of the current version on a copy of this board
- [ ] Test: with no change on the board a pass reads no task and starts no git
- [ ] Measured: under 1 s of processor time in 10 minutes for an idle member, before and after in the note
- [ ] Test: a message, a CI end and a review still wake the member as fast as before

## Notes

crab, 1 January: measured again on the old running process (pid 69717, started before v2612.1.4): CPU comes in bursts, 108% for about a second, then 0 for 16 s and more; total 228 min 50 s in 6 days 2 h = 2.6% of one processor on average (pid 43376: 231 min in 6 days 3 h, the same). 'sample' for 5 s caught it only asleep. So: two members cost about 5% of a processor, all day. Profile the current version over a whole burst.
