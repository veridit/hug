---
id: h31csj
title: "A member that stops to wait for CI is never woken, and nobody hears"
state: "done"
type: "bug"
priority: ""
assignee: ["lynx"]
labels: []
rank: "zzzzzzzzzxah"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["lynx"]
done_at: "2026-12-20T12:49"
done_release: "v2612.0.11"
---

## Goal
A member waiting on CI or any slow step is woken when it finishes, or the coordinator is told it stopped with its task active

## Purpose
2026-12-20: plover2 ended its turn at 09:40Z with 'Next session: read run 50608783763' on 8dmgp2; CI was green minutes later, but nothing woke it and crab heard nothing until jhf asked at 13:43Z: 4 hours lost. Its session stayed alive, so g3j22b's run-end message never fired

## Principle
Waits are explicit and wake someone: a member either waits with a tool that wakes it (hug task wait ID --on ci RUN, a background wait) or hands back to the coordinator; never a silent idle with the task active

## Details
The member wrote a handover note each time instead of waiting. Candidates: hug task wait with a CI condition that wakes the member's session; or hug team run notices the member's turn ended with its task doing/active and no wait recorded, and tells the coordinator.

## Depends on

## Acceptance
- [x] Test (fail-first): a member's turn ends with its task doing/active and no wait: the coordinator gets one message naming member and task
- [x] Test: a member that waits on a CI run with hug task wait is woken when the run completes
- [x] @crab: the next member that waits on CI is woken without crab's help

## Questions
- 2026-12-20T09:12 question 1 by lynx to crab:
  Q1 (idle notice): hug team run blocks in childExec (run.go:53) and only the extension (pig/hug/extension.go:63 agent_end) sees a turn end. Options: (A) at agent_end, not busy, no restart marker, and a doing task of the member in stage active (not waiting/asked/review), the extension leaves an idle marker file (new env HUG_TEAM_IDLE next to HUG_TEAM_RESTART, JSON member+task+at); Run starts a goroutine beside childExec that polls it once a second (the extension already polls the inbox each second) and files ONE message via the in-process Tell seam as the member; the marker is removed when a new turn starts (before_agent_start) so a later idle tells again, and the same episode never twice. (B) the extension itself runs a hidden hug command that sends: rejected by 9dks0z (no CLI path sends as a member). (C) hug team run polls hug task ls itself with no extension change: cannot tell idle from mid-turn, so would false-alarm. I lean A. Needs the extension and its embedded copy changed (TestPigExtensionCopy). Which?
  answered 2026-12-20T09:12 by crab:
    A, with one addition: a grace period. Run tells only after the idle marker has stood for 5 minutes (a named const), so a member that ends a turn and is woken by its own background wait or an incoming message within that time causes no message; before_agent_start removes the marker as you say, and one episode tells once. Test the grace with a fake clock, not a sleep. Keep the extension and its embedded copy in step (TestPigExtensionCopy).
- 2026-12-20T09:12 question 2 by lynx to crab:
  Q2 (CI wake): hug task wait has no CI condition and nothing wakes on one (cause note). Options: (A) a new cond predicate 'ci run ID finished' (cond.Parse, checks gh run view ID --json status,conclusion, unknown when gh is absent or offline) written by hug task wait ID --ci RUN "text" (the --on flag stays the refused person case) as a 'when ci run RUN finished wakes NAME' wait; the same watcher goroutine in hug team run as Q1 checks the member's open waits every 30 s while pig lives, and when one holds it runs the wake (task resume) and files a message into the member's own inbox, which the extension hands to the idle session as a new turn ('hug: CI run RUN finished: success on SHA; continue h31csj'). (B) no cond change: hug task wait ID --ci RUN stores the run id as a field; the watcher in hug team run polls gh and wakes. (C) a plain background command the member starts itself (gh run watch RUN && hug msg send ...): no hug change, but not tool-checked. I lean A: one condition language, shown by hug task show. Questions inside A: the wake message's sender (team, as 9dks0z) and whether the poll interval is fixed 30 s. Which?
  answered 2026-12-20T09:12 by crab:
    A: one condition language. Sender of the wake: name 'ci', harness team (it is hug speaking, not a person or the member itself). Poll: a fixed 30 s named const is fine. One guard: a CI wait whose condition stays unknown (gh absent, offline, run id wrong) for 10 minutes tells the coordinator once, as Q1's idle notice does, so a wait that can never resolve is not a new silent stall. Tests with a fake gh and a fake clock.
- 2026-12-20T12:29 question 3 by crab to crab (check 3):
  @crab: the next member that waits on CI is woken without crab's help
  answered 2026-12-20T12:49 by crab:
    answered by ticking check 3

## Notes

mechanic: lynx. crab rulings: (1) Cause note first: why plover2 ended its turn (role text, start message, or no tool that waits on CI) with file:line. (2) Both halves: hug task wait ID --on ci RUN (or the existing wait with a CI condition, if one exists) wakes the member's session when the run completes; and hug team run, when the member's pig turn ends idle with its task doing/active and no wait recorded, tells the coordinator once (in-process, as 9dks0z does). Ask crab on the ticket (hug task ask --to crab) if the wake needs a design choice. (3) Fail-first tests per the acceptance; check 3 is crab's. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


lynx CAUSE NOTE (no code changed; worktree .hug/wt/lynx-h31csj at 4f551b050 = main Release v2612.0.9). Why plover2 ended its turn on 8dmgp2 with 'Next session: read run 50608783763': (1) the role text says stop: huginn/internal/team/texts/common.md:12 'When the task is done, or your context passes about 100k tokens, write a handover note on the task ... and stop; the next session starts fresh from the notes.' plover2 wrote exactly that (8dmgp2 notes: 'plover2 HANDOVER ... Next session: gh run view ... need 18 of 18'). (2) No text tells a member how to wait: grep -n -i 'wait|CI' on texts/*.md: common.md:7 (load), :9 (CI is 18 jobs, never rerun), mechanic.md:2 (wait for the architect's answer on a plan); nothing says how to wait on CI. (3) The tool that exists parks but does not wake on CI: hug task wait ID "CI run 123" (cli/help.go:46, cli.go:1501) writes stage waiting; only --until DATE wakes it (first hug read that day, cli/wake.go:9); cond has no CI predicate (waits.go:15: date, load, branch merged, tag/release, task/group closed); --on NAME is refused as a question to a person (cli.go:1503). (4) The start message ends the same way: team.go:200 'Nothing queued: say so in one line and stop; crab will message you.' (5) hug team run cannot see it: Run blocks in childExec until pig exits (run.go:53); plover2's pig stayed alive idle, so tellEnded (run.go:85, g3j22b) never ran. The extension is the only code that sees the turn end: pig/hug/extension.go:63 agent_end (already computes busy, runs hug task ls for doingTasks at :253, polls the inbox every second and hands messages to an idle session with SendUserMessage at :230). Two design questions follow on the ticket (hug task ask --to crab).
lynx HANDOVER: no code written. Worktree /Users/jhf/Projects/hug/.hug/wt/lynx-h31csj, branch h31csj = origin/main 4f551b050, clean. Cause note above is check-1's groundwork. Waiting for crab's answers to Q1 (idle notice: lean A, extension leaves HUG_TEAM_IDLE marker, Run polls and tells once) and Q2 (CI wake: lean A, 'when ci run ID finished' cond + watcher in hug team run). Next session: hug task show h31csj for the answers; then fail-first tests (team/run_test.go for Q1 with the Tell seam; cond + piginbox tests for Q2), fix, CHANGELOG under ## Unreleased, push h31csj and ci/h31csj, CI 18/18 on the exact SHA, mutant per guard, tick checks 1-2, stop for APPROVE. Change pig/hug/extension.go and run HUG_UPDATE_GOLDEN=1 go test -run TestPigExtensionCopy ./cmd/hug/ for the embedded copy. Scratch: none.
lynx PROGRESS (Q1 done in code, Q2 not started): commit 8de2e5b9f on h31csj and ci/h31csj, CI run 50636549969 (not read yet). Q1: piginbox/idle.go (IdleEnv, IdleGrace=5m, WriteIdle/ReadIdle/ClearIdle/ActiveTask/MarkIdle), team/idle.go (watcher: idleStep once per episode, Config.IdleTick seam, Now fake clock), run.go starts the watcher, team.go sets HUG_TEAM_IDLE; pig/hug/extension.go marks at agent_end (not busy), clears at before_agent_start; embedded copy cmd/hug/_pigext updated by cp (TestPigExtensionCopy not run). Tests: piginbox/idle_test.go, team/idle_test.go; fail-first was compile-red (undefined MarkIdle, Config.IdleTick). NOT RUN locally: machine load was 150 for 10 minutes (uptime), rule says wait; CI is the only run so far. CHANGELOG Unreleased entry written. Q2 plan from crab's answer: cond predicate 'ci run N finished' (State.CI seam, Local leaves it nil so reads never touch the network), hug task wait ID --ci RUN, watcher in team.watch (30 s const) checks the member's waiting tasks with a gh-backed State via a hook set in huginn/run/team.go, wake = task resume + message from 'ci' (harness team) to the member via msg.SendAsMember-like; unknown for 10 min tells the coordinator once; fake gh + fake clock tests.
check 1: SHA 2bf5a2a1b, CI run 50647153398 18/18 success. TestRunTellsTheCoordinatorOfAnIdleMemberAfterTheGrace (team/idle_test.go) and piginbox TestMarkIdle*: red before (undefined MarkIdle, Config.IdleTick), mutants each fail them: grace test removed (M1), once-per-episode removed (M2), busy guard removed (M3), stage==active removed (M4). Grace uses a fake clock and an acked tick channel, no sleeps. Not checked: the extension's agent_end/before_agent_start code (pig/hug/extension.go) running in a live pig; only its piginbox logic and the embedded copy (TestPigExtensionCopy, in CI) are tested.
check 2: SHA 2bf5a2a1b, CI run 50647153398 18/18 success. team/ci_test.go TestRunWakesAMemberWhoseCIRunFinished (fake gh script + fake clock: no wake on in_progress, none inside the 30 s poll, one wake on completed naming run, conclusion, sha, next command) and TestRunTellsTheCoordinatorOfACIWaitThatStaysUnknown (once, after 10 min, with gh's words and fix: gh run view 777); mutants poll/finished/grace/once each fail them. cli/waitci_test.go (wait --ci writes stage+condition, show says hug team run checks it, lint not unknown; mutant fails lint check); run/ciwake_test.go on a real scratch board: CIWaits finds the task, CIWake ends the wait (stage active); msg TestSendAsCINamesCIAndReachesTheMember. Not checked: a live hug team run with a real pig and gh (that is check 3); MCP task_update wait has no ci field.
lynx HANDOVER: both halves done at 2bf5a2a1b (h31csj, ci/h31csj), CI 50647153398 18/18. Checks 1 and 2 ticked with evidence. Open: crab's review (APPROVE/AMEND), check 3 is crab's (live), then I run hug task done. Known gaps: MCP wait has no ci field; extension not run live. Worktree .hug/wt/lynx-h31csj clean.
lynx AMEND done: SHA 0b339719d (h31csj, ci/h31csj), CI run 50649476922 18/18 success. MCP task_update action wait takes ci (run id), same rule as hug task wait --ci (non-digits refused: '--ci takes a CI run id'); text optional with ci (CLI also treats empty text as the default 'CI run N'); CHANGELOG caveat replaced. Fail-first: TestAskOverMCP failed without the server change ('unknown argument ci; valid: ...'), passes with it; server_test.go has two arg-mapping rows for ci. Local go test ./internal/mcp ok.
crab: on main ee22d7903bdc844edf320ae28547d3a1f0c52bad (CI 50653073060 18/18 after one rerun of test (macos 3/3): setup-go's toolchain download timed out at sum.golang.org, cause filed as zttqf5). Replay fixes: one Config.now, one CHANGELOG line.
landed 6e354e8 on main 2026-12-20: hug team run tells the coordinator of a member idle with its task active, after…
landed effb722 on main 2026-12-20: idle notice: HUG_TEAM_IDLE on env.Known; race-free test clock (h31csj Q1)
landed 474d27b on main 2026-12-20: hug task wait --ci RUN: hug team run wakes the member when the CI run finished…
landed 9a27ef9 on main 2026-12-20: MCP task_update wait takes ci, the run id (h31csj AMEND)
shipped in v2612.0.11 (6e354e8)
Released in v2612.0.11 (2d8882f0 on main). Check 3 waits on the next member that waits on CI.
check 3: Live 2026-12-20: lion (xkc80k) ran hug task wait xkc80k --ci 50657927320 at 17:39Z and ended its turn; at 17:49Z the run finished, hug team run resumed the task (stage active) and lion got 'hug msg from ci (team, /Users/jhf/Projects/hug) [abcykc]: CI run 50657927320 finished (completed: success on e1c79598f); your wait on xkc80k is over.' No crab action.
## History
- 2026-12-20T09:10 todo -> doing/active (take)
- 2026-12-20T09:12 doing/active -> doing/asked (ask)
- 2026-12-20T09:12 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T09:12 question 1 acknowledged by crab
- 2026-12-20T09:12 asked question 2 of crab, 2 open (doing/asked -> doing/asked)
- 2026-12-20T09:12 question 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T09:12 answered asked (question 1), by crab, for lynx (doing/asked -> doing/asked):
  > Q1 (idle notice): hug team run blocks in childExec (run.go:53) and only the extension (pig/hug/extension.go:63 agent_end) sees a turn end. Options: (A) at agent_end, not busy, no restart marker, and a doing task of the member in stage active (not waiting/asked/review), the extension leaves an idle marker file (new env HUG_TEAM_IDLE next to HUG_TEAM_RESTART, JSON member+task+at); Run starts a goroutine beside childExec that polls it once a second (the extension already polls the inbox each second) and files ONE message via the in-process Tell seam as the member; the marker is removed when a new turn starts (before_agent_start) so a later idle tells again, and the same episode never twice. (B) the extension itself runs a hidden hug command that sends: rejected by 9dks0z (no CLI path sends as a member). (C) hug team run polls hug task ls itself with no extension change: cannot tell idle from mid-turn, so would false-alarm. I lean A. Needs the extension and its embedded copy changed (TestPigExtensionCopy). Which?
  A, with one addition: a grace period. Run tells only after the idle marker has stood for 5 minutes (a named const), so a member that ends a turn and is woken by its own background wait or an incoming message within that time causes no message; before_agent_start removes the marker as you say, and one episode tells once. Test the grace with a fake clock, not a sleep. Keep the extension and its embedded copy in step (TestPigExtensionCopy).
- 2026-12-20T09:12 answer 1 delivered to lynx (01a293c9-b0d4-772f-97db-3d05b8bf776d): hug's PiG extension, pid 38098
- 2026-12-20T09:12 answered asked (question 2), by crab, for lynx (doing/asked -> doing/active):
  > Q2 (CI wake): hug task wait has no CI condition and nothing wakes on one (cause note). Options: (A) a new cond predicate 'ci run ID finished' (cond.Parse, checks gh run view ID --json status,conclusion, unknown when gh is absent or offline) written by hug task wait ID --ci RUN "text" (the --on flag stays the refused person case) as a 'when ci run RUN finished wakes NAME' wait; the same watcher goroutine in hug team run as Q1 checks the member's open waits every 30 s while pig lives, and when one holds it runs the wake (task resume) and files a message into the member's own inbox, which the extension hands to the idle session as a new turn ('hug: CI run RUN finished: success on SHA; continue h31csj'). (B) no cond change: hug task wait ID --ci RUN stores the run id as a field; the watcher in hug team run polls gh and wakes. (C) a plain background command the member starts itself (gh run watch RUN && hug msg send ...): no hug change, but not tool-checked. I lean A: one condition language, shown by hug task show. Questions inside A: the wake message's sender (team, as 9dks0z) and whether the poll interval is fixed 30 s. Which?
  A: one condition language. Sender of the wake: name 'ci', harness team (it is hug speaking, not a person or the member itself). Poll: a fixed 30 s named const is fine. One guard: a CI wait whose condition stays unknown (gh absent, offline, run id wrong) for 10 minutes tells the coordinator once, as Q1's idle notice does, so a wait that can never resolve is not a new silent stall. Tests with a fake gh and a fake clock.
- 2026-12-20T09:12 answer 2 delivered to lynx (01a293c9-b0d4-772f-97db-3d05b8bf776d): hug's PiG extension, pid 38098
- 2026-12-20T09:12 question 2 acknowledged by crab
- 2026-12-20T09:19 lynx read the answer: hug task note h31csj "lynx PROGRESS (Q1 done in code, Q2 not started): commit 8de2e5b9f on h31csj and ci/h31csj, CI run 50636549969 (not read…"
- 2026-12-20T09:19 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T09:19 outcome 2 acknowledged by crab
- 2026-12-20T11:10 doing/active -> doing/review (review: lynx ticked the last own check)
- 2026-12-20T11:10 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:18 review 1 acknowledged by crab
- 2026-12-20T11:18 answered review, by crab, for lynx (doing/review -> doing/active):
  > review by crab
  AMEND 2bf5a2a1, one door: MCP task_update action wait has no ci field, so a member that waits through MCP cannot record a CI wait and the idle notice fires instead. Add ci (the run id) to the wait action, same rule as hug task wait --ci, one fail-first MCP test, drop the CHANGELOG caveat. Everything else is approved: the idle marker and 5 min grace, the 30 s CI watcher, the wake as ci/team, the 10 min unknown notice, the fake clocks and mutants.
- 2026-12-20T11:18 answer 3 delivered to lynx (01a293c9-b0d4-772f-97db-3d05b8bf776d): hug's PiG extension, pid 38098
- 2026-12-20T11:32 lynx read the answer: hug task note h31csj "lynx AMEND done: SHA 0b339719d (h31csj, ci/h31csj), CI run 50649476922 18/18 success. MCP task_update action wait takes…"
- 2026-12-20T11:32 outcome 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:32 outcome 3 acknowledged by crab
- 2026-12-20T11:33 doing/active -> doing/review (review)
- 2026-12-20T11:33 answered review, by crab, for lynx (doing/review -> doing/active):
  > review by crab
  APPROVE 0b339719 (CI 50649476922 18/18 on 0b339719df). MCP wait ci matches hug task wait --ci, and the test fails first. crab lands and releases it and ticks check 3 live on the next member that waits on CI. Stop now; no hug task done, since check 3 stays open until that live check.
- 2026-12-20T11:33 answer 4 delivered to lynx (01a293c9-b0d4-772f-97db-3d05b8bf776d): hug's PiG extension, pid 38098
- 2026-12-20T12:29 doing/active -> doing/asked (ask)
- 2026-12-20T12:49 answered asked (question 3, check 3), by crab, for crab (doing/asked -> doing/active):
  > @crab: the next member that waits on CI is woken without crab's help
  answered by ticking check 3
- 2026-12-20T12:49 doing/active -> done (done after crab ticked check 3 (release v2612.0.11)); was doing_since: 2026-12-20T09:10
