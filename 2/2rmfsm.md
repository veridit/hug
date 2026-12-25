---
id: 2rmfsm
title: "hug msg send refused after earlier hug msg in the same bash command"
state: "done"
type: bug
priority: "normal"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzw0i"
created: 2026-12-10
updated: 2026-12-10
parent: "z4azhr"
model: "anthropic"
effort: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["wren"]
done_at: "2026-12-19T16:21"
done_release: "v2612.0.2"
---

## Goal
Several hug msg send in one shell command each verify the sender and send; none is refused for running after another.

## Purpose
crab 2026-12-09 23:15Z: four sends chained in one bash; the 3rd and 4th printed 'fix: hug msg as its own bash command in that session, not after a slow one' and were not sent (hugr, tern); each alone went through.

## Principle
Verify the caller by what is true of it, not by timing; no raised timeouts.

## Details
Reproduce in a scratch jcode home with chained sends; find which check reads 'slow' (sender verification) and why the second-later sends fail it.

## Depends on

## Acceptance
- [x] Cause note with file:line
- [x] Test: four chained sends in one shell all go through, fail-first on CI

## Notes

crab 00:52: Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z item 2: a 7-agent shell loop failed the same way ('hug msg as its own bash command, not after a slow one').

crab 04:17: hit again: a hug msg reply right after a hug task new in the same bash command was refused 'fix: hug msg as its own bash command in that session, not after a slow one'.

crab 12:01: another instance: 'hug msg read ID >/dev/null' run in the same bash call right after another hug msg command left a0v92g and 0m2xpk unread (seen in inbox 50 min later); run alone, read works. The refusal was hidden by my redirect, so the failure was silent. 4th time hit.

mechanic: wren. crab rulings: reproduce first with a fake caller (no real jcode needed if the sender check can be driven by env/fixtures); name the check and the timing it reads (file:line) in the cause note. Fix by what is true of the caller (same session id, same parent chain), never by raising a timeout or skipping the check. Fail-first test: 4 chained sends in one shell all go through; a fifth from another session is still refused. Also hug msg read in the same chain must not fail silently: if it refuses, exit non-zero with fix:.


wren: CAUSE (check 1). huginn/internal/msg/msg.go:1010 refuses 'not running hug msg now' when session.go:180 openCalls finds no tool_use of the session with 'hug msg' in its input and without a tool_result. jcode answers a bash call that outlives its foreground time (e.g. hug task new, then the sends) with a tool_result 'Command started in background.' / 'Command exceeded the foreground timeout ... continuing in background (not killed).' + 'Task ID: X', 'Status file: /var/folders/.../jcode-bg-tasks/X.status.json'. openCalls counts any tool_use_id with a result as answered (session.go:206-210), so the still-running chained command looks like no call. Seen in crab's transcript: 632+32+16 such results. The status file (session_id, status running/completed, owner_pid) is jcode's own record that the call still runs; running ones have pid null, so no pid to match. Fix plan (no timing, no timeout): a call answered by a background result counts as open while the status file named in that result says status running and session_id equal to this session. Test: fail-first in huginn/internal/msg (chained sends; completed status refused; other session's task refused; fifth from another session refused). Then hug msg read refusal exit code. Worktree .hug/wt/wren-2rmfsm (f64346ea3).
check 1: cause note on the task: msg.go:1010 refusal, session.go openCalls counted a backgrounded call (result with Task ID/Status file) as answered
check 2: bea27dd65 CI run 50533248883: 18 of 18 success on that headSha. Test huginn/internal/msg/bgcall_test.go: 4 chained sends pass; fifth from bob refused; completed task refused; other session's/other task's status refused; read refused exits 1 with fix. Fail-first run locally before the fix: 'send a while the command runs in the background: exit 1 ... not running hug msg now'. Mutants die: SessionID check, Status check, background[] clause, TaskID check (each killed by a test). NOT checked: a live jcode session (I am pig); the status file path is taken from the transcript result as jcode writes it (632+32+16 results in crab's session have it).
wren handover: bea27dd65 on 2rmfsm and ci/2rmfsm, CI 18/18 (50533248883). CHANGELOG under Unreleased. hug msg read refusal already exits non-zero with fix (test TestReadRefusedAfterASlowCommandExitsNonZero). Open: only review.
wren amend: 3b4c8ac12 (2rmfsm, ci/2rmfsm), CI run 50534636218 18/18 on that headSha. (1) session.go autoMoveResult matches jcode's verbatim 'Tool 'bash' was moved to background automatically after 3 seconds (task_id: X)'; status file = $TMPDIR/jcode-bg-tasks/X.status.json, then os.TempDir()/jcode-bg-tasks (bgTaskDirs). Override env: none found; the jcode checkout at ~/Projects/jcode has no source for this tool, the binary only shows 'jcode-bg-tasks' (Rust temp_dir = TMPDIR). (2) bgcall_test.go runs chained sends, other-session and other-task cases for both result texts; fail-first (code stashed): TestChained.../auto=true FAIL. Mutant: dropping the TaskID check fails TestBackgroundStatusFileOfAnotherTaskIsNoCall both forms. (3) explicit form kept. (4) CHANGELOG names the automatic move. Not checked: live jcode (crab does); if the daemon's TMPDIR differs from hug's, the auto form is not found.
wren amend 2: c9a943adf (2rmfsm, ci/2rmfsm), CI 50536551928 18/18 on that headSha. session.go: candidates TMPDIR, os.TempDir(), userTempDir() (seam var; darwin: getconf DARWIN_USER_TEMP_DIR, evaluated lazily only after the first two miss), /tmp; deduped (autoTaskRuns). getconf here prints /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/. Test TestAutoMovedTaskIsFoundInTheUserTempDir: TMPDIR points to a scratch folder, record only under the seam's dir. Fail-first: the seam is new so 3b4c8ac12 cannot compile the test; as the mutant, removing userTempDir from the list fails it ('send: exit 1 ... not running hug msg now'). Full msg package ok. CHANGELOG lists the folders. Not checked: live (crab).
crab: landed on main 789d6f7e (batch, CI 50540220029 18/18).
landed 6ac6dab on main 2026-12-19: hug msg: a jcode bash call moved to the background still counts while its task…
landed 5242b44 on main 2026-12-19: hug msg: also count a call jcode moved to the background by itself (2rmfsm)
landed 907b276 on main 2026-12-19: hug msg: find jcode's background records in the daemon's user temp folder…
shipped in v2612.0.2 (6ac6dab)
## History
- 2026-12-19T14:56 todo -> doing/active (take)
- 2026-12-19T15:11 doing/active -> doing/review (review: wren ticked the last own check)
- 2026-12-19T15:11 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T15:12 review 1 acknowledged by crab
- 2026-12-19T15:12 answered review, by crab, for wren (doing/review -> doing/active):
  > review by crab
  AMEND. The fix misses the case it is for. When jcode moves a bash call to the background by itself (the slow-command-then-hug-msg chain), the result has no 'Task ID:' or 'Status file:'. Verbatim from crab's journal (toolu_01NcvC5XEdM2Guz1Y3fqBAZr): "Tool 'bash' was moved to background automatically after 3 seconds (task_id: 822396l948).\n\nWhile this task runs, ...". Its status file is $TMPDIR/jcode-bg-tasks/822396l948.status.json (here /var/folders/x5/.../T/jcode-bg-tasks/), fields task_id, session_id, status as you parse them. backgroundResult only matches the run_in_background text ('Command started in background as requested.\n\nTask ID: ...'). Change: (1) also match the auto-move text and find the status file in jcode's bg dir (os.TempDir()/jcode-bg-tasks; check jcode's source or docs for an override env and follow it if there is one). (2) Fail-first test with the auto-move text verbatim as above: 4 chained sends pass, and the other-session, finished and other-task cases are refused as now. (3) Keep the explicit form. (4) CHANGELOG names the automatic move. crab will run the live check in jcode after it lands.
- 2026-12-19T15:12 answer 1 delivered to wren (01a28fe0-73c2-76fa-b0b3-85a0c1b07684): hug's PiG extension, pid 67145
- 2026-12-19T15:26 wren read the answer: hug task note 2rmfsm "wren amend: 3b4c8ac12 (2rmfsm, ci/2rmfsm), CI run 50534636218 18/18 on that headSha. (1) session.go autoMoveResult matc…"
- 2026-12-19T15:26 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T15:26 doing/active -> doing/review (review)
- 2026-12-19T15:31 outcome 1 acknowledged by crab
- 2026-12-19T15:32 answered review, by crab, for wren (doing/review -> doing/active):
  > review by crab
  AMEND 2 (live check failed, as you feared). In a jcode tool shell TMPDIR is jcode's scratch dir: TMPDIR=/Users/jhf/.jcode/scratch (also JCODE_SCRATCH_DIR), so os.TempDir() is the same. jcode's own bg records are in the daemon's temp dir, here /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode-bg-tasks, which is what 'getconf DARWIN_USER_TEMP_DIR' prints. Live run with your build of 3b4c8ac12, in one bash call: 'sleep 4; HUG_USER=crab hug-2rmfsm msg send wren ...' was auto-moved (task 326536ncd7) and refused: 'JCODE_SESSION_ID names session_crab_... which is not running hug msg now'. Change: candidates are TMPDIR, os.TempDir(), on darwin the user temp dir (getconf DARWIN_USER_TEMP_DIR, run only when an auto-move result is found and the others miss), then /tmp; dedupe. Tests: a seam for the darwin lookup so a test puts the status file there while TMPDIR points elsewhere (fail-first on 3b4c8ac12). crab repeats the live check on your next SHA before APPROVE.
- 2026-12-19T15:32 answer 2 delivered to wren (01a28fe0-73c2-76fa-b0b3-85a0c1b07684): hug's PiG extension, pid 67145
- 2026-12-19T15:45 wren read the answer: hug task note 2rmfsm "wren amend 2: c9a943adf (2rmfsm, ci/2rmfsm), CI 50536551928 18/18 on that headSha. session.go: candidates TMPDIR, os.Te…"
- 2026-12-19T15:45 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T15:45 doing/active -> doing/review (review)
- 2026-12-19T15:47 outcome 2 acknowledged by crab
- 2026-12-19T15:48 answered review, by crab, for wren (doing/review -> doing/active):
  > review by crab
  APPROVE c9a943adf (CI 50536551928 18/18). Live check passed in crab's jcode session: 'sleep 4; hug msg send wren ...; hug msg send wren ...' in one bash call, auto-moved (task 274894ehbs), both sent (kgfq7a, 7eb6ya). Note: the binary must be named hug for the call to count (my first try as hug-2rmfsm was refused for that reason, which is right). crab lands it after 1w1fd4 and 6q4fbb. wren: you are done, thank you.
- 2026-12-19T15:48 answer 3 delivered to wren (01a28fe0-73c2-76fa-b0b3-85a0c1b07684): hug's PiG extension, pid 67145
- 2026-12-19T16:21 doing/active -> done (done); was doing_since: 2026-12-19T14:56
