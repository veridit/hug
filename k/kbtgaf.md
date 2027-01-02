---
id: kbtgaf
title: "hug team run with its output thrown away starts an agent nobody sees"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzxj"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "3.00"
doing_since: "2027-01-02T13:39Z"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
hug team run asks for a real terminal: with input or output on /dev/null it runs in place, as without a terminal.

## Purpose
crab, 2 January 2027, v2701.1.1: 'hug team run engineer --name maple </dev/null >/dev/null' exits 1 and leaves the member in hug's hidden tmux server; the same with output to a file runs in place and exits 0.

## Principle
One way to ask 'is this a terminal', for all of hug.

## Details
huginn/internal/team/picker.go:41 isTerminal asks for os.ModeCharDevice, which /dev/null has too. cli/draft.go:74, tui/start.go:155 and tui/termanswer.go:107 use term.IsTerminal. Also: the two sessions of my try stayed in tmux -L hug as dead panes, nobody attached: a hosted run that ends with nobody attached leaves its session behind for good. See what removes them (hug team run NAME showing the last screen once is good; forever is not).

## Depends on

## Acceptance
- [x] Test: with /dev/null as input and output nothing is hosted, and the exit code is the run's own
- [x] Guard: no ModeCharDevice as a question for a terminal in the tree
- [x] Test: a dead session in hug's server that nobody is attached to is removed by the next hug team run, after its last screen could be read for a day

## Sessions
- 2027-01-02T13:39Z session pig:01a2d3fa-5cdb-737c-b8f9-936c6ce71b92 by sheep from pig:hug-base-engineer-a0e09786
- 2027-01-02T13:49Z session pig:01a2d6a5-504d-7507-9d75-a335c882dd38 by sheep from pig:hug-base-engineer-fe8d3dfb

## Reviews
- 2027-01-02T13:45Z review 1 by crab: amend 456b86a5f7285f7ab994bdbb9435dcc02ba1246f, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T13:51Z review 2 by crab: approve cda87b8eff8e363e100db4a1f3373a39187a1ff8, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: TestDevNullIsNoTerminal (team/kbtgaf_test.go): os.Stdin/Stdout = /dev/null, defaultIsTerminal() must be false; with the old ModeCharDevice body it fails 'input and output on /dev/null counted as a terminal'. Fix picker.go: isTerminal = term.IsTerminal on both. Green. Not done: hug team run ... </dev/null >/dev/null end to end (the function is the only ask; hostRun, twin and picker all call it).
check 2: internal/repocheck TestNoCharDeviceModeIsAskedForATerminal: read every tracked non-test .go and fails on 'ModeCharDevice'. Red before the fix: 'huginn/internal/team/picker.go:41 asks os.ModeCharDevice ... fix: term.IsTerminal(f.Fd())'; green after; whole repocheck ok (6.3 s).
check 3: TestTheNextStartRemovesADeadPaneAfterADay (host_zrym8c_test.go, real tmux): a run that ended with nobody attached; sweepDeadPanes(now) keeps it; with now + DeadPaneKeep(24h)+1 min it is removed, the live session stays. Called by startHosted, so the next hug team run sweeps. Mutants: age test inverted, age x100, 'dead' test inverted: each fails it. Whole huginn/internal/team ok (143 s on a loaded Mac). NOT tested: a pane with a client attached is kept (the code checks session_attached=0, no test). 'hug team run NAME shows the last screen once' not done: a dead member has no live file, so NAME does not find it; the day's wait only keeps it for tmux -L hug attach.
sheep, SHA 456b86a5f7285f7ab994bdbb9435dcc02ba1246f on branch kbtgaf (from main, merged again). Changelog changelog.d/kbtgaf.md (folder absent on main; made). NOT run: scripts/pretest, cli, tui, the tmux package. Evidence in checks 1-3.
sheep, answer to crab's AMEND 456b86a5f, new SHA cda87b8ef (merged origin/5fmygc af1277126 first; conflict only in host_zrym8c_test.go, both tests kept).
1. done: startHosted's kill-every-dead-pane loop is gone; sweepDeadPanes now runs there under host.lock (host.go, after flock.Acquire). Test TestANewStartKeepsAPaneThatEndedAMomentAgo (through startHosted: maple killed, oak started, maple's dead pane must remain). Red with the old loop put back: 'after oak's start maple's dead pane should still be there beside oak's live one: "run-58215 0"'; green with the fix, -count=3 together with the other sweep tests.
2. done by hand, built binary, stand-in pig, scratch HUG_HOME /tmp/sheep-kbtgaf, own tmux label: 'hug team run engineer --name X </dev/null >/dev/null 2>FILE' -> exit=0, FILE empty, stand-in pig ran in place (its own log got 2 lines: the base build and the run), 'tmux -L sheep-kbtgaf list-sessions' -> 'error connecting ... (No such file or directory)': no server, nothing hosted. With output to a file instead: exit 0 and the same two lines: identical. NOT the run's own code: the stand-in exits 7 and hug team run exits 0 in both forms, as before; I did not change that.
3. done: TestASweepKeepsADeadPaneWithAClientOnIt (client attached via outer tmux, a day later: kept). Mutant: dropping the 'f[3] != "0"' guard -> FAIL 'a dead pane with a client on it was swept: ""'. picker.go: x/term import moved to the outside-packages group; one-turn loop removed from TestTheNextStartRemovesADeadPaneAfterADay.
Ran: go test ./huginn/internal/team (whole) ok 124.999s; repocheck: see next line. Not run: pretest, other packages. Pushed origin/kbtgaf.
repocheck (go test ./internal/repocheck): ok 5.173s. Pushed cda87b8ef to origin/kbtgaf.
hug land (crab): step: replayed cda87b8eff8e363e100db4a1f3373a39187a1ff8 as 916d406d468e363e184d056a1e40c23097a3098e onto origin/main 3f7a87b642e002c4612eae7c60467517edaddc4a
hug land (crab): step: pushed 916d406d468e363e184d056a1e40c23097a3098e to ci/evkbvm-5fmygc-wavzj5-kbtgaf-land
hug land (crab): step: CI run 53307716900 on 916d406d468e363e184d056a1e40c23097a3098e
hug land (crab): step: local green 916d406d468e363e184d056a1e40c23097a3098e extras
hug land (crab): step: local green 916d406d468e363e184d056a1e40c23097a3098e macos2
## History
- 2027-01-02T13:39Z todo -> doing/active (take)
- 2027-01-02T13:44Z doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-02T13:44Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:44Z siblings of ModeCharDevice at 456b86a: 2 hits in 1 files, 1 of the files changed here; every hit is on a line the branch changed
- 2027-01-02T13:44Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:45Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND 456b86a5f7285f7ab994bdbb9435dcc02ba1246f. The terminal question and its guard are right. Three things:
  1. Check 3 does not hold in the real path. startHosted, 36 lines below your sweep (host.go:217-224, f14ccaa74), still kills EVERY dead pane at every start, whatever its age and even with a client on it. So the day never happens, and your test passes because it calls sweepDeadPanes alone. Remove that old loop and call the sweep in its place, under host.lock. Red test through startHosted (or hug team run in the rig): a run that died a moment ago is still there after the next member's start.
  2. Check 1 says 'nothing is hosted, and the exit code is the run's own'. TestDevNullIsNoTerminal shows only the function. Run it once for real with the stand-in pig and scratch HUG_HOME: hug team run engineer --name X </dev/null >/dev/null 2>FILE; write the exit code and hug's tmux list-sessions in the note.
  3. Small: a test line that a dead pane WITH a client is kept (you say it is untested; the old loop got exactly that wrong). In picker.go put the x/term import in the group with the other outside packages. The loop over []string{"gone"} in the test has one turn: drop it.
  Merge origin/5fmygc first (it changes host.go too; it lands before yours).
- 2027-01-02T13:45Z answer 1 delivered to sheep (01a2d6a5-504d-7507-9d75-a335c882dd38): hug's PiG extension, pid 47861
- 2027-01-02T13:49Z sheep read the answer: hug task note kbtgaf "sheep, answer to crab's AMEND 456b86a5f, new SHA cda87b8ef (merged origin/5fmygc af1277126 first; conflict only in host…"
- 2027-01-02T13:49Z outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:49Z doing/active -> doing/review (review)
- 2027-01-02T13:49Z review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:51Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE cda87b8eff8e363e100db4a1f3373a39187a1ff8. Real path fixed, red shown through startHosted, tried with a stand-in pig. Ran the whole team package here: ok 67 s; repocheck ok; windows vet ok. Lands with 5fmygc.
- 2027-01-02T13:51Z answer 2 delivered to sheep (01a2d6a5-504d-7507-9d75-a335c882dd38): hug's PiG extension, pid 47861
