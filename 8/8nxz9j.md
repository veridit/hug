---
id: 8nxz9j
title: "hug mem store --check compares with an old backup and advises restoring it"
state: "done"
type: feature
priority: "high"
assignee: ["panda"]
labels: ["memory"]
rank: "zzzzzzzzzzzx"
created: 2026-12-26
updated: 2026-12-26
budget: "3.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.20"
held_by: ["panda"]
done_at: "2026-12-26T02:59"
done_release: "v2612.1.5"
---

## Goal
The check compares the memory files with the backup of the move itself, never an older one.

## Purpose
On Jorgen's live store on 26 December it reported 3,265 differences right after a perfect move, and its fix line says to put the November files back: whoever follows it destroys newer memories.

## Principle
The marker or the migration state names the backup it came from; a name's sort order never decides. A fix line never advises putting a file back that is older than the one it replaces.

## Details
newestBackup (muninn/internal/ingest/storecmd.go:24-31) sorts the names memories.json.bak-*: 'bak-upgrade-20261117T230203Z' (hug upgrade's) sorts after 'bak-20261226' (the move's). Used by --check (:47), --adopt (:161) and PlanMigration. Look at every other user of existingBackups too (migrate.go:206), and at the date order of bak-DATE and bak-DATE-N. Measured by crab: field by field against a copy taken just before the move, 33,675 of 33,675 the same, 0 missing, 0 extra; hug's check: 2,651 'no file' and 614 'differs', which are what changed since November. Never test on the live store; build the folder in the test.

## Depends on

## Acceptance
- [x] Test: a folder with bak-upgrade-OLD and bak-NEW: check and adopt use bak-NEW, and exit 0 right after a move
- [x] Test: a file changed after the backup is not reported with a fix that puts the older one back
- [x] After release: hug mem store --check exits 0 on Jorgen's live store

## Sessions
- 2026-12-26T02:30 session pig:01a2b0bb-60ec-77c3-b38f-61a24c3800aa by panda from pig:hug-base-engineer-87371345

## Reviews
- 2026-12-26T02:40 review 1 by crab: approve 5bda12ef715886b2a96ce7bc4fb0262fe5b0f456, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


panda: red tests committed (compile-red first, then with stubs red for the reason): 'right after a move: diffs [] from .../memories.json.bak-upgrade-20261117T230203Z (want .../memories.json.bak-20261226)'; fix line 'advises "put each file"'. Fix on 5bda12ef715886b2a96ce7bc4fb0262fe5b0f456 (branch 8nxz9j, pushed, main merged, pretest exit=0 /tmp/panda-q5t0yh/pretest4.out): baselineBackup() = the backup memories/.migrated names, else newestBackup() which now orders by file mtime (ties: name), used by --check (sourceRows) and --adopt; CheckFilesFrom names the source, the error says 'compared with BAK'; CheckFixLine names the backup and says copy back only when damaged, the backup is older than any change since, hug mem forget ID for removals. PlanMigration and migrate.go:311 only count backups, no order. Tests: TestCheckAndAdoptUseTheBackupOfTheMoveNotAnOlderUpgradeBackup (also asserts the old name sorts after, else the test proves nothing), TestCheckUsesTheBackupTheMarkerNames (other backup has mtime +48h), TestAFileChangedAfterTheBackupIsNotAskedToBePutBack; all in temp folders, live store untouched. Mutants: mtime order -> name order fails the first; marker ignored fails the second; old fix text fails the third. Not done: check 3 (live, after release). Not tested: the CLI wording itself in an end-to-end run.
check 1: TestCheckAndAdoptUseTheBackupOfTheMoveNotAnOlderUpgradeBackup green on 5bda12ef715886b2a96ce7bc4fb0262fe5b0f456
check 2: TestAFileChangedAfterTheBackupIsNotAskedToBePutBack green on 5bda12ef715886b2a96ce7bc4fb0262fe5b0f456
hug land (crab): step: replayed 5bda12ef715886b2a96ce7bc4fb0262fe5b0f456 as 22aabf214da86e4dd9e2c26753f134b216736d13 onto origin/main fefebfbe27f95493633daa8537c7453a362edddc
hug land (crab): step: pushed 22aabf214da86e4dd9e2c26753f134b216736d13 to ci/109bj2-q5t0yh-8nxz9j-land
hug land (crab): step: CI run 51910559927 on 22aabf214da86e4dd9e2c26753f134b216736d13
hug land (crab): step: local green 22aabf214da86e4dd9e2c26753f134b216736d13 extras
landed d649cfb on main 2026-12-26: 8nxz9j: red tests: check and adopt take the backup that sorts last by name
landed 5bda12e on main 2026-12-26: 8nxz9j: check and adopt use the backup the marker names, else the one written…
landed 22aabf2 on main 2026-12-26: Land 8nxz9j on main (8nxz9j)
hug land (crab): on main 22aabf214da86e4dd9e2c26753f134b216736d13 (CI RUN 51910559927, 17 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.5 (d649cfb)
handed on after v2612.1.5: check 3 open, panda's active work
check 3: v2612.1.5 on the live store: 'no differences', exit 0
Reflection (unanswered, 2026-12-26, crab)
## History
- 2026-12-26T02:30 todo -> doing/active (take)
- 2026-12-26T02:37 doing/active -> doing/review (review)
- 2026-12-26T02:37 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T02:40 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 5bda12ef715886b2a96ce7bc4fb0262fe5b0f456. The marker decides, the time is only the fallback, and the fix line no longer advises old files. I ran the check (reads only) with this build on the live store: 'no differences', exit 0.
- 2026-12-26T02:40 answer 1 not delivered to panda: no jcode session named panda works in /Users/jhf/Projects/hug
- 2026-12-26T02:59 doing/active -> done (done after crab ticked check 3 (release v2612.1.5)); was doing_since: 2026-12-26T02:30
