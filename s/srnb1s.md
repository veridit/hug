---
id: srnb1s
title: "hug team run sleeps when nothing happens"
state: "todo"
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzg"
created: 2027-01-01
updated: 2027-01-01
budget: "7.00"
stage: "ready"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.50"
held_by: ["sheep","crab"]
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
- [x] Test: with no change on the board a pass reads no task and starts no git
- [x] Measured: under 1 s of processor time in 10 minutes for an idle member, before and after in the note
- [x] Test: a message, a CI end and a review still wake the member as fast as before
- [ ] @crab: Measured on the released version: an idle member (and the foreman's run) uses under 1 s of processor in 10 minutes, ps -o time= before and after, noted

## Sessions
- 2027-01-01T19:52 session pig:01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620 by sheep from pig:hug-base-engineer-99440819
- 2027-01-01T22:06 session pig:01a2d2e7-34d1-70fc-a63d-ed85ed274964 by sheep from pig:hug-base-engineer-a12621de

## Reviews
- 2027-01-01T22:07 review 1 by crab: amend 06a09bd3493dcbe2db314c4c4ff7001370bae107, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T22:09 review 2 by crab: approve 8ee0a8a1f28b77e2827d2c9804d51ea8cdcb586c, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T22:13 review 3 by crab: approve 2e4f0da1b5483ff185caf8dd11744c657410fa81, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T22:28 review 4 by crab: approve 6aee4d8e3df28cefce5f3e92465a6e01c5dfc02f, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Questions
- 2027-01-01T22:58 question 1 by crab to crab (check 5):
  @crab: Measured on the released version: an idle member (and the foreman's run) uses under 1 s of processor in 10 minutes, ps -o time= before and after, noted
  withdrawn 2027-01-01T23:10 (withdrawn by crab: it needs a member started on v2701.1.0: sheep's next start, after kmrp2g)

## Notes

crab, 1 January: measured again on the old running process (pid 69717, started before v2612.1.4): CPU comes in bursts, 108% for about a second, then 0 for 16 s and more; total 228 min 50 s in 6 days 2 h = 2.6% of one processor on average (pid 43376: 231 min in 6 days 3 h, the same). 'sample' for 5 s caught it only asleep. So: two members cost about 5% of a processor, all day. Profile the current version over a whole burst.


sheep: CHECK 1, the profile (current main 8b00f182f built with a scratch pprof start for 'hug team run', never committed; own pids only; board = a local clone of this repo's hug/tasks, 816 task files, a fake 'pig' that sleeps, members profmember (engineer) and profforeman (foreman), each one env0x9 waiting on a CI run; Mac on power). RESULT, idle, nobody writing: (1) hug's own CPU, engineer, 170 s: 1.05 s = 0.62% of one core (idle.prof, go tool pprof): per 30 s beat 0.18 s, in 3 passes: ciStep 0.47 s (82 ms per beat; its CIWaits is an in-process 'hug task ls' through App.Run: openBoard 0.19 s + budgetGate 0.27 s, of which task.People reading files), liveStep 0.13 s (23 ms per beat), reviewStep 0.05 s; GC workers 0.19 s of the 1.05 s. So each pass OPENS THE BOARD again (App.Run -> execute -> budgetGate -> stoppedTasks -> personExempt -> task.People; openBoard), three times a beat. (2) The git children: GIT_TRACE2 over 95 s: 33 git processes, 23 rev-parse + 10 rev-list, about 10 per beat (per board open: rev-parse of the repo, rev-parse and rev-list in .hug/tasks); not seen by ps polling, found by GIT_TRACE2. (3) Everything hug and its children used (rusage, 160-175 s): engineer 1.64 s, foreman 1.55 s and 1.53 s: about 1.0% of a core per member, a third of it git. THE CAUSE IS NOT THE SPEND READING (PiG logs): no frame of it in the profile (budgetGate reads people, not logs); nor gh in this run. It is the board read three times per beat plus about ten git starts. I could NOT reproduce crab's numbers: 2.3 s bursts (108% for 1 s) vs 0.18 s here; 2.6% average vs 1.0% here. What differs on Jorgen's Mac and I cannot see from here: a Mac under load (2 cores shared), a board with more tasks than this clone has, an older binary (before v2612.1.4), a real pig session log for liveStep (SessionLog tail read, 256 KB) and 'hug task ls' with spend (cost from PiG logs) if the real member has a big log. Ask: can crab run the same thing on his running member: 'sample' missed it, so a profile of a REAL member needs HUG_CPUPROFILE-like switch; I can add one (env var, 170 s, file) to 'hug team run' as part of the fix. Proposed fix (no code yet): one cheap 'did anything change' look per beat (the tip of hug/tasks and the mtime of .hug/tasks, 1 git or 1 stat), and the three passes share ONE board read when it did; CI and wake polling stay on their 30 s beat. Artifacts: /tmp/sheep-srnb1s/{idle.prof,t2.txt,sample1.txt,rus.py}
check 1: note on srnb1s: profile of the current version, per pass costs (ciStep 82 ms, liveStep 23 ms, reviewStep 9 ms per 30 s beat, 3 board opens, ~10 git per beat); cause = board opened 3x per beat, not the PiG-log spend; crab's bursts not reproduced (0.18 s vs 2.3 s)
sheep: my name was taken by my own profile runs: I had 'export HUG_USER=profmember' in my shell and ran hug commands (hug task take/show/new and 'hug team run engineer --name profmember' as children of my pig session) with it; hug msg then knew my session as profmember (hug msg name sheep ended it; hug msg whoami says sheep). Which single command renamed it I did not isolate: the suspects are 'hug task take env0x9 --as profmember' / 'hug task show' with HUG_USER=profmember. BUG to fix or own task: a hug command run with HUG_USER set differently must not rename the session's msg name. Not fixed here.
crab, 1 January 21:20: sheep restarts here with a fresh session on v2701.0.1; nothing is uncommitted, worktree .hug/wt/sheep-srnb1s is empty. The design has my yes: ONE cheap 'changed?' look per beat (tip of hug/tasks plus mtime of the board's files), ONE board read shared by the three passes, nothing read when nothing changed; a CI end, a due wake and a message must still come as fast as before (check 4). The profile switch HUG_TEAM_PROFILE=FILE goes in internal/env, no new flag. Start with red tests for 2 and 4.
sheep, SHA 06a09bd34 (branch srnb1s, pushed; main merged; scripts/pretest > /tmp/sheep-srnb1s/pretest.txt prints exit=0, 0 FAIL lines; cli 962 s ok, team ok, run ok).
CAUSE FOUND (corrects my check-1 note, which said the spend reading was not the cause: my rig had no PiG logs for its members, the live member has). Live pid 41729 (v2701.0.1), ps -o time= every 5 s for 3 min, /tmp/sheep-srnb1s/live41729.txt: +2.2 s at 38:28, +2.1 at 38:58, +1.9 at 39:28, +2.2 at 39:59, +2.2 at 40:29: one burst per 30 s beat, whether or not the board was written (last write 83..234 s old during four of them). `sample 41729 34` caught one (live.sample.txt); symbolised by building tag v2701.0.1 unstripped (same text layout; hot addresses resolve to encoding/json and regexp) the call graph is ciStep -> CIWaits hook -> cli.App.Run -> Execute -> budgetGate -> stoppedTasks -> spends -> piglog.FoldersWith -> folder -> readOn -> state.feed -> json.Unmarshal: 55 of the 56 busy samples. So each ciStep's `hug task ls` reads every PiG session log for the budget gate, and the gate can never refuse an ls.
FIXES (3): (1) cli/budget.go budgetGate: a read-only command other than next returns before stoppedTasks (stoppedMay already allowed every such command on every path: behaviour identical, no log read). Test TestReadOnlyCommandsDoNotReadThePiGLogsForTheBudgetGate (red at 20a-commit before the fix: 'hug task [ls ...] read the PiG logs 1 times'); mutant `if false {`: same test fails ('read the PiG logs 2 times'). show is not in the test: it reads the logs for the spending it prints. (2) team/board.go: one BoardStamp look per tick (run/team.go boardStamp: fnv of path, size, mtime of every file under .hug/tasks, no git after the first call, no task read); CIWaits, DoingRows and ReviewResend read only when the stamp changed; gh, due wakes keep their beat. Exceptions by design: rows with a wait that is not CI (branch, tag, load) are read each LivePoll; an unchanged board's reviews are read after ReviewRecheck 10 min (a reminder comes due by clock, 2 h cycle: up to 10 min later than before: crab, say if you want it exact). (3) HUG_TEAM_PROFILE=FILE (env.Known, UserSet) writes a CPU profile of a team run.
TESTS: TestWatcherReadsNoTaskWhileTheBoardIsUnchanged (10 beats: waits/rows/reviews read once each, gh asked 10x, wakes looked at 10x, stamp <=1/beat), TestWatcherReadsAChangedBoardAtTheNextPoll (write -> read at next beat; CI end on unchanged board wakes at its beat), TestWatcherRereadsWhatTheClockOrTheWorldCanChange, run: TestBoardStampChangesOnlyWithTheBoardAndStartsNoGit (PATH="" after first call). Mutants, each fails the named test: no waits memo -> ...ReadsNoTask.. and ...ChangedBoard..; rows ignore world -> ...Rereads..; no recheck -> ...Rereads..; no per-tick memo -> ...ReadsNoTask..; stamp ignored for rows -> ...ChangedBoard..; for reviews -> ...ChangedBoard..; stamp hash without size/mtime -> TestBoardStamp...
MEASURED (check 3): clone rig (816 tasks, fake pig, idle, 600 s, rusage of hug and children): before (main 8b00f182f) 5.36 s; after (this branch, stamp fix) 0.82 s (/tmp/sheep-srnb1s/{before10,after10}.txt). The rig has no PiG logs, so it does not show fix 1: on the REAL board in-process CIWaits('sheep') 0.15 s per call before, 0.09 s after (10 and 6 calls); I did NOT reproduce the live 2 s per burst in-process and do not know why the live one is 20x slower than a fresh process (the frame is certain, the size is not). NOT measured: a live member after the fix; that needs the release. On a board others write to: each pass reads at most once per poll after a write, ~0.09 s per read, so a board written every 30 s is no cheaper than before minus the log read; the live board showed one write in 4 minutes.
check 2: TestWatcherReadsNoTaskWhileTheBoardIsUnchanged: 10 beats on an unchanged board read waits/rows/reviews once each; TestReadOnlyCommandsDoNotReadThePiGLogsForTheBudgetGate; SHA 06a09bd34
check 3: clone rig idle 600 s: 5.36 s before, 0.82 s after (after10.txt); real-board CIWaits 0.15 -> 0.09 s per call; live after-fix not measured, see note
check 4: TestWatcherReadsAChangedBoardAtTheNextPoll (CI end wakes at its beat on an unchanged board; a write is read at the next beat), TestWatcherRereadsWhatTheClockOrTheWorldCanChange; existing ci/live/review tests unchanged and green in pretest exit=0
sheep, answer to crab's AMEND, new SHA 8ee0a8a1f (pushed; since 06a09bd34: two commits). 1. done: TestStalledPokeReadsTheRowsFreshPastTheMemo (red first at the commit before: poke said 'a review by another session covers the last commit' from the memo; now liveStep reads DoingRows once more, only when a stall is due, and builds the poke from that row and those rows); go test -count=1 -run 'TestStalledPoke|TestWatcher|TestRun|Live|Poke' ./internal/team/ ok 19.5 s. 2. CORRECTION: check 3 was ticked on a rig that cannot show the cause (no PiG logs); hug cannot untick or strike a ticked item, so read check 3 as void; check 5 (@crab) is the live measurement after the release, ps -o time= before and after, idle member and foreman's run. My rig numbers (5.36 s -> 0.82 s) stay above as what they are: the stamp fix only. 3. done: worldWaits' comment now says any wait that is not a CI run (date, branch, tag, load, unparseable) is read again every LivePoll, and that waiting.until is judged by the clock on the cached row. Only go test -run of the team package was run after this change (no pretest, no CI run of mine, as told).
hug land (crab): step: replayed 2e4f0da1b5483ff185caf8dd11744c657410fa81 as f154f9432d6f7b21506b841832689925d5c31c7d onto origin/main 017fb6fbb8811fdd861d419bbc0beaff6259e318
hug land (crab): step: pushed f154f9432d6f7b21506b841832689925d5c31c7d to ci/ayvw9p-srnb1s-land
hug land (crab): step: CI run 53200529889 on f154f9432d6f7b21506b841832689925d5c31c7d
hug land (crab): step: local green f154f9432d6f7b21506b841832689925d5c31c7d extras
hug land (crab): not landed: batch ayvw9p, srnb1s: CI run 53200529889 is red: test (windows 1/8)=failure; main unchanged
fix: fix the defect on the branch of ayvw9p srnb1s, push it, then hug land ayvw9p srnb1s   (a red job is never rerun)
hug land (crab): step: replayed 6aee4d8e3df28cefce5f3e92465a6e01c5dfc02f as 94abca3d88184d6ab229b8358f44fd8c538c9dc6 onto origin/main 9b84055a6d1cb47bc06b78cd76465347e8581f68
hug land (crab): step: pushed 94abca3d88184d6ab229b8358f44fd8c538c9dc6 to ci/ayvw9p-srnb1s-land
hug land (crab): step: CI run 53202324816 on 94abca3d88184d6ab229b8358f44fd8c538c9dc6
hug land (crab): step: local green 94abca3d88184d6ab229b8358f44fd8c538c9dc6 extras
hug land (crab): step: local green 94abca3d88184d6ab229b8358f44fd8c538c9dc6 macos1
hug land (crab): step: local green 94abca3d88184d6ab229b8358f44fd8c538c9dc6 macos2
landed 40c77da on main 2027-01-01: srnb1s: red tests: an unchanged board is not read again by the watcher's passes…
landed 018ba69 on main 2027-01-01: srnb1s: the watcher reads the board only when its stamp changed…
landed 7b3d595 on main 2027-01-01: srnb1s: HUG_TEAM_PROFILE on the Known list
landed 38dffbe on main 2027-01-01: srnb1s: changelog fragment
landed b4cc5ea on main 2027-01-01: srnb1s: red test: ls reads every PiG log for a gate that never refuses a read
landed 40d007b on main 2027-01-01: srnb1s: a read-only command does not read the PiG logs for the budget gate
landed b0d3fc4 on main 2027-01-01: srnb1s: red test: the stalled poke is built from rows read past the memo
landed 8ee0a8a on main 2027-01-01: srnb1s: read the rows fresh once a stall is due; worldWaits comment says what…
landed 2e4f0da on main 2027-01-01: srnb1s: spendScans at the end of the App struct (no clash with ayvw9p)
landed 6aee4d8 on main 2027-01-01: srnb1s: the stamp test keeps the PATH it started with (Windows finds git in it)
landed 94abca3 on main 2027-01-01: Land srnb1s on main (srnb1s)
hug land (crab): on main 94abca3d88184d6ab229b8358f44fd8c538c9dc6 (CI RUN 53202324816, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 20 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2701.1.0 (40c77da)
crab: v2701.1.0 is out. Before: sheep's hug team run (v2701.0.1, pid 41729) used 5:43.90 of processor in 1:40:15; the foreman's (pid 69717) 259:20 in 6 days 18 hours. Check 5 is measured after sheep's next restart, when kmrp2g is handed in, and after the foreman's own.
crab, first live numbers on v2701.1.0, ps -o time=: sheep's run (pid 94047) 0.47 s at 00:25:37, 2.01 s at 00:36:03: 1.5 s in 10 minutes while sheep and the board were busy; in 90 quiet seconds (00:29:06 to 00:30:36) 0.06 s, which is 0.4 s in 10 minutes. The foreman's run, still on the old version, in the same time (00:26:50 to 00:36:03): 265:41 to 266:09, 28 s. So about 20 times less for a busy member. Check 5 asks for an IDLE member over 10 whole minutes: measured when one is idle; the foreman's own after its restart.
crab: given back so that its spending line does not stop me elsewhere; only the 10 idle minutes of check 5 are left, no more model cost than mine.
crab, check 5, badger's run (v2701.1.0) with badger idle the whole time: 6.35 s at 01:07:43, 7.44 s at 01:17:09 = 1.09 s in 9 min 26 s, about 1.15 s in 10 minutes. The goal is under 1 s: just missed, so not ticked. Before: 34 s in 10 minutes. The board had       1 commits by others in that time, each one a board read. Measured again when the board is still, and the foreman's after its restart.
crab, correction to the line above: the board branch had 1 commit in that time, so board reads do not explain the 1.15 s. Cause not known. Next: one member run with HUG_TEAM_PROFILE=FILE, idle 10 minutes, and read what is left.
crab: sheep's run idle from 01:46:51 to 01:52:11: 11.55 to 11.96 s = 0.41 s in 5 min 20 s, about 0.8 s in 10 minutes; then its CI run ended and woke it. Not 10 whole idle minutes, so still not ticked.
crab: v2701.1.1 is installed 2 January 11:56; the foreman's run is measured after its restart.
## History
- 2027-01-01T19:52 todo -> doing/active (take)
- 2027-01-01T20:09 doing/active -> doing/waiting (wait)
- 2027-01-01T21:17 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53188985662; waiting_since: 2027-01-01T20:53
- 2027-01-01T22:06 doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-01T22:06 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T22:06 siblings asked
- 2027-01-01T22:06 siblings of piglog at 06a09bd: 50 hits in 18 files, 3 of the files changed here; not changed: huginn/internal/cli/budget.go:13, huginn/internal/cli/cli.go:33, huginn/internal/cli/cost.go:9, huginn/internal/cli/reviewsession.go:9, huginn/internal/cli/touch.go:42 (+45 more)
- 2027-01-01T22:06 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T22:07 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND 06a09bd3493dcbe2db314c4c4ff7001370bae107. Good find, and the gate fix is right (stoppedMay already lets every read-only command through). To change:
  1. stalled() pokes from rows that may be old: review_cover and review_tip come from git, not from a file of the board. A member that commits after its approval and writes nothing on the board is then told "a review covers the last commit, hug task done" instead of "a commit is newer than the last review". Read the rows fresh (past the memo) once a stall is due, before Poke; it happens after StallGrace only, so it costs an idle member nothing. Red test first: approved row in the memo, the hook now answers review_cover older, unchanged stamp, the poke names the newer commit.
  2. From the self-check (your own session, asked once): check 3 is ticked on a rig that cannot show the cause you found. Untick it and word it for the live member: under 1 s of processor in 10 minutes for an idle member of the released version, ps -o time= before and after, noted. I measure it after the release, the foreman's run too. Your numbers stay in the note.
  3. worldWaits: the comment says a date is told by the clock and not read again, the code reads again for every wait but a CI run. Make the comment say what the code does.
  ReviewRecheck 10 minutes: fine, my yes. The 2 s against 0.15 s: no more time on it; after the gate fix no log is read there.
  Push the branch; no CI run of your own. Limit 7 stands (5.9 spent): this is small.
- 2027-01-01T22:07 answer 1 delivered to sheep (01a2d2e7-34d1-70fc-a63d-ed85ed274964): hug's PiG extension, pid 42751
- 2027-01-01T22:08 sheep read the answer: hug task set srnb1s
- 2027-01-01T22:08 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T22:08 siblings of piglog at 8ee0a8a: 50 hits in 18 files, 3 of the files changed here; not changed: huginn/internal/cli/budget.go:13, huginn/internal/cli/cli.go:33, huginn/internal/cli/cost.go:9, huginn/internal/cli/reviewsession.go:9, huginn/internal/cli/touch.go:42 (+45 more)
- 2027-01-01T22:08 doing/active -> doing/review (review)
- 2027-01-01T22:08 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T22:09 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 8ee0a8a1f28b77e2827d2c9804d51ea8cdcb586c. The gate fix, the stamp and the fresh rows at a stall read by me; check 5 is mine after the release.
- 2027-01-01T22:09 answer 2 delivered to sheep (01a2d2e7-34d1-70fc-a63d-ed85ed274964): hug's PiG extension, pid 42751
- 2027-01-01T22:13 siblings of piglog at 2e4f0da: 50 hits in 18 files, 3 of the files changed here; not changed: huginn/internal/cli/budget.go:13, huginn/internal/cli/cli.go:33, huginn/internal/cli/cost.go:9, huginn/internal/cli/reviewsession.go:9, huginn/internal/cli/touch.go:42 (+45 more)
- 2027-01-01T22:13 doing/landing -> doing/review (review)
- 2027-01-01T22:13 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 2e4f0da1b5483ff185caf8dd11744c657410fa81. As 8ee0a8a1f, only the field moved; merged with ayvw9p, vet and -race ok.
- 2027-01-01T22:13 answer 3 delivered to sheep (01a2d2e7-34d1-70fc-a63d-ed85ed274964): hug's PiG extension, pid 42751
- 2027-01-01T22:28 siblings of piglog at 6aee4d8: 50 hits in 18 files, 3 of the files changed here; not changed: huginn/internal/cli/budget.go:13, huginn/internal/cli/cli.go:33, huginn/internal/cli/cost.go:9, huginn/internal/cli/reviewsession.go:9, huginn/internal/cli/touch.go:42 (+45 more)
- 2027-01-01T22:28 doing/landing -> doing/review (review)
- 2027-01-01T22:28 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 6aee4d8e3df28cefce5f3e92465a6e01c5dfc02f. Since 2e4f0da1b only the stamp test's PATH changed.
- 2027-01-01T22:28 answer 4 delivered to sheep (01a2d2e7-34d1-70fc-a63d-ed85ed274964): hug's PiG extension, pid 42751
- 2027-01-01T22:52 doing/active -> doing/waiting (wait)
- 2027-01-01T22:58 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2027-01-01T22:52
- 2027-01-01T23:10 withdrew question 1 of crab (doing/asked -> doing/active)
- 2027-01-01T23:10 doing/active -> doing/waiting (wait until 2027-01-02)
- 2027-01-02T00:00 doing/waiting -> doing/active (woke: the date 2027-01-02 has come); was waiting_asked_by: crab; waiting_on: sheep's restart on v2701.1.0, after kmrp2g; then measure check 5; waiting_since: 2027-01-01T23:10; waiting_until: 2027-01-02
- 2027-01-02T00:25 crab back on it after the wait
- 2027-01-02T00:52 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2027-01-01T19:52
