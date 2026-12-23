---
id: amq7p7
title: "A land's script test puts a fake git in the folder every test run uses"
state: todo
type: bug
priority: "high"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzy"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
scripts/test-pretest.sh never writes outside its own temporary folder.

## Purpose
2026-12-23 11:03:17Z: the end of njk9m4's land ran it; case 15a linked the shared hug-real-git-UID/git to its fake and removed the fake. 44 cli tests of tapir's running pretest went red (gckywj), a 15 minute run lost.

## Principle
The test's whole TMPDIR is its own folder, set once at the top, not case by case. A check in the test proves the caller's folder is untouched.

## Details
scripts/test-pretest.sh: rg_git without TMPDIR in 15a to 15e; 15g sets it and then unsets it. scripts/ci-local-shards runs it at the end of every land.

## Depends on

## Acceptance
- [ ] Test: after the script ran, the caller's TMPDIR holds no hug-real-git folder made by it (red before the fix)

## Notes
