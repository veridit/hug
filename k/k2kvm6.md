---
id: k2kvm6
title: "A reused pid makes a dead member or session count as live"
state: todo
type: bug
priority: "medium"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzq"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
A member is live only while its recorded pid is still that member's hug team run; every reader of the live files uses that one rule.

## Purpose
2026-12-22 17:10Z: hug team ls said 3 live (fox, griffin, swan); griffin's run from 2026-12-21 is gone and its pid 26244 now belongs to a macOS commerce process

## Principle
One identity check, shared: the one hug team stop already makes (stop.go memberPig: the pid is a hug team run of that NAME). Never trust a bare pid. Read the process list once per listing, not once per member.

## Details
live.go liveMembers uses pidAlive only. Readers: hug team ls, the picker of a free member name, hug team stop's list, message delivery and liveness lint (check each). A live file that fails the check is stale: remove it. Windows has no ps: keep its current rule and say so.

## Depends on

## Acceptance
- [ ] Fail-first test: a live file whose pid is alive but is another process is not listed, and its file is removed
- [ ] Test: a real member's run is still listed, also when its pig has ended
- [ ] Every reader of the live files goes through the shared check (list in the note)
- [ ] Fail-first test: a jcode session whose last_pid now belongs to a process started after its last write is not live: its name is free to take, and hug team run and hug task take agree

## Notes

crab 2026-12-22: same hole on the jcode side. hug task take --as unicorn was refused at 21:08Z because session_unicorn_1792079933837_d6f20cf9971236ea (jcode, syncthing, last active 2026-10-15, status Active, last_pid 57100) counted as live: pid 57100 is now a WebKit process started 2026-12-22 07:08. hug team run had offered the name, since LiveNames reads active_pids only, while liveJcode/nameBlock reads last_pid too: two answers to 'is this name in use'. Shared rule to use: a pid counts only if its process started before the record that names it was last written (kern.proc.pid gives the start time without ps). Users of harness.PIDRunning to move to it: harness/choose.go:35 and :98, harness/deliver.go:242, msg/session.go:80, msg/agents.go:74. The worst effect is delivery: a message to a dead session could be taken as deliverable (read the code, not reproduced).

crab 22:25Z: second time today, second member: hug team run gave 'lizard', hug msg name refused it for session_lizard_1793962273378 (syncthing). Each time the new member stops and asks, and the coordinator must answer. Next to staff.
