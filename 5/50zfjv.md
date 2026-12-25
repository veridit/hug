---
id: 50zfjv
title: "scripts/release calls a running release a failure when gh run watch drops"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzxdh"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-20T12:30"
---

## Goal
scripts/release judges release.yml by the run's conclusion, not by gh run watch's exit code

## Purpose
v2612.0.10: gh run watch exited non-zero at 16:18 while run 50648901958 was in progress; it succeeded at 16:24, but release said did not succeed and skipped the brew check

## Principle
re-watch while the run is not completed (bounded); fail only on a completed run whose conclusion is not success

## Details
scripts/release line ~79

## Depends on

## Acceptance
- [x] a fake gh whose first watch fails mid-run and whose run then succeeds: release goes on to brew
- [x] a completed failure still stops with the log-failed fix line

## Notes

taken by crab: small, doing it myself

landed 40b4677 on main 2026-12-20: scripts/release: judge release.yml by its conclusion, re-watch a dropped gh run…

check 1: fake gh: watch rc 1 then 0, status in_progress then completed success: release re-watches and brews (test-land.sh 123 PASS, old script fails 4); on main 836c80d4, CI 50650327713 18/18

check 2: status completed failure: refuses with 'did not succeed (completed failure)' and the --log-failed fix line; 836c80d4

shipped in v2612.0.11 (40b4677)

Live: scripts/release for v2612.0.11 watched release.yml to success and verified brew (hug v2612.0.11).


check 1: fake gh: watch rc 1 then 0, status in_progress then completed success: release re-watches and brews (test-land.sh 123 PASS, old script fails 4); on main 836c80d4, CI 50650327713 18/18; live in v2612.0.11 release
check 2: status completed failure: refuses with 'did not succeed (completed failure)' and the --log-failed fix line; 836c80d4
## History
- 2026-12-20T12:30 todo -> doing/active (take with a4zj2d)
- 2026-12-20T12:30 doing/active -> done (done); was doing_since: 2026-12-20T12:30; doing_with: a4zj2d
