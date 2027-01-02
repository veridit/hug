---
id: kbtgaf
title: "hug team run with its output thrown away starts an agent nobody sees"
state: "doing"
type: bug
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzz8"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "3.00"
doing_since: "2027-01-02T13:39Z"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
review_by: "crab"
review_since: "2027-01-02T13:44Z"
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

## Notes


check 1: TestDevNullIsNoTerminal (team/kbtgaf_test.go): os.Stdin/Stdout = /dev/null, defaultIsTerminal() must be false; with the old ModeCharDevice body it fails 'input and output on /dev/null counted as a terminal'. Fix picker.go: isTerminal = term.IsTerminal on both. Green. Not done: hug team run ... </dev/null >/dev/null end to end (the function is the only ask; hostRun, twin and picker all call it).
check 2: internal/repocheck TestNoCharDeviceModeIsAskedForATerminal: read every tracked non-test .go and fails on 'ModeCharDevice'. Red before the fix: 'huginn/internal/team/picker.go:41 asks os.ModeCharDevice ... fix: term.IsTerminal(f.Fd())'; green after; whole repocheck ok (6.3 s).
check 3: TestTheNextStartRemovesADeadPaneAfterADay (host_zrym8c_test.go, real tmux): a run that ended with nobody attached; sweepDeadPanes(now) keeps it; with now + DeadPaneKeep(24h)+1 min it is removed, the live session stays. Called by startHosted, so the next hug team run sweeps. Mutants: age test inverted, age x100, 'dead' test inverted: each fails it. Whole huginn/internal/team ok (143 s on a loaded Mac). NOT tested: a pane with a client attached is kept (the code checks session_attached=0, no test). 'hug team run NAME shows the last screen once' not done: a dead member has no live file, so NAME does not find it; the day's wait only keeps it for tmux -L hug attach.
sheep, SHA 456b86a5f7285f7ab994bdbb9435dcc02ba1246f on branch kbtgaf (from main, merged again). Changelog changelog.d/kbtgaf.md (folder absent on main; made). NOT run: scripts/pretest, cli, tui, the tmux package. Evidence in checks 1-3.
## History
- 2027-01-02T13:39Z todo -> doing/active (take)
- 2027-01-02T13:44Z doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-02T13:44Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:44Z siblings of ModeCharDevice at 456b86a: 2 hits in 1 files, 1 of the files changed here; every hit is on a line the branch changed
- 2027-01-02T13:44Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
