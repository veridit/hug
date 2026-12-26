---
id: 8nxz9j
title: "hug mem store --check compares with an old backup and advises restoring it"
state: "doing"
type: feature
priority: "high"
assignee: ["panda"]
labels: ["memory"]
rank: "zzzzzzzzzzzz"
created: 2026-12-26
updated: 2026-12-26
budget: "3.00"
doing_since: "2026-12-26T02:30"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.20"
held_by: ["panda"]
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
- [ ] Test: a folder with bak-upgrade-OLD and bak-NEW: check and adopt use bak-NEW, and exit 0 right after a move
- [ ] Test: a file changed after the backup is not reported with a fix that puts the older one back
- [ ] After release: hug mem store --check exits 0 on Jorgen's live store

## Sessions
- 2026-12-26T02:30 session pig:01a2b0bb-60ec-77c3-b38f-61a24c3800aa by panda from pig:hug-base-engineer-87371345

## Notes


## History
- 2026-12-26T02:30 todo -> doing/active (take)
