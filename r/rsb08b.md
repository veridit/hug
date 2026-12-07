---
id: rsb08b
title: "CI timing tests fail on slow runners: two flakes on 2026-12-06"
state: "doing"
type: feature
priority: "high"
assignee: ["vole"]
labels: []
group: ""
rank: "zzzzzzzzzzzt"
created: 2026-12-06
updated: 2026-12-06
doing_since: "2026-12-07T04:28"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Wall-clock tests in muninn/run pass on every CI runner, or measure what they mean without a fixed budget a slow runner misses.

## Purpose
Two CI runs failed today on code the change did not touch, costing a rerun each: 47701041461 (ci/s7yrr1, windows) and 47691099517 (main v0.7.121, macos).

## Principle
A test fails for a defect, not for a slow machine; never raise a budget blindly, find what the slow case waited on.

## Details
47701041461 windows: TestRememberDuringFullReindexSucceedsWithin5s, 'a remember took 6.5290946s during a full reindex, want at most 5 s' (remember 22, batches 63..63; 23 others 0.17-2.9s), muninn/run/remember_during_index_test.go:158. 47691099517 macos: TestOpenersDoNotQueueBehindALockedSchemaUpdate failed at 5.06s. s7yrr1 changed nothing under muninn/. HUG_SKIP_TIMING exists (line 44).

## Depends on

## Acceptance
- [ ] the cause of the 6.5s remember at the last batch is named from a trace, with a fix or a test change that keeps the check meaningful
- [ ] the same for TestOpenersDoNotQueueBehindALockedSchemaUpdate at 5.06s on macos
- [ ] 20 CI runs in a row pass both tests on all three OSes

## Notes

crab 03:05Z: third hit. CI 47738453461 (ci/0r39a5, af69b9f3), windows: TestRememberDuringFullReindexSucceedsWithin5s, 'CHECK4 remember 11 took 5.361s (batches 32..34)'. 0r39a5 touches no muninn code. Rerun of the failed job.

crab 03:18Z: fourth timing failure, in release.yml this time (47740769085, v0.7.125, before publish): cmd/hug TestIdleReloadWaitsForStillFile 'reload_idle_unit_test.go:196: exec'ed a file still being written' (50ms tick, 10ms writes for 400ms; a slow runner sees the file still for one tick). 0r39a5 touches no reload code. Add it to this task's scope.


vole 03:40Z cause, TestOpenersDoNotQueueBehindALockedSchemaUpdate (macos, 47691099517 attempt 1): NOT the 5 s bound. The failing assertion is open_nowait_test.go:262 'at 1.5 s an opener held muninn.db.init.lock while it waited on the locked database'; both openers returned at 5.041s with the expected SQLITE_BUSY + fix: line (log lines 16315-16321). The probe is ONE flock.TryAcquire at 1.5 s, but store.migrate (store.go:531-548) legitimately takes the init lock for each try (TryAcquire, migrateOnce: PRAGMA busy_timeout=0, BEGIN IMMEDIATE fails, PRAGMA restore) and lets it go before its 50 ms sleep. Two openers x one try per ~50 ms: a single instant probe lands in a try window with a probability that grows with how slow each try is on the runner. The code did not hold the lock while waiting; the test cannot tell 'holds while trying' from 'holds while waiting'. Fix: test change, probe with a blocking flock.Acquire that must succeed before either opener returns (the old bug held the lock for the whole wait, so it could not).
vole 03:40Z cause, TestIdleReloadWaitsForStillFile (release.yml 47740769085 attempt 1, ubuntu, go test ./... all packages in parallel): reload_idle_unit_test.go:196 fired at 0.45s. idleCheck (reload.go:325-357) execs only when two looks at least one tick (50 ms) apart (pump: d = tick - since(lastIdle), reload.go:255) saw the same fileID (inode, mtime, size; reload.go:68). Every test write changes size (+1 byte) and mtime (+i s), so an exec proves the test goroutine wrote nothing for >= 50 ms: its time.Sleep(10ms) loop was descheduled on a loaded runner. The reloader did what its spec says (the file held still a tick); the test's 'copy in progress' is a wall-clock race. Fix: test change, the file changes between every two looks by construction (a stat hook on the reloader, like exec/probe), and the exec must come at the first look after the copy stops, counted in looks, not ms.
vole 03:52Z preliminary, TestRememberDuringFullReindexSucceedsWithin5s (windows): the two slow remembers differ. 47701041461 a1 remember 22, 6.529s at batches 63..63: printed 'hug mem: waiting 2s for the write turn, held by pid 9680 (run.test.exe ...index)', so it waited >= 2 s on the turn the index child held at the end of embedding (the pipeline switch step, then neighbour writes in back-to-back 250 ms steps with a 5 ms gap, steps.go:124-129, 432-434). 47738453461 a1 remember 11, 5.361s at batches 32..34: no turn notice (TurnNotice fires on the first 250 ms poll after 2 s, turn.go:193), so < ~2.25 s on the turn and the rest elsewhere. Locally (mac, load 7 on 10 cpus) 23 remembers take 0.1-0.9 s. Next: a stack trace from inside the slow remember and the index child at the same moment, run on windows CI.
vole 04:07Z status: tests 2 and 3 fixed by test changes in 4b2d0f33 (causes in the notes above); both checked by mutation: with the reloader's hold-still wait removed, TestIdleReloadWaitsForStillFile fails 'exec'ed after look 1 ... want look 7'; with migrate holding the init lock across its pause, TestOpenersDoNotQueueBehindALockedSchemaUpdate fails. Local: cmd/hug reload tests -race -count=30 ok 43.7s; store opener tests -count=3 PROBE at 1.501s/1.601s, openers 5.0s. Test 1: cause not yet named from a trace; b1f9b688 makes each child sample its stacks (HUG_TEST_STACKS) and a remember over 2 s logs both children's stacks over its span. Pushed rsb08b + ci/rsb08b, CI 47746778613. Next: a stress branch running test 1 many times on windows to catch a slow case with its trace.
vole 04:16Z cause (trace), TestRememberDuringFullReindexSucceedsWithin5s: caught twice on windows in stress run 47746991779 job 146390945740 (b1f9b688 stack sampling, 50 ms). Case A, remember 22, 3.545s at batches 63..63: the remember waits in store.WriteTurn (flock.Acquire) from 13.270s to ~16.5s. The index child is in writeLists until 13.392s; from 13.439s to 16.539s (3.1 s, no change in 62 samples) it is '[syscall] syscall.syscalln < index.(*Indexer).step < writeLists < neighborStep < finish', i.e. in step outside its body, which runs only BEGIN IMMEDIATE / COMMIT (steps.go:107-117). Case B, remember 13, 3.585s at batches 31..33: the index child is '[syscall] ... < index.(*Indexer).step < embedSteps' from 9.800s to 13.160s (3.36 s), and the remember waits on the turn 11.101s..13.160s, after 1.2 s in a syscall in store.Open (9.851s..11.054s). So the write turn was held ~3 s by one COMMIT doing I/O. Candidate: SQLite's WAL auto-checkpoint (1000 pages) runs inside that COMMIT and fsyncs (FlushFileBuffers) the db and wal on a disk the suite loads, under hug's write turn. The 2 earlier CI hits fit: 6.5 s = 2 s+ turn wait printed; 5.4 s no notice (Open + turn). Confirming the SQLite frame with 7b9639fb (keeps checkpoint/sync/lock frames) on the stress rerun.
vole 04:29Z CAUSE NAMED, TestRememberDuringFullReindexSucceedsWithin5s: SQLite's WAL auto-checkpoint, run inside an index step's COMMIT under hug's write turn, fsyncs muninn.db (FlushFileBuffers) and on a loaded Windows runner that takes 2-8.5 s. Stress run 47748425569 (7b9639fb, 20 rounds/OS beside the suite): windows 2 of 20 over 5 s (8.903s, 5.135s), linux 20/20 and macos 20/20 pass. Trace of the 8.903s case (job 146395453715 round 4): index pid 1456 from 6.968s to 17.517s is '[syscall] windows.FlushFileBuffers < libc.XFlushFileBuffers < sqlite winSync < sqlite3OsSync < walCheckpoint < ... < sqlite3Checkpoint < index.(*Indexer).step < embedSteps' (holds the turn: step took it at 6.774s). The remember pid 9676 sits from 9.078s to 17.535s in '[syscall] syscall.CloseHandle < internal/poll.(*FD).destroy < store.Open', i.e. Windows makes closing a handle to muninn.db wait for the other process's flush of it; an earlier remember (pid 3952) sat 6.975s..8.670s in CloseHandle under app.(*App).Close the same way. This explains both CI flavours: 6.5 s with 'waiting 2s for the write turn' (queued on the turn held across the checkpoint) and 5.4 s with no notice (stuck in Open's close). Not hug's step body: the bodies stay under stepBudget 250 ms.
vole 04:36Z second cause in the same stress run, job 146395453695 round 1 (remember 0, 5.135s, batches 0..0): the remember beat the index child to the pass. The index child was still in store.migrate's sleep (0.146s) on the fresh store, so remember 0's indexWritten got ErrNotCurrent with no pass running and ran the whole 2000-memory source pass itself (stack: index.prepare < plan < indexFile < IndexNative < sources < Run < App.Reindex < App.indexWritten), with a checkpoint fsync inside it (3.486-3.757s). Remember 0 took 3.0-3.4 s in 3 more windows rounds. That is the test's start-up race, not a remember during a reindex. Plan (test change, crab 04:11Z direction): (1) start remembering only once the index child holds the pass lock (an event: muninn.db.index.lock is taken); (2) replace the 5 s wall clock with what t0qap9 promises, measured from write-turn events each child records (store.TurnTrace, test-only hook): a remember that waits for the turn gets it at the pass's next step boundary, i.e. the pass takes the turn at most K times while the remember waits. The checkpoint fsync stays inside one step's hold; the Windows CloseHandle stall is outside the turn. K is set from the stress data, not from a clock.
crab ruling 04:38Z on vole's 04:36Z question. The ruling is crab's, not Jørgen's: t0qap9's goal (his) is 'memory writes never wait on index work; each lock hold is seconds'; 'within 5 s' in check 4 was crab's proxy for it. So: (1) Test change accepted: wait for the pass lock before the first remember; replace the 5 s wall clock with turn-event checks (each remember's turn wait spans at most K pass holds, K from the stress data, wall time still logged). Note it on t0qap9 as a narrowing by crab. (2) Code fix IN scope: cause (a) is a real stall inside the turn (WAL auto-checkpoint's flush inside the step COMMIT, 2-8.5 s on the loaded runner), against the goal's 'each hold is seconds'. Move the checkpoint off the turn (wal_autocheckpoint off on the writer, PASSIVE checkpoint after the turn drops), with a test that the turn is not held during a checkpoint, and keep the WAL bounded (checkpoint still runs every pass/step). (3) Cause (b), CloseHandle waiting on another process's flush on Windows, is out of scope: file it as its own task with the trace. Deadlines: fixes 06:30Z -> 07:00Z, report 08:00Z unchanged.
## History
- 2026-12-07T04:28 todo -> doing/active (take)
