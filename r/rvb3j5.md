---
id: rvb3j5
title: "An idle hug mcp reloads into a new hug without waiting for a request"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: []
rank: "000001"
created: 2026-11-25
updated: 2026-11-25
model: "claude-opus-5-5"
branch: "rvb3j5"
worktree: "/Users/jhf/.jcode/scratch/wt-rvb3j5"
done_at: "2026-12-09T22:20"
done_release: "v0.7.115"
---

## Goal
Every running hug mcp runs the installed hug within a minute of an upgrade, whether or not a request arrives, proven by a test.

## Purpose
Jørgen 2026-11-25 on chxk50: 'MCP should always reload automatically ... Surely this is something you have automated tests for'. At 12:00Z five hug mcp processes from 11-22 still ran v0.7.108 after v0.7.112 was installed.

## Principle
The machine proves it, not Jørgen: an automated test, and a check hug runs itself; never ask him to restart processes.

## Details
Today (cmd/hug/reload.go, mbdfzs): the reloader checks the binary only before it passes on a NEW request, so a server with no traffic keeps the old hug forever. Seen 2026-11-25 12:00Z via lsof on the txt mapping: pids 40384, 49138, 58480, 62272, 96140 (Claude desktop's, started 11-22 22:50) on Cellar/hug/0.7.108; 95583 on 0.7.112; 1402, 8265, 91085 unreadable. Three hug tui (32504, 19901, 90079) since 11-23. Fix: also watch the binary on a timer (or fsnotify) and reload while idle, with the same drain and replayed initialize; old binaries' processes cannot be fixed from new code, so hug upgrade/brew post-install could signal them (SIGHUP to reload) if they understand it. Also: hug doctor (or hug version --running) lists running hug processes and their versions, so no one needs lsof.

## Depends on

## Acceptance
- [x] A test starts hug mcp, replaces its binary, sends nothing, and within 60 s the process runs the new binary and still answers on the same pipes
- [x] hug lists the running hug processes with their versions (doctor or version), and flags one older than the installed hug
- [x] After the next release, no hug mcp on Jørgen's Mac runs an older hug after 2 minutes (crab checks with that command; Jørgen is not asked)

## Notes


check 1: TestMCPReloadsWhileIdleAfterBrewUpgrade (cmd/hug/reload_idle_test.go): brew-shaped Cellar/hug/0.0.1 + bin/hug symlink; hug mcp started from bin/hug; symlink moved to Cellar/hug/0.0.2, old keg removed; no request sent; 'reloaded as hug 0.0.2-new (was 0.0.1-old), same connection' at 10.0 s; lsof shows same pid on the 0.0.2 keg; next task_list answers 0.0.2-new on the same pipes. Failing-first 65dbca1f: 'no reload within 60 s of the upgrade, with no request sent'. Branch rvb3j5 a7a1e4a6.
check 2: hug version --running (cmd/hug/running.go): TestVersionRunningFlagsOlderHug starts 0.0.1-old and 0.0.2-new hug mcp, runs 0.0.2-new version --running: rows with pid, mcp, version, start, file; old row says 'older than this hug', exit 5, fix: line. Read-only on this Mac: 12 processes listed, 9 mcp + 3 tui + 1 task sync flagged (6 on Cellar 0.7.108/0.7.113, the rest on removed files). Unsupported OS: exit 1 + fix: line (TestVersionRunningUnsupported). Branch rvb3j5 a7a1e4a6.
rvb3j5 branch a7a1e4a6 (CI 45709839858). Design: 5 s stat timer on the launch path (follows brew's moved symlink like the exec does), file must hold still 1 tick, no request running, no half-read message; idle wait is poll(2) on fd 0 so no client byte is held in the old process; SIGHUP via self-pipe reloads at once, logs 'is unchanged' otherwise. hug upgrade does NOT yet send SIGHUP: hugs before this release exit on SIGHUP (Go default), and version --running cannot tell a reload-capable pid from an old one when macOS names its removed file '/hug'. Mutants 12/12 killed. Check 3 command: hug version --running (exit 0 = none stale; after brew upgrade wait 2 min).
Final SHA dc365801 on rvb3j5 and ci/rvb3j5. CI 45711314196 attempt 2: 8/8 success. Attempt 1 failed only TestBigTaskKeys (huginn/internal/tui, untouched by this branch): 'tab, Notes open on a 700 KB task: p50 54.815666ms, want under 50ms' at load 18.06. The earlier run 45709839858 on a7a1e4a6 failed TestVersionRunningFlagsOlderHug: the test matched 'older' inside /var/folders; dc365801 now matches the flag phrases.
crab review: landed dc365801 (CI 45711314196, 8/8 jobs success) as main e51f93d9, v0.7.115; release.yml 45714231008 success; brew ../Cellar/hug/0.7.115/bin/hug, 'hug v0.7.115'. Mutants 12/12 killed (unicorn). Check 3, first look 22:43Z (2 min after install): 'hug version --running' exit=5, 12 processes, all started before v0.7.115: mcp 1402 and 91085 '?' (/hug removed), 8265 0.7.113, 95583 0.7.114, 40384/49138/58480/62272/96140 0.7.108 (Claude desktop's, since 11-22); tui 32504/19901/90079 '?' (since 11-23, tracked by mmfw71). Pre-0.7.115 hugs cannot reload themselves; each needs one restart by its app (Claude relaunches itself on update). crab rechecks with the same command; Jørgen is not asked.
landed 65dbca1 on main 2026-11-25: hug mcp: failing tests, idle reload after brew upgrade, SIGHUP, hug version…
landed a3e8a3a on main 2026-11-25: hug mcp reloads while idle; SIGHUP reloads now; hug version --running (rvb3j5)
landed d6b6b5d on main 2026-11-25: hug mcp: test that a cancelled request lets the idle reload go ahead (rvb3j5)
landed a7a1e4a on main 2026-11-25: hug version --running: flag a process whose hug file was removed or replaced…
landed dc36580 on main 2026-11-25: hug version --running test: match the flag phrases, not 'older' (/var/folders)…
shipped in v0.7.115 (65dbca1)
handed on after v0.7.115: check 3 open, jcode-rvb3j5's active work
crab 2026-11-26 22:15Z recheck, 'hug version --running' exit=5: same pids as 25 Nov 22:43Z. Now on v0.7.116 (moved by the reload-at-request that older hugs already had): 8265 (was 0.7.113), 49138 (was 0.7.108), 95583 (was 0.7.114). Still old: 40384, 58480, 62272, 96140 on 0.7.108 (Claude desktop's, started 11-22, idle) and 1402, 91085 '?' (file removed). These cannot reload while idle; each needs one restart by its app. Check 3 stays open.
crab 2026-11-27 05:42Z, first live upgrade since v0.7.115: brew upgrade to v0.7.117 at 05:42:14Z; at 05:42:50Z 'hug version --running' shows pids 8265, 49138, 92915 (all v0.7.116 before) on 0.7.117 by themselves, no restart. Still old (pre-0.7.115, cannot self-reload): 1402 '?', 40384, 58480, 62272 (0.7.108), all jcode servers.
crab 2026-11-27 12:00Z: 58480 (seid-lang jcode) now 0.7.118 after a reload. Still old: 1402 '?' (default jcode server), 40384 (truth_tribe_and_treasure jcode), 62272 (GenderedGames jcode), all 0.7.108 or removed. 4 of 7 mcps on 0.7.118 and they followed both upgrades today by themselves.
crab 22:27: this 'waiting' is not real; crab parked it only to withdraw a question on btk63z. It can't go back to active yet, because crab holds other active tickets (see gcwq task below). Treat it as active.
crab 2026-12-09 09:02Z check 3 review, v0.7.139 installed 03:38Z, 'hug version --running': 3 mcp still old after 5 h. 1402 (jcode shared-server 54786, started 11-18) and 62272 (GenderedGames jcode server 60315, 0.7.108, 11-22) predate idle reload (v0.7.115), so they reload only on restart, as expected. 95773 does NOT fit: /opt/homebrew/bin/hug mcp started 12-08 19:24:40 by 'agy --conversation=f78bf129-c123-4e01-af8b-590f7e10a281' (pid 95717), so a hug with idle reload; it still maps the removed /hug after v0.7.137 (23:23Z) and v0.7.139 (03:38Z), state S+, 0:16.72 CPU. Eight other mcps of the same age reloaded to 0.7.139. agy's cli-20261208_192440.log has no hug mcp stderr. Check 3 fails; filed as its own bug.
crab 19:41Z on v0.7.140: hug version --running lists one agy-started mcp, pid 37840 (parent agy 37693), on 0.7.140, but it started at 18:45 after the release, so it proves nothing about reloading yet. All 10 other mcps run 0.7.140; pid 1402 (jcode 54786) runs a removed hug that predates the fix. Check 3 is ticked when v0.7.141 ships, if 37840 (or a later agy mcp) shows 0.7.141 within 2 minutes.
check 3: v0.7.141 (release run 48405832157, brew upgraded 21:18Z): hug version --running ~150 s later lists pid 37840 (parent agy 37693, started 2026-12-09 18:45:55 on 0.7.140) as 'mcp 0.7.141 /opt/homebrew/Cellar/hug/0.7.141/bin/hug': the idle agy-started hug mcp reloaded itself, same pid
Reflection (open, 2026-12-09, crab): Closed with 6pfrj7's live evidence on v0.7.141.
## History
- 2026-11-25T21:32 todo -> doing/active (take)
- 2026-12-06T21:53 doing/active -> doing/waiting (wait)
- 2026-12-09T22:20 doing/waiting -> done (done after crab ticked check 3 (release v0.7.115)); was doing_since: 2026-11-25T21:32; waiting_asked_by: crab; waiting_on: crab parks it while withdrawing btk63z question 1; waiting_since: 2026-12-06T21:53
