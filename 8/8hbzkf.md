---
id: 8hbzkf
title: "'It may be hung' is told about a member whose tests are running"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzz9"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["goat","crab"]
done_at: "2026-12-22T21:52"
done_release: "v2612.0.25"
---

## Goal
The coordinator hears 'may be hung' only when no process under the member's open tool call is working.

## Purpose
2026-12-22: droid was reported as hung twice (21:06Z after 16m, 21:31Z after 20m) while scripts/pretest was running; a real pretest takes 20 to 40 min on a busy Mac. Each false alarm costs the coordinator a look and teaches it to ignore the real one.

## Principle
Judge by work done, not by time or by command name. Never kill or interrupt anything here. A tool call whose processes are all idle is still reported, at the same time as today.

## Details
huginn/internal/team/liveness.go:148. Walk the process tree under the member's pig (sysctl on macOS and /proc on Linux, no ps per process) and sum its CPU time at each look; the sum grew by more than noise since the last look = working. A child that ended also counts as a change. Watch out: a wait loop (sleep, gh run watch) uses almost no CPU, so say what it is waiting in ('idle in: gh run watch 123') instead of 'may be hung'.

## Depends on

## Acceptance
- [x] Fail-first test: a tool call whose child process uses CPU past the limit is not reported
- [x] Test: a tool call whose processes are all idle past the limit is reported once, naming the idle command

## Notes

crab 21:52Z, second cause: the Mac was asleep. The 21:31Z alarm said 20m0s, but pmset -g log shows sleep 21:20:39Z to 21:31:24Z ('Software Sleep'), so about 9 minutes were awake time. Count awake time (a monotonic clock that stops in sleep), not wall time, before judging. Add a test with a clock that jumps.

crab rulings: branch from origin/k2kvm6 (9e04f2a18, approved, lands next: it adds Config.Procs and harness/procstart.go next to what you need), merge origin/main once it is in. (1) At each look (once a minute) read the member's process tree once and keep, per process, its CPU time; 'working' = the tree's total grew since the last look by more than 1% of the awake time between them, or a process in it ended or started. Read CPU time as harness/procstart.go reads the start time (kern.proc / proc_pidinfo on macOS, /proc/PID/stat on Linux), through one injected reader. Windows or no reading: today's rule. (2) The silence that counts is time with no work, measured on a clock that stops while the Mac sleeps. Go's monotonic clock does that on macOS; on Linux too (CLOCK_MONOTONIC); say in the note how you checked. A jump of the wall clock between two looks adds at most one look's length. (3) Working: say nothing. Idle for HangGrace: tell once, with what it waits in: the leaf command, cut to 100 characters ('idle for 15m in: sleep 40'). (4) A poll loop looks idle and is worth telling: name the loop's whole command, and add 'fix: hug task wait ID --run CMD' if that command exists; else hug task show ID as today. (5) No kill, no restart here. Tests: busy child, idle child, child that ends, sleep of 20 minutes, no reader. Fail-first, changelog.d/8hbzkf.md, pretest once, ask review; do not wait for CI.


crab AMEND on your first push (read ahead): the reader, the injected tree, the clock that adds at most one look and the messages are right. Two things, the first is my own ruling's fault. (1) 'A process started or ended = working' hides every poll loop: 'sleep 40' is a new process at each look, so 'while ! gh run view; do sleep 40; done' is never told, though ruling 4 wants it. Drop that rule and count CPU including reaped children: per process own time plus the time of children it has waited for (Linux /proc/PID/stat cutime+cstime, fields 16 and 17; macOS proc_pid_rusage ri_child_user_time/ri_child_system_time through the same proc_info call), so a child that ends moves its CPU to its parent and the tree's sum only grows; a new process counts by the CPU it has used. If macOS does not give it that way, say what it does give and fall back to: ended or started counts only when CPU also passed the 1%. Tests: a loop whose sleep has a new pid at every look and 0.3 s of CPU a minute is told at 15; many short busy children, none alive at two looks, is not. (2) The pig has long-lived children that are not the tool call: on this Mac node-cell, a Go cell runner, 'hug mcp' and 'npm exec @playwright/mcp', the last with children of its own. waitingIn takes the deepest leaf, so it would name playwright, not 'sleep 40', and their CPU counts as the tool's work. Look only at the subtrees of the pig's direct children that started at or after the tool call opened (harness.ProcStart, with its grain); if there is none, the whole tree without naming a command. Test with such a neighbour, deeper and with 5% CPU. Then one pretest, push, ask review.
crab 00:22Z read 1676860af ahead: right. Reaped children's CPU on both systems, only what started with the call, and the neighbour is out of the name and the sum. Nothing to change. One thing I want in the evidence: the macOS reading against a real process (a busy child of about 1 s: ProcTree's CPU within a factor of two of what 'ps -o time' says), since a wrong tick unit would pass every fake. When the pretest is green: tick 1-2, ask review with this SHA.
check 1: fail-first 1199a1ae8 (ci/8hbzkf-failfirst): TestRunDoesNotCallAToolCallHungWhileAChildUsesCPU failed 'told "hug team run: wren has a tool call open and its session log has not grown for 15m0s (bash: scripts/pretest)... it may be hung" after 40 minutes of a child at 17% CPU'. Fixed in 6d7dc028a: same test passes; scripts/pretest exit 0 (team, harness, repocheck ok).
check 2: TestRunTellsOnceOfAToolCallWhoseProcessesAreAllIdle and TestRunTellsOfAPollLoopWhoseSleepHasANewPidAtEveryLook: once, at 15m, 'idle for 15m in: sleep 40 (under: bash -c while ! gh run view 123...)', fix: hug task show. 11 mutants each killed by a named test (nocpu->DoesNotCall..ChildUsesCPU/ShortBusyChildren; nocap->CountsOneLookForAWallClockJump; nofirstcap->..LogOlderThanTheFirstLook; nologreset->CountsALogThatGrows; noread->WithNoTreeReading; noroot->TellsTheCoordinatorOfAToolSilentForFifteenMinutes; nocut->CutsTheIdleCommand; nofilter->LooksOnlyAtTheProcessesThatStarted; nofallback/noname->LooksAtTheWholeTree; nochild->ProcTreeCountsTheTimeOfChildren).
goat: 6d7dc028a pushed to 8hbzkf and ci/8hbzkf (CI not waited for). scripts/pretest exit 0 on it (first run failed repocheck timing.Budget on my harness tests; fixed). macOS CPU reading vs ps: 'ProcTree CPU 1.579506916s, ps time 1.58s' (TestProcTreeCPUAgreesWithPsWithinAFactorOfTwo, passes -count=5). macOS uses proc_info(336) PIDRUSAGE/RUSAGE_INFO_V1 with child times, ticks/hw.tbfrequency. Monotonic clock: runtime sys_darwin.go imports mach_absolute_time for nanotime (read, not slept-tested); Linux CLOCK_MONOTONIC not checked in source; the code adds min(now.Sub, LivePoll) per look so a wall jump counts one look either way. Linux reader (/proc cutime/cstime, btime start) only compiled (GOOS=linux go vet), not run here: CI runs it. Notes: no 'hug task wait --run' exists (grep), fix line is hug task show. First look at a silence credits min(now-logAt, LivePoll). Not merged with main: k2kvm6 not yet in origin/main. Mutants run with source restored after each.
hug land (crab): step: replayed 6d7dc028a758a985f6f40b72219b4d6906686390 as 9246c7586e596de18cd4b7e043cbfb493bbf116f onto origin/main 28e42af284d400dd085cea72cc4418ffac950e5c (pretest ok)
hug land (crab): step: pushed 9246c7586e596de18cd4b7e043cbfb493bbf116f to ci/qv0wy1-8hbzkf-land
hug land (crab): step: CI run 51214432634 on 9246c7586e596de18cd4b7e043cbfb493bbf116f
hug land (crab): not landed: batch qv0wy1, 8hbzkf: CI run 51214432634 is red: test (ubuntu 2/4)=failure; main unchanged
fix: fix the defect on the branch of qv0wy1 8hbzkf, push it, then hug land qv0wy1 8hbzkf   (a red job is never rerun)
hug land (crab): step: replayed bcaff0cc8226267142eecd93589aefdaffc0c25e as 78ba5ca9914f2c27f69d609d6f022bdc818bf700 onto origin/main 634ffe6900d9123ca0254a69f3354f736f3fba07 (pretest ok)
hug land (crab): step: pushed 78ba5ca9914f2c27f69d609d6f022bdc818bf700 to ci/qv0wy1-8hbzkf-land
hug land (crab): step: CI run 51218935815 on 78ba5ca9914f2c27f69d609d6f022bdc818bf700
hug land (crab): on main 78ba5ca9914f2c27f69d609d6f022bdc818bf700 (CI RUN 51218935815, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 348a56f on main 2026-12-22: 8hbzkf: 'may be hung' only when no process under the tool call works
landed 1676860 on main 2026-12-22: 8hbzkf: count reaped children's CPU; look only at what started with the tool…
landed 6d7dc02 on main 2026-12-22: 8hbzkf: ProcTree's CPU against ps -o time; timing.Budget on the harness tests
landed bcaff0c on main 2026-12-22: 8hbzkf: the ps comparison allows for Linux's whole-second ps
landed 78ba5ca on main 2026-12-22: Land 8hbzkf on main (8hbzkf)
Reflection (open, 2026-12-22, crab): A test that compares with a system tool must allow for how that tool rounds on each OS: Linux ps prints whole seconds. Reader code for another OS can be run here in a container before CI.
shipped in v2612.0.25 (348a56f)
## History
- 2026-12-22T20:06 todo -> doing/active (take)
- 2026-12-22T20:37 doing/active -> doing/review (review: goat ticked the last own check)
- 2026-12-22T20:37 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T20:37 review 1 acknowledged by crab
- 2026-12-22T20:38 answered review, by crab, for goat (doing/review -> doing/active):
  > review by crab
  APPROVE 6d7dc028a758a985f6f40b72219b4d6906686390 read whole; the macOS reading agrees with ps, the silence is idle awake time of what the call started, and a poll loop is still told once. The Linux reader has only been compiled here: the land's Ubuntu jobs run it. Lands with qv0wy1 after the running batch.
- 2026-12-22T20:38 answer 1 delivered to goat (01a2a038-05fb-77eb-910b-46121772afef): hug's PiG extension, pid 67563
- 2026-12-22T20:38 handed to crab: goat's session went silent (last seen 2026-12-12 13:24)
- 2026-12-22T21:14 doing/active -> doing/review (review)
- 2026-12-22T21:14 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE bcaff0cc8226267142eecd93589aefdaffc0c25e: 6d7dc028a as reviewed, plus one test-only commit of mine: TestProcTreeCPUAgreesWithPsWithinAFactorOfTwo failed on Ubuntu because Linux's ps prints whole seconds (0.63 s read as 0 s, CI 51214432634). Run natively in ubuntu:jammy arm64, three times: ProcTree 2.8 s, ps 2 s; the other reader tests and the team tests pass there too. No product code changed.
- 2026-12-22T21:52 doing/active -> done (done); was doing_since: 2026-12-22T20:06
