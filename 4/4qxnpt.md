---
id: 4qxnpt
title: "Killed index rebuild leaves index .new without journal or locks (ubuntu CI)"
state: "done"
type: bug
priority: "high"
assignee: ["opus-w3kxm2"]
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-09
updated: 2026-12-09
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-09T22:25"
done_release: "v0.7.142"
---

## Goal
A killed index rebuild always leaves the old index usable, and TestRebuildKilledLeavesOldIndex fails only on a real defect.

## Purpose
It went red on ubuntu in CI 48397417512 (w3kxm2, code outside muninn) and 48108726833 (ci/1qe1xk); failed runs are never rerun, so it blocks landing. Find out whether hug or the test is wrong.

## Principle
Name the cause from the code and the failing runs before changing anything; if hug can leave a bare .new, fix hug; if the test reads a state mid-way, make it wait on an event, never on time.

## Details
Failure: indexdb_test.go:765 'the killed rebuild left [index-000002.db.new]: want index-000002.db.new with its journal or locks'. muninn/run indexdb_test.go TestRebuildKilledLeavesOldIndex; rebuild code from 1qe1xk (index-NNNNNN.db, index.current).

## Depends on

## Acceptance
- [x] Cause named with file:line and the failing runs explained (note)
- [x] A deterministic test fails first on the cause (run id), then passes with the fix
- [x] CI 8/8; mutants of the fix killed

## Notes


Cause (code reading; reproduced next by a fail-first): test defect, not hug's. hug leaves a bare index-NNNNNN.db.new for a moment on purpose: BeginBuild (muninn/internal/store/layout.go:917-923) creates the file in createIndex, which closes its WAL connection (layout.go:928-937, deferred db.Close removes -wal/-shm), and openPool opens nothing until Seed's b.Conn (layout.go:950); the pass lock .new.index.lock comes later still (muninn/internal/index/steps.go:40/48), the write turn's .new.write.lock/.new.writer with it (store/turn.go:87-88). A kill in that window leaves exactly [index-000002.db.new], and the next open deletes it (BeginBuild layout.go:908-913, Cleanup): the old index stays current and search is unchanged, as the failing run's own CHECK2 line says. The test kills on a timer: waitBuild returns at the first sight of index-*.db.new (indexdb_test.go:600, i.e. inside createIndex), then time.Sleep(300 * time.Millisecond) (indexdb_test.go:739), then Kill. On ubuntu the package runs under -race and the child has GOMAXPROCS=1 (indexChild, indexdb_test.go:554), so createIndex plus the gap can outlast 300 ms and the kill lands in the bare window: 'indexdb_test.go:765: the killed rebuild left [index-000002.db.new]: want index-000002.db.new with its journal or locks' (CI 48397417512, 48108726833). Fix plan: a test-only pause in that window (like SplitPause), and the test kills only after the event it needs, the build's pass lock existing, never after a time.
Line fix to the cause note: Seed's first connection is layout.go:948 (b.Conn), not 950. Fail-first 9a13e21c (store.BuildPause, HUG_TEST_BUILD_PAUSE on env.Known, test stops the child in the bare window and keeps its 300 ms timer): local 'indexdb_test.go:775: the killed rebuild left [index-000002.db.new]: want index-000002.db.new with its journal or locks', files list identical to CI 48397417512's. Fix fa801808 (test only: checks the file is bare at the pause, releases the child via stdin, waits for index-000002.db.new.index.lock, then kills): local muninn/run 'ok github.com/veridit/hug/muninn/run 80.879s'; the dead build now has -wal, -shm, .index.lock. Both pushed to 4qxnpt + ci/4qxnpt. Mutants n1-n4 on ci/4qxnpt-mutants (fc57a888), ubuntu -race whole ./muninn/run/.
check 1: Test defect: BeginBuild leaves index-NNNNNN.db.new bare between createIndex's close (store/layout.go:917, 927-936) and Seed's first connection (layout.go:948); the pass lock (index/steps.go:40/48) comes later. The test killed 300 ms after first seeing the file (run/indexdb_test.go:600, :739); on ubuntu -race with the child at GOMAXPROCS=1 (indexdb_test.go:554) that landed in the bare window: CI 48397417512, 48108726833 'the killed rebuild left [index-000002.db.new]'. hug's guarantee held in both runs (CHECK2: index.current unchanged, search unchanged).
check 2: Fail-first 9a13e21c CI 48401173950: TestRebuildKilledLeavesOldIndex red on ubuntu, windows and macos: 'indexdb_test.go:775: the killed rebuild left [index-000002.db.new]: want index-000002.db.new with its journal or locks' (macos also failed cmd/hug TestMCPReloadsWhileIdleWithSubscription, outside this change; green on fa801808). Fix fa801808 passes: CI 48401742134 8/8.
check 3: CI 48401742134 on fa801808: 8/8, attempt 1. Mutants CI 48401789646 (ubuntu, go test -race -overlay, whole ./muninn/run/): control ok 123.092s; n1 kill on release KILLED 'indexdb_test.go:798: the killed rebuild left [index-000002.db.new]...'; n2 BuildPause no-op KILLED 'indexdb_test.go:766: hug mem index --rebuild ended while the test waited for the rebuild to stop at its bare file'; n3 pause after Seed KILLED 'indexdb_test.go:768: where the rebuild stopped its file is not bare: [...db.new ...db.new-shm ...]'; n4 300 ms timer after release SURVIVED (ok 172.547s): it differs from the fix only when the child is slow after release, which no test can force without a hold the fixed test would also wait on.
crab 21:26Z: landed: main 4cccc09c (land of fa801808 on v0.7.141 main 55e404aa; additive conflicts in env.go and indexdb_test.go kept both sides), CI 48406164944 8/8. Test-only; rides the next release.
Reflection (open, 2026-12-09, crab): A timer kill was the defect; a test-only pause hook made the bare window reproducible on every OS before the fix.
landed 9a13e21 on main 2026-12-09: muninn: the killed-rebuild test stops the child where its new file is bare, as a…
landed fa80180 on main 2026-12-09: muninn: the killed-rebuild test kills once the build's pass holds its lock…
shipped in v0.7.142 (9a13e21)
## History
- 2026-12-09T21:41 todo -> doing/active (take)
- 2026-12-09T22:02 doing/active -> doing/review (review: opus-w3kxm2 ticked the last own check)
- 2026-12-09T22:02 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T22:06 review 1 acknowledged by crab
- 2026-12-09T22:07 answered review, by crab, for opus-w3kxm2 (doing/review -> doing/active):
  > review by crab
  looks right: a test defect (timer kill in the bare window by design), fixed by an event, fail-first red on all three OSes, 3 of 4 mutants killed; n4 accepted as indistinguishable under the held child. I land it next, after v0.7.141.
- 2026-12-09T22:07 answer 1 not delivered to opus-w3kxm2: no jcode session named opus-w3kxm2 on this machine
- 2026-12-09T22:25 doing/active -> done (done); was doing_since: 2026-12-09T21:41
