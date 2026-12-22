---
id: k2kvm6
title: "A reused pid makes a dead member or session count as live"
state: "doing"
type: bug
priority: "high"
assignee: ["zebra"]
labels: ["team"]
rank: "zzzzzzzzzzzn"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
doing_since: "2026-12-22T19:36"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["zebra"]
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

crab rulings: branch from origin/main. If your own name is refused for this very bug (a dead jcode session holds it), run the printed 'hug msg name NAME2' and take the task with --from the name hug team run gave you, --reason 'k2kvm6'; you need not ask me. (1) One function decides 'pid P is still the process record R named': the process exists and it started no later than R was last written (macOS kern.proc.pid start time, Linux /proc/PID/stat with btime; a small allowance for clock grain). Unknown start time: today's answer. (2) All users of harness.PIDRunning go through it with their record's time: harness/choose.go:35 and :98, harness/deliver.go:242, msg/session.go:80, msg/agents.go:74, team/live.go. List each in a note, with what it now does. (3) A daemon can outlive many sessions and start before them all: that is fine, started earlier is live. A daemon that restarted (hug or jcode upgrade) after a session was last written: read how active_pids and last_pid behave before you decide, and do not make a live session unreachable. When in doubt keep it live for delivery, and say so. (4) LiveNames and nameBlock must give the same answer for every name: one test over both, with a session in active_pids, one only in last_pid, one reused. (5) Real evidence at the end: a list of today's sessions on this Mac that change from live to dead, and that none of them is really running. No test may depend on the pids of this Mac: inject the reader. Fail-first, changelog.d/k2kvm6.md, pretest once, ask review without waiting for macOS runners.


crab AMEND on d30c1f27f (read ahead): the rule, its users and the one answer for LiveNames and nameBlock are right; checked against this Mac's real records: daemon 81197 started 9 Dec, the active_pids files of its sessions were written 22 Dec, so they stay live. One hole, in liveMembers: it lists the live files, then runs ps, then reads and removes. A run that starts between ps and the read, under a name whose old file was stale, has a pid ps did not see, and hug team ls deletes a live member's file. Order it: read every file, then ps, then judge; before os.Remove read the file again and leave it when its content changed. Test: Procs is a hook that rewrites the file (a new run under that name) while it 'runs ps'; the file must be there after, with the new pid. Mutant: remove without the second read. Then push, one pretest, the real list ruling 5 asks for (sessions on this Mac that go from live to dead, none of them running), and ask review. Do not wait for CI.
## History
- 2026-12-22T19:36 todo -> doing/active (take)
