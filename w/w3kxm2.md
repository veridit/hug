---
id: w3kxm2
title: "Windows: cache reads fail 'cannot find the file' while setup rewrites it"
state: "done"
type: bug
priority: "high"
assignee: ["opus-w3kxm2"]
labels: []
rank: "zzzzzzzzzzzd"
created: 2026-12-09
updated: 2026-12-09
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-09T22:20"
done_release: "v0.7.141"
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
- [x] The cause is named with the code line and why Windows differs (note)
- [x] A Windows-only reproduction fails first on a ci/ branch (run id), then passes with the fix
- [x] CI 8/8 on the fix; mutants of the fix killed

## Notes


Cause (probe run 48385066233/48386178553 on ci/w3kxm2-probe, 3 windows-latest runners, 48 rounds of 3 s): the replace itself leaves a gap. sharefile.Rename (internal/sharefile/sharefile_windows.go:41, os.Root.Rename -> Go internal/syscall/windows.Renameat, FileRenameInformationEx REPLACE_IF_EXISTS|POSIX_SEMANTICS) takes the target name away before it links the temp file; a reader that opens the name in that window (sharefile_windows.go:19 CreateFile OPEN_EXISTING, via readCache backlogcheck.go:326) gets errno 2 'The system cannot find the file specified'. Evidence: 9 not-found reads in the probe, every one while a rename was in flight (fails-with-no-rename-in-flight=0 in all 48 rounds), dir listing at the failure shows only the temps, e.g. 'inflight-fail dir=[.setup-files-x.json.1251938261.tmp .setup-files-x.json.2330453840.tmp]'; gaps up to 7.09 ms; also with 1 writer, with serialized writers, and with a raw SetFileInformationByHandle(FileRenameInfoEx) POSIX rename (no Go fallback). Not a delete-first, retry, or missing FILE_SHARE_DELETE in hug. CI's 38-89% failure counts (runs 47711835828, 48108726833, 48221228924, 48367650580) are the same gap stretched by a loaded runner: failing opens are cheap and loop fast. Unix rename never unlinks the name. Fix plan: a reader never opens a name while a sharefile replace in that folder is renaming: a per-folder named mutex (Local\hug-sharefile-<hash>) held around the rename and around the open, cross-process, no retry.
Correction to the cause note: the probe run is 48385982995 only (48385066233 was the first probe, which stopped at its raw variant on a struct offset bug), 72 rounds (3 runners x 3 passes x 8 variants), 9 not-found reads in 5 rounds: 1w-again, 2w, 2w-again (x2 runners), 2w-serial-again. The raw SetFileInformationByHandle POSIX rename variant had 0 fails in its 9 rounds, so the probe does not show the gap for it; it is not evidence either way. All 72 rounds: fails-with-no-rename-in-flight=0.
check 1: sharefile_windows.go:41 replace (os.Root.Rename, POSIX FileRenameInformationEx) leaves the name absent while it runs; reader open sharefile_windows.go:19 sees errno 2. Probe 48385982995: 9 of 9 not-found reads with a rename in flight, dir listings show only temps. Unix rename never unlinks the target name.
Fail-first 499ec132 (deterministic Windows test internal/sharefile/gap_windows_test.go TestReadDuringReplaceGap: the replace seam removes the name, lets a reader open, links once the reader answered or waits) pushed to w3kxm2 + ci/w3kxm2, run 48387140531. Fix ab7ee4a4 (per-folder named mutex around open and replace, sharefile_windows.go lockFolder/folderMutex, CHANGELOG Unreleased) pushed. Mutants: 7 + control on ci/w3kxm2-mutants (74fe54e3).
Mutants of the fix, go test -overlay over the whole ./internal/sharefile/ package on windows-latest, CI 48388233468 (mutants of 48719c6f): 7 of 7 killed, control (no overlay) ok. m1 open unlocked (3 subtests fail), m2 replace unlocked (2), m3 unlock before replace (2), m4 open keys the file not the folder (3), m5 wait gives up at once (3), m6 other-folder rename unlocked (1), m7 folder key not lower-cased (1). Kill line e.g. m7: 'gap_windows_test.go:88: a read while the replace had the name away got "", open C:\USERS\RUNNER~1\...\setup-files-x.json: The system cannot find the file specified.; want "new"'. First mutant run 48387518921 (on ab7ee4a4) left m6 and m7 alive; 48719c6f added the move seam and two subtests.
Fail-first red: CI 48387140531 on 499ec132 (ci/w3kxm2): 7 of 8 jobs green, test (windows-latest) red with '--- FAIL: TestReadDuringReplaceGap (0.00s)' / 'gap_windows_test.go:58: a read while the replace had the name away got "", open C:\Users\RUNNER~1\AppData\Local\Temp\TestReadDuringReplaceGap828958850\001\setup-files-x.json: The system cannot find the file specified.; want "new"' / 'FAIL	github.com/veridit/hug/internal/sharefile	0.056s'. Runs 48387411756 (ab7ee4a4) and 48388191750 (48719c6f) cancelled by me as superseded, never judged. Final SHA 92716e90 (48719c6f + comment/CHANGELOG wording only, 0 non-comment Go lines), run 48388991134 pending.
CI 48388991134 on 92716e90 attempt 1: 7 of 8 jobs success; test (macos-latest) cancelled with no runner and no steps (runner_name empty, annotation: 'The job was not acquired by Runner of type hosted even after multiple attempts'). Rerun of that job only (allowed: cancelled with no runner).
check 2: Fail-first 499ec132 CI 48387140531: test (windows-latest) red, 'gap_windows_test.go:58: a read while the replace had the name away got "", open ...setup-files-x.json: The system cannot find the file specified.; want "new"'; other 7 jobs green. Passes with the fix: 92716e90 CI 48388991134 8/8.
check 3: CI 48388991134 on 92716e90: 8/8 success (attempt 2: only test (macos-latest) rerun, attempt 1 it was cancelled with no runner and no steps). Mutants: CI 48388233468, go test -overlay over whole ./internal/sharefile/ on windows, 7 of 7 killed, control ok (m1 open unlocked, m2 replace unlocked, m3 unlock before replace, m4 open keys file not folder, m5 wait gives up, m6 other-folder rename unlocked, m7 key not lower-cased).
Handoff: branch w3kxm2 = 92716e90 (on origin/main 9968e35f: 499ec132 fail-first, ab7ee4a4 fix, 48719c6f test shapes + move seam, 92716e90 wording). Not merged, no tag. Left in doing for the lander: hug task done after it reaches main. Temporary evidence branches ci/w3kxm2-probe, ci/w3kxm2-mutants, ci/w3kxm2-mutants2 (never to merge).
Amend (crab 20:04Z): TestAbandonedFolderLock (internal/sharefile/abandon_windows_test.go) at 1e19e58c: parent holds the folder mutex open; child takes the lock and exits unreleased; 2nd child zero-wait probe sees abandoned; parent ReadFile returns the file; 3rd child zero-wait probe must see free. First version dfb52e9d failed its own control (CI 48393778208: 'found it "free", want abandoned': with no other handle the named mutex died with the child); 1e19e58c holds it open. Mutants CI 48394230959 (66cfc93e = 1e19e58c + workflow + mutant file): control 'ok  github.com/veridit/hug/internal/sharefile 0.083s'; m8 (WAIT_ABANDONED taken as failure) KILLED: 'abandon_windows_test.go:95: after the read took the abandoned lock another process found it "held", want free: the read kept it'. CI on dfb52e9d (48393754955) cancelled by me as superseded.
CI 48394221754 on 1e19e58c: red, my defect: TestEveryHUGNameIsKnown on windows and ubuntu, 'known_test.go:53: internal/sharefile/abandon_windows_test.go:22 uses HUG_SHAREFILE_CHILD, which is not on env.Known: add it there (hug refuses unknown HUG_ variables)' (6 lines, FAIL github.com/veridit/hug/internal/env); test (macos-latest) cancelled with no runner ('The job was not acquired by Runner of type hosted even after multiple attempts'). Fixed in the next commit (two Test entries on env.Known); not rerun.
CI 48397417512 on da755117: 6 of 8. Red, both in muninn/run, not rerun: (a) test (windows-latest) TestRebuildBesideRememberAndSearch: 'indexdb_test.go:661: remember 12: "hug mem: waiting 2s for the write turn, held by pid 8776 (run.test.exe -test.run=^TestRebuildBesideRememberAndSearch$) since 20:35:14...' -- the same test failed on windows without this change in CI 48189018842, 48338697820, 48358068565 and is task 5tnm5e (wall-clock budgets, doing, chipmunk). (b) test (ubuntu-latest) TestRebuildKilledLeavesOldIndex: 'indexdb_test.go:765: the killed rebuild left [index-000002.db.new]: want index-000002.db.new with its journal or locks' -- ubuntu runs sharefile_other.go, which this branch does not change (diff vs origin/main: CHANGELOG, env.go, sharefile tests, sharefile.go doc, sharefile_windows.go); the same test failed on ubuntu in CI 48108726833 (ci/1qe1xk); no task found for it. Other 6 jobs green incl. both windows-cli shards and test (macos-latest).
crab 20:42Z: amend accepted at da755117: TestAbandonedFolderLock, m8 killed on CI 48394230959 ('abandon_windows_test.go:95: after the read took the abandoned lock another process found it "held", want free: the read kept it'), control ok. CI 48397417512 6/8: windows TestRebuildBesideRememberAndSearch (5tnm5e) and ubuntu TestRebuildKilledLeavesOldIndex (filed 4qxnpt, given to the same worker); both outside this diff, not rerun. Lands in one land merge after 5tnm5e and 4qxnpt, with j2ks7d, CI 8/8 judged on that merge.
crab 21:21Z: released in v0.7.141 (main 55e404aa, land b9ee5c4d CI 48401980434 8/8, release run 48405832157); brew hug v0.7.141.
Reflection (open, 2026-12-09, crab): A Windows-only gap was found by a probe on CI runners before any fix; the abandoned-lock test came from review.
landed 499ec13 on main 2026-12-09: sharefile: a Windows test opens the replace's gap on purpose and reads in it…
landed ab7ee4a on main 2026-12-09: sharefile: on Windows an open and a replace in one folder take turns, so a read…
landed 48719c6 on main 2026-12-09: sharefile: the gap test also reads with the folder in another case and replaces…
landed 92716e9 on main 2026-12-09: sharefile: lockFolder's comment and the changelog line say only what was…
landed dfb52e9 on main 2026-12-09: sharefile: a Windows test pins the abandoned folder lock: a child exits holding…
landed 1e19e58 on main 2026-12-09: sharefile: the abandoned-lock test holds the folder mutex open across the…
landed da75511 on main 2026-12-09: env: the abandoned folder lock test's HUG_SHAREFILE_CHILD and HUG_SHAREFILE_DIR…
shipped in v0.7.141 (499ec13)
## History
- 2026-12-09T20:17 todo -> doing/active (take)
- 2026-12-09T21:03 doing/active -> doing/review (review: opus-w3kxm2 ticked the last own check)
- 2026-12-09T21:03 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T21:03 review 1 acknowledged by crab
- 2026-12-09T21:04 answered review, by crab, for opus-w3kxm2 (doing/review -> doing/active):
  > review by crab
  Cause and fix look right; one change before landing. Add a Windows test for the abandoned mutex: a child process takes the folder lock and exits without releasing it, then the parent's read in that folder succeeds. That pins the WAIT_ABANDONED branch of lockFolder: if it were treated as failure, the thread would keep the mutex, and every later open would wait forever. Show it killed by that mutant (go test -overlay, whole ./internal/sharefile/, on windows CI) and the control ok. Then CI 8/8 on the final SHA, and I land w3kxm2 first, then j2ks7d.
- 2026-12-09T21:04 answer 1 not delivered to opus-w3kxm2: no jcode session named opus-w3kxm2 on this machine
- 2026-12-09T21:10 opus-w3kxm2 read the answer: hug task note w3kxm2 "Amend (crab 20:04Z): TestAbandonedFolderLock (internal/sharefile/abandon_windows_test.go) at 1e19e58c: parent holds the…"
- 2026-12-09T21:10 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-09T21:10 outcome 1 acknowledged by crab
- 2026-12-09T21:41 doing/active -> doing/review (review)
- 2026-12-09T22:20 doing/review -> done (done); was doing_since: 2026-12-09T20:17; review_by: crab; review_since: 2026-12-09T21:41
