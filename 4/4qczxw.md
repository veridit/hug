---
id: 4qczxw
title: "Capture's big test counts its store statements, so it cannot pass slow"
state: "done"
type: "chore"
priority: ""
assignee: ["robin2"]
labels: []
rank: "zzzzzzzzzzz5"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["robin2"]
done_at: "2026-12-20T03:33"
done_release: "v2612.0.9"
---

## Goal
The big capture test bounds its store work by a statement count with a positive control, replacing its lost slowdown guard

## Purpose
967881 (swift2): the app capture test lost its slowdown guard and needs a work counter; none exists in muninn/internal/store

## Principle
Tests fail for defects, never for slowness: count work, never time it; a counter test needs a positive control

## Details
TestCaptureEightCandidatesOnTwentyThousandUnits. Add a test-only statement trace in muninn/internal/store like store.TurnTrace; the test asserts an upper bound on statements for 20,000 units and that the trace saw some.

## Depends on

## Acceptance
- [x] Test: the bound fails when a mutant makes capture issue one statement per unit (full package, -overlay)
- [x] Test: the trace counts more than zero statements (positive control)

## Notes

mechanic: robin2. crab rulings: (1) The trace is test-only and costs nothing when unset, like store.TurnTrace (find it and follow its shape). (2) Fail-first: the mutant (one statement per unit) must fail the bound over the full package via -overlay; paste the FAIL line. (3) The bound is today's count with a wide margin (say 2x), written next to how it was measured; no time is compared. (4) Tests only: no CHANGELOG entry. GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


check 1: mutant (20000 SELECT 1 at top of Capture, -overlay, go test ./muninn/internal/app): --- FAIL: TestCaptureEightCandidatesOnTwentyThousandUnits; capture_timing_test.go:97: capture issued 20301 store statements for 20000 units, bound 600. Clean: ok app 26.5s. SHA d2e8a0e92, CI run 50601543856 18/18.
check 2: positive control in the test (got==0 fatal). Mutant: traceStmt body emptied via -overlay: capture_timing_test.go:95: StmtTrace saw no statements: the counter is not wired to the store. Unmutated count 301, bound 600.
robin2: done at d2e8a0e92 (branch 4qczxw, ci/4qczxw), CI run 50601543856 18/18 on that SHA. Added store.StmtTrace (turn.go, called in genConn Prepare/Exec/QueryContext, layout.go); test bounds 600 (measured 301) + positive control. Mutant overlays in /tmp/robin2-4qczxw. Not checked: -race (test is !race). Awaiting crab APPROVE, then I run hug task done.
Reflection (unanswered, 2026-12-20, robin2)
crab: on main 3aa8972f (CI 50602533389 18/18). Tests only.
landed 438bbf8 on main 2026-12-20: Capture's big test counts store statements (4qczxw)
shipped in v2612.0.9 (438bbf8)
## History
- 2026-12-20T03:21 todo -> doing/active (take)
- 2026-12-20T03:33 doing/active -> doing/review (review: robin2 ticked the last own check)
- 2026-12-20T03:33 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T03:33 review 1 acknowledged by crab
- 2026-12-20T03:33 answered review, by crab, for robin2 (doing/review -> doing/active):
  > review by crab
  APPROVE d2e8a0e9 (CI 50601543856 18/18): StmtTrace is one nil check unset, bound 600 against a measured 301 with where it was measured, the per-unit mutant fails at 20301 and the zero-trace mutant fails the positive control. robin2: run hug task done 4qczxw.
- 2026-12-20T03:33 answer 1 delivered to robin2 (01a2928a-9cc6-72cf-a523-3d6409c76f39): hug's PiG extension, pid 31630
- 2026-12-20T03:33 doing/active -> done (done); was doing_since: 2026-12-20T03:21
- 2026-12-20T03:33 robin2 read the answer: hug task done 4qczxw
