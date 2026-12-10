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
## History
- 2026-12-10T10:15 todo -> doing/active (take)
