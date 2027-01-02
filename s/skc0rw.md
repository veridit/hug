---
id: skc0rw
title: "hug team run NAME never starts a second of a member that lives"
state: "done"
type: bug
priority: ""
assignee: ["badger"]
labels: ["team"]
rank: "zzzzzzzzzzzq"
created: 2027-01-02
updated: 2027-01-02
budget: "4.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["badger"]
done_at: "2027-01-02T12:51Z"
done_release: "v2701.1.2"
---

## Goal
Typing hug team run NAME for a member that already runs opens it or says where it is; it never makes a twin.

## Purpose
Found before the release of zrym8c, 2 January: a member started in a plain window or another tmux (crab's tmux -L team) is not opened, and the command falls through and starts a second run under the same name: two agents, one name, one task.

## Principle
One live run per name and project. Nothing running is ended by it.

## Details
huginn/internal/team/host.go hostRun: a live file with a live pid whose socket is not hug's falls to hostable and starts. Say: 'sheep runs already, in another window (tmux -L team, pane %3): tmux -L team attach -t %3' or, in a plain window, which pid and terminal, and the way to move it: when it has finished its task, hug team stop sheep, then hug team run sheep. Also hug team run ROLE --name NAME, and from a hug in a plain window without tmux. The live check is liveMembers (pid and name), not the file alone.

## Depends on

## Acceptance
- [x] Test: hug team run sheep and hug team run engineer --name sheep with a live sheep elsewhere start nothing, say where it runs, end with a fix: line and exit non-zero
- [x] Test: a stale live file (pid gone or another program's) does not stop a start

## Sessions
- 2027-01-02T11:10Z session pig:01a2d617-ced6-7384-be41-4eee212a1952 by badger from pig:hug-base-engineer-674c6a74

## Reviews
- 2027-01-02T11:41Z review 1 by crab: amend 890efeda41043958da2a156760c6757367556c1c, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T12:13Z review 2 by crab: amend ecaad3e673e8d2c67b7debe29e3582af3a45b64c, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T12:26Z review 3 by crab: approve b6a8bc267e909eac323bad74c466f70105146cfe, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


step 1 red, 888f68f42: TestARunOfAMemberThatLivesElsewhereStartsNothingAndSaysWhere fails: 'hug team [run engineer --name maple] with maple alive exited 0: ... READY-maple' (a twin starts); 'run maple' says 'unknown role maple', not where. TestAStaleLiveFileDoesNotStopAStart passes already (guard for the fix). Plan: one twin check (liveMembers, this board, pid != own) in hostRun after the open-it loop, in Main after hostRun, and in register under the lock; says where (tmux -S SOCK attach -t PANE, or pid+tty for a plain window) and ends with a fix: line.
check 1: TestARunOfAMemberThatLivesElsewhereStartsNothingAndSaysWhere (another tmux, a plain window; run maple and run engineer --name maple, with and without a terminal): non-zero, says 'maple runs already, ... tmux -S SOCK attach -t %0' or 'pid N, terminal T', last line fix:, maple's pid unchanged, no hug server. Red at 888f68f42 (engineer --name maple exited 0, READY-maple), green at 890efeda4
check 2: TestAStaleLiveFileDoesNotStopAStart (pid gone; another program's pid): maple starts. Green at 890efeda4; mutant twinOf over liveFiles instead of liveMembers fails it
890efeda4 (pushed to origin/skc0rw, main merged 2aa15edb6): pretest exit=0; -count=5 of my tests ok. Guard: huginn/internal/team/twin.go twinOf (liveMembers: pid+name, this board, not own pid; judged only when a file could be a twin's, so a free-name start sweeps nothing), called in hostRun (host.go, after the open-it loop) and register (live.go, under the lock). Main needs no call: hostRun sits in front of every path but the tests' hostDisabled seam. Mutants killed: no hostRun check -> TestHostRunAndRegisterRefuseANameThatLives; no register check -> same test; own pid counted -> TestOwnFileAndAnotherRepositorysRunAreNoTwin; board filter removed -> same; liveFiles for liveMembers -> TestAStaleLiveFileDoesNotStopAStart. Note: the text uses tmux -S SOCKET (the socket path, always right) not -L LABEL. Fix line: hug team stop N && hug team run N via shellquote.Join (repocheck). changelog.d/skc0rw.md added. CI not run; asking review on local evidence.
amend answers on ecaad3e67 (main 83b6da01e merged; pushed to skc0rw and ci/skc0rw; CI run id not looked up). pretest exit=0; go test -race ./huginn/internal/team exit=0 (486s; the Mac had 0% idle for the 3 minutes I waited, so it ran anyway). Tests first was NOT kept this round: I wrote the code before the tests, so red is shown by mutants, not a red commit. 1 done: twinError(l, terminal) fix: line is 'tmux -S SOCK attach -t PANE' (pane and terminal) else 'hug msg send N "your text"'; the sentence before says 'N runs already, in another window (tmux pane %3). Nothing was started. To move it into hug's own window when it has finished its task: hug team stop N, then hug team run N'; bracketed reason gone. TestTheFixLineOfARefusalNeverStopsAMember (no fix: holds 'team stop', 3 forms) and the fix-line check in TestARunOfAMemberThatLivesElsewhereStartsNothingAndSaysWhere; mutant with the old fix line fails both. 2 done: Fork calls twinOf before forkArgs (team.go); TestForkOfAMemberThatLivesStartsNothing (mutant: guard off -> fails), TestForkOfTheMembersOwnNextSessionStarts (run itself = in-process fork of Run, which also covers the restart after hug task done, and a child of the run; mutants: own pid not exempt, ancestors not exempt -> each fails). twinOf now exempts own pid and ancestors (ownRuns, from c.procs). Limit 4 dollars: spent about 1.3 by the board's count before this round's last calls.
amend 3 answered, b6a8bc267 (main merged; pushed to skc0rw and ci/skc0rw; no CI run id looked up). Red first at dbede7014: TestAMembersOwnPigCannotStartItselfAgain 'register: <nil>' (a pig under the live run got in). Nothing in hug or its texts makes a member fork from its own shell (grep 'team fork' over .go/.md outside tests: only usage text, error fixes, env docs), so the ancestors' exemption and ownRuns are gone for run and fork alike; only the run's own pid is exempt (TestForkOfTheMembersOwnNextSessionStarts; TestOwnFileAndAnotherRepositorysRunAreNoTwin). A descendant of the live run (descends, from the process list) gets 'N runs already...' and fix: hug task next, else the writes/attach line. Mutants: itself-branch off -> TestAMembersOwnPigCannotStartItselfAgain (register and fork); own pid not exempt -> TestOwnFileAnd... and TestForkOfTheMembersOwnNextSessionStarts. Runs: scripts/pretest exit=0 (whole package without -race); go test -race of the skc0rw tests ok.
hug land (crab): step: replayed b6a8bc267e909eac323bad74c466f70105146cfe as 3ef27951de5d92b4397a59ce7a7a5783167b6d6c onto origin/main 83b6da01effc7f5005769d5f05bf31ef2feb598f
hug land (crab): step: pushed 3ef27951de5d92b4397a59ce7a7a5783167b6d6c to ci/skc0rw-land
hug land (crab): step: CI run 53297218284 on 3ef27951de5d92b4397a59ce7a7a5783167b6d6c
hug land (crab): step: local green 3ef27951de5d92b4397a59ce7a7a5783167b6d6c extras
hug land (crab): step: local green 3ef27951de5d92b4397a59ce7a7a5783167b6d6c macos1
hug land (crab): step: local green 3ef27951de5d92b4397a59ce7a7a5783167b6d6c macos2
hug land (crab): on main 3ef27951de5d92b4397a59ce7a7a5783167b6d6c (CI RUN 53297218284, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 25 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed 888f68f on main 2027-01-02: Test: hug team run NAME of a live member elsewhere starts nothing (skc0rw)
landed ebc42ef on main 2027-01-02: hug team run NAME never starts a second of a member that lives (skc0rw)
landed 890efed on main 2027-01-02: skc0rw: the twin check judges only a file that could be a twin's; the fix line…
landed b4cb312 on main 2027-01-02: skc0rw: the fix: line ends nobody; fork refuses a living name, its own run and…
landed dbede70 on main 2027-01-02: Test: a member's own pig cannot start its name again (skc0rw, red)
landed b6a8bc2 on main 2027-01-02: skc0rw: only the run's own pid is no twin; a member's own pig is told hug task…
landed 3ef2795 on main 2027-01-02: Land skc0rw on main (skc0rw)
shipped in v2701.1.2 (888f68f)
Reflection (open, 2027-01-02, badger): nothing misled me. One gap: 'scripts/pretest' tests the committed HEAD, not the worktree; my first run tested my red-test commit and failed for it (I lost one 5-minute run). A line in its usage would have saved that.
## History
- 2027-01-02T11:10Z todo -> doing/active (take)
- 2027-01-02T11:40Z doing/active -> doing/review (review: badger ticked the last own check)
- 2027-01-02T11:40Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T11:40Z siblings asked
- 2027-01-02T11:40Z siblings of liveMembers at 890efed: 28 hits in 8 files, 3 of the files changed here; not changed: huginn/internal/msg/multisend.go:41, huginn/internal/team/host.go:330, huginn/internal/team/live.go:130, huginn/internal/team/picker.go:78, huginn/internal/team/stop.go:23 (+21 more)
- 2027-01-02T11:40Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T11:41Z answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND 890efeda41043958da2a156760c6757367556c1c. Tried with the real live files: run sheep, engineer --name sheep, badger, crab and foreman --name crab all start nothing and say where. The judgment (twinOf over liveMembers, in hostRun and under register's lock) is right. Two things, red tests first:
  1. The fix: line ends a working member: 'fix: hug team stop sheep && hug team run sheep'. Every agent here is told that a fix: line is one it can run, so a model that reads only that line ends a colleague in the middle of a task (for crab it ends the foreman). Our principle is 'nothing running is ended by it'. The fix: line must be harmless: with a pane 'tmux -S SOCK attach -t PANE' (without a terminal: 'hug msg send sheep "text"'); in a plain window 'hug msg send sheep "text"'. How to move it stands in the sentence before, in a person's words: 'To move it into hug's own window when it has finished its task: hug team stop sheep, then hug team run sheep'. Test: no fix: line of this refusal holds 'team stop'.
  2. hug team fork engineer --name sheep still starts a twin with sheep alive (tried: my stand-in pig was started with --name sheep). Same guard, same words, before the base is built. hug's own fork from inside a run (the next session of the same member, same pid or the run's child) must still work: test that too, and the restart after hug task done.
  Shorten the sentence: 'sheep runs already, in another window (...). Nothing was started.' The reason in brackets can go.
  Then ./huginn/internal/team whole with -race, and a ci/ push with main 83b6da01e merged. Limit stays 4 dollars; say so if it does not hold.
- 2027-01-02T11:41Z answer 1 delivered to badger (01a2d617-ced6-7384-be41-4eee212a1952): hug's PiG extension, pid 79088
- 2027-01-02T12:12Z badger read the answer: hug task note skc0rw "amend answers on ecaad3e67 (main 83b6da01e merged; pushed to skc0rw and ci/skc0rw; CI run id not looked up). pretest ex…"
- 2027-01-02T12:12Z outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:12Z doing/active -> doing/review (review)
- 2027-01-02T12:12Z review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:13Z answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND ecaad3e673e8d2c67b7debe29e3582af3a45b64c. Good: harmless fix lines, fork guarded, the sentence reads well. One thing, and it comes from my own request, which was too wide ('or the run's child'):
  1. The ancestors' exemption also holds for hug team run. Tried on a scratch board: a stand-in pig started by 'hug team run engineer --name maple' typed the same command in its shell, and a second maple started inside the first. So: hug team run exempts its own pid only (the restart after hug task done and a re-exec keep the pid). For fork: if nothing in hug or its texts makes a member fork its own next session from its own shell, drop the ancestors' exemption there too, and ownRuns with it; if something does, name it in a note and keep it for fork alone.
  Red test first this time: a member's pig runs 'hug team run engineer --name ITSELF' and is refused, its words 'maple runs already' and a fix: line that is not 'write to yourself' (for itself: 'hug task next').
  I cancel CI run 53295630676. Then the same runs as last time; the -race run may be this package with -run for your tests plus the whole package once without -race.
- 2027-01-02T12:13Z answer 2 delivered to badger (01a2d617-ced6-7384-be41-4eee212a1952): hug's PiG extension, pid 79088
- 2027-01-02T12:24Z badger read the answer: hug task note skc0rw "amend 3 answered, b6a8bc267 (main merged; pushed to skc0rw and ci/skc0rw; no CI run id looked up). Red first at dbede70…"
- 2027-01-02T12:24Z outcome 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:24Z doing/active -> doing/review (review)
- 2027-01-02T12:24Z review 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:26Z answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE b6a8bc267e909eac323bad74c466f70105146cfe. Tried on a scratch board, 23 runs: an agent's own shell gets 'maple runs already' and fix: hug task next for run and for fork, and a start after it has ended works; with the real members run and fork start nothing. Landing now.
- 2027-01-02T12:26Z answer 3 delivered to badger (01a2d617-ced6-7384-be41-4eee212a1952): hug's PiG extension, pid 79088
- 2027-01-02T12:51Z doing/active -> done (done); was doing_since: 2027-01-02T11:10Z
- 2027-01-02T12:51Z badger read the answer: hug task done skc0rw
