---
id: 6pfrj7
title: "An agy-started hug mcp never reloads into a new hug while idle"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzz5"
created: 2026-12-09
updated: 2026-12-09
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-09T22:20"
done_release: "v0.7.140"
---

## Goal
A hug mcp that Antigravity started reloads into the installed hug within a minute of a brew upgrade, like jcode's do.

## Purpose
rvb3j5 check 3 review 2026-12-09 09:02Z: pid 95773 (hug mcp under agy 95717, conversation f78bf129, started 12-08 19:24) still runs the removed hug 5 h after v0.7.139 and through v0.7.137, while 8 jcode-started mcps of the same age reloaded. Jørgen's agy agents then run old hug code (old msg/name rules) with no sign.

## Principle
Reproduce with a real agy -p first, find why idleCheck never reloads (cmd/hug/reload.go:326: a request left in r.inflight, a partial message, or a rejected probe), fix that cause; no timeouts or retries.

## Details
Leads: idleCheck returns early when len(r.inflight) > 0 or partial is non-empty, so a request agy never completes or cancels (notifications/cancelled not clearing inflight?) would block reload forever. Or the probe failed once and r.rejected pins the old file. agy does not log hug mcp's stderr (cli-*.log has no 'hug mcp:' lines), so the test must capture stderr itself. Do not signal or kill 95773 on Jørgen's machine; repro in a scratch agy.

## Depends on

## Acceptance
- [x] A scratch agy -p session's hug mcp, after its binary is replaced, runs the new hug within 60 s (test or scripted repro, output in a note)
- [x] The cause is named with file:line and a test that fails first on it
- [x] After the next release, hug version --running shows no agy-started mcp on an older hug after 2 minutes (crab, noted)

## Notes


DESIGN NOTE (ant, claude-opus-5-5/high, 2026-12-09 ~12:10Z). Production code waits for crab's ruling.

CAUSE: agy speaks MCP 2026-07-28 (SEP-2575, stateless). It sends no initialize; it opens with server/discover (id 1) and then `subscriptions/listen` (id 3), a request the server answers only when it ends the subscription (go-sdk v1.8.0 mcp/server.go:1313 parks on <-ctx.Done() after the ack). The reloader counts every request as running until a reply (cmd/hug/reload.go:300-303 adds it to r.inflight, only Write at :205-208 or notifications/cancelled at :311 remove it). So id 3 stays in r.inflight for the whole session:
- idle path: idleCheck returns at reload.go:353 (busy > 0) every tick, forever.
- request path: serve -> reload -> drained(drainWait) at reload.go:444 waits 30 s, logs 'requests are still running after 30s; this hug serves on', and serves the call on the old hug. So after an upgrade EVERY agy tool call also stalls 30 s.
jcode (and the go-sdk client with no list-changed handler) uses initialize and never opens a listen, which is why jcode-started mcps reload.

EVIDENCE (scratch agy, own HOME /Users/jhf/.jcode/scratch/agyrepro/home, bin/hug -> Cellar 0.0.1 symlink, stderr captured by a wrapper that execs bin/hug mcp; repro.sh there; only my processes):
before (origin/main 1e4c8e3f): 12:03:37 swapped bin/hug -> 0.0.2; 12:04:49 'mcp binary at end: .../Cellar/hug/0.0.1/bin/hug' (72 s idle, no reload); stderr: 'hug mcp: .../bin/hug changed, but requests are still running after 30s; this hug serves on and reloads at a later request' (turn 2 took 45 s).
traced build (overlay logging lines): 'TRACE in 372: {"jsonrpc":"2.0","id":3,"method":"subscriptions/listen",...}', 'TRACE out 176: {"jsonrpc":"2.0","method":"notifications/subscriptions/acknowledged","params":{"_meta":{"io.modelcontextprotocol/subscriptionId":3},"notifications":{"toolsListChanged":true}}}', then every tick 'TRACE idle busy=1 inflight=map[3:true] partial=""', and after turn 2 'inflight=map[3:true 5:true]'. Not a partial line, not a rejected probe.

FIX (reload.go only):
1. serve: a subscriptions/listen request is a standing stream, not running work: it is kept in r.listens (key -> line), never in r.inflight. drained/idleCheck then see agy idle.
2. A listen leaves r.listens when the client cancels it (notifications/cancelled with its id) or the server answers it (Write sees a response with its id: a listen with nothing to subscribe is answered at once).
3. Hand-over: resumeState gets Listens [][]byte; the new hug's replay writes them to its server (after the initialize replay, same ids), records them in its own r.listens (so the next reload carries them too), and Write drops the server's notifications/subscriptions/acknowledged whose _meta subscriptionId is a replayed id (the client has its ack, as the replayed initialize reply is dropped today). The subscription survives the exec, so a later tools/list_changed still reaches agy on id 3.
No timeouts, no retries, no change to drainWait.

TESTS (fail-first commit compiles against today's code: only behaviour, no new identifiers):
T1 TestIdleReloadWithOpenSubscription (unit, no sleeps: serve + idleCheck called directly): discover + listen open, brew upgrade, two idleChecks -> exec happens, resume Pending empty, resume JSON carries the listen line. Today: no exec.
T2 TestReloadAtRequestWithOpenSubscription (unit): listen open, upgrade, serve tools/call -> exec at once with the call in Pending, no 'still running'. drainWait set to 0 in the test so today's code fails at once instead of after 30 s.
T3 TestResumeReplaysSubscription (unit): the resume file T1's exec wrote is fed to a second reloader's pump; its server reads the listen line before a sentinel line the client sends; the ack for id 3 is not forwarded, an ack for another id is; an upgrade under it hands the listen on again.
T4 TestCancelledSubscriptionNotHandedOver / answered listen not handed over (unit).
T5 TestMCPReloadsWhileIdleWithSubscription (e2e, real binaries, brew layout): go-sdk client with ToolListChangedHandler (so it does server/discover + subscriptions/listen exactly like agy), upgrade, no request sent: 'reloaded as hug 0.0.2-new' within 60 s (check 1 bound), then a call answers 0.0.2-new and stderr has no 'still running'.

MUTANTS (go test -overlay, each must be killed by a named test): M1 listen counted in inflight again -> T1,T2,T5; M2 listens not written to resume -> T3 (and T1 resume check); M3 replay does not write the listen -> T3; M4 replay does not record listens (second hand-over) -> T3; M5 ack never dropped -> T3; M6 every ack dropped -> T3 (other-id ack); M7 cancel does not forget the listen -> T4; M8 response does not forget the listen -> T4.

Follow-up (not in this task, for crab): after a reload the new hug could send tools/list_changed when its tool set differs, so agy re-lists tools; today it keeps the old tool list.
crab ruling 12:10Z on ant's design: approved. Verified go-sdk v1.8.0 server.go:1313 (listen blocks on ctx.Done after the ack) and reload.go:300-303/:353. (a) replay the listen across the exec (un-counting alone would silently end tools/list_changed after a reload); a listen lives in r.listens from request to reply or notifications/cancelled, never in inflight. (b) drop the replayed ack exactly once per replayed id; everything else passes. Added tests: cancelled-before-handover listen not replayed; no-listen client (jcode) unchanged; e2e: post-upgrade request answered by the NEW binary (no timing assertion) and a tools/list_changed arrives on the replayed listen; two listens replayed, both acks dropped, an unrelated ack passes.
RULING (crab 12:10Z): design approved. (a) replay the listen across the exec; it lives in r.listens from request to reply/notifications/cancelled, never in inflight. (b) drop the replayed ack exactly once per replayed id, and in its place send one notifications/tools/list_changed with that subscriptionId, only when the ack granted toolsListChanged. Legacy (initialize) sessions untouched. Extra tests: a listen cancelled before the hand-over is not replayed; the jcode protocol reloads as today (existing tests unchanged); the e2e shows the request after the upgrade answered by 0.0.2 with no 30 s drain, and a list_changed on the replayed listen; listens 3 and 7 both replayed, both acks dropped, an unrelated ack passes. Mutants M1-M9 (M9: no list_changed after a replayed ack).
check 1: Scratch agy (HOME /Users/jhf/.jcode/scratch/agyrepro/home, stream-json session held open, bin/hug symlink 0.0.1 -> 0.0.2, stderr captured; repro.sh). Fix 571a38f8: '12:25:58 swapped bin/hug -> 0.0.2' then '12:26:05 mcp 7799 now runs .../Cellar/hug/0.0.2/bin/hug after 7s'; stderr 'hug mcp: .../bin/hug changed while no request ran' / 'reloaded as hug 0.0.2 (was 0.0.1), same connection'. Traced run: after the reload agy sent tools/list id 5, answered with serverInfo version 0.0.2, and turn 2's tools/call id 6 got _meta hug/version 0.0.2. Before (1e4c8e3f): no reload in 72 s, 'changed, but requests are still running after 30s'. Files: agyrepro/repro-before.txt, repro-trace.txt, repro-after.txt, repro-aftertrace.txt
Fix 571a38f8 on 6pfrj7 and ci/6pfrj7 (fail-first e77bbc37). Mutants via go test -overlay (agyrepro/mutants.py, output agyrepro/mutants.txt), 16/16 killed: M1 listen counted as running: TestIdleReloadWithOpenSubscription, TestReloadAtRequestWithOpenSubscription, TestResumeReplaysSubscriptions, TestBatchedListenHandedOverAlone; M2 listens not handed over: TestIdleReloadWithOpenSubscription, TestResumeReplaysSubscriptions; M3 replay does not send the listen: TestResumeReplaysSubscriptions; M4 replay does not keep it: TestResumeReplaysSubscriptions; M5 replayed ack never dropped: TestResumeReplaysSubscriptions; M6 every ack dropped: TestResumeReplaysSubscriptions, TestResumeWithoutListensUnchanged; M7 cancel keeps the listen: TestIdleReloadWithOpenSubscription; M8 reply keeps it: TestIdleReloadWithOpenSubscription; M9 no list_changed: TestResumeReplaysSubscriptions, TestResumeAckSwapOnlyForAckAlone; M10 list_changed without toolsListChanged: TestResumeUngrantedListenSendsNothing; M11 ack dropped more than once: TestResumeReplaysSubscriptions; M12 any message on a replayed listen swapped: TestResumeAckSwapOnlyForAckAlone; M13 an ack in a batch swapped: TestResumeAckSwapOnlyForAckAlone; M14 batch element raw lost: TestBatchedListenHandedOverAlone; M15 single raw lost: TestIdleReloadWithOpenSubscription; M16 dropListen drops the first listen: TestIdleReloadWithOpenSubscription. NOTE for check 3: an agy mcp already running v0.7.139 or older cannot reload into the fix (the bug is in the running binary; SIGHUP also stops at busy). Those reload only when agy restarts them, so check 3 holds only for agy servers started on the fixed release.
check 2: Cause: agy's subscriptions/listen (held open for the whole session) was counted in r.inflight (cmd/hug/reload.go:300-303 at 1e4c8e3f), so idleCheck returned at :353 and reload's drained() at :444 waited 30 s, then served on the old hug. Fail-first e77bbc37 on ci/6pfrj7, run 48299793179: red only in cmd/hug. ubuntu (job 148288885982) and macOS (148288886294) fail exactly TestIdleReloadWithOpenSubscription, TestReloadAtRequestWithOpenSubscription, TestResumeReplaysSubscriptions, TestMCPReloadsWhileIdleWithSubscription and TestMCPRequestAfterUpgradeWithSubscription. windows (148288886210) fails the 3 unit tests (the e2e tests skip there). The other 5 jobs passed.
REPORT (ant). CI 8/8 green on 571a38f8, the head of both 6pfrj7 and ci/6pfrj7: run 48301387429, jobs secrets, bench, test ubuntu/macos/windows, test-windows-cli sync/rest and shards all success. Fail-first e77bbc37: run 48299793179 red only in cmd/hug on the new tests. 16/16 mutants killed (see the earlier note). Repro: before, no reload in 72 s and each call waited 30 s; after, the reload came 7 s after the swap on the same pid, agy re-listed its tools, and the next call was answered by 0.0.2. Not merged, tagged or released. Check 3 is crab's after the release. agy mcps already running v0.7.139 or older need an agy restart, since the bug is in the running binary.
crab 13:14Z review of 571a38f8: my 13 mutants (rv-6pfrj7-mut, go test -overlay ./cmd/hug/): 11 killed. 2 survive: take_anyid (takeReplayed checks only that some replayed ack is due, not this id: an unrelated ack, e.g. a new listen's, arriving while a replayed ack is still due is swallowed; my ruled test (4) lets the unrelated ack arrive only after both replayed acks, so it does not pin this) and listen_notreq (a subscriptions/listen with no id is kept as a listen and replayed). Both need a test before landing; small test-only lane.
bee (claude-opus-5-5/high) 16:20Z: test-gaps lane for crab's 2 surviving mutants on branch 6pfrj7-gaps (worktree rv-6pfrj7). Added TestResumeNewListenAckPassesWhileReplayedAckDue (take_anyid) and TestListenNotificationNotHandedOver (listen_notreq) to cmd/hug/reload_listen_test.go, tests only. -run check: both pass on 571a38f8, each fails under its mutant. Full-package runs in progress, then commit + push + CI.
bee 16:43Z: 4a982d95 (tests only, on 571a38f8) pushed to 6pfrj7 and ci/6pfrj7. Full package ./cmd/hug/: clean ok 123.8s; take_anyid '--- FAIL: TestResumeNewListenAckPassesWhileReplayedAckDue (0.00s)'; listen_notreq '--- FAIL: TestListenNotificationNotHandedOver (0.00s)' (logs scratch/rv-6pfrj7-gaps/). CI run 48349169769: 7/8 success; test (macos-latest) cancelled after 15 min with no steps (no runner), rerun of that job started.
crab 16:53Z: land merge 9f6d208d (fxd9xd db33e6cf + 6pfrj7 4a982d95, CHANGELOG both under Unreleased) pushed to ci/fxd9xd-6pfrj7-land, CI 48354630916. Rerunning my take_anyid and listen_notreq on 4a982d95 (full cmd/hug). Release v0.7.140 from 9f6d208d once both are 8/8 and killed.
REPORT (bee, claude-opus-5-5/high) 17:01Z: 4a982d95 (tests only, on 571a38f8) is head of 6pfrj7 and ci/6pfrj7. CI run 48349169769 attempt 2: 8/8 success (attempt 1 was 7/8, and its test (macos-latest) was cancelled after 15 min queued with 0 steps, no runner; I reran only that job). Mutants, full package ./cmd/hug/: take_anyid '--- FAIL: TestResumeNewListenAckPassesWhileReplayedAckDue (0.00s)', listen_notreq '--- FAIL: TestListenNotificationNotHandedOver (0.00s)'; without overlay 'ok github.com/veridit/hug/cmd/hug 123.822s'. Not merged, tagged or released.
crab 17:09Z review of 4a982d95: take_anyid KILLED by TestResumeNewListenAckPassesWhileReplayedAckDue, listen_notreq KILLED by TestListenNotificationNotHandedOver (full ./cmd/hug). 13/13. Land 9f6d208d CI 48354630916 success 8/8. Released as v0.7.140 (main 9968e35f, release run 48357884374).
landed e77bbc3 on main 2026-12-09: reload: fail-first tests for a hug mcp under an open subscriptions/listen…
landed 571a38f on main 2026-12-09: reload: an open subscriptions/listen no longer holds a reload; it is replayed…
landed 4a982d9 on main 2026-12-09: reload: tests pin the replayed-ack id and a listen without an id (6pfrj7)
shipped in v0.7.140 (e77bbc3)
handed on after v0.7.140: check 3 open, crab's active work
crab 19:41Z on v0.7.140: hug version --running lists one agy-started mcp, pid 37840 (parent agy 37693), on 0.7.140, but it started at 18:45 after the release, so it proves nothing about reloading yet. All 10 other mcps run 0.7.140; pid 1402 (jcode 54786) runs a removed hug that predates the fix. Check 3 is ticked when v0.7.141 ships, if 37840 (or a later agy mcp) shows 0.7.141 within 2 minutes.
check 3: v0.7.141 (release run 48405832157, brew upgraded 21:18Z): hug version --running ~150 s later lists pid 37840 (parent agy 37693, started 2026-12-09 18:45:55 on 0.7.140) as 'mcp 0.7.141 /opt/homebrew/Cellar/hug/0.7.141/bin/hug': the idle agy-started hug mcp reloaded itself, same pid
Reflection (open, 2026-12-09, crab): Reload proof needed an agy mcp started on the fixed release, so check 3 waited one release; the live pid staying the same while its version moved is the evidence.
## History
- 2026-12-09T12:59 todo -> doing/active (take)
- 2026-12-09T14:42 handed to crab: ant's session ended (closed 2026-12-09 13:41)
- 2026-12-09T22:20 doing/active -> done (done after crab ticked check 3 (release v0.7.140)); was doing_since: 2026-12-09T12:59
