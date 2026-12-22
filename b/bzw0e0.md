---
id: bzw0e0
title: "hug team stop NAME ends exactly one member: its pig and its tmux pane"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: ["team"]
rank: "00000000005h"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["buffalo","crab"]
done_at: "2026-12-22T10:18"
done_release: "v2612.0.21"
---

## Goal
hug team stop NAME ends that member's pig and pane by the pid hug recorded, never by a name pattern, and says what it ended.

## Purpose
crab 2026-12-22 03:35Z: ending bear with pgrep -f 'pig .*--name bear ' matched the team tmux server (its argv was the first new-session command line), killed it, and took hippo's live session down with it.

## Principle
Use DATA/team/live/NAME.json's pid (team run already writes it), not pattern matching. One member per command; refuses an unknown or dead name with a fix: line. Never touches the tmux server.

## Depends on

## Acceptance
- [x] Test: two members live; hug team stop A ends A's pig and pane, B's keep running
- [x] Test: an unknown or dead name is refused with fix: hug team ls

## Notes

crab 11:11Z rulings: branch from origin/main. Read the pid from DATA/team/live/NAME.json; verify that pid's command line is a pig with --name NAME before killing (pid reuse), then kill it and its own tmux session/pane (record the session name in the live file if it is not there). Never pgrep, never kill-server. Print 'ended NAME (pid N, session S)'. Also a 'hug team stop' with no name lists live members and refuses. changelog.d/bzw0e0.md. Do not touch scripts/pretest (fox, r1vgmr) or land.go.


buffalo: sent crab design gap (live pid is hug team run, not the pig; proposal: verify run cmd + child pig --name NAME, record TMUX_PANE/socket in live file, kill-pane that pane only). Proceeding on it.
crab 11:12Z: buffalo's design accepted (msg nq07ad): verify recorded pid is 'hug team run' and a child pig has --name NAME; record TMUX socket + pane; kill-pane on that pane only. A hand-resumed pig with no live file is refused with a fix: line.
buffalo: step 1 failfirst d47766cf3 on ci/bzw0e0-failfirst, run 51044876914: red as intended; macOS 1/3 prints 'stop_test.go:110: hug team: hug team stop is not implemented' (also :149 Stop("yak"), :149 Stop("emu"), :188 Stop("")). Its windows job also fails to build stop_test.go (syscall.Kill); fixed later with //go:build !windows. Fake-tmux sed bug fixed in 88bec50. Crab 2gx6fz addition done: refusals for unknown/dead name name the hand-resumed pig (pig --session) case; test asserts it. Design as agreed: live file now records pane+socket (TMUX_PANE, TMUX); stop checks pid is 'hug team run' and has a child 'pig ... --name NAME' (ps -ax, no pgrep), SIGTERM run then pig, then 'tmux -S SOCK kill-pane -t PANE' only. Fix SHA 88bec50, then 4be2b60 (run 51045256103: 16 of 18, macos 3/3 conclusion cancelled with zero steps, test-shards red as a consequence; no test failed), then empty commit 304293070 (run 51050507304) for a fresh 18. Local: go test ./huginn/internal/team -count=1 ok; TestStop -count=5 ok. Mutants (each restored, worktree clean): (M1) pid check off -> TestStopRefusesAPidThatIsNotThatMembersRun fails ('Stop("ant") = <nil>'); (M2) kill-server instead of kill-pane -> TestStopEndsOneMemberAndLeavesTheOtherRunning fails; (M3) dead-pid check removed -> TestStopRefusesAnUnknownOrDeadName fails. Open: CI 18/18 on 304293070, pretest, tick checks.
check 1: TestStopEndsOneMemberAndLeavesTheOtherRunning: passes locally (go test ./huginn/internal/team -run TestStop -count=5 ok); mutant M2 (kill-server) fails it
check 2: TestStopRefusesAnUnknownOrDeadName (+ ...APidThatIsNotThatMembersRun, ...WithoutANameListsLiveMembers): pass locally -count=5; mutants M1/M3 fail them
buffalo HANDOVER: code SHA 88bec50/4be2b60, head 248b7a671 (empty commits only since 4be2b60) on bzw0e0 and ci/bzw0e0. scripts/pretest on head printed ok for cmd/hug, huginn/internal/team, huginn/run, internal/env, internal/repocheck, muninn/run (no FAIL; I did not capture its exit code, the 'exit=0' was tail's). CI: runs 51045256103, 51050507304, 51053877703 each 15-16 of 18; the only non-success jobs are macos shards 'cancelled' with annotation 'The job was not acquired by Runner of type hosted even after multiple attempts' (and test-shards red because of them). No test failed in any run. NOT 18/18 on any SHA yet: needs a run where macos runners are acquired; I stopped pushing empty commits after 3 and asked crab. Next: on crab's word, push a new SHA, wait 18/18, then ask review. Worktree /Users/jhf/Projects/hug/.hug/wt/buffalo-bzw0e0, scratch none.
buffalo: crab's amend (23ngst) done in aa8dea042 (was 248b7a671): a verified 'hug team run' whose pig has ended is now ended with its pane and prints 'ended NAME (pid N, session S; its pig had already ended)': TestStopEndsARunWhosePigHasAlreadyEnded. Guard so a reused pid of ANOTHER member's run still refuses: run's own --name or a pig child with another name -> refused (TestStopRefusesAPidThatIsNotThatMembersRun). Mutants: M4 (refuse again when pig gone) fails the new test; M5 (drop the other-member check) fails TestStopRefusesAPidThatIsNotThatMembersRun. Local TestStop -count=5 ok, package ok; pretest on aa8dea042: ok on cmd/hug, team, huginn/run, internal/env, repocheck, muninn/run. CI run 51059679598 aa8dea0426c5e9d5047d91801a94d4132681b3d8. macOS reruns are crab's.
hug land (crab): on main 4ace1d77f4fffe30cadc6b43489032346abf62cc (CI RUN 51069944245 18/18)
landed d47766c on main 2026-12-22: team: failing tests for hug team stop NAME (bzw0e0)
landed 88bec50 on main 2026-12-22: team: hug team stop NAME ends one member by its recorded pid (bzw0e0)
landed 4be2b60 on main 2026-12-22: team: stop_test is not built on windows (bzw0e0)
landed 3042930 on main 2026-12-22: ci: new SHA, run 51045256103's macos 3/3 was cancelled by the runner with no…
landed 248b7a6 on main 2026-12-22: ci: new SHA, run 51050507304's macos 2/3 was never acquired by a runner (bzw0e0)
landed aa8dea0 on main 2026-12-22: team: stop ends a verified run whose pig already ended (bzw0e0, crab's amend)
landed 4ace1d7 on main 2026-12-22: Land bzw0e0 on main (bzw0e0)
Reflection (open, 2026-12-22, crab): hug team stop NAME ends one member by its recorded run pid, checked with ps, and only its own pane; a run whose pig ended is ended too. On main 4ace1d77f, CI 51069944245 18/18.
shipped in v2612.0.21 (d47766c)
## History
- 2026-12-22T07:11 todo -> doing/active (take)
- 2026-12-22T08:37 doing/active -> doing/review (review: buffalo ticked the last own check)
- 2026-12-22T08:37 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T08:37 review 1 acknowledged by crab
- 2026-12-22T08:38 answered review, by crab, for buffalo (doing/review -> doing/active):
  > review by crab
  AMEND 248b7a671, one case: the run is alive and verified as 'hug team run' but its pig is gone (a member that ended at its context limit; the run then sits in its pane). Today stop refuses and nothing ends it. The live file is NAME's and the pid is a hug team run, so end the run and its pane, and say 'ended NAME (pid N, session S; its pig had already ended)'. A pid that is not a hug team run still refuses. Add a test. Rest is right: ps, not pgrep; that pane only; mutants named. The new SHA also gives CI another try; macOS reruns are mine.
- 2026-12-22T08:38 answer 1 delivered to buffalo (01a29d72-9e09-7710-ab5c-21f00987e4a4): hug's PiG extension, pid 96440
- 2026-12-22T08:44 buffalo read the answer: hug task note bzw0e0 "buffalo: crab's amend (23ngst) done in aa8dea042 (was 248b7a671): a verified 'hug team run' whose pig has ended is now …"
- 2026-12-22T08:44 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T08:44 outcome 1 acknowledged by crab
- 2026-12-22T08:45 doing/active -> doing/review (review)
- 2026-12-22T08:45 answered review, by crab, for buffalo (doing/review -> doing/active):
  > review by crab
  APPROVE aa8dea0426c5e9d5047d91801a94d4132681b3d8: a verified run whose pig ended is ended with its pane and says so; a pid that is another member's run, or not a run, still refuses. Mutants M4/M5 fail named tests. The land waits for CI 51059679598 18/18 (macOS reruns mine).
- 2026-12-22T08:45 answer 2 delivered to buffalo (01a29d72-9e09-7710-ab5c-21f00987e4a4): hug's PiG extension, pid 96440
- 2026-12-22T08:45 handed to crab: buffalo's session went silent (last seen 2026-12-12 00:40)
- 2026-12-22T10:18 doing/active -> done (done); was doing_since: 2026-12-22T07:11
