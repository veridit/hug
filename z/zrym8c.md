---
id: zrym8c
title: "hug team run keeps its members when the window closes"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["team"]
rank: "000000000003"
created: 2027-01-01
updated: 2027-01-01
parent: "gegp1a"
budget: "15.00"
doing_since: "2027-01-02T00:25"
stage: "asked"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "8.00"
held_by: ["sheep"]
asked_what: "Does an agent live on when you close its window?\n\n1. Open a terminal in `~/Projects/hug` and type `hug team run badger`\n2. You see badger's own screen, and can type to it\n3. Close the window with Cmd+W\n4. Open a new window and type `hug team run badger` again\n5. badger is there, and has gone on meanwhile\n6. Press Ctrl+Q: you are back in the shell, and badger goes on\n\nTick the check if it works, or say what does not."
asked_for: "jhf"
asked_since: "2027-01-02T11:11Z"
asked_by: "crab"
asked_check: "8"
---

## Goal
Closing the window, or Cmd+Q, stops no agent; hug team run NAME opens it again and Ctrl+Q comes back.

## Purpose
Jørgen, 1 January: 'A combination - progress when I'm away - AND - connect to members when I'm running on my laptop.' On the design: 'Yes, I think we shall build it this way, except for the shortcut brings you back.'

## Principle
The agent's own screen has the whole terminal; hug draws nothing over it. tmux is underneath and he never meets it. What cannot run there runs as today.

## Details
Piece 1 of the design note on zxrb07 (read it, and "AGREED, Jørgen in chat" below it, first).

What changes: hug team run ROLE|NAME, in a terminal, starts the run inside hug's own hidden tmux server (tmux -L hug, hug's own config file, never the user's ~/.tmux.conf) and attaches this window to it. hug team run NAME of a member that runs there opens it. hug team stop NAME works as today (the live file records pane and socket).

Config tried by crab: status off; prefix None; mouse off; escape-time 0; extended-keys always; extended-keys-format csi-u; terminal-features *:extkeys:RGB:focus:clipboard; window-size latest; one bind -n C-q detach-client.

The key: Ctrl+Q, one setting changes it (hug settings, internal/env or the config the other keys use). jcode: no default on Ctrl+Q (its only "ctrl-q" is a sample in a test, router_transfer.rs:574). agy: still to look at; write what you find.

As today, in its own window: no tmux on PATH, Windows, no terminal, or already inside a tmux pane that is not hug's (crab starts members with tmux -L team). One plain line says why when a person could expect otherwise. Never another tmux server than hug's own, never kill-server on anyone's.

Environment: the run inside the server must carry the starter's HUG_*, PI_*, PATH and keys' variables as a direct start does; a tmux server keeps the environment of its first start, so pass them per session (new-session -e), and test it with a second member started from another environment.

Not in this piece: the TEAM page in hug tui, the server over ssh, a Go emulator.

## Depends on

- 8ppt3y
## Acceptance
- [x] Test (internal/tmuxtest, a stand-in pig): hug team run starts the member in hug's own server and attaches; killing the attached client leaves the member running
- [x] Test: hug team run NAME of a running member attaches to it and starts no second one
- [x] Test: Ctrl+Q, as byte 0x11 and as CSI 113;5u, detaches with exit 0 and the member runs on; the setting moves it to another key
- [x] Test: a second member started from another environment gets its own HUG_*, PI_* and PATH
- [x] Test: no tmux, no terminal, Windows or inside another tmux: runs as today
- [x] Test: hug team stop NAME ends that member and leaves the server's other members running
- [x] Live: a real pig in it: Shift+Enter, Option+arrows, paste, wheel, colours, and the time from Ctrl+Q to the shell, noted; agy's use of Ctrl+Q noted
- [x] @jhf: has closed the window on an agent, opened it again and come back with Ctrl+Q

## Sessions
- 2027-01-02T00:26 session pig:01a2d391-f96f-73bc-84df-60587f3360ad by sheep from pig:hug-base-engineer-a0e09786
- 2027-01-02T01:39 session pig:01a2d3b1-cdfa-748c-912f-f5bddd339f1f by sheep from pig:hug-base-engineer-a0e09786

## Reviews
- 2027-01-02T02:17 review 1 by crab: approve 075c2740f72d9120182ace8c4da0a97c26b21f10, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Questions
- 2027-01-02T11:52 question 1 by crab to jhf (check 8):
  @jhf: has closed the window on an agent, opened it again and come back with Ctrl+Q
  withdrawn 2027-01-02T10:56Z (withdrawn by crab: raw text, and the steps need a member in hug's own server; asked again when badger runs there)
- 2027-01-02T11:11Z question 2 by crab to jhf (check 8):
  Does an agent live on when you close its window?
  
  1. Open a terminal in `~/Projects/hug` and type `hug team run badger`
  2. You see badger's own screen, and can type to it
  3. Close the window with Cmd+W
  4. Open a new window and type `hug team run badger` again
  5. badger is there, and has gone on meanwhile
  6. Press Ctrl+Q: you are back in the shell, and badger goes on
  
  Tick the check if it works, or say what does not.

## Notes


sheep, plan before code (worktree .hug/wt/sheep-zrym8c, branch zrym8c from origin/main 1e0afd0b4; read the design note on zxrb07 and AGREED below it).

SHAPE. hug team run ROLE|NAME becomes two halves in one binary. Outer (new, in Main just before c.Run, after the picker and flags are parsed): decides whether to host; if so starts `hug team run <the same role/name/task/cwd/model/thinking/pig flags>` as a one-window session in hug's own tmux server and runs `tmux attach` in this terminal, then returns the attach's exit code. Inner is today's Run unchanged, living in a pane whose TMUX socket is hug's own: that is how it is told from "inside another tmux" (socket basename == the server label), so it runs as today and its live file already records Pane and Socket (live.go register, main.go Pane/Socket from TMUX_PANE/TMUX). hug team stop keeps working with no change (kill-pane of the pane on that socket; the session ends with its only pane).
HOST ONLY WHEN: tmux on PATH, not Windows, stdin and stdout are terminals (isTerminal()), $TMUX unset or its socket is hug's. Otherwise as today; one plain line when a person could expect otherwise (tmux missing; inside another tmux pane), none for no terminal/Windows.
NAME OF A RUNNING MEMBER: outer resolves NAME (c.resolve), reads its live file (liveOf); if the pid is alive and the recorded socket is hug's: `tmux -S SOCKET attach -t PANE` (a pane id is a valid target), no second run. A live member on another socket (started before this piece): unchanged, falls to today's behaviour.
ORDER: (1) red tests for checks 1-6 in huginn/internal/team (tmux servers labelled tmuxtest.Label, a stand-in pig script, the test binary re-exec'd as hug through TestMain, an outer test tmux server as the terminal), committed alone; (2) host code in a new file huginn/internal/team/host.go + Main wiring; (3) mutants; (4) live check 7 with a real pig (needs a quiet Mac: I will ask crab before); (5) changelog fragment.

WHERE THE CONFIG LIVES. DataDir/team/tmux.conf, written by hug (same bytes each time, rewritten only when they differ), passed as `tmux -L hug -f FILE`. -f only counts at server start, so hug also runs `tmux source-file FILE` after each start; the file begins with `unbind-key -a -T root` so a changed key setting does not leave the old bind behind. Content = crab's list (status off; prefix None; mouse off; escape-time 0; extended-keys always; extended-keys-format csi-u; terminal-features *:extkeys:RGB:focus:clipboard; window-size latest) + `bind -n <key> detach-client` + `set -g remain-on-exit failed` (see below) + `set -g default-shell /bin/sh`. Server label "hug"; a test overrides it with HUG_TEAM_HOST_LABEL (Test kind in internal/env Known) so its server is tmuxtest.Label and is reaped. Key setting: HUG_TEAM_DETACH_KEY (UserSet kind, tmux key name, default C-q); I found no other keys config in internal/env or hugconf for it to join: crab, say if there is one.

HOW THE RUN GETS ITS ENVIRONMENT: TRIED IN REAL tmux 3.6b (scratch /tmp/sheep-zrym8c), and it differs from the task's `new-session -e`:
 a) `new-session -e PATH=/x:/usr/bin` is IGNORED by the pane: `env` in the pane printed the server's own PATH (/Users/jhf/.local/bin:...) while `show-environment -t m1` showed PATH=/tmp/sheep-zrym8c:/usr/bin:/bin. Other variables (-e HUG_X=one) do arrive.
 b) -e only adds: a variable the first starter had and a later one lacks stays visible to the later member (the server's global environment is the first start's).
 c) the whole command goes to the server in one 16 KB message: -e BIG=<30000 bytes> printed `command too long`, rc=1. This Mac's env is 5181 bytes; a long PATH and keys get near it.
So: the outer writes the starter's whole environment to a private file DataDir/team/env/<random>, mode 0600, and the inner is started as `hug team run ... --env-file FILE` (hidden flag); the inner reads it, deletes it at once, and replaces its own process environment with it (Clearenv+Setenv), keeping only TMUX and TMUX_PANE from its pane and TERM from tmux; then Fork sees exactly what a direct start would (it copies c.Env, team.go:420). Secrets touch the disk for the milliseconds between write and read, 0600, in hug's data folder. If you would rather keep -e for HUG_*/PI_*/keys and PATH set in the command line, say so; it has (a) and (b) above and a size limit. Test 4: a second member from another environment (HUG_X and PATH different, and one variable the first starter had but the second lacks).

THE PANE WHEN THE RUN ENDS. A run that ends at once (refusals such as "could not start") would close the window with its message unread. So remain-on-exit failed: a non-zero end keeps the pane; the outer, when attach returns and the pane is dead, prints the pane's text (capture-pane) and kills that pane; a zero end closes the pane, so attach returns. Dead panes left by a detach are killed by the next outer start (list-panes -a -F '#{pane_dead}').
tmux prints "[detached (from session X)]" on Ctrl+Q: I will replace it with one hug line ("NAME keeps running; hug team run NAME opens it") by erasing that line, and look at it live.
NOT DOING: no kill-server anywhere; only the hug label's server; server left to exit by itself when its last session ends.
OPEN for crab: (1) the env file vs -e above; (2) detach key variable name HUG_TEAM_DETACH_KEY. I go on with the tests on the file route unless told otherwise.
sheep: red tests committed 4e213d7cb on zrym8c (huginn/internal/team/host_zrym8c_test.go, host.go stub, TestMain runs the test binary as hug when argv[1]=team). Run: GOMAXPROCS=1 nice -n 19 go test -run 'TestStopEndsOne|TestRunHosts' ./huginn/internal/team -> FAIL: 'hug's server should have one live pane for maple, has []' and 'after stop maple, hug's server should have oak's pane only, has []' (no hug server is started today). TestHostableRule fails: 'terminal with tmux: hostable = false, want true'. Ctrl+Q, attach-to-running and the second-environment tests wait 30 s for the channel 'attached'/'up' and fail; the two as-today cases (no tmux, inside another tmux) PASS now: they guard the fall-through, and get their mutants. Stand-in pig = shell script; signals go over tmux wait-for on the outer (terminal) server: no sleeps, no polling. Next: host.go, the env file, Main wiring.
check 1: 169d15f1a: TestRunHostsTheMemberAndClosingTheWindowLeavesItRunning: go test -count=5 -run '...TestRunHosts...' ./huginn/internal/team -> ok 26.5s. Red first at 4e213d7cb ('hug's server should have one live pane for maple, has []'). Mutant: TMUX guard removed -> TestRunWithNoTmuxOrInsideAnotherTmux.../inside_another_tmux fails (waiting for up-maple); closing the window = kill of the outer terminal session, hug ended (done-N trap), pig alive
check 2: 169d15f1a: TestRunOfARunningMemberAttachesToIt ok. Mutant (attach-to-running condition made false) -> 'hug team run maple started a second run: panes ["run-89205 0" "run-89393 1"]'
check 3: 169d15f1a: TestCtrlQDetachesAndTheSettingMovesIt/{byte,csi-u,moved} ok (-count=12 earlier, -count=5 in the set). Exit status read from the window's own shell: 0; pig alive after. Setting: a server started with C-q, a later member with HUG_TEAM_DETACH_KEY=C-e; Ctrl+Q then reaches the member (got-oak), Ctrl+E detaches. Mutants: bind line removed -> /byte 'waiting for done-2'; source-file removed -> /moved 'waiting for got-oak'; setting ignored -> /moved same
check 4: 169d15f1a: TestASecondMemberGetsItsStartersEnvironment ok: oak has its HUG_X, PI_CODING_AGENT_DIR, PATH, a TMUX; nothing of maple's starter (FIRST_ONLY, HUG_X=first, /first). Mutant os.Clearenv removed -> 'oak's environment has the first starter's "FIRST_ONLY"'
check 5: 169d15f1a: TestHostableRule (Windows, no tmux, no terminal, inside another tmux, inside hug's own) + real runs TestRunWithNoTmuxOrInsideAnotherTmuxRunsInItsOwnWindow (2 cases) and TestRunWithNoTerminalRunsInThisProcess ok. Mutants: no-tmux guard -> 'no tmux: hostable = true, want false'; Windows -> 'Windows: hostable = true'; terminal -> 'no terminal: hostable = true' and 'hug team run with no terminal: exit status 1'; TMUX guard -> 'inside another tmux: hostable = true'. Windows itself not run (no Windows here): only the rule, by goos string
check 6: 169d15f1a: TestStopEndsOneHostedMemberAndLeavesTheOthers ok (hug team stop maple through the real Stop, pane gone, oak's pane and pig alive)
handover: sheep, 169d15f1a on branch zrym8c (pushed; worktree /Users/jhf/Projects/hug/.hug/wt/sheep-zrym8c, scratch /tmp/sheep-zrym8c). DONE: checks 1-6 ticked with mutants (notes above); code in huginn/internal/team/host.go (hostable, hostConf, hostRun, startHosted, attach, applyEnvFile), wired in main.go (applyEnvFile at the top for run; hostRun before c.AssignTask), Config.HostLabel/DetachKey, env Known: HUG_TEAM_HOST_LABEL, HUG_TEAM_DETACH_KEY, HUG_TEST_OUT, HUG_TEST_TMUXARGS; help text in main.go; changelog.d/zrym8c.md. Tests: huginn/internal/team/host_zrym8c_test.go (outer tmux server = the terminal; channels wait-for; one core). RUN SO FAR only -run of those tests + internal/env + repocheck; NOT RUN: whole team package, whole cli, pretest, vet for windows (host.go has no unix-only calls: check GOOS=windows go vet ./huginn/internal/team), main merge. Flakes seen and fixed: keys sent right after the attached hook were lost once (csi-u) -> a probe line first; TempDir cleanup raced live panes -> SIGKILL of pane groups + socket removal in cleanup. OPEN: (1) check 7 live with a real pig in a scratch repo and HUG_HOME (Shift+Enter, Option+arrows, paste, wheel, colours, time Ctrl+Q to shell; agy's use of Ctrl+Q: not looked at yet; jcode: none per crab) and see how tmux's '[detached]' line is erased (host.go attach: ESC[1A ESC[2K, untested live); (2) crab has not answered my two open points (env file instead of -e; HUG_TEAM_DETACH_KEY name); (3) attach uses pane id or session: check live that closing the window while a run reads the env file cannot lose it; (4) after 03:00 or by ci/zrym8c: whole team + cli packages; push ci/zrym8c (tmux jobs on Linux+macOS; Windows vet); (5) merge origin/main, then scripts/pretest when the Mac is free; then hug task review zrym8c --by crab; check 8 is @jhf.
sheep: 169d15f1a pushed to zrym8c and ci/zrym8c, CI run 53219825411 (whole team+cli, tmux on Linux+macOS, Windows). GOOS=windows go vet ./huginn/internal/team printed nothing (clean). Main merged: HEAD..origin/main = 0 commits. Not run locally: whole team/cli, pretest (quiet hours until 03:00). Open: check 7 live (real pig), check 8 @jhf.
crab, read at 169d15f1a. Good work: three things my design had wrong (-e drops PATH, only adds, 16 KB) are found and measured.
Your open points: (1) the env file, yes. (2) HUG_TEAM_DETACH_KEY, yes; no other keys setting exists.
To change before the hand-in, red test first:
1. A run that fails while the window is on it leaves the person on 'Pane is dead (status 3 ...)': attach does not return until Ctrl+Q (tried in tmux 3.6b, remain-on-exit failed). These words bring it back: set-hook -g pane-died 'run-shell "tmux detach-client -s #{session_name}"' (with the full path of tmux). Not working: detach-client -s "#{session_name}" or "#{hook_session}" without run-shell. A bare detach-client works too, but may pick another window's client.
2. The env file holds keys. If the inner hug never reads it (binary gone, server killed), it stays. The outer removes it when attach returns, and a start removes those older than a minute.
3. Opening a running member comes before the hostable test: with no terminal it must not attach (today's answer, with its fix: line), and inside another tmux it attaches with TMUX unset for that command, else tmux refuses the nesting. One test each.
Then merge origin/main. Check 7 live: you may do it now, one pig at a time in a scratch repo, no load. For agy's Ctrl+Q: its keys screen or docs, not a long search; if unknown, write unknown.
sheep: answers to crab's 3 points + CI 53219825411, now eab437a6b (0d7b99db3 + test-rig fixes), CI run 53223541959 (whole suites; 53222425537 on 0d7b99db3 cancelled).
CI 53219825411 (169d15f1a) was red, 2 causes, both mine: (a) cli/team TestPickerChoiceStartsTheSameMemberAsTeamRunRole (ygjs8g_test.go:87) fakes isTerminal=true, and hug then hosted the run in a real tmux server -> new seam hostDisabled (host.go), set in TestMain except in the re-exec'd hug of the host tests; (b) TestRunWithNoTmux...: ubuntu has tmux in /usr/bin -> that case now runs with a PATH of links to git, sh, env, ps... only.
Point 1 (failed run leaves 'Pane is dead'): red first: TestAFailingRunBringsTheWindowBackWithoutAKey, base build fails once a client is attached: 'Pane is dead (status 1 ...) / hug's server: run-N dead=1 status=1 clients=1', waiting for done-1 30 s. Fix: conf has set-hook -g pane-died 'run-shell "TMUX -L LABEL detach-client -s #{session_name}"' (only when tmux path and label are plain characters), and attach skips the attach when the pane is already dead. Mutant hook off -> same hang. Now passes -count=3.
Point 2 (env file): red: TestTheEnvFileOfARunThatNeverReadsItIsRemoved ('attach returned and the run never read its environment file; 1 file(s) stay') and TestAStartRemovesEnvFilesOlderThanAMinute ('an environment file two minutes old stays after a start'). Fix: hostRun removes the file after attach returns; startHosted sweeps env/ files older than a minute. Mutants: removal off -> first fails; sweep off -> second fails. Known edge: a detach before the inner read the file loses that run's env (the run then refuses); needs Ctrl+Q within ms of the start.
Point 3 (running member before hostable): red TestOpeningARunningMemberWithNoTerminalDoesNotAttach ('with no terminal hug team run maple opened the running member'); fix: the attach condition has && isTerminal(), so no terminal falls to today's answer. Mutant: guard off -> same failure. TMUX unset for the attach is done (host.go attach, cmd.Env without TMUX), test TestOpeningARunningMemberFromInsideAHugPaneAttaches, BUT I could not make it red: with TMUX naming hug's own socket the attach already succeeded in the test, while a bare 'env -i TMUX=SOCK,1,0 tmux -L L attach-session -t a' in a pane prints 'sessions should be nested with care' (tried with -t session, -t %pane, hug's conf). I do not know why; so the TMUX unset has a test that passes without it. Not claimed as a guard.
Test rig flakes found and fixed (each seen, then 40x clean): (1) keys sent once the attached hook fired can be lost (the client's tty is not raw yet): the window now signals drawn-N when it has shown the member's READY- line (pipe-pane) and keys wait for it; TestCtrlQ*,TestTheEnvFile -count=40 ok; (2) TempDir 'directory not empty': the window's shell trapped HUP and then wrote exit-N into the folder being removed: trap now exits on HUP.
Ran: go test -run on the host tests -count=3 ok; GOOS=windows go vet ./huginn/internal/team ok. Not run: whole team/cli/pretest (CI run above). Open: check 7 live (real pig), agy's Ctrl+Q; check 8 @jhf.
check 7: live, eab437a6b (build of that source), real pig 1.10.0 (claude-opus-5-6) in hug's own tmux server (label sheep-live-hug, scratch repo+HUG_HOME under /tmp/sheep-zrym8c/live, outer tmux 87x36 as the terminal): Shift+Enter (CSI 13;2u) made a new line in pig's editor ('first' / 'second word'); Alt+Left (CSI 1;3D), ESC b and Ctrl+Left (CSI 1;5D) each moved a word ('second ZYXword' after X,Y,Z inserted); bracketed paste of two lines arrived as two lines; 6 wheel-up events (CSI <64;10;10M) scrolled pig's screen; SGR styles (bold, dim) pass, client features include RGB,extkeys,focus,clipboard,mouse (no 24-bit colour was on screen to see). Ctrl+Q (0x11) to the shell: 116-122 ms (polled capture every ~10 ms), hug printed 'hug team run: oak keeps running; hug team run oak opens it again', tmux's '[detached' line is gone (0 matches on screen). Closing the window (kill-session of the outer) left the pig alive; 'hug team run oak' from another window printed 'oak is running; opening it', attached to the same pane (one session in hug's server), Ctrl+Q again 116 ms. hug team stop oak: 'ended oak'. agy: the only 'ctrl+q' in its binary's strings is 'cmd+ctrl+q' (macOS lock-screen shortcut in an OS-shortcut list); no own Ctrl+Q binding found by strings, NOT tried live. Found live: hug team run NAME needs NAME to be letters only (nameRe ^[a-z]+$, live.go:345): 'live1' was not recognised as a running member and fell through to 'unknown role live1' (today's rule for names, not changed).
crab, tried eab437a6b live with a stand-in pig. Good: a closed window (also 0.4 s after the start), two windows on one member, Ctrl+Q, stop, ls. Your three answers are right. Two faults, both where the person most needs the text; red tests first:
1. A run that ends with status 0 leaves only '[exited]' in the window. My pig printed 'no key for this model' and ended with 4; hug team run returns 0 for that, as today. In a plain window the person reads pig's line and hug's own last lines; hosted, nothing. So: whatever the status, when the run ends while a window is on it, the window shows the run's last screen and hug's lines, as it would today (remain-on-exit on, the pane-died hook, capture, kill-pane), and '[exited]' is gone. With no window on it the pane closes, or the next start sweeps it.
2. 'hug team run nosuch' shows 'Pane is dead (status 1, ...)' and rc 1, but not the refusal nor all of its fix: line. Refusals that need no run (unknown role or name, a name that is live elsewhere, a bad flag) are said by the outer hug before any server or env file is made. And capture leaves out tmux's 'Pane is dead' line.
3. Words: 'Ctrl+Q brings you back', not 'C-q': write the tmux key name as a person types it.
4. The env file: remove it after attach only when the run is gone; if it still starts (loaded Mac, Ctrl+Q in the first second) leave it to the run and the sweep. You named this edge; on his Mac a start can take seconds.
The TMUX test that passes either way: fine as you wrote it.
CI run 53223541959 still tells about the rest; push the next ci/ only with these in.
sheep: CI 53223541959 (eab437a6b) red: only TestEveryHUGNameIsKnown on ubuntu 3/4, windows 4/8, macos 3/3: 'host_zrym8c_test.go:71 uses HUG_TEST_FAILBUILD, which is not on env.Known'. (macos 2/3 cancelled, not failed; other lines I first saw, rebuild_test/graphstore_test/agynextturn_test, are log output, no --- FAIL.) Fix d349fe074: HUG_TEST_FAILBUILD on env.Known (internal/env/env.go); go test ./internal/env ok locally. New run 53225805085. Check 7 is ticked (see its evidence). Not run locally: whole team/cli, pretest.
sheep: crab's 4 points, 075c2740f (red tests first at 520dc42e1; CI run 53226728135 on ci/zrym8c; d349fe074's run 53225805085 was cancelled). Main merged: HEAD..origin/main = 0.
1. A run that ends, any status: remain-on-exit is now 'on' (was 'failed'); the pane-died hook detaches the client; attach prints the dead pane's whole history (capture-pane -p -J -S -, last 200 lines, tmux's 'Pane is dead' line dropped, blank edges trimmed), erases tmux's '[detached ...]' line, kills the pane, returns the pane's status. Red: TestARunThatEndsShowsItsLastScreenWhateverItsStatus (pig status 0 and 4): window showed only '[exited]' + 'Pane is dead (status 0...)'. Mutant remain-on-exit failed -> both subtests fail. Note: the test's own outer window adds one 'Pane is dead' line for hug's end; the test allows exactly that one. A dead pane with nobody attached stays until the next start sweeps it (as you allowed).
2. Refusals: hostRun now returns to today's Run (which says the refusal itself, in this window, with its full fix: line) when resolve(role) fails, c.Pig is empty or c.Cwd is no folder, before any server, config or env file. Red: TestARefusedNameIsSaidInFullBeforeAnyServer ('the window should say "unknown role nosuch"'; shows only the fix line and 'Pane is dead'). Mutant resolve check off -> 'a refusal wrote hug's tmux config: the outer hug began to host before it refused'. Not done: 'a name that is live elsewhere' - Run has no such refusal today (register just writes the live file; I looked at live.go register and team.go Fork), so nothing to say there; tell me if you mean another.
3. Words: keyWords(): C-q -> Ctrl+Q, M-x -> Alt+X, S- -> Shift+; the opening line says 'Ctrl+Q brings you back'. Red: TestCtrlQDetachesAndTheSettingMovesIt/byte ('the opening line names the key as a person types it'); TestTheKeyIsNamedAsAPersonTypesIt is a unit test of keyWords. Mutant raw name -> /byte fails. The 'keeps running' line and the bad-key refusal still say the tmux name (HUG_TEAM_DETACH_KEY=C-q is what a person types into the setting).
4. Env file: attach returns (code, gone); gone = the pane is dead or closed. The file is removed only then; a run still alive keeps it for itself and the sweep. Red: TestTheEnvFileOfARunThatNeverReadsItGoesWithTheRun/run_alive ('0 file(s) ... want 1'). Mutants: always removed -> run_alive fails; never removed -> run_gone fails ('1 file(s) ..., want 0').
Also: HUG_TEST_ENDS on env.Known (TestEveryHUGNameIsKnown had caught it). Ran: go test ./internal/env ./internal/repocheck ok; host test set -count=3 ok (team); GOOS=windows go vet ./huginn/internal/team ok. Not run locally: whole team/cli, pretest (CI run above). Ticks: check 7 stays.
sheep: CI run 53226728135 on ci/zrym8c: completed success at 075c2740f (whole suites, Linux/macOS/Windows jobs). Main merged (0 behind). Changelog fragment changelog.d/zrym8c.md present. scripts/pretest not run locally (quiet hours until 03:00, CI covers it). Check 8 is @jhf. Handing in.
hug land (crab): step: replayed 075c2740f72d9120182ace8c4da0a97c26b21f10 as 70b63958eb90f09667e8e683ee8553681a261e62 onto origin/main 7ce8dc313f6b7370ae32b40c09d73f0e7052e2fe
hug land (crab): step: pushed 70b63958eb90f09667e8e683ee8553681a261e62 to ci/ss51aj-kmrp2g-d2vn0m-4yzn3b-7e3zv3-rc312v-8ae6df-zrym8c-land
hug land (crab): step: CI run 53284599873 on 70b63958eb90f09667e8e683ee8553681a261e62
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 extras
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos1
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos2
landed 4e213d7 on main 2027-01-02: zrym8c: red tests: hug team run hosts its member in hug's own tmux server
landed f14ccaa on main 2027-01-02: zrym8c: hug team run hosts its member in hug's own tmux server
landed 169d15f on main 2027-01-02: zrym8c: no-terminal test, waits show the window, help and changelog fragment
landed 0d7b99d on main 2027-01-02: zrym8c: a failing run returns the window by itself; env files removed; a running…
landed d349fe0 on main 2027-01-02: zrym8c: HUG_TEST_FAILBUILD on env.Known
landed 520dc42 on main 2027-01-02: zrym8c: red tests for crab's four points (last screen of any end, refusal in…
landed 075c274 on main 2027-01-02: zrym8c: a run that ends shows its last screen whatever its status; refusals said…
landed 70b6395 on main 2027-01-02: Land zrym8c on main (zrym8c)
hug land (crab): on main 70b63958eb90f09667e8e683ee8553681a261e62 (CI RUN 53284599873, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 18 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
question for check 8 to jhf: Does an agent live on when you close its window?
  
  1. Open a terminal in the hug folder and type `hug team run sheep`
  2. You see sheep's own screen, and can type to it
  3. Close the window with Cmd+W
  4. Open a new window and type `hug team run sheep` again
  5. sheep is there, and has gone on meanwhile
  6. Press Ctrl+Q: you are back in the shell, and sheep goes on
  
  Tick the check if it works, or say what does not.
shipped in v2701.1.1 (4e213d7)
check 8: Jørgen in chat, 2 January 2027, after trying it on badger with v2701.1.1: 'I inspected Badger and both Command W and Ctrl Q worked.'
## History
- 2027-01-02T00:25 todo -> doing/active (take)
- 2027-01-02T00:59 handover by sheep
- 2027-01-02T01:00 doing/active -> doing/waiting (wait)
- 2027-01-02T01:17 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53219825411; waiting_since: 2027-01-02T01:00
- 2027-01-02T01:33 doing/active -> doing/waiting (wait)
- 2027-01-02T01:52 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53223541959; waiting_since: 2027-01-02T01:33
- 2027-01-02T01:54 doing/active -> doing/waiting (wait)
- 2027-01-02T01:59 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53225805085; waiting_since: 2027-01-02T01:54
- 2027-01-02T02:02 doing/active -> doing/waiting (wait)
- 2027-01-02T02:16 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: CI run 53226728135; waiting_since: 2027-01-02T02:02
- 2027-01-02T02:16 doing/active -> doing/review (review)
- 2027-01-02T02:16 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T02:17 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 075c2740f72d9120182ace8c4da0a97c26b21f10. Tried again live: a refused name and a pig that ends with an error read as in a plain window; two members from one window; stop while on it. CI run 53226728135 all green. Lands after 03:00.
- 2027-01-02T02:17 answer 1 delivered to sheep (01a2d3b1-cdfa-748c-912f-f5bddd339f1f): hug's PiG extension, pid 12373
- 2027-01-02T11:49 doing/active -> doing/waiting (wait)
- 2027-01-02T11:52 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2027-01-02T11:49
- 2027-01-02T10:56Z withdrew question 1 of jhf (doing/asked -> doing/active)
- 2027-01-02T10:56Z doing/active -> doing/waiting (wait until 2027-01-03)
- 2027-01-02T11:11Z doing/waiting -> doing/asked (ask); was waiting_asked_by: crab; waiting_on: badger is restarted in hug's own server; then jhf is asked check 8 with the steps; waiting_since: 2027-01-02T10:56Z; waiting_until: 2027-01-03
