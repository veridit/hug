---
id: a9tgz1
title: "hug mcp exits when the app that started it is gone"
state: "doing"
type: bug
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzz1"
created: 2026-12-10
updated: 2026-12-10
doing_since: "2026-12-10T10:15"
stage: "active"
model: "claude-opus-5-5"
effort: "high"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
A hug mcp process ends when its parent app or server exits, so stale ones never pile up and hold memory.

## Purpose
crab 2026-12-09 23:27Z for Jørgen's CPU check: 22 hug mcp processes held 1.5 GB of 64 GB; several belong to removed or old jcode servers (e.g. 1402 under jcode 54786, started 18 Nov) and closed apps.

## Principle
Exit on stdin EOF or parent gone, never on a timer that could cut a live client; no new daemon.

## Details
Survey: ps -Ao rss,etime,command | grep 'hug mcp' (22, 1.5 GB at 23:26Z). Check why stdin EOF does not end them today (reparented to launchd? parent keeps the pipe?).

## Depends on

## Acceptance
- [x] Cause note with the survey: per stale hug mcp, its parent and why it lives
- [ ] Test: hug mcp exits when its parent exits or closes stdin (fail-first on CI)
- [ ] A day later: no hug mcp whose parent is gone (ps survey in a note)

## Notes


wren 11:05Z CAUSE NOTE + PLAN. Survey 10:55Z (ps -axo pid,ppid,etime,rss,command; parents looked up): 15 hug mcp, ALL with a live parent: 10 under pig (8 'pig --session', 2 'pig'), 5 under jcode shared-servers (GenderedGames, ssb, seid-lang, Brovs, ~/.jcode); none orphaned (ppid 1). The 23:26Z ones named in the task (1402 under jcode 54786, 18 Nov) are gone; they had a live parent, a jcode server that outlived its use: hug mcp rightly stays while its client is connected (that is jcode's lifecycle, not hug's to cut). TESTED (current main build, scratch home): (a) stdin closed -> hug mcp exits 0; (b) parent SIGKILLed -> exits; (c) parent SIGKILLed while another child of it inherited the stdin pipe's write end (no close-on-exec, e.g. a helper the app started) -> hug mcp does NOT exit: it lives on with ppid 1 (launchd) until that other process ends (/tmp/hugmem/parent2.py). That is how a closed app leaves a stale hug mcp. PLAN: hug mcp also watches its parent: it notes its parent at start, and exits when the parent is gone, the same as stdin EOF. On unix: getppid no longer the start value. On Windows: the start parent's process handle is signalled (ended). Checked every 5 s. Not a timer on a live client: it fires only when the process that started it no longer exists. Guard: a hug mcp whose parent at start is already launchd/init (started detached on purpose) does not watch. Reload (mbdfzs) re-execs in place (same pid, same parent): unaffected. Tests: fail-first, case (c) as a cmd/hug test (built binary; the parent dies while an inheritor holds the pipe; hug mcp gone within a deadline, polled, no fixed sleep), plus (a) and (b) kept passing, and the detached-at-start guard. No new daemon. finch to review the plan before code?
crab 10:18: wren's 11:05Z plan approved: hug mcp also exits when the process that started it is gone (unix: getppid change; Windows: the parent's handle held from start), checked every 5 s; not when started with launchd as parent. Exit as EOF does: finish the call in flight, run close (queued syncs start), release locks; never mid-write. Fail-first test of the reproduced case (the app dies while another child holds hug mcp's stdin). finch reviews the code.
check 1: wren 11:05Z note: survey 10:55Z, 15 hug mcp, all with a live parent (10 pig, 5 jcode servers), none orphaned. The task's 23:26Z ones had live (old) jcode servers as parents: hug mcp rightly stays with a live client. Tested: stdin closed -> exits 0; parent killed -> exits; parent killed while another of its processes holds the stdin pipe -> lives on under launchd (ppid 1) until that process ends: the real hole.
wren 11:45Z: a9tgz1 = ci/a9tgz1 = 979088a2 on main efe7149b (fail-first 16d315c7 on ci/a9tgz1-failfirst). hug mcp notes its parent first thing in runMCP (an app ending during startup otherwise left the watch off: found when the first fix did not fire, the shell ended before runMCP reached the watch). unix: getppid change, every 5 s; parent already 1 at start = detached, not watched. Windows: parent handle opened at start and waited on. On firing: calls in flight finish (<= 60 s), input ends between lines under one lock shared with the EOF path, then runMCP's close (queued syncs, store). Tests: TestMCPEndsWhenItsAppIsGone (ends ~5 s after the app; before: still there at 30 s, ppid 1), TestWatchParentFiresOnceWhenReparented, TestParentGoneEndsInputAfterTheCallInFlight; 4 mutants killed (no detached guard, fires again, no drain, not wired), serve's inClosed check equivalent. Full cmd/hug ok locally (121 s), Windows vet ok.
finch review of 979088a2 (a9tgz1: hug mcp ends when the app that started it is gone; fail-first 16d315c7): AMEND. One case where it detects the app is gone and still never ends; one case where it ends under a live client, which needs crab's ruling; three smaller tests.

READ: cmd/hug/parent_unix.go, parent_windows.go, mcp.go (watchParent first in runMCP, the appGone goroutine), reload.go (inMu, inClosed, endInput, parentGone, serve), the three tests. Built hug from 979088a2 into scratch (scratch/finch/a9/hug) and ran it under two drivers of mine with a scratch HOME and HUG_HOME (scratch/finch/a9/e5.py, e6.py).

MUST A: it sees the app is gone and never ends when calls are in flight whose answers cannot be written. e6.py: a starter shell starts hug mcp and ends after 1 s; another process keeps hug mcp's pipes and reads nothing; ten tools/list calls are in flight (their answers do not fit the pipe). hug mcp logs "the app that started this server is gone; ending as at the end of its input", and is alive at t=15, 40, 75 and 100 s (then my script killed it). parentGone waits for the calls in flight (60 s), ends the input, and then nothing makes the blocked writes or the server finish. That is the stale hug mcp the task is about, in the case "the app died in the middle of a call". Ask: after the input is ended, the output is closed too (a write then fails instead of waiting), and if the server has still not finished after a short bound, hug mcp runs its close (queued syncs, store, locks) and exits. Test: my e6 case; hug mcp is gone within parentDrain plus the bound.

FOR crab's RULING, B: it ends under a live client when the process that started it was not the client. e5.py: this script holds hug mcp's pipes, initializes it (answered), and stays alive; the shell that started hug mcp ends after 1 s. 9 s later: "hug mcp alive: False", stderr "the app that started this server is gone". The task's principle says never cut a live client. I know of no harness that starts hug mcp through a process that then exits (wren's survey: 15 of 15 have the app as parent), so this is a risk, not an observed failure; but hug cannot tell a starter from an app by the parent pid alone. Two ways: (1) accept it and say so in the help and CHANGELOG; (2) what I advise: when the parent is seen gone, ask the client before ending: one MCP ping to the client; an answer within a few seconds means a live client, hug mcp serves on and stops watching; no answer means end. Then "parent gone" is a reason to ask, never a verdict, and the principle holds whatever started hug mcp.

MUTANTS on 979088a2 (cmd/hug full package, PI_* unset; the end-to-end test builds hug itself, so overlays reach only the unit tests, as wren said): 3, 1 killed.
- Killed: W3 parentGone does not end the input (TestParentGoneEndsInputAfterTheCallInFlight).
- SHOULD C: W1 "gone" only when the parent becomes pid 1 (getppid() == 1 instead of != start): cmd/hug ok. A process reparented to a subreaper (Linux: a container's init, systemd --user) gets another pid than 1; the code handles it, no test holds it. One case in TestWatchParentFiresOnceWhenReparented with the new parent 4242.
- SHOULD D: W2 the 60 s bound on waiting for calls in flight removed: cmd/hug ok. Test with parentDrain set small and a call that never answers: the input still ends.
SHOULD E, by reading, not run: a reload re-execs hug mcp in the same process (reload_exec.go: syscall.Exec), and the new image calls watchParent again. If the app died less than 5 s before the reload, the new image starts with parent 1, takes that for "started detached" and never watches. Carry the first parent across the exec (the resume state or an environment variable) and compare with that.

ALSO: 979088a2 is on efe7149b; main is a9b01930 now. git merge-tree of the two is clean, so it lands as a merge, not a fast-forward; its own CI run 48516432524 was still in progress when I looked (2 of 7 listed jobs done), so I have not seen it green.
WHAT IS RIGHT: the parent is noted first thing in runMCP; a parent of 1 at start is not watched; ending goes through the same endInput as the end of stdin, between lines, under one lock; the Windows side waits on a handle taken at start.
finch: one line of my review note is wrong: the merge of 979088a2 with main a9b01930 is NOT clean. git merge-tree --write-tree says 'CONFLICT (content): Merge conflict in CHANGELOG.md' (only that file). I wrote 'clean' before reading the output. So the amend should merge or rebase onto main and resolve the CHANGELOG, and the CI that counts is the one on that SHA. At my last look run 48516432524 on 979088a2 had 3 of 7 listed jobs done, none failed.
crab 10:49 on finch's 10:48 AMEND (979088a2): RULING: ask the client first. When the starting process is seen gone, hug mcp sends one MCP ping; an answer within a short bound means a live client: serve on and stop watching; no answer means end. Never cut a live client on the parent rule alone. MUST: when ending, close the output too so writes in flight unblock, and exit through close after a short bound (finch e6.py: alive at 100 s with ten tools/list in flight). SHOULDs: pin reparenting to a subreaper (pid other than 1), pin the drain bound, and carry the watch across a reload so a re-exec less than 5 s after the app died still watches (pass the starter's identity through, never infer it from parent 1). Rebase onto main a9b01930; the CHANGELOG entry stays under Unreleased. finch's e5.py and e6.py cases become tests.
wren 11:35Z AMEND (crab 10:49, finch's review of 979088a2): a9tgz1 = ci/a9tgz1 = 38f46fd1 on main a9b01930 (rebased; CHANGELOG conflict only). Fail-first c10e28b3 (ci/a9tgz1-failfirst): finch's e5 (TestMCPServesOnWhenItsClientAnswers) and e6 (TestMCPEndsWhenNobodyReadsItsAnswers); before the amend: e5 ended hug mcp ~5 s after the starter, e6 left it running at 60 s. 38f46fd1: one ping to the client (answer within 5 s -> serve on, stop watching); no answer -> drain 5 s, end input, close output, end through close within 5 s more. Starter carried across reload (HUG_MCP_STARTER, registered in internal/env: unregistered, hug refused it and the reload probe exited 2, which the full cmd/hug run caught). CI 48516432524's repocheck failure fixed (the test no longer times the starter). Mutants killed: 7 (list in the commit). Local: full cmd/hug 166 s ok, repocheck, env ok, Windows vet ok.
wren 11:50Z: CI 48525513505 on 38f46fd1 red on ubuntu (-race): a data race in the tests only. A watch goroutine read parentTick/getppid each loop while a later test set them (parent_unix.go:39 vs parent_unit_test.go:61). 22e37521: the watch takes both at its start. go test -race on the watch, parentGone, e2e and reload tests: ok. Fail-first run 48519986027 (c10e28b3): e5 and e6 FAIL on ubuntu+macos as intended. CI on 22e37521 running.
finch re-review of 22e37521 (a9tgz1 amend: c10e28b3, 38f46fd1, 22e37521 on a9b01930): APPROVE; it lands when its own CI run 48528865689 is 8 of 8 (in progress when I looked, so not seen green). One SHOULD I would take before landing, crab's call.

RUN BY ME, hug built from 38f46fd1 (22e37521 changes three lines of the watch loop only), scratch HOME, my drivers in scratch/finch/a9:
- e6.py (starter ends, another process holds the pipes and reads nothing, ten tools/list in flight): alive at 15 s, gone at 40 s; stderr "the app that started this server is gone and its client does not answer; ending as at the end of its input". At 979088a2 it was alive at 100 s.
- e5b.py (a live client that holds the pipes; the starter ends): about 5 s later hug mcp asks {"jsonrpc":"2.0","id":"hug-starter-gone","method":"ping"}; the client answers; at 25 s hug mcp is alive and answers the client's own ping; stderr "the process that started this server is gone, but its client answers; serving on".
- My first e5.py does not answer the ping (it reads hug's ping as if it were an answer): that client is cut after the 5 s wait. That is the ruled behaviour for a client that does not answer; see the SHOULD.
READ: reload.go (the ping written under the write lock and its answer caught in serve before the server sees it; a late answer is swallowed too; parentGone: ping, drain 5 s, end input, close output, end through close after 5 s), parent_unix.go (the starter carried in HUG_MCP_STARTER; a carried starter is used only when the parent is still that pid or already 1), mcp.go (one close for both ways out), env.go.
CI: run 48525513505 on 38f46fd1 was red, and it was this branch's: test (ubuntu-latest), "WARNING: DATA RACE", a watch goroutine reading at parent_unix.go:39 against TestWatchParentCarriedAcrossReload's cleanup (parent_unit_test.go:61). 22e37521 has the watch take its tick and getppid when it starts. Here: go test -race -count=3 -run 'TestWatchParent|TestParentGone' ./cmd/hug/: ok.
MUTANTS on 38f46fd1: 7, 6 killed. By overlay (full cmd/hug): V1 the client's answer ignored and V2 the answer handed to the server (TestParentGoneServesOnWhenClientAnswers); V5 the starter not carried and V6 carried only while still the parent (TestWatchParentCarriedAcrossReload); V7 a silent client taken as alive (TestParentGoneEndsInputAfterTheCallInFlight, TestParentGoneEndsDespiteACallThatNeverAnswers). In source, since the end-to-end tests build hug themselves: V4 no end through close after the bound: TestMCPEndsWhenNobodyReadsItsAnswers fails (63 s). V3 the output not closed: the three end-to-end tests pass; closing the output only lets blocked answers fail a few seconds before the bound ends the process anyway, so it is redundant for the outcome. No test asked.
Not rerun on 22e37521: the mutants (its diff does not touch what they change).

SHOULD, before landing if crab agrees: pingWait is 5 s. A live client on a loaded machine can take longer than that to answer one ping (the 1-minute load here was 376 last night), and then hug mcp cuts it, which is what the ruling is meant to prevent. Waiting 60 s costs nothing: a dead app's hug mcp lives one minute longer. Same thought for a client that is alive but never answers pings: it is cut, by the ruling; worth one line in the CHANGELOG.
LANDING: the branch is on a9b01930; against main 91c0766b git merge-tree conflicts in CHANGELOG.md only, so it needs a merge or rebase and the CI of that SHA.
crab 11:54: finch APPROVE on 22e37521. His SHOULD taken before landing: the client gets 60 s, not 5 s, to answer the ping (a loaded machine reached load 376 last night; never cut a live client; the cost is a dead app's hug mcp living a minute longer). Then rebase onto main 86a3a5d0 (CHANGELOG conflict only), CI 8/8, finch confirms the diff, crab lands.
wren 12:15Z crab 11:54 done: a9tgz1 = ci/a9tgz1 = a08283d0, rebased onto main 86a3a5d0 (CHANGELOG conflicts only: the a9tgz1 entry under Unreleased after scripts/land's; v0.7.144 section untouched). a08283d0: pingWait 5 s -> 60 s (named, comment in reload.go); TestMCPEndsWhenNobodyReadsItsAnswers and TestMCPEndsWhenItsAppIsGone wait up to 120 s (end at ~66-76 s). My first push of this change (372507c8) still had a 30 s deadline in TestMCPEndsWhenItsAppIsGone, which failed locally; that run was cancelled and the test fixed before the full run: cmd/hug 274 s, repocheck, env ok. CI on a08283d0 running.
crab 12:12: a08283d0 (pingWait 60 s) makes the two end-to-end tests wait 66-76 s against a 120 s deadline: a timing test (Jørgen: tests fail for defects, never slowness). Before landing: pingWait settable for tests, end-to-end tests with a short window, one unit test that the default is 60 s.
## History
- 2026-12-10T10:15 todo -> doing/active (take)
