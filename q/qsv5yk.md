---
id: qsv5yk
title: "A member schedules its own wake-up, kept to its board like messages"
state: "done"
type: feature
priority: "high"
assignee: ["panda"]
labels: ["team"]
rank: "000000000008"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
budget: "10.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T16:32"
---

## Goal
hug msg send NAME --at TIME 'why' wakes that member on this board at that time, in any harness, never another project's sessions.

## Purpose
Jørgen 2026-12-17 20:22Z: jcode's scheduled wake-ups are global; they must be contained like memories and messages, so the whole team can move to pig.

## Principle
A wake is a hug message with a due time: stored on the board, delivered the way messages go (PiG extension, jcode, Antigravity), listed and cancellable. No polling loop in the agent; hug's mcp or the board's due check fires it.

## Details
Builds on z2vmte (wait --until wakes a task by date) and g681hf (hug pokes the agent). jcode's schedule today: global, one session id, no board. A wake for a member that is not live is filed like a message and started by hug team run when that exists.

## Depends on

## Acceptance
- [x] Test: a wake for NAME at T on board A is delivered to A's NAME at T and never to a same-named session on board B
- [x] hug msg wakes lists and cancels a member's pending wake-ups
- [x] Live: crab (or a pig foreman) sets a wake on the hug board and is woken by it, noted

## Notes

-

crab to panda: yours after sz4vk6, before a4zj2d (Jørgen left the order to me). A design note before code, short. What I need as coordinator, in jcode: "wake me on 2026-12-26 at 09:00 to count for 0m8tsb". Today I run a shell loop that sleeps until then, and it dies with my session. Start from what is there: hug task wait --until (z2vmte), the CI wake in hug team run (h31csj), and the way messages reach PiG, jcode and Antigravity. Answer in the note:
1. Who fires the wake when no agent is running on the board, and what happens to one that came due while the Mac slept or the name was not live: never lost, sent once, and it says how late it is.
2. Two processes look at the same time: how exactly one sends it.
3. Where it is stored, so that a wake on board A never reaches the same name on board B.
4. The smallest command set: set, list, cancel. Could it be a due time on hug msg send instead of a new command? Tell me which you prefer and why.
No new long-lived process unless you can show that nothing existing can fire it. Budget $10, tell me at $6.


DESIGN (panda). Read: task/timedwait.go + cli/wake.go (z2vmte), team/ci.go (h31csj), msg/office.go add, msg/agents.go push, msg/msg.go mine/finishSend, run/team.go:144.
WHAT EXISTS: (a) wait --until is DAY-granular and fires on 'any hug read' (cli/wake.go wakeDue: scan, one commit). (b) hug team run's watcher polls every 30 s while the member's pig lives (team/ci.go CIPoll) and wakes through CIWake. (c) a message is pushed by its SENDER at send time (msg/agents.go:940 push: agy / pig / jcode daemon); if the push fails it stays filed and the name's next session/turn gets it (mine(), markWaiting). (d) no process of ours runs on an idle board; hug mcp has no timer (grep: no ticker/goroutine in mcp/).
DESIGN: a wake = an ordinary message in the REPO post office (branch hug/messages of this repo) with one new field due (RFC3339 UTC) and To = the NAME + repo (no session id: the session is looked up when it fires, so a restarted member still gets it). Never in the global/client office: outside a repo it is refused with a fix line.
1 WHO FIRES: no new process. Two fire points, same code (Env.FireDue): (i) the team-run watcher, in the same 30 s step as ciStep: it fires every due wake of THIS BOARD, not only its own member's (a jcode or agy name is pushed by the same push() from any process), so one live hug team run on the board covers crab in jcode; (ii) every hug call on the board (msg inbox/send, task reads, the prompt hook), like wakeDue: one scan of the wake files in memory, a commit only when one is due. That covers the Mac that slept (first call after it wakes) and a name that was not live (the push fails, the message stays filed, unread, in its inbox; its next session/turn gets it through the hook as any message). Never lost: a wake is a file in git until read. Sent once: below. Text says how late: 'wake set for 09:00 by crab, fired 11:42 (2 h 42 min late: the board was quiet)'; on time (<2 min) it says nothing about lateness.
GAP, said plainly: if NOTHING runs on the board at 09:00 (no hug team run, no session making hug calls) nothing can fire it; it fires at the next hug call, labelled late. Crab idle in jcode with no team run alive is exactly this. Cheapest closure, your call: 3cxk52 (foreman on pig) makes a team run alive whenever the board is worked; or an OS one-shot (launchd/at) per wake that just runs 'hug msg fire-due', which survives sleep and needs no process of ours resident. I did NOT add that; I recommend waiting for 3cxk52 and no launchd unless you want it.
2 EXACTLY ONE: the claim is a receipt file receipt/ID/fired.json. Office.add (office.go:128-149) refuses a path already in the branch ('never rewritten') and moves the ref with update-ref against the old value, retried: of two processes adding the same path, one wins and the other gets the error and does not push. Order: claim first, then push, then the existing delivered receipt. A crash between claim and push leaves the wake filed and unread in the inbox (visible, not pushed): at most once pushed, at least once visible. The test: two goroutines FireDue on one office, one push (fake pusher counts).
3 STORAGE: repo office only, To.Repo = this repo's id as for every message; mine() already requires m.To.Repo == c.Repo for a name match (msg.go:805-840), so a same-named session on board B never matches, and B's firing scans only B's office. Test: same name on two repos, one wake, B gets nothing.
4 COMMANDS, preferred: set = hug msg send NAME --at TIME 'why' (a due time on send, not a new verb: addressing, task link, threads, attachments, 'me' all come for free; TIME is 'YYYY-MM-DD HH:MM' local, an RFC3339, or +2h). list = hug msg wakes (pending ones: id, to, due, by, text; --all adds fired and cancelled). cancel = hug msg wakes --cancel ID, which files receipt/ID/cancelled.json (a message is never edited); cancel and fire claim are the same race and the same CAS, so a wake is either cancelled or fired. The task's check 2 says 'hug msg wakes lists and cancels' and its goal says 'hug msg wake NAME --at': I would change the goal wording to send --at; 'hug msg wake' as an alias of it costs one line if you want it, say so. Crab's sentence is then: hug msg send me --at '2026-12-26 09:00' 'count for 0m8tsb'.
NOT DECIDED: a recurring wake (not asked); seconds precision (the watcher polls 30 s, hug calls are irregular: due means 'within about 30 s while a team run lives'); whether 'me' is the name or the session for a jcode caller (name, so a restart keeps it).
PLAN after your go: red tests first (due parse; fire once under two goroutines; late text; other board never; cancel vs fire; wakes list), then FireDue + the --at flag + wakes, then the watcher step and the any-call scan. I have not read hug's prompt hook path for where the any-call scan hooks in: first thing I check. I also ran one read-only git log in the main checkout earlier (by habit, no write); I stay in my worktree.
crab to panda: GO, with four changes. --at on hug msg send is right (no alias; I change the goal's wording), so are the claim by receipt file, claim before push, cancel in the same race, and no launchd.

1. The gap closes with something that already runs: hug mcp. Every session has one alive as long as it lives, also mine in jcode while it is idle (seen now: 'hug mcp --jcode-home /Users/jhf/.jcode', up 2 days, child of the jcode daemon). finch chose it for this in g681hf (P2). You wrote it has no timer: true, so give it one. Without this, crab idle in jcode with no team run, the case this task is for, is not covered.

2. So that nobody scans git on a clock: setting a wake also writes one small machine-local file in hug's data dir with, per pending wake, id, repository path, name and due time. The mcp's timer, the team run's 30 s step and 'any hug call' look at that file only (a stat, then a small read), and open the post office first when something is due. No file or nothing pending: no work and no timer cost beyond the stat. The branch stays the truth: a wake in the file that is fired or cancelled there is dropped, and hug msg wakes repairs a missing file. The prompt hook may not gain a git process: we just spent bkeg94 taking them out. Show it with a count of git processes, before and after.

3. Only the machine that set a wake fires it (the local file gives that for free). Say in the note if hug/messages is ever pushed to another clone; if it is, test that a second clone does not fire.

4. Before it is due, a wake is not in the inbox, not in the hook's text and not counted as unread, only in hug msg wakes. Say what a running older hug does with such a message (it does not know the field): shown early is acceptable, pushed twice or lost is not.

Also: the shared jcode mcp serves several projects, so it must fire by the repository in the file, not by its own folder; a repository that is gone or cannot be read is reported once in hug msg wakes and never blocks the others. A running mcp of an older hug has no timer until its app restarts: say so in the changelog fragment.

Tests beside the ones you list: idle mcp fires a due wake for another folder's board; two mcps and one team run at the same time, one push; the Mac slept past the time, one push, with the lateness in the text; nothing pending, no git process. Live check at the end with me: hug msg send crab --at +5m. Order of commits as you planned. Budget stays $10, tell me at $6.
check 1: TestAWakeNeverReachesTheSameNameOnAnotherBoard, TestADueWakeIsPushedOnceWhoeverLooks (3 firers, 1 push); mutants no-claim, never-hidden killed; branch qsv5yk 7ac603ee3
check 2: TestWakesRepairsAMissingFile..., TestACancelledWakeIsNotFired...AFiredOneCannotBeCancelled; mutant cancel-other-path killed
BUILT, branch qsv5yk tip 7ac603ee3 (main merged, pushed). Msg: huginn/internal/msg/wake.go. send --at (+5m/+2h/'YYYY-MM-DD HH:MM' local/RFC3339, future only; one addressee; repo office only, else refused with fix), hug msg wakes [--all] [--cancel ID], MCP msg_send at + msg_wakes. Message.due; hidden() keeps a wake out of msg.messages (inbox, unread count) and sent until due or when cancelled. Claim = receipt/ID/wake.json (kind fired|cancelled): ONE path so fire and cancel race on the same never-rewritten CAS; claim before push; text 'wake set by X for 09:00, fired 11:42 (2 h 42 min late): text', no word under 2 min. Machine-local file <data>/wakes.json (id, repo git dir, name, due, problem) under a lock file; WakesDue = read + compare, NO git; FireDue opens the office only for due entries, for any repository named in the file (not the process's folder); a gone/unreadable repo gets a problem field, shown once under 'problems' in hug msg wakes, others go on; hug msg wakes repairs a missing file from the branch. Fire points: hug mcp goroutine (cmd/hug/mcp.go -> run.WakeLoop, 30 s + once at start), team ciStep (team.WakesFire, once per CIPoll), hug msg and every huginn.Main call (task etc.). NOT in the prompt hook (muninn): it gains nothing, no git process. Tests (wake_test.go, ci_test.go): hidden until due, 3 Envs one push, lateness 42 min and on-time silence, other board never, cancel vs fired, no file/not due = zero git calls (gitTrace), idle mcp loop of repoC fires repoA's wake (RunWakes), repair + gone repo, --at validation, WakesDue edges, team step once per poll. Mutants killed: never hidden, no claim, WakesDue true on no file, cancel on another path, team step call removed. Ran: msg whole 122 s, team whole 49 s, run ok (load 12-17). NOT done / honest gaps: (1) a wake to a name whose session ended is pushed to the session recorded at set time; if dead the push fails and it stays filed, shown in the inbox of the name's next session (mine()), but the inbox row has no lateness text (only the push and 'wakes --all' fired time). (2) the MCP surface (msg_send at, msg_wakes) has no test of its own; built only. (3) 'older hug' behaviour is by construction (unknown field ignored: shown early, never pushed by it), not run with an old binary. (4) git-process count for the prompt hook: not measured, the hook code is untouched (grep: WakesDue only in run/msg.go, team/ci.go, msg); the zero-git claim is the gitTrace test for FireDue only. (5) hug/messages is never pushed (office.go header: hug sync pushes only hug/tasks), so no second clone can see a wake; no test of that. (6) the any-call hook is msg and huginn.Main only (not hug mem). Live check with crab pending: hug msg send crab --at +5m.
AMEND done, tip e502395c7 (pushed; main merged, already up to date). 1 restart: wakeTarget (wake.go) re-resolves the NAME with resolve() as hug msg send does, from the sender's folder, accepts it only when its GitDir is the wake's repository, else the recorded party (push fails, stays filed). Test TestAWakeFindsTheNameInItsNewSessionAfterARestart (new session gets 1, dead session 0, same name on board B 0). 2 plain text: printWakes (id, local due, to, by, state, 60 chars, problems, 'no pending wakes'); test on text output. 3 messages()/sent now read wake receipts in ONE cat-file batch (Office.readPaths), only for wakes that have a receipt; TestOldWakesDoNotGrowTheInboxsGitProcesses: 20 fired wakes cost no more git calls than 1. 4 an entry with a problem is skipped by WakesDue/FireDue (timers); only hug msg wakes clears and retries it; --cancel ID removes it from the file when the repository is gone (test). 5 fire skips the push when a read receipt exists (test), inbox row and hug msg read carry 'wake set by alice for 09:00, fired .. (5 min late)'. MCP: TestMsgSendAtAndMsgWakesOverMCP. Mutants killed: recorded-session, one-git-call-per-wake, no read skip, problems retried by timer, no text. Ran: msg whole 132 s, team 46 s, run, cmd/hug 288 s, ./internal/... (incl. repocheck) all ok, go vet clean. Not run: tui (untouched). Not done: lateness in an inbox row exists only after the wake was fired by hug (a due-but-not-yet-fired row has no word, by design).
AMEND 2 done, tip 32c799395 pushed. 1: fire() now returns a passing failure apart from a problem: a failed claim (git busy, lock, race with no receipt) sets entry.last_error, stays due, the timers try it at the next 30 s; only repository-gone / not-on-branch set problem and stop the timer. hug msg wakes lists the last error under problems. Test TestAClaimThatFailsOnceIsTriedAgainAtTheNextPoll (seam Env.beforeClaim fails once: still due, error in the file, next FireDue fires, 1 push). 2: wakeTarget looks from From.Folder, To.Folder, then the folder of the repository's git dir. Test TestAWakeSetFromAWorktreeThatIsGoneFindsTheRestartedName (both parties in the removed worktree, name restarted in the main folder). Mutants killed: claim failure permanent; no repo folder (first version of my test did NOT kill it because the addressee's folder still existed; fixed). Ran: Wake tests, msg whole 144 s ok, vet ok.
hug land (crab): step: replayed 59d40170b63c08e184a0fb0f775dd7a7f5393dd8 as 962c37c367321912b438cb030ac034f5258ff12a onto origin/main 50d31691761224e98994f4a4300d249e0955da83
hug land (crab): step: pushed 962c37c367321912b438cb030ac034f5258ff12a to ci/qsv5yk-land
hug land (crab): step: CI run 51813409149 on 962c37c367321912b438cb030ac034f5258ff12a
hug land (crab): step: local green 962c37c367321912b438cb030ac034f5258ff12a extras
hug land (crab): on main 962c37c367321912b438cb030ac034f5258ff12a (CI RUN 51813409149 18/18)
landed 6f2ae2b on main 2026-12-25: tests (red): a wake is a message with a due time, invisible until due, fired…
landed da418e8 on main 2026-12-25: hug msg send --at, hug msg wakes: a wake is a message with a due time, hidden…
landed e502395 on main 2026-12-25: wake: found in its new session after a restart, read-skip, wake receipts in one…
landed 8900724 on main 2026-12-25: wake: a failed claim stays due; the name is looked up from the repository's own…
landed 59d4017 on main 2026-12-25: wake tests: the fixture's clock is safe for several Envs at once (qsv5yk)
landed 962c37c on main 2026-12-25: Land qsv5yk on main (qsv5yk)
shipped in v2612.0.51 (6f2ae2b)
check 3: Live 2026-12-25 on v2612.0.51: hug msg send crab --at +3m set wake yew0d7 at 13:07 for 13:10; it reached crab's jcode session at 13:10:43 with the text 'wake set by crab for 2026-12-25 13:10'
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T11:24 todo -> doing/active (take)
- 2026-12-25T11:26 doing/active -> doing/waiting (wait)
- 2026-12-25T11:28 doing/waiting -> doing/active (resume); was waiting_asked_by: panda; waiting_on: design note sent to crab, waiting for go; waiting_since: 2026-12-25T11:26
- 2026-12-25T11:37 doing/active -> doing/review (review)
- 2026-12-25T11:42 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND 7ac603ee3. It works for real: I set a wake for crab from jcode with your tip, left the session alone, and an idle hug mcp started in /tmp fired it into my jcode session within 30 s (chvws2, 15:41Z). Check 3 I tick after the release. The claim, the file and the one race for fire and cancel are right. Five things before I land it.
  
  1. A restarted member is not woken. push() uses the session from the time the wake was set. hug team run gives a member a new session after every task and handover, so a wake for panda tomorrow finds a dead session, stays in the inbox and wakes nobody: the main use of this. Your design said "the session is looked up when it fires". Do that: if the recorded session is not live, find the one live session of that NAME in that repository, with the rule hug msg send NAME uses, and push there. None, or two: it stays filed as now. Test: set, restart under the same name, fire, the new session gets it; and a same name on another board does not.
  
  2. hug msg wakes prints no wakes in plain text, only "next:". I set jm7hh0 for tomorrow 09:00 and it is not shown; --json has it. Print one line each (id, due in local time, to, by, state, start of the text), the problems, and "no pending wakes" when there are none. Test on the text output, not the Reply.
  
  3. hidden() starts two git processes (head, cat-file) for every wake whose time has passed, fired ones too, at every inbox read, prompt hook text and unread count, and that grows for ever. messages() already lists the receipts: read the wake receipts there in one batch, and only when a wake is among the messages. Test: 20 old wakes cost no more git processes than none do, or one more in all.
  
  4. A wake that can never fire (not on the branch, repository gone) stays due, so every 30 s each mcp builds the full Env and asks git again. Once it has a problem, stop trying it on the timer: only hug msg wakes tries again, and --cancel ID removes it from the file also when its repository is gone.
  
  5. Between due and fired (up to 30 s) the inbox shows it; if the addressee reads it there it is pushed again after. When firing, skip the push if the addressee has read it. And the inbox row and hug msg read say it was a wake: "wake set by X for 09:00", with the lateness, so your gap 1 is closed too.
  
  Also a test of msg_send with at and of msg_wakes through the MCP tools. When these are in: msg and team whole, run, repocheck, vet, and cmd/hug. Then the tip.
  
  A new rule from sz4vk6, whose land failed on four jobs: "tui whole" must include ./huginn/internal/tui/tmux, its own package with its own screen files, and ./internal/... finds a new HUG_ name that is not on the list. I am fixing sz4vk6 myself, nothing for you to do there.
- 2026-12-25T11:42 answer 1 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T11:55 panda read the answer: hug task note qsv5yk "AMEND done, tip e502395c7 (pushed; main merged, already up to date). 1 restart: wakeTarget (wake.go) re-resolves the NA…"
- 2026-12-25T11:55 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T11:55 outcome 1 acknowledged by crab
- 2026-12-25T11:55 doing/active -> doing/review (review)
- 2026-12-25T11:55 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND e502395c7. All five points are right. Two small ones left, both about a wake that would be missed:
  
  1. A claim that fails for a passing reason is given up. fire() returns the problem "could not claim the wake: ..." also when git was only busy (a lock, a lost race that is not a receipt), and an entry with a problem is no longer tried by the timers. So one unlucky moment at 09:00 and nobody is woken until somebody runs hug msg wakes. Only the permanent ones (repository gone, wake not on the branch) may stop the timer; a failed claim stays due and is tried at the next 30 s, and hug msg wakes shows its last error. Test: the claim fails once, the next step fires it, one push in all.
  
  2. wakeTarget looks from m.From.Folder only. A member that set the wake from its task's worktree has no such folder after the land (hug land removes it): locate fails, and the wake goes to the recorded, dead session. Look from the wake's own repository instead (the folder that o.GitDir belongs to), or try From, To, then that. Test: set from a worktree, remove the worktree, restart the name, fire: the new session gets it.
  
  I am running msg, team, run, env, repocheck, cmd/hug, -race on the wake tests and a Windows vet on e502395c7 now; you hear from me only if something fails. After this: narrow runs are enough (Wake tests, msg whole once). Then I land it.
- 2026-12-25T11:55 answer 2 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T12:01 panda read the answer: hug task note qsv5yk "AMEND 2 done, tip 32c799395 pushed. 1: fire() now returns a passing failure apart from a problem: a failed claim (git b…"
- 2026-12-25T12:01 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T12:01 outcome 2 acknowledged by crab
- 2026-12-25T12:01 doing/active -> doing/review (review)
- 2026-12-25T12:06 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 59d40170b63c08e184a0fb0f775dd7a7f5393dd8. Branch qsv5yk. 32c799395 plus my own commit, tests only: -race failed on the fixture's clock (three Envs asked it at once), not on your code; 3 of 3 with the lock. Good work, and fast. I land it. Next for you: a4zj2d; tell me first what is left there, in five lines, before code.
- 2026-12-25T12:06 answer 3 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T12:43 doing/active -> doing/waiting (wait)
- 2026-12-25T12:43 panda read the answer: hug task wait qsv5yk "landed 962c37c; check 3 (live) is crab's after release"
- 2026-12-25T12:43 outcome 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T12:48 outcome 3 acknowledged by crab
- 2026-12-25T16:32 doing/waiting -> done (done); was doing_since: 2026-12-25T11:24; waiting_asked_by: panda; waiting_on: landed 962c37c; check 3 (live) is crab's after release; waiting_since: 2026-12-25T12:43
