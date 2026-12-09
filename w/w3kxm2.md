---
id: w3kxm2
title: "Windows: cache reads fail 'cannot find the file' while setup rewrites it"
state: "doing"
type: bug
priority: "high"
assignee: ["opus-w3kxm2"]
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-09
updated: 2026-12-09
doing_since: "2026-12-09T20:17"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
On Windows a hug command reading a cache file while another rewrites it always reads one whole version, never 'file not found'.

## Purpose
CI 48367650580 (j2ks7d land, test-windows-cli rest) failed TestCacheWriteRacesReads on code it does not touch; failed runs are never rerun, so this blocks every land until fixed. Same class as 557s7n (Windows CI 44172854884 lost remembered checks).

## Principle
Find the cause in writeAtomic/readCache/sharefile on Windows (a rename that is not an atomic replace, or a reader open without FILE_SHARE_DELETE) and fix it there; the test stays as it is.

## Details
Failure: cachewrite_test.go:78 '59999 of 67536 reads failed (first: open C:\Users\RUNNER~1\AppData\Local\Temp\TestCacheWriteRacesReads...\001\huginn\setup-files-x.json: The system cannot find the file specified.), 0 of 368 writes failed, 0 torn reads'. Test: huginn/internal/cli/cachewrite_test.go:21 (2 writers, 4 readers, 2 s). Last change there: c4da2842 (557s7n).

## Depends on

## Acceptance
- [ ] The cause is named with the code line and why Windows differs (note)
- [ ] A Windows-only reproduction fails first on a ci/ branch (run id), then passes with the fix
- [ ] CI 8/8 on the fix; mutants of the fix killed

## Notes


## History
- 2026-12-09T20:17 todo -> doing/active (take)
