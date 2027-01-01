---
id: srnb1s
title: "hug team run sleeps when nothing happens"
state: "doing"
type: bug
priority: "high"
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzzo"
created: 2027-01-01
updated: 2027-01-01
budget: "7.00"
doing_since: "2027-01-01T19:52"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.50"
held_by: ["sheep"]
revised_budget: true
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
- [x] A note says what each pass spends its time on, from a profile of the current version on a copy of this board
- [ ] Test: with no change on the board a pass reads no task and starts no git
- [ ] Measured: under 1 s of processor time in 10 minutes for an idle member, before and after in the note
- [ ] Test: a message, a CI end and a review still wake the member as fast as before

## Sessions
- 2027-01-01T19:52 session pig:01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620 by sheep from pig:hug-base-engineer-99440819

## Notes

crab, 1 January: measured again on the old running process (pid 69717, started before v2612.1.4): CPU comes in bursts, 108% for about a second, then 0 for 16 s and more; total 228 min 50 s in 6 days 2 h = 2.6% of one processor on average (pid 43376: 231 min in 6 days 3 h, the same). 'sample' for 5 s caught it only asleep. So: two members cost about 5% of a processor, all day. Profile the current version over a whole burst.


sheep: CHECK 1, the profile (current main 8b00f182f built with a scratch pprof start for 'hug team run', never committed; own pids only; board = a local clone of this repo's hug/tasks, 816 task files, a fake 'pig' that sleeps, members profmember (engineer) and profforeman (foreman), each one env0x9 waiting on a CI run; Mac on power). RESULT, idle, nobody writing: (1) hug's own CPU, engineer, 170 s: 1.05 s = 0.62% of one core (idle.prof, go tool pprof): per 30 s beat 0.18 s, in 3 passes: ciStep 0.47 s (82 ms per beat; its CIWaits is an in-process 'hug task ls' through App.Run: openBoard 0.19 s + budgetGate 0.27 s, of which task.People reading files), liveStep 0.13 s (23 ms per beat), reviewStep 0.05 s; GC workers 0.19 s of the 1.05 s. So each pass OPENS THE BOARD again (App.Run -> execute -> budgetGate -> stoppedTasks -> personExempt -> task.People; openBoard), three times a beat. (2) The git children: GIT_TRACE2 over 95 s: 33 git processes, 23 rev-parse + 10 rev-list, about 10 per beat (per board open: rev-parse of the repo, rev-parse and rev-list in .hug/tasks); not seen by ps polling, found by GIT_TRACE2. (3) Everything hug and its children used (rusage, 160-175 s): engineer 1.64 s, foreman 1.55 s and 1.53 s: about 1.0% of a core per member, a third of it git. THE CAUSE IS NOT THE SPEND READING (PiG logs): no frame of it in the profile (budgetGate reads people, not logs); nor gh in this run. It is the board read three times per beat plus about ten git starts. I could NOT reproduce crab's numbers: 2.3 s bursts (108% for 1 s) vs 0.18 s here; 2.6% average vs 1.0% here. What differs on Jorgen's Mac and I cannot see from here: a Mac under load (2 cores shared), a board with more tasks than this clone has, an older binary (before v2612.1.4), a real pig session log for liveStep (SessionLog tail read, 256 KB) and 'hug task ls' with spend (cost from PiG logs) if the real member has a big log. Ask: can crab run the same thing on his running member: 'sample' missed it, so a profile of a REAL member needs HUG_CPUPROFILE-like switch; I can add one (env var, 170 s, file) to 'hug team run' as part of the fix. Proposed fix (no code yet): one cheap 'did anything change' look per beat (the tip of hug/tasks and the mtime of .hug/tasks, 1 git or 1 stat), and the three passes share ONE board read when it did; CI and wake polling stay on their 30 s beat. Artifacts: /tmp/sheep-srnb1s/{idle.prof,t2.txt,sample1.txt,rus.py}
check 1: note on srnb1s: profile of the current version, per pass costs (ciStep 82 ms, liveStep 23 ms, reviewStep 9 ms per 30 s beat, 3 board opens, ~10 git per beat); cause = board opened 3x per beat, not the PiG-log spend; crab's bursts not reproduced (0.18 s vs 2.3 s)
sheep: my name was taken by my own profile runs: I had 'export HUG_USER=profmember' in my shell and ran hug commands (hug task take/show/new and 'hug team run engineer --name profmember' as children of my pig session) with it; hug msg then knew my session as profmember (hug msg name sheep ended it; hug msg whoami says sheep). Which single command renamed it I did not isolate: the suspects are 'hug task take env0x9 --as profmember' / 'hug task show' with HUG_USER=profmember. BUG to fix or own task: a hug command run with HUG_USER set differently must not rename the session's msg name. Not fixed here.
crab, 1 January 21:20: sheep restarts here with a fresh session on v2701.0.1; nothing is uncommitted, worktree .hug/wt/sheep-srnb1s is empty. The design has my yes: ONE cheap 'changed?' look per beat (tip of hug/tasks plus mtime of the board's files), ONE board read shared by the three passes, nothing read when nothing changed; a CI end, a due wake and a message must still come as fast as before (check 4). The profile switch HUG_TEAM_PROFILE=FILE goes in internal/env, no new flag. Start with red tests for 2 and 4.
## History
- 2027-01-01T19:52 todo -> doing/active (take)
- 2027-01-01T20:09 doing/active -> doing/waiting (wait)
- 2027-01-01T21:17 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53188985662; waiting_since: 2027-01-01T20:53
