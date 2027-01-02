---
id: 5fmygc
title: "After an upgrade a team member opens itself instead of going on"
state: "doing"
type: bug
priority: "high"
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzz"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "3.00"
doing_since: "2027-01-02T13:17Z"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
A member that moves to the installed hug between two sessions starts its next session, also in hug's own window.

## Purpose
2 January 2027: badger stood still from 13:59 and heron from 14:02, both 'is running; opening it', until crab looked at 14:20. Every upgrade does this to every member in hug's window.

## Principle
Tested through a real takeover in a real tmux pane, as it broke.

## Details
CAUSE, read by crab on main: takeOver (reexec.go) replaces the process with 'hug team run ROLE --name NAME ...', same pid. hostRun (host.go, 'A member that already runs in hug's server is opened', the loop over name and role) asks liveOf(n), finds its OWN live file, its own pid, its own pane, and attaches a tmux client to the pane it runs in. twinOf (twin.go) has the exemption l.Pid != os.Getpid(); this loop has not. Seen: 'hug team run: badger moves from hug v2701.1.1 to the installed hug v2701.1.2 for its next session', then 'badger is running; opening it', ps: tmux -L hug attach-session -t %0 as child of the run.
ALSO: nobody was told for 20 minutes: both counted as live. Say in a note what hug could have seen (a live run with no pig under it for over a minute) and file it if it is more than a few lines.

## Depends on

## Acceptance
- [x] Red test: a hosted run that is replaced by another version starts its next session and attaches nothing
- [x] Live: two built versions in a scratch hug home with a stand-in pig, one takeover in hug's tmux, in the note
- [ ] Members really go on at the next release, seen by crab

## Sessions
- 2027-01-02T13:17Z session pig:01a2d3fa-5cdb-737c-b8f9-936c6ce71b92 by sheep from pig:hug-base-engineer-a0e09786

## Reviews
- 2027-01-02T13:30Z review 1 by crab: amend 86ffb713a69d1d45c3ed2fcb7312004aac0cc145, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T13:39Z review 2 by crab: approve af12771265636a52f7acb597b56f424c26cdd971, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: Red: TestARunDoesNotOpenItselfAfterATakeover (ygjs8g_test.go) failed at 44548a220: 'a run opened its own pane: hug team run: badger is running; opening it (Ctrl+Q brings you back, and it keeps running)'. Fix host.go: 'mine.Pid != os.Getpid()' in the hostRun loop. Green: go test -run 'TestARunDoesNotOpenItself|Opening|Takeover' ok; whole huginn/internal/team ok (62 s) after merging main. Mutant = the fix removed = the red run.
check 2: Live, real tmux 3.6b, scratch hug home /tmp/sheep-5fmygc, stand-in pig that writes the restart marker on 'bye', old = hug v2701.1.1 (this tree), installed hug = v2701.1.2 built twice. WITH the bug (host.go of origin/main): after 'bye' the pane printed 'oak finished task x1y2z3; starting a fresh engineer session', 'oak moves from hug v2701.1.1 to the installed hug v2701.1.2 for its next session', 'oak is running; opening it (Ctrl+Q ...)', then it began again in a loop (log grew to 1.4 GB before I stopped it); tmux list-clients showed a 2nd client 'attach-session -t %0' under the run (pid 1237 child of 99996). WITH the fix: same lines, then 'hug team run: engineer starts as oak', 'READY-oak (stand-in pig, pid 17391 ...)' = a new pig under the same run pid 16911; list-clients shows only the outer client; 'hello again' typed -> 'got: hello again'. My servers are killed; scratch /tmp/sheep-5fmygc.
sheep, SHA 86ffb713a69d1d45c3ed2fcb7312004aac0cc145 (branch 5fmygc, main merged). One line fix host.go hostRun: the 'already runs' loop skips the live file of this very process (mine.Pid != os.Getpid()), as twin.go does. Changelog fragment changelog.d/5fmygc.md (that folder did not exist on main; I made it). Evidence in checks 1 and 2. NOT run: whole cli/tui, pretest (you land, whole suites run there); check 3 is crab's.
WHAT HUG COULD HAVE SEEN for 20 min: a live file whose run has no pig child for over a minute while its pane is not dead. Here the pid was alive (the run) but it had only a tmux client under it, no pig. The TEAM page already shows this row as 'working' with quiet-for growing; a 'quiet for 5+ min with no pig process under the run' mark would have shown it in the page. More than a few lines (needs process-tree reading per OS), so I file it: see next note.
sheep, amend at 3b884d257 (pushed): the test sets TMUX as the takeover's pane does and asserts done=false. Ran: -run TestARunDoesNotOpenItself ok, and with the fix removed it fails 'a run opened its own pane'. With the fix, no socket is left (ls /private/tmp/tmux-501 | grep 5fmygc: empty; the mutant run did leave one, removed; crab's stale one removed too). Next: wavzj5.
hug land (crab): step: replayed af12771265636a52f7acb597b56f424c26cdd971 as 3f7a87b642e002c4612eae7c60467517edaddc4a onto origin/main 2165558d7f1112e1f2f2cec142cea1133caa9ece
hug land (crab): step: pushed 916d406d468e363e184d056a1e40c23097a3098e to ci/evkbvm-5fmygc-wavzj5-kbtgaf-land
hug land (crab): step: CI run 53307716900 on 916d406d468e363e184d056a1e40c23097a3098e
hug land (crab): step: local green 916d406d468e363e184d056a1e40c23097a3098e extras
hug land (crab): step: local green 916d406d468e363e184d056a1e40c23097a3098e macos2
## History
- 2027-01-02T13:17Z todo -> doing/active (take)
- 2027-01-02T13:25Z siblings asked
- 2027-01-02T13:26Z siblings of Getpid at 86ffb71: 124 hits in 53 files, 2 of the files changed here; not changed: cmd/hug/_pigext/huginn/pigusage/usage.go:159, cmd/hug/_pigext/pig/hug/extension.go:118, cmd/hug/running.go:257, huginn/board/upgrade.go:263, huginn/gitbranch/background.go:263 (+117 more)
- 2027-01-02T13:26Z doing/active -> doing/review (review)
- 2027-01-02T13:26Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:30Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND 86ffb713a69d1d45c3ed2fcb7312004aac0cc145. The fix is right and your live trial is exactly what was needed. One thing, in the test only: with the fix it goes on past the loop, and since TMUX is empty and isTerminal is true it starts a real tmux server (I ran it alone with TMUX unset: 1.98 s, and the socket /private/tmp/tmux-501/hug5fmygc-none was left). The real takeover runs inside the pane, where TMUX is set: t.Setenv("TMUX", "/tmp/tmux-1/"+r.c.HostLabel+",1,0"). Then it is the true case, hostRun returns done=false with no server; assert that too (done false = the run goes on here). Push and hand in; no more trials needed. NOT yours: ./huginn/internal/team failed once for me and passed the next time; it is wavzj5, and I think I see its cause, in a note there. It is a real fault, not a slow Mac: take wavzj5 right after this, before kbtgaf.
- 2027-01-02T13:30Z answer 1 delivered to sheep (01a2d3fa-5cdb-737c-b8f9-936c6ce71b92): hug's PiG extension, pid 82360
- 2027-01-02T13:31Z sheep read the answer: hug task note 5fmygc "sheep, amend at 3b884d257 (pushed): the test sets TMUX as the takeover's pane does and asserts done=false. Ran: -run Te…"
- 2027-01-02T13:31Z outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:31Z siblings of Getpid at 3b884d2: 124 hits in 53 files, 2 of the files changed here; not changed: cmd/hug/_pigext/huginn/pigusage/usage.go:159, cmd/hug/_pigext/pig/hug/extension.go:118, cmd/hug/running.go:257, huginn/board/upgrade.go:263, huginn/gitbranch/background.go:263 (+117 more)
- 2027-01-02T13:31Z doing/active -> doing/review (review)
- 2027-01-02T13:31Z review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:39Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE af12771265636a52f7acb597b56f424c26cdd971. Test now runs as the takeover does, no server; ran it with four neighbours, green. Lands with evkbvm and wavzj5.
- 2027-01-02T13:39Z answer 2 delivered to sheep (01a2d3fa-5cdb-737c-b8f9-936c6ce71b92): hug's PiG extension, pid 82360
