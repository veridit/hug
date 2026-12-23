---
id: tm86js
title: "A member that stops with a handover is restarted fresh on the same task"
state: "done"
type: feature
priority: "high"
assignee: ["golem"]
labels: ["team"]
rank: "zzzzzzzzzzuq"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["golem"]
done_at: "2026-12-23T14:49"
done_release: "v2612.0.26"
---

## Goal
When a member writes its handover and stops with its task still doing, hug team run starts a fresh fork of the role base on that task

## Purpose
common.md tells members to hand over at about 100k tokens and stop; nothing starts the next session, so lynx (twice) and duck (16:39) stalled until crab stepped in

## Principle
Restart only on a handover note written in this session; at most 2 restarts per task without a new ticked check or commit, then tell the coordinator once (jhf: restarting in a loop is wrong too)

## Details
snn616 restarts on hug task done; h31csj tells the coordinator after 5 min idle. This adds the handover case to snn616's restart path (huginn/internal/team/run.go marker DATA/team/restart/NAME.json).

## Depends on

## Acceptance
- [x] fake pig: a handover note then idle restarts the member on the same task with the handover as start message
- [x] fake pig: a third handover with no new tick or commit tells the coordinator and does not restart
- [x] @crab: a live member crosses a handover without crab's help

## Questions
- 2026-12-23T01:10 question 1 by crab to crab (check 3):
  @crab: a live member crosses a handover without crab's help
  answered 2026-12-23T14:49 by crab:
    answered by ticking check 3

## Notes

crab 2026-12-23: twice in one hour. fish (sjcxpj, 00:44Z) and dove (qs6xxh, 01:49Z) each wrote a handover after the fail-first step at about 100k tokens and stopped, as common.md:12 says; the session sat idle until crab happened to look and sent 'go on'. dove was found by chance through a timer. This is the most frequent stall left: do it next, after mgph0a or qs6xxh frees a slot.

crab rulings, base on origin/main (afb335709 or later). (1) The signal is explicit, not guessed from words: hug task note ID --handover "state, next step, where the files are". Under hug team run (HUG_TEAM_RESTART) it leaves snn616's restart marker with the task and a handover flag, by the same LeaveRestart the done path uses; the extension then ends pig at the end of that turn as it does today. Outside hug team run it is a plain note. (2) Only when the task is the member's own, doing and stage active. In review, asked or waiting: no marker, the note is kept and one line says why the session stays (a fresh session would have nothing to do). (3) Run, on a handover marker: a fresh fork of the role base on the SAME task, same member name; the start message says that this continues the task after a handover, to read the last handover note first, and that the worktree and branch already exist (do not tell it to add the worktree again; check that AssignTask is quiet when the task is already its own). (4) The cap: at most 2 handover restarts of a task with no new ticked check and no new commit on its branch since the restart before; then no third: the run stops and tells the coordinator once, with a fix: line that starts it again. Count in Run, no new state file. This is separate from RestartCap (dead model streams). (5) texts/common.md: the last paragraph names the exact command instead of 'write a handover note ... and stop', and says that hug starts the next session by itself. (6) A member under hug team run whose plain note begins with or contains the word handover gets one line: next: hug task note ID --handover "..." ends this session and starts a fresh one. (7) piginbox exists twice (huginn/piginbox and cmd/hug/_pigext): keep both the same, the way the repo already does it. Help and the MCP note action get the flag if it is one field; otherwise say so on the task. Tests with the fake pig as in the snn616 tests: checks 1 and 2, a handover while in review (no restart), a commit between restarts resets the count, a plain note with no flag does not restart, and done still behaves as before. Check 3 is mine. Fail-first commit, push early (I read at the first push), do not wait for CI, no stops between steps. Finish with scripts/pretest, then ask me for review.


golem step 1: fail-first cb716324065b376e1b06aceb9da02a7fa4cb3174 pushed to ci/tm86js-failfirst, run 51230260998 (running; not waited for, per ruling). Locally red for the named reasons: team: 'the restart's start message lacks "Your task is abc123"', 'TestRunStopsAtAThirdHandoverWithNoProgress: 5 forks, want 3'; piginbox: 'LeaveHandover = false, <nil>, want true'; cli: 'unknown flag --handover'; mcp: 'unknown argument handover'; run: 'TaskProgress reads nothing'. Design: marker gets handover flag; Config.Progress/team.TaskProgress (ticks+branch head) gives the cap's 'new tick or commit'; note stored as 'handover: TEXT'; MCP note gets one bool field handover. Next: the fix.
crab, read whole at 810d25c48: good, it is what I asked for. One hole, in handoverCount.allow: when Progress fails, p is empty, differs from the last value and starts the count again, so a board or git that fails now and then lets the restarts loop. Make an error mean 'nothing gained seen': keep the last value for the same task and count on. Test: Progress that fails on every second call still stops at the third handover. Then scripts/pretest once and ask review.
golem step 2-4: fix SHA e7e2b729787c7f12ddfa9352beafbdb90188e7c4 (rebased on origin/main, up to date). Since crab's reviewed 810d25c48: handoverCount.allow keeps the last reading when Progress errors (run.go) + TestRunHandoverCountSurvivesAFailingProgress (red without the fix: '5 forks, want 3: a failing Progress must not reset the count'; green with it, -count=3). scripts/pretest exit 0 on e7e2b72. Mutants (each guard removed, named test then fails; script /tmp/golem_mut.py, all 14 FAIL): flag not set -> TestLeaveHandoverFlagsTheMarker; own-task guard -> TestHandoverNoteOnAnotherMembersTaskLeavesNoMarker; state/stage guard -> TestHandoverNoteInReviewLeavesNoMarker; RestartEnv gate -> TestPlainNoteWithTheWordHandoverSaysTheFlag; word gate -> TestPlainNoteLeavesNoMarker; cap 3 -> TestRunStopsAtAThirdHandoverWithNoProgress; no progress reset -> TestRunHandoverCountResetsWhenTheTaskGainedSomething; no per-task reset -> TestRunHandoverCountIsPerTask; done keeps count -> TestRunDoneEndsTheHandoverCount; empty text -> TestHandoverNoteNeedsText; mcp flag -> TestTaskUpdateNoteHandoverLeavesTheMarker; handover msg unused -> TestRunRestartsOnTheSameTaskAfterAHandover; ticks/head ignored -> TestTeamTaskProgressSeesATickAndACommit. (the failing-Progress mutant is the test's red-without-fix above). CI: fail-first run 51230260998 on cb716324 concluded failure (expected). Run 51232808725 on 810d25c4: 17 of 18 green, only test-shards red: 'ci-shard-check: macos: all-macos.txt is missing or empty' (not rerun, not a test of mine). Run 51237778701 on e7e2b72 is the one to read; result follows. changelog.d/tm86js.md present. AssignTask quiet on own task: TestTeamAssignTaskIsQuietOnTheMembersOwnTask passes.
check 1: TestRunRestartsOnTheSameTaskAfterAHandover (fake pig: handover marker then idle -> second fork, same task, handover start message); red at cb716324, green at e7e2b729 (go test ./huginn/internal/team ok; scripts/pretest exit 0)
check 2: TestRunStopsAtAThirdHandoverWithNoProgress (3 forks, one coordinator message with fix: hug team run engineer --name wren --task abc123) and TestRunHandoverCountSurvivesAFailingProgress; red at cb716324, green at e7e2b729; mutant cap 3 fails the first
hug land (crab): step: replayed e7e2b729787c7f12ddfa9352beafbdb90188e7c4 as de00909b27859e753f9ccaf89fd0a7705f9a1ecb onto origin/main c24af60c0981f6e134022467738ec0be13718929
hug land (crab): step: pushed de00909b27859e753f9ccaf89fd0a7705f9a1ecb to ci/mgph0a-qs6xxh-tm86js-land
hug land (crab): step: CI run 51242996174 on de00909b27859e753f9ccaf89fd0a7705f9a1ecb
hug land (crab): step: local green de00909b27859e753f9ccaf89fd0a7705f9a1ecb extras
hug land (crab): step: local green de00909b27859e753f9ccaf89fd0a7705f9a1ecb macos
landed cb71632 on main 2026-12-22: tm86js: failing tests: a handover note restarts the member on the same task
landed 75b2de5 on main 2026-12-22: tm86js: a handover note restarts the member on the same task
landed 810d25c on main 2026-12-22: tm86js: tests for the per-task count, done ending it, empty text, the env gate
landed e7e2b72 on main 2026-12-22: tm86js: a failing Progress keeps the last reading, so the count goes on
landed de00909 on main 2026-12-23: Land tm86js on main (tm86js)
hug land (crab): on main de00909b27859e753f9ccaf89fd0a7705f9a1ecb (CI RUN 51242996174, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.26 (cb71632)
check 3: Observed 2026-12-23 chipmunk on hhh5fp. PiG 01a2a420 ended 18:40:21Z after handover at 4d46e4d5d. Fresh 01a2a434 started 18:40:22Z, prompt 18:40:25Z: This continues it after a handover you wrote in the session before this one. Same member committed f642c686b 18:42:04Z and f1b008c7c 18:48:48Z without coordinator intervention.
## History
- 2026-12-22T22:36 todo -> doing/active (take)
- 2026-12-22T23:45 doing/active -> doing/review (review: golem ticked the last own check)
- 2026-12-22T23:45 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T23:45 review 1 acknowledged by crab
- 2026-12-22T23:45 answered review, by crab, for golem (doing/review -> doing/active):
  > review by crab
  APPROVE e7e2b729787c7f12ddfa9352beafbdb90188e7c4 read whole at 810d25c48, and the count fix with its test after it; pretest exit 0 on this commit by golem's note. Check 3 is mine after the release: a member that crosses a handover without my help.
- 2026-12-22T23:45 answer 1 delivered to golem (01a2a0c1-82a0-75e6-b5fd-a4fe958386e2): hug's PiG extension, pid 18842
- 2026-12-23T00:25 doing/active -> doing/waiting (wait)
- 2026-12-23T01:10 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-23T00:25
- 2026-12-23T14:49 answered asked (check 3), by crab, for crab (doing/asked -> doing/active):
  > @crab: a live member crosses a handover without crab's help
  answered by ticking check 3
- 2026-12-23T14:49 doing/active -> done (done after crab ticked check 3 (release v2612.0.26)); was doing_since: 2026-12-22T22:36
