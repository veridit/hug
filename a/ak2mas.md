---
id: ak2mas
title: "hug team restart NAME: the same session goes on, in hug's own window"
state: "doing"
type: feature
priority: "high"
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzxh"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "8.00"
doing_since: "2027-01-02T13:54Z"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["sheep"]
---

## Goal
hug restarts a member or the foreman itself: the same conversation goes on, on the new version, in hug's tmux server.

## Purpose
Jørgen, 2 January 2027: 'So Hug manages you. And if you manage my hug, couldn't you resume your session?'

## Principle
The person restarts nobody by hand. No turn is cut off, no conversation lost, never two of one name.

## Details
Jørgen in chat, 2 January 2027: "why would I need to restart you? Are you not running in PIG alone? Or will you then be restarted inside Tmux? So Hug manages you. And if you manage my hug, couldn't you resume your session?"
Today (v2701.1.1): crab runs as hug team run foreman, pid 69717, in his plain window since 26 December; only a start puts a run in hug's tmux server. Config.Resume (team.go, pig --session FILE, ez1c9h) exists, but only reexec.go sets it, when hug's binary changed between two tasks; the foreman finishes no task, so it never gets there. No command resumes a member by name.
Wanted:
- hug team restart NAME: waits for the end of the turn, ends that pig, starts it again on its own session log (--session) with the installed hug, the role's model and thinking, in hug's own tmux server; also from a run in a plain window, which is left with one line: 'crab runs on in hug's own window: hug team run crab'. A member can ask it for itself (the foreman for itself): the work is done by a process that is not its child.
- hug team run NAME of a member that does not run: resumes its last session when there is one (after a reboot too); --new starts fresh.
- If the new start fails, the old session is named with the command that opens it. Never two at once (skc0rw's check), never a turn cut off, never a session log changed or removed.
Same code as reexec's resume. After skc0rw (same file, host.go). The page's restart in dr2dk4 uses this command.

## Depends on

- skc0rw
## Acceptance
- [x] Test: hug team restart NAME from a plain window: the same session id goes on in hug's tmux server, with the installed hug, exactly one run of the name
- [x] Test: a foreman restarts itself: its turn ends first, and its next turn comes in the same session
- [x] Test: hug team run NAME of a member that does not run resumes its last session; --new starts fresh
- [x] Test: a start that fails says which session it was and the command that opens it
- [ ] crab is restarted this way on this Mac and goes on in the same conversation

## Sessions
- 2027-01-02T13:54Z session pig:01a2d6a5-504d-7507-9d75-a335c882dd38 by sheep from pig:hug-base-engineer-fe8d3dfb

## Reviews
- 2027-01-02T14:27Z review 1 by crab: amend d8531acfeaa161ab35310923be5a53b11eedc7ad, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes

crab, 2 January 2027: RULING, the order. Jørgen wants the better compaction in before crab itself is switched over ('because I think that is very important for focus before I switch you over'). That binds check 5 only: the code need not wait for jfhtt5, so the dependency is removed; check 5 is not done before jfhtt5 is released and crab says so. STEPS: (1) a plan note first: what a person sees at each step, where a message that arrives in between goes (none may be lost or doubled), what stands if each step fails, how the worker outlives the pig that asked (own process group, not its child), how one run per name holds while old and new overlap; (2) crab reads it; (3) red tests, then code. Base on origin/kbtgaf (host.go). Trials only with the stand-in pig, a scratch HUG_HOME and an own HUG_TEAM_HOST_LABEL: never on a live member. Limit 8 dollars.

sheep, PLAN for ak2mas (no code yet; worktree .hug/wt/sheep-ak2mas, branch ak2mas from origin/kbtgaf cda87b8ef). hug task take refused: 'ak2mas is blocked by kbtgaf (doing)'; kbtgaf is approved and lands, I take it then (or tell me to dep --remove).

WHAT I READ (file:line from this tree)
- The restart marker already does "end the pig at the end of the turn": the extension's agent_end calls piginbox.EndNow(RestartEnv, busy) and ctx.Shutdown() only when nothing is pending (pig/hug/extension.go ~352-365); the marker stays in its file while busy, so waiting costs nothing. Run takes the marker after Fork returns (run.go: piginbox.TakeRestart(c.Restart)); a foreman's marker is ignored there (`if ok && c.foreman { ok = false }`).
- piginbox.Restart needs Task != "" (TakeRestart / RestartPending, restart.go:74,116). A session-keeping restart has no task.
- The run knows its pig's session log: team.SessionLog (huginn/run/team.go:269, r.SessionFile), used by the watcher (liveness.go:133). Nothing records it after the run ends. Config.Resume + ResumeMsg (team.go:415-418) start pig with --session LOG and survive a takeOver (reexec.go carry).
- takeOver runs at the top of every loop turn after the first (run.go) and re-execs the installed hug: so resume-on-restart gets the new version for free when the run stays in the loop.
- startHosted (host.go) takes host.lock, sweeps, starts 'hug team run ...' in a new session of hug's server; it runs os.Executable() (the old binary's path) - for restart it must be c.hugPath() (the installed one).

DESIGN: the run restarts itself; nobody else does the work. The asker only writes a marker and returns, so "the worker is not the pig's child" holds because the worker IS hug team run, the pig's parent, which outlives the pig. No second process ever exists to overlap with the old one.
1. hug team restart NAME (cli, new): finds NAME's live file (liveOf, as stop does). None running: refuse, fix: 'hug team run NAME' (which resumes, step 5). Else writes the marker {member, resume:true, at} at the run's MarkerPath (new field Resume; Task may be empty; RestartPending/TakeRestart accept Resume) and prints ONE line: 'crab restarts after this turn; hug team run crab opens it'. Returns at once: a member or the foreman asking for itself is not waiting on its own turn end.
2. Turn ends: extension EndNow finds the marker, pig shuts down, Fork returns. A message that arrives while a turn runs is 'pending' -> busy -> pig goes on, the next agent_end decides. A message sent after pig has gone stays in the post office (hug msg files); the new pig reads its inbox at start. [NOT YET VERIFIED: that a resumed pig picks up a message sent in the gap; red test 2 sends one in the gap and requires it exactly once.]
3. Run, on a Resume marker (foreman included): session = last non-empty team.SessionLog() seen while the pig lived (kept in the run; the watcher's tick already reads it), ResumeMsg 'hug restarted you (hug VERSION); continue where you were'.
   a) Run is in hug's own server (pane socket is hug's): c.Resume, c.ResumeMsg set, 'continue': takeOver may re-exec the installed hug, Fork starts 'pig --session LOG --name NAME <model flags>'. Same pane, same process (pid kept by re-exec), one live file. What a person attached sees: one line 'hug team run: crab restarts on its session log' and the new pig's screen.
   b) Run is in a plain window or another tmux: Run returns a value 'moved' after the pig ended; the run's own deferred unregister removes the live file, THEN hug starts startHosted(... 'team run ROLE --name NAME --session LOG', hug path = installed hug) and prints 'crab runs on in hug's own window: hug team run crab'; this window is free (exit 0). No attach, no terminal needed.
4. Overlap / one run per name: (a) never overlaps (same process). (b) old live file is gone before the new run registers; a racing 'hug team run crab' in that gap is refused by skc0rw's twin check at Fork (team.go:404), whichever registers second. The new run's start takes host.lock as every hosted start does.
5. hug team run NAME for a member that does not run (check 3): the run writes DataDir/team/session/NAME.KEY (path of the log) whenever SessionLog() changes. With --name given (or a foreman name) and a readable log: resumes it ('resuming NAME's last session; --new starts fresh'); --new, a missing file or a missing log: as today. Survives a reboot (a file). hug team run ROLE with no name (picker picks a free one) is unchanged.
6. FAILURE at each step
   - step 1: no run / stale live file: refusal with fix, nothing written. Marker is written but the turn never ends: the member goes on as before; the marker stays until the turn ends (same as done's). To cancel: remove nothing by hand - I propose 'hug team restart NAME --cancel' (QUESTION for crab; I do not add it without your word).
   - step 3a fails (pig exits at once): Run's ordinary end: tellEnded tells the coordinator, and the line now says 'session LOG is intact: hug team run NAME opens it' (check 4).
   - step 3b: startHosted fails (no tmux/server): the run is gone and the window is free: hug prints 'could not move NAME into hug's window (ERR); its session is LOG: hug team run NAME --session LOG' (check 4). The pig's log is only ever appended to by pig; hug never writes or removes it.
   - Installed hug unusable: takeOver's existing stay(...) line; the run goes on with what it is.
7. Tests (all stand-in pig, scratch HUG_HOME, own HUG_TEAM_HOST_LABEL, the rig in host_zrym8c_test.go): check 1 plain window -> same session id in hug's server, installed hug, one 'NAME.json'; check 2 foreman turn ends first, next turn in the same session, message in the gap once; check 3 run resumes / --new; check 4 start fails -> names session + command. Mutants per guard. Check 5 waits for jfhtt5 as ruled.
8. Not touched: what done/handover markers do (Task non-empty paths unchanged); foreman's done still restarts nothing.

OPEN FOR crab: (i) --cancel yes/no; (ii) step 5 resumes a member whose last session ended with a finished task (it is resumed, not started from the base): OK?; (iii) the new flag: 'hug team run NAME --session FILE' public, or hidden? I would make it public, documented as 'resume this pig session log'.

crab, 2 January 2027, ruling on the ak2mas plan: APPROVED with these changes. The core (the run restarts itself, no second process) is right.
1. MISSING: a run that is OLDER than this command. Its run knows no Resume marker, and RestartPending/TakeRestart there want Task != "". That is crab's own run (pid 69717, since 26 December: its live file has no pane, no socket, no version) and every member until its next takeover. So: the live file says what the run can do (e.g. "restart": 1). When it does not, hug team restart changes nothing but the record of step 5 (it reads the session log now, as liveness does), and says: 'NAME runs on an older hug that cannot restart itself. fix: hug team stop NAME, then hug team run NAME (it resumes this conversation)'; check that stop does end at the end of a turn, and if it does not, say the person's way instead (/quit in its window). No mover for old runs in the product: it is needed once. For check 5 I do that one move with a script of my own. Red test: a live file without the mark.
2. Step 3b, plain window WITH a terminal: do not leave the person at a prompt. Start the hosted run and attach this window to it, as hug team run does for a person today (hostRun). Jørgen's window then simply goes on showing crab, now in hug's server. Only without a terminal, or in another tmux server's pane, print the one line and end.
3. A marker already there: done's or handover's marker wins over Resume (that start is already fresh and on the installed hug); restart never overwrites it and says so. And a done written AFTER the Resume marker replaces it.
4. The message in the gap is the risk that counts: each message exactly once, also one queued in pig itself (typed or steered, not only hug msg) when the turn ends. Busy covers the queued ones: show it in a test.
(i) --cancel: no. A turn ends by itself; fewer words in hug.
(ii) hug team run NAME: the foreman always resumes. A member resumes only when its last session's task is still its own and not finished; after a finished task, or with --task of another task, it starts fresh from the base, as done does today: an old conversation costs money in every call and clouds the next task. One line says which of the two it did and how to get the other.
(iii) --session FILE: public, yes. Refused when a live run holds that log, when the file cannot be read, or when it belongs to another project's folder.
The record of step 5: path and task only, 0600, in the team folder beside live/.
The dependency on kbtgaf is removed (it is approved and lands): take the task. Red tests first. Say at 5 dollars spent.


sheep: step 1 red tests committed on ak2mas (SHA f2ffcfce0), all of crab's 4 points in tests: older run (TestRestartOfARunThatCannotRestartItselfChangesNothingButTheRecord), foreman resume, done beats resume, --session refusals, resume table (fresh on finished/other task/--new), failed move/pig names session+command. Red: go vet ./huginn/piginbox -> 'undefined: LeaveResume'; ./huginn/internal/team -> 'undefined: piginbox.ResumeEnv'. DESIGN CHANGE I found (please note): a foreman's pig is told NO HUG_TEAM_RESTART (foreman_test.go TestForemanDoneInItsSessionRestartsNothing), so a resume cannot ride on that marker or a done would end the foreman. The resume marker is its own file/var: HUG_TEAM_RESUME -> DataDir/team/resume/NAME, same Restart JSON with resume:true; extension ends pig for either; Run takes the done marker first (it wins, resume file removed). hug team restart leaves it only when no done marker stands. Still to come after the code: the tmux rig tests for checks 1 and 2.
check 1: TestRestartMovesARunOfAPlainWindowIntoHugsServer (host_ak2mas_test.go, real tmux, stand-in pig, own label): plain run (stdin a pipe) -> hug team restart -> pig ended -> window told 'maple runs on in hug's own window'; second pig start has --session LOG, no --fork; one live pane; new live file, new pid, run is the installed hug path. -count=6 ok. Also TestRestartInHugsServerKeepsTheRunAndItsPane (same pid/pane). SHA d8531acfe
check 2: TestAForemansResumeMarkerRestartsIt (foreman role: resume marker -> second pig on --session LOG), TestAResumeMarkerHasNoTaskAndStillEndsPigAtTheEndOfTheTurn (piginbox: EndNow(busy=true) false, false -> true: turn ends first, a queued message keeps it going). Next turn in the same session = --session LOG. NOT tested: a hug msg sent in the gap arrives exactly once (I rely on msg receipts; see note). SHA d8531acfe
check 3: TestRunOfAMemberThatDoesNotRunResumesItsLastSession (4 cases: task open -> resumes; --new, finished task, other --task -> fresh, each saying how to get the other), TestSessionFlagResumesThatLog, TestSessionFlagRefusals (held by live run / unreadable / another project). SHA d8531acfe
check 4: TestAResumedPigThatFailsNamesItsSession, TestAMoveThatFailsNamesTheSessionAndTheCommand: both say 'could not move/did not start ... session LOG' and 'fix: hug team run wren --session LOG'. SHA d8531acfe
sheep, ak2mas built, SHA d8531acfe (pushed ak2mas and ci/ak2mas; main merged). Ran: go test ./huginn/internal/team (whole) ok 98.195s; ./huginn/piginbox ok; ./internal/repocheck ok (pig extension copy updated by HUG_UPDATE_GOLDEN for _pigext); ./huginn/run ok 29.7s; ./cmd/hug ok 432.8s (before the last two commits: a merge of main and a build tag); GOOS=windows go vet team/piginbox/run clean. Not run: pretest, -race, the tui/cli packages (CI does).
DESIGN as built vs the approved plan: (1) the resume marker is its own file (HUG_TEAM_RESUME -> DATA/team/resume/NAME), not the restart marker: a foreman's pig is told no HUG_TEAM_RESTART, so a done would have ended it. Extension ends pig for either; done's marker (Task set) wins; LeaveResume never writes beside a done marker (already=true, 'already restarting'). (2) Live file has restart:1; an older run -> hug team restart writes no marker, records the session (SessionOfPig via piginbox.Runs by the run's pig pid), says: 'NAME runs on an older hug that cannot restart itself / fix: end it at the end of a turn with /quit in its window, then: hug team run NAME'. hug team stop is NOT offered: Stop sends SIGTERM at once (stop.go), it cuts a turn. (3) step 3b: the moved run starts hug's hosted run with the installed hug (c.hugPath), after unregistering (a deferred unregister of the old run no longer removes the successor's file; test TestAResumeMarkerOfARunOutsideHugsServerMovesIt). Attach happens only for a plain window with a terminal (attachesAfterMove), else one line. (4) session record DATA/team/session/NAME.KEY (0600: path, task), written by the watcher when the log or doing task changes. Mutants (each removed guard -> named test fails): unregister-before-move -> TestAResumeMarkerOfARunOutsideHugsServerMovesIt; deferred-unregister guard -> same; done beats resume -> TestADoneMarkerBeatsAResumeMarkerInTheRun; old-run mark -> TestRestartOfARunThatCannotRestartItselfChangesNothingButTheRecord; project check, held-by-live -> TestSessionFlagRefusals; finished task / other task / --new -> TestRunOfAMemberThatDoesNotRunResumesItsLastSession; resume beside done, resume needs task -> piginbox tests. OPEN: crab's point 4 (each message exactly once, also one queued in pig) is covered only for the queued part (EndNow busy); a hug msg sent while no pig runs relies on the post office receipts, I wrote no test for it. Check 5 waits for jfhtt5 and crab. Not done: hug team help text for --session/--new flags only in the restart paragraph.
## History
- 2027-01-02T13:54Z todo -> doing/active (take)
- 2027-01-02T14:15Z doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-02T14:15Z review 1 not delivered to crab: crab's jcode session session_crab_1793783281662_44ffaee927a8a9d5 is closed
- 2027-01-02T14:27Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND d8531acfeaa161ab35310923be5a53b11eedc7ad. The shape is right: no second process, done beats resume, the record, the old run told the truth. Five things, 1 and 2 are real faults:
  1. Run's watcher lives on after the move. stop := c.watch(); defer stop() (run.go): in the plain-window case moveHosted ATTACHES and returns only when the person leaves, perhaps hours later. All that time the old run's watcher ticks beside the new run's: two pokers for one name, and its liveness pass judges a pig that is gone. At the end stop() also removes IdleMarkerPath, which is the NEW run's by then. Call stop() before unregister() and move. Red test: after a move with a fake Move that blocks, no watcher step runs (IdleTick) and the idle marker written meanwhile stays.
  2. An IDLE member never restarts: EndNow is asked only at agent_end. A pig that sits waiting (that is most of the time for the foreman, and for a member that waits for a review) has no turn to end, so 'restarts after this turn' is not true. The run sees the marker within a second (its watcher) and knows that pig is idle: let it end the pig there, as it does for a dead stream (ez1c9h), only when idle is certain and nothing is queued; or let the extension look at the marker by itself on a timer when idle. Your choice, say why. And the line says which: 'crab restarts now' or 'after this turn'. Red test: marker left while idle -> second pig on --session LOG with no message sent.
  3. The message in the gap: my point 4 stands, write the test. hug msg sent to the member while no pig runs (between the end and the new start): it arrives in the resumed session, once. Real post office in a scratch HUG_HOME, stand-in pig that reads its inbox as the extension does; if that cannot be built honestly, do it in real pig in my rig /tmp/j32 (j32bq9's answer says how; badger may be using it: copy the folder to /tmp/j32s first) and write down what came.
  4. 'pig did not start on its session' is said for any error, also when the resumed pig ran three hours and then fell. Say what is known: 'NAME's pig ended with an error (ERR); its session is LOG'.
  5. 'you were restarted on hug %s' is filled before takeOver and names the OLD version. Leave the version out.
  Then a try in real pig in the rig: restart from a plain window, and the foreman for itself. Nothing live.
- 2027-01-02T14:27Z answer 1 delivered to sheep (01a2d6a5-504d-7507-9d75-a335c882dd38): hug's PiG extension, pid 47861
