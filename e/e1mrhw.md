---
id: e1mrhw
title: "deduce misses commits named 'ID: subject', so shipped tasks go unasked"
state: "done"
type: bug
priority: "high"
assignee: ["phoenix"]
labels: []
rank: "zzzzzzzzzxvh"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["phoenix"]
done_at: "2026-12-20T23:42"
done_release: "v2612.0.15"
---

## Goal
Every task landed on main gets its landed and shipped notes, so a release asks its person checks by itself.

## Purpose
v2612.0.13 shipped vm3vm8, y5hkqc, 9zmq16, xkc80k, 1qy8cq; only w5bgjj (subject ends '(w5bgjj)') got 'shipped in v2612.0.13'. The others' commits start 'vm3vm8: ...' and the land merge says 'Land crab-vm3vm8 on main', so deduce saw no id and crab had to ask jhf by hand.

## Principle
Read the id where agents put it, not where a rule says. No doctrine for commit messages; the tool adapts.

## Details
hug task deduce: 'a commit whose subject ends with ticket ids'. Fix both ends: deduce also takes a leading 'ID: ' (a known task id only), and scripts/land writes 'Land BRANCH on main (ID)' when BRANCH names one task id. Replay: hug task deduce --since v2612.0.12 must then note the five.

## Depends on

## Acceptance
- [x] Test (fail-first): deduce on a commit 'k7m2qx: fix the thing' reaching main notes 'landed' on k7m2qx; a leading word that is no task id is ignored
- [x] test-land.sh: scripts/land crab-k7m2qx commits 'Land crab-k7m2qx on main (k7m2qx)'
- [x] hug task deduce --since v2612.0.12 on the real board notes 'shipped in v2612.0.13' on vm3vm8, y5hkqc, 9zmq16, xkc80k and 1qy8cq

## Notes

crab rulings for the builder: (1) deduce takes a task id from a subject's start too: 'ID: ...' or 'ID, ID2: ...', the ids known tasks on this board; any other leading word is ignored (no guessing on 'fix:' or 'tui:'). Ends-with '(ID)' stays. (2) scripts/land's commit subject becomes 'Land BRANCH on main (ID)' when BRANCH contains exactly one 6-char token that is a task file on the hug/tasks branch (crab-vm3vm8, mech-f8gk0k, sqmry3); otherwise unchanged. Test in scripts/test-land.sh. (3) After landing, run hug task deduce --since v2612.0.12 on the real board and note what it wrote (check 3). (4) Entry as changelog.d/e1mrhw.md; never edit CHANGELOG.md. Run the deduce package tests plus ./internal/repocheck ./internal/env niced. Ask crab for anything outside this.


check 1: huginn/internal/task/deduce_test.go TestSubjectIDsLeading + TestPlanLandedLeadingID, failed first (SubjectIDs("k7m2qx: fix the thing") = [], want [k7m2qx]), pass after; mutant (leading non-id word no longer voids the list) fails 'fix, k7m2qx: a word among ids'. SHA 7b94a94e, CI 50726634463 18/18
check 2: scripts/test-land.sh: 'land crab-k7m2qx: subject names the task' failed first, 130 PASS 0 FAIL after; mutants: '-ge 1' fails 'two tasks in the name: subject unchanged', 'if true ||' fails 'crab-zzzzzz: no task, subject unchanged'. Code: scripts/lib-land.sh branch_task, scripts/land. SHA 7b94a94e, CI 50726634463 18/18
phoenix handover: branch e1mrhw SHA 7b94a94e89c0328460c727a7e06c38b01fe32bc5 (rebased on origin/main c4d82637+), CI run 50726634463 18/18 success on that SHA; also pushed ci/e1mrhw. Checks 1,2 ticked. Files: huginn/internal/task/deduce.go (SubjectIDs reads leading ids; plans drop unknown ids via get), scripts/lib-land.sh branch_task, scripts/land, tests, changelog.d/e1mrhw.md. Local: task+cli tests pass without -race (cli 501s, load 118); go test -race of cli hit the 10m go timeout under load, not a failure of a test; CI's ubuntu race job passed. OPEN: crab lands it (scripts/land e1mrhw); then check 3: hug task deduce --since v2612.0.12 on the real board must note 'shipped in v2612.0.13' on vm3vm8 y5hkqc 9zmq16 xkc80k 1qy8cq. Not run (needs the new binary from main, and writes the real board). Worktree .hug/wt/phoenix-e1mrhw.
crab APPROVE 7b94a94e8 (CI 50726634463 18/18): read deduce.go SubjectIDs (leading ids, any non-id word voids the head; id-shaped words like 'update' are dropped by the plans' lookup), lib-land branch_task (exactly one id-shaped token that is a task file on origin/hug/tasks) and land's subject. Matches rulings 1-2. crab lands; check 3 after release.
crab: on main 1f48d9573fefb0847532a51d70ad7c55d11790fd (CI 50727793291 18/18).
landed 7b94a94 on main 2026-12-20: e1mrhw: deduce reads a leading task id; land names the task in its subject
shipped in v2612.0.15 (7b94a94)
handed on after v2612.0.15: check 3 open, phoenix's active work
check 3: hug v2612.0.15 (brew), hug task deduce --since v2612.0.12 on the real board: 'shipped in v2612.0.13' on vm3vm8 (04a3a29), y5hkqc (47fc1d6), 9zmq16 (272d312), xkc80k (cdb01d6), 1qy8cq (044a415); also sqmry3 and e1mrhw 'shipped in v2612.0.15'.
Reflection (open, 2026-12-20, crab): nothing misled; the gap was found because I had to ask jhf by hand after v2612.0.13.
## History
- 2026-12-20T22:51 todo -> doing/active (take)
- 2026-12-20T23:42 doing/active -> done (done after crab ticked check 3 (release v2612.0.15)); was doing_since: 2026-12-20T22:51
