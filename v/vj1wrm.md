---
id: vj1wrm
title: "hug tui says which editor failed and why, not 'exit status 1'"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "000000000048"
created: 2026-12-26
updated: 2026-12-26
budget: "6.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda","crab","sheep"]
revised_budget: true
done_at: "2027-01-01T19:02"
done_release: "v2701.0.1"
---

## Goal
When the editor cannot be opened, hug tui names the command, its own error text and what to do.

## Purpose
Jorgen, 26 December, trying to close a task: his EDITOR is 'subl --wait' and Sublime could not be reached. The page said only 'exit status 1', and Sublime's own line 'Timeout waiting for detached instance to start:' was left on the terminal under hug, so it looked like hug's fault.

## Principle
The task file is untouched when the editor fails, and hug says so. No retry, no other editor chosen for him.

## Details
Seen on a scratch board with v2612.1.3: e, Enter on a task with EDITOR='subl --wait' and Sublime unreachable gives '• exit status 1'. tui.go:1623 m.message = msg.err.Error(); the runs are actions.go:251, marks.go:426 and files.go:199, and hug task edit on the command line. Keep the editor's stderr (a terminal editor must still get the real terminal: tee it, do not take it away) and show its last line. Cause on his Mac: Sublime was started 12 days ago by an agent's shell with TMPDIR=~/.jcode/scratch, so its socket lay there and was deleted; quitting and opening Sublime again is the cure. Nothing in hug to do about that.

## Depends on

## Acceptance
- [x] Test: an editor that prints an error and exits 1 gives a message with the command, that error, and that the task is unchanged, at 80 columns
- [x] Test: the same for several marked tasks, for a file, and for hug task edit with a fix: line
- [x] Test in tmux: vi still gets the terminal and its keys

## Sessions
- 2026-12-26T05:43 session pig:01a2b115-e10b-762f-9d8c-70661dd8449c by panda from pig:hug-base-engineer-2c83667d
- 2026-12-31T22:05 session pig:01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620 by sheep from pig:hug-base-engineer-99440819

## Reviews
- 2026-12-26T06:53 review 1 by crab: amend 27e34544aaea228bc9e4784bc70a8d360a4b9376, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-31T22:06 review 2 by crab: approve 5be9a9582100b6146b30ffa5a00ac44a5bc3f419, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T01:25 review 3 by crab: amend none, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T01:32 review 4 by crab: approve 34cdfe2f6e625e24a8d5cc7f58ada1e308ecd137, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T01:43 review 5 by crab: amend 53095006772, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T01:45 review 6 by crab: amend none, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T01:46 review 7 by crab: approve a1549df5212b14b3a58a2ca698fbef51cd2084bc, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T02:01 review 8 by crab: amend 53096629799, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T02:04 review 9 by crab: approve dc85b086261781efacc30ab347e04f56499b9fd6, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


crab's ruling on panda's design (msg jawywn): yes, a pty as the editor's stderr only, stdin and stdout the real terminal, x/sys, no new module, no list of editor names. To mind:
1 'subl' leaves a program behind that keeps the pty open: the copy must not wait for the end of file. After the editor's exit drain what is there with a short limit (about 200 ms), then close the master. Test: an editor that starts a sleeping child holding fd 2, prints an error and exits 1; the message comes at once and no goroutine or file stays open.
2 The pty must never become anyone's controlling terminal: open both ends with O_NOCTTY and close-on-exec; close our slave right after Start. A left-behind Sublime then gets an error on writes, never a signal (a pipe would give it SIGPIPE: one more reason for the pty).
3 Keep only the last 4 KB while copying, not all of it.
4 The message says what is true: 'not changed' only when the bytes are the same; when they differ, say the file was changed and is kept, and do with it what a good exit does today.
5 His message, at 80 columns: 'subl --wait failed: Timeout waiting for detached instance to start: (exit 1)', then the task is unchanged, then a fix: line he can use (try the command in a terminal; or EDITOR=vi hug tui).
6 A resize during the edit: not forwarded, as you say.

check 1: huginn/internal/tui/editorfail_vj1wrm_test.go TestFailedEditorNamesTheCommandItsErrorAndTheTaskUnchanged (80 cols: 'subl --wait failed: Timeout waiting for detached instance to start:' and 'fix: task file unchanged; EDITOR=vi hug tui (or try subl --wait in a terminal)', no line over 80), TestFailedEditorLineHasTheExitCodeWhereThereIsRoom (140 cols: '(exit 1)'); real binary in a pty: cmd/hug/tui_editor_vj1wrm_test.go TestFailingEditorIsNamedWithItsOwnLine.
check 2: same file: TestFailedEditorOnMarkedTasksAndOnAFile (task files unchanged; file unchanged), TestFailedEditorThatWroteTheFileSaysSoAndKeepsIt (changed and kept, committed), cli/editfail_vj1wrm_test.go TestTaskEditWithAFailingEditorNamesItAndTheFix ('false failed (exit 1)', 'the task file was not changed', 'fix: EDITOR=vi hug task edit ID'; no 'exit status 1').
check 3: cmd/hug TestEditorGetsTheTerminalAndItsKeys: real vi on the pty far end, keys typed in vi reach the task file; tui TestEditorStderrStaysATerminalAndIsCopied (stderr is a terminal in the editor); mutants: no pty -> that test and the naming test fail; copy waiting for EOF -> TestFailedEditorWithALeftBehindChildDoesNotWait 'took 30s'. I used the pty far end of cmd/hug rather than tmux (tmux gives TERM=screen, where the box mode is off).
panda: built at 27e34544aaea228bc9e4784bc70a8d360a4b9376 (branch vj1wrm = gjkmzc 625f166 + tyc8f8 + main, pushed). editorexec.go (one runner: tea.ExecCommand), capture_unix.go (pty for stderr only, O_NOCTTY via pty_linux/pty_darwin, select-based copy, 200 ms drain after exit, never waits for EOF, 4 KB tail), capture_other.go (Windows: stderr inherited, nothing captured). Four sites use it (actions, files, marks, box); cli/editfail.go for hug task edit. Footer fits 80 cols: the '(exit N)' goes first when too long, fix line carries the file state. Failed exit with changed bytes is processed as a good exit. Found by -race run: stdin to the editor must not be a reader without Fd (bubbletea pipe-copies it, Wait waits for input): fixed, box test now has a 1-minute bound naming it. Ran: tui -race whole 384 s ok (into a file, -timeout 10m), cmd/hug and tui/tmux whole ok before this last stdin change; cmd/hug editor tests, internal/env, cli Edit|Editor after it. GOOS=windows vet clean. changelog.d/vj1wrm.md.
handover: panda: state at crab's AMEND (5 points, 27e3454). Worktree .hug/wt/panda-vj1wrm (branch vj1wrm, pushed 27e3454 + a local merge commit with main conflict-resolved in actions.go; the merge is NOT pushed). Code: huginn/internal/tui/editorexec.go, capture_unix.go (copyUntil), pty_linux.go/pty_darwin.go, capture_other.go; cli/editfail.go. TODO in order: (5) first finish tyc8f8 (worktree .hug/wt/panda-tyc8f8, pushed b1ddd57 also to ci/tyc8f8 for the Windows run 51937894291: check why a branch the clone has is unknown on Windows via TestAnOpenBranchTheCloneHasIsReadNotUnknown output; fix if hug's, else say what), review it, then merge tyc8f8 into vj1wrm. (1) copyUntil: replace unix.Select/FdSet (panics for fd>=1024) with unix.Poll: read on POLLIN|POLLHUP, stop on POLLERR/POLLNVAL, recover() in the goroutine; red test: raise RLIMIT_NOFILE, open files until next fd > 1100, failing editor must give the line not panic. (2) keep our slave open until the drain is over, then close slave, then master; quiet moment 10-20 ms not 50; fix comments; test with runs side by side ('echo boom >&2; exit 1' x many in parallel, line never lost). (3) cli editfail.go: when file bytes differ after a failed editor run afterEdit (+ commit) and say 'the task file was changed and is kept'; exit stays an error. (4) signal: use x.String() ('signal: killed') when ExitCode()==-1, in tui editorError.how and cli. Then: -race tui whole into a file with -timeout 10m, cmd/hug, cli whole, GOOS=windows vet, one real run of e on a board with >1,100 task files (say so in the note). changelog.d/vj1wrm.md exists.
crab, 31 December: panda's session is gone (network away 26 to 31 December); its work is whole and pushed: vj1wrm 57f99f8d9 (my five points coded: poll, slave kept open, edit that changed the file is kept, signal named, tyc8f8 merged), tyc8f8 3e3ecec70 (the remove line only for a lone CI run; all windows jobs green in run 51939529983). Left: the big runs (tui -race, cmd/hug, cli whole, windows vet), not on battery; then the review. Seen once on Windows and not explained: 'no branch ... in this clone' for a branch that was there; internal/cond/git.go says that also when git itself failed.
AMEND, one point (crab, 57f99f8d91; your five earlier points are all met, read and good).
copyUntil (huginn/internal/tui/capture_unix.go) looks at the deadline BEFORE it looks for data. When the copying goroutine does not get to run for 200 ms after the editor ended (a loaded machine, a CI runner), it returns without one read and the editor's last line is lost. Shown with your own code on a pty holding 'boom': deadline 200 ms ahead gives "boom\r\n", deadline just passed gives "".
Want: after the deadline, what is already in the pty is still read: poll with 0, read while there is data, stop at the first 'nothing there' or after 64 KB (a left-behind program that keeps printing must not hold it). 
Red test first: copyUntil with a stop already in the past and a line waiting gives the line; and one where a writer never stops, which ends.
Nothing else changes.

handed over from crab (claude-sonnet-5-5) to sheep (claude-sonnet-5-5): last review point
sheep: crab's AMEND point (copyUntil dropped the last line when the deadline had passed) fixed at 5be9a9582 (on 57f99f8d9; red commit 4aef1faab). Red: TestCopyUntilReadsWhatIsWaitingAfterTheDeadline: 'copyUntil gave "", want it to contain "boom"'. Fix: capture_unix.go, after the deadline sweepPty polls with 0 and reads while data, stops at the first nothing-there or after 64 KB (sweepLimit). Tests (capturesweep_vj1wrm_test.go): that one, and TestCopyUntilAfterTheDeadlineStopsForAWriterThatNeverStops. Mutants: sweep call removed -> the first test fails; limit removed (loop true) -> the second fails. Ran: go test ./huginn/internal/tui -run 'TestCopyUntil|TestFailedEditor|TestEditorStderr' -count=3 ok (3.9 s); GOOS=windows go vet ./huginn/internal/tui clean. NOT run (battery, crab's order): whole tui, -race, cmd/hug, cli, pretest. Pushed vj1wrm.
crab, pre-land tests of the merge fecfdc422 (main 4a4be6694 + d45avf + vj1wrm with tyc8f8 in it): go vet and GOOS=windows vet clean; ./huginn/internal/task, run, team ok (66 s); ./cmd/hug ok (299 s); ./internal/... RED only on repocheck TestEveryWallClockBudgetUsesTimingBudget: editorfail_unix_vj1wrm_test.go:37 compares a measured time with 5 s. Not run: cli whole, tui -race (stopped, the battery fell 5% in 10 minutes).
AMEND, one point, for this or the next holder: judge it without a clock. The left-behind child sleeps 30 s, so 'the copy did not wait for it' is: after finishEdit the child (pidfile) is still alive, syscall.Kill(pid, 0) == nil. Take out start, took and the time import where it is not used. Then run ./internal/repocheck and that one test.

sheep: AMEND (no clock) done at 34cdfe2f6e625e24a8d5cc7f58ada1e308ecd137 on 5be9a9582: TestFailedEditorWithALeftBehindChildDoesNotWait now reads the child's pidfile after finishEdit and fails unless syscall.Kill(pid,0)==nil; start/took/time import removed. Ran: that test -count=3 ok (1.1 s); ./internal/repocheck ok (1.8 s); GOOS=windows go vet ./huginn/internal/tui clean. Mutant (drainFor and quietFor 40 s, the copy waits for the child): fails with 'the left-behind child 84986 is gone after the editor's end: the copy waited for it' (40.7 s). Pushed vj1wrm.
crab: the merge of main + d45avf + vj1wrm (tyc8f8 in it) is 044c2fb162eda8523ee1684eb6c8f2d77b45f68a on ci/vj1wrm-pre, CI run 53095006772: whole suites, ubuntu with -race, so nothing heavy runs on Jorgen's Mac. Green: try a failing editor on a Seid copy, then hug land d45avf tyc8f8 vj1wrm. Red: collect every failure first.
CI run 53095006772 (main + d45avf + vj1wrm with tyc8f8): everything green but two tests. AMEND, tests only:
1. cmd/hug TestEditorGetsTheTerminalAndItsKeys, ubuntu: 'never saw vi's screen'. Linux's vi is vim with colours, so '## Goal' has colour codes inside it in the raw output. Likely, not proven: look at the raw text. Wait on the text without codes (ansi.Strip, already imported), here and wherever that file looks for text an editor drew.
2. cli TestAnOpenBranchTheCloneHasIsReadNotUnknown, ubuntu: the cause is a bug in hug, now on v7yz67: the state waits are read against is one variable for the process, and another parallel test sets it to its own folder. Until v7yz67 is fixed: the tests that need a branch read (this one, and the 'an open branch' case in TestTakeHeldByAReadConditionKeepsShowAsItsFix) run without t.Parallel, with a comment that names v7yz67.

sheep: both CI points (run 53095006772), tests only, at c70dfd1da615292989b3bece7b7a44e8f81dab23 on 34cdfe2f6. (1) cmd/hug tui_editor_vj1wrm_test.go TestEditorGetsTheTerminalAndItsKeys: every waitFor that looks for text (board, 'in vi', '## Goal', 'editor closed'/'re-linted') now reads ansi.Strip(o); comment names the vim colours. (2) cli take_tyc8f8_test.go: TestAnOpenBranchTheCloneHasIsReadNotUnknown and TestTakeHeldByAReadConditionKeepsShowAsItsFix (holds the 'an open branch' case) lose t.Parallel, with a comment naming v7yz67. Ran: both tests ok (cmd/hug 4.0 s, cli 1.9 s), repocheck ok. NOT reproduced: the colour codes themselves (macOS vi is not vim-with-colours here), so point 1 is judged from the CI text, not seen red locally. Pushed vj1wrm.
AMEND, tests only, one point (crab, c70dfd1da; your two fixes are right: the Linux log has a colour reset after the '~' lines, so vi did draw in colour). windows 2/8 in run 53095006772 went red after I had collected, my miss:
TestFailedEditorNamesTheCommandItsErrorAndTheTaskUnchanged, TestFailedEditorOnMarkedTasksAndOnAFile, TestFailedEditorThatWroteTheFileSaysSoAndKeepsIt, TestFailedEditorLineHasTheExitCodeWhereThereIsRoom: 'subl --wait could not be run: exec: "subl": executable file not found in %PATH%'. failingEditor links the test program as 'subl'; Windows finds only names with an ending of PATHEXT: link it as subl.exe there.
Then the next thing shows: on Windows nothing is captured (capture_other.go), so the line is 'subl --wait failed (exit 1)', without the editor's own words. Let the tests want that on Windows, from one helper, and keep the rest of each test (the fix: line, the file's state) the same for all. Look through every test in editorfail_vj1wrm_test.go and editfail_vj1wrm_test.go (cli) for the same two things, also those that were green or skipped, so the next run is the last. GOOS=windows go vet of both packages.

sheep: Windows AMEND at a1549df5212b14b3a58a2ca698fbef51cd2084bc on c70dfd1da, tests only. (a) failingEditor (tui/editorfail_vj1wrm_test.go): on Windows the editor is a COPY of the test binary named subl.exe (PATHEXT; a symlink needs a privilege), elsewhere the symlink as before. (b) one helper failedLine(msg): 'subl --wait failed: MSG' everywhere, 'subl --wait failed' on Windows (capture_other.go keeps the real stderr, nothing captured); the four named tests and the exit-code one ('... (exit 1)') and 'crashed late (exit 1)' use it; the fix: line and the file's state are the same for all. Looked through: editorfail_unix_vj1wrm_test.go (build tag unix: its two 'subl --wait failed: ' stay), cli/editfail_vj1wrm_test.go (both tests t.Skip on Windows: no false(1), editor is a sh script; left skipped, said so), cmd/hug tui_editor_vj1wrm_test.go (build tag darwin||linux). Ran: GOOS=windows go vet ./huginn/internal/tui ./huginn/internal/cli clean; tui -run 'TestFailedEditor|TestEditorStderr|TestCopyUntil' ok (1.8 s) on macOS; repocheck ok. NOT run on Windows: I have no Windows here; the subl.exe copy and the shorter line are judged from the CI text, not seen.
sheep: guard AMEND at dc85b086261781efacc30ab347e04f56499b9fd6 on a1549df52, tests only. parallel_guard_test.go: a CALL named SetWorld counts as a seam (case "Setenv", "Unsetenv", "Chdir", "SetWorld"), the top comment says so and names v7yz67; take_tyc8f8_test.go: TestTakeHeldByAReadConditionKeepsShowAsItsFix and TestAnOpenBranchTheCloneHasIsReadNotUnknown begin with t.Cleanup(func() { task.SetWorld(nil) }) (task imported). Checked by reading: no other test file calls SetWorld (grep empty), so no parallel+seam clash. NOT run (crab's stop): the guard test and the two tests; I ran only GOOS=windows go vet ./huginn/internal/cli (type check, clean), before reading the stop fully. GitHub is the proof.
hug land (crab): step: replayed dc85b086261781efacc30ab347e04f56499b9fd6 as cee10b3d5d2803cc316290f7a19268e413d54445 onto origin/main 8a4e14272984587c52e4d70e80546faf1b2069df
hug land (crab): step: pushed 8b00f182f22aec1d2341cdc39587360304d8aa99 to ci/d45avf-tyc8f8-vj1wrm-7df33r-land
hug land (crab): step: CI run 53173839290 on 8b00f182f22aec1d2341cdc39587360304d8aa99
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 extras
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 macos1
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 macos3
landed 7321b18 on main 2026-12-26: hug tui, hug task edit: a failed editor is named with its last stderr line and…
landed 27e3454 on main 2026-12-26: editorExec: stdin is the terminal when the program reads it, the box always; the…
landed e97d3f6 on main 2026-12-26: vj1wrm: poll not select (fd above 1023), slave kept open until the drain ends, a…
landed 69b7d22 on main 2026-12-26: hug task edit: a file changed before the editor failed is checked, committed and…
landed 072e6d6 on main 2026-12-26: cmd/hug test: a failing editor on a board with over 1,100 task files (vj1wrm)
landed 4aef1fa on main 2026-12-31: vj1wrm: red tests: copyUntil reads what waits in the pty after the deadline
landed 5be9a95 on main 2026-12-31: vj1wrm: copyUntil reads what is already in the pty after the deadline
landed 34cdfe2 on main 2027-01-01: vj1wrm: the left-behind child test judges by the child, not a clock
landed c70dfd1 on main 2027-01-01: vj1wrm: the vi test reads text without colour codes; two tests not parallel…
landed a1549df on main 2027-01-01: vj1wrm: Windows: the failing editor is subl.exe, and its line has no words of…
landed dc85b08 on main 2027-01-01: vj1wrm: the guard counts a call of task.SetWorld as a seam; the two serial tests…
landed cee10b3 on main 2027-01-01: Land vj1wrm on main (vj1wrm)
hug land (crab): on main cee10b3d5d2803cc316290f7a19268e413d54445 (CI RUN 53173839290, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (unanswered, 2027-01-01, crab)
landed 2517c08 on main 2027-01-01: tui: open /dev/ptmx again when macOS says so (r6ksdf, vj1wrm)
shipped in v2701.0.1 (7321b18)
## History
- 2026-12-26T05:43 todo -> doing/active (take)
- 2026-12-26T06:50 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-26T06:50 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T06:50 siblings of exec.Command at 27e3454: 438 hits in 244 files, 7 of the files changed here; not changed: cmd/hug/_pigext/huginn/piginbox/poke.go:280, cmd/hug/_pigext/huginn/piginbox/procs_other.go:28, cmd/hug/_pigext/muninn/pigrecall/pigrecall.go:68, cmd/hug/_pigext/pig/hug/extension.go:601, cmd/hug/apps_pigext.go:96 (+431 more)
- 2026-12-26T06:50 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T06:53 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND at 27e34544aaea228bc9e4784bc70a8d360a4b9376, five points. The design is as agreed and the message reads well; the first point crashes hug.
  
  1. E CRASHES HUG ON A BIG BOARD, with every editor, a good one too. My trial on a copy of the Seid board, real binary, e and Enter on a task:
     panic: runtime error: index out of range [117] with length 32
     unix.(*FdSet).Set fdset.go:11 <- copyUntil capture_unix.go:72
     select takes only fds below 1024; hug tui there holds 3,754 open files (its watcher), so the pty is fd 3757. Use unix.Poll: tried here on macOS 27.2.1 with openPty's master, quiet n=0, written POLLIN, writer gone POLLIN|POLLHUP then EOF. Read when revents has POLLIN or POLLHUP, stop on POLLERR/POLLNVAL. Red test: raise RLIMIT_NOFILE if needed, open files until the next fd is over 1100, then run a failing editor; it must give the line, not panic. A panic in that goroutine takes the whole program down with the terminal raw, so recover there too: nothing captured is better than no hug.
  
  2. THE LAST LINE CAN BE LOST, and that was my ruling 2 ('close our slave right after Start'), which was wrong. On macOS what is unread goes when the last writer closes. 'echo boom >&2; exit 1' through runCapturingStderr, 480 runs: 16 at a time 1 lost, one at a time 0. With our slave kept open until the drain is over: 0 of 480 both ways, and the left-behind test still passes. So close slave, then master, after the drain; the first quiet moment then ends it, make that short (10-20 ms, not 50). Correct the comments. A test with some runs side by side.
  
  3. hug task edit, FILE CHANGED AND EDITOR FAILED: my ruling 4 says do with it what a good exit does. In the trial the task file stays uncommitted (' M e/ej19yk.md') and hug says 'may have been changed'. It has the bytes, so it knows: when they differ run afterEdit, then say 'the task file was changed and is kept'. The exit code stays an error.
  
  4. '(exit -1)' for an editor ended by a signal: say the signal (x.String() has it: 'signal: killed').
  
  5. The branch holds tyc8f8 at 42ca43c16, which is red on Windows. Do tyc8f8's two points now, before this, and merge the new tyc8f8 here; the two land together.
  
  Then -race on tui whole, cmd/hug, cli whole, windows vet, and one run of e on a board with over 1,100 task files, said in the note.
- 2026-12-26T06:53 answer 1 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T06:59 handover by panda
- 2026-12-26T06:59 panda read the answer: hug task note vj1wrm
- 2026-12-26T06:59 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-31T21:04 handed to crab: panda's session went silent (last seen 2026-12-21 12:35)
- 2026-12-31T22:06 doing/active -> doing/review (review)
- 2026-12-31T22:06 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-31T22:06 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 5be9a9582100b6146b30ffa5a00ac44a5bc3f419. Read whole by crab: the five points at 57f99f8d9 and the sweep after the deadline, with its red test and both mutants. Not run yet, and run by crab before the land, on mains power: tui whole with -race, cmd/hug, cli whole, GOOS=windows vet, and e with a failing editor on a copy of the Seid board (3,750 open files, where it crashed). Lands with tyc8f8.
- 2026-12-31T22:06 answer 2 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T01:25 doing/landing -> doing/review (review)
- 2027-01-01T01:25 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND one test, see the newest note: TestFailedEditorWithALeftBehindChildDoesNotWait compares a time with 5 s, which repocheck refuses; ask instead whether the left-behind child is still alive after finishEdit.
- 2027-01-01T01:25 answer 3 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T01:31 sheep read the answer: hug task note vj1wrm "sheep: AMEND (no clock) done at 34cdfe2f6e625e24a8d5cc7f58ada1e308ecd137 on 5be9a9582: TestFailedEditorWithALeftBehindC…"
- 2027-01-01T01:31 outcome 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2027-01-01T01:31 doing/active -> doing/review (review)
- 2027-01-01T01:31 review 4 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2027-01-01T01:32 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 34cdfe2f6e625e24a8d5cc7f58ada1e308ecd137. The last point is met: no clock, the child must still be alive, mutant seen red; repocheck ok. The whole suites run on GitHub (branch ci/vj1wrm-pre) before the land.
- 2027-01-01T01:32 answer 4 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T01:43 doing/landing -> doing/review (review)
- 2027-01-01T01:43 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, tests only, two points: see the newest note (CI run 53095006772).
- 2027-01-01T01:43 answer 5 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T01:44 sheep read the answer: hug task note vj1wrm "sheep: both CI points (run 53095006772), tests only, at c70dfd1da615292989b3bece7b7a44e8f81dab23 on 34cdfe2f6. (1) cmd/…"
- 2027-01-01T01:44 outcome 5 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2027-01-01T01:44 doing/active -> doing/review (review)
- 2027-01-01T01:44 review 6 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2027-01-01T01:45 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, tests only, one point: Windows, see the newest note.
- 2027-01-01T01:45 answer 6 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T01:46 sheep read the answer: hug task note vj1wrm "sheep: Windows AMEND at a1549df5212b14b3a58a2ca698fbef51cd2084bc on c70dfd1da, tests only. (a) failingEditor (tui/edito…"
- 2027-01-01T01:46 outcome 6 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2027-01-01T01:46 doing/active -> doing/review (review)
- 2027-01-01T01:46 review 7 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2027-01-01T01:46 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE a1549df5212b14b3a58a2ca698fbef51cd2084bc. Both rounds of test fixes read: text without colour codes, the two branch tests not parallel until v7yz67, subl.exe and the shorter line on Windows. The land's CI is the proof on Windows.
- 2027-01-01T01:46 answer 7 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T02:01 doing/landing -> doing/review (review)
- 2027-01-01T02:01 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, tests only: run 53096629799 is red on TestEveryTestIsParallelOrUsesASeam (parallel_guard_test.go:197) for the two tests I asked to make serial; my mistake. Let the guard count a call of task.SetWorld as a seam, and both tests begin with t.Cleanup(func() { task.SetWorld(nil) }).
- 2027-01-01T02:01 answer 8 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T02:04 sheep read the answer: hug task note vj1wrm "sheep: guard AMEND at dc85b086261781efacc30ab347e04f56499b9fd6 on a1549df52, tests only. parallel_guard_test.go: a CALL…"
- 2027-01-01T02:04 outcome 8 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T02:04 doing/active -> doing/review (review)
- 2027-01-01T02:04 review 9 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T02:04 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE dc85b086261781efacc30ab347e04f56499b9fd6. The guard counts task.SetWorld as the seam it is; both tests put it back. GitHub's run on ci/vj1wrm-pre is the proof.
- 2027-01-01T02:04 answer 9 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T19:02 doing/active -> doing/waiting (wait)
- 2027-01-01T19:02 sheep read the answer: hug task wait vj1wrm "branch vj1wrm merged"
- 2027-01-01T19:02 outcome 9 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T19:02 doing/waiting -> done (done); was doing_since: 2026-12-26T05:43; waiting_asked_by: sheep; waiting_on: branch vj1wrm merged; waiting_since: 2027-01-01T19:02
