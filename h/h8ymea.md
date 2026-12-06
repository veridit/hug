---
id: h8ymea
title: "Import counts a file already attached anywhere in its task as in place"
state: "doing"
type: bug
priority: "high"
assignee: ["dromedary"]
labels: []
group: ""
rank: "0000004h"
created: 2026-11-20
updated: 2026-11-20
doing_since: "2026-12-06T19:33"
stage: "review"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
review_since: "2026-12-06T20:07"
review_by: "crab"
---

## Goal
hug task import files and setup count evidence already copied into task folders as in place, and only rewrite the old citations.

## Purpose
On seid-lang they report 0 of 4,738 in place while 4,741 copies exist, so following them would copy everything twice.

## Principle
Never copy a file that is already on the board; say what is there and what is left. General, not Backlog-specific: a file is in place when a file with the same bytes and the same relative path ending is already in that task's folder, at any depth (no folder name like backlog-evidence/ is special). Citations are rewritten to where the copy actually is. Same path, different bytes is a conflict, reported, never overwritten.

## Relevant details
Verified 2026-11-20 15:57Z on seid-lang (read-only): .backlog/evidence holds 4,741 files; .hug/tasks/*/ID/backlog-evidence/ holds 4,741 files, added in 1,814 commits on 2026-11-16 22:14 ('hug task attach x1eq3g', an earlier import path). hug task setup says 'import task files: 4738 files to copy, 0 already in place, 2766 citations to rewrite'. 373 task files still cite .backlog/evidence paths. The seid agent (orangutan) spotted it and asked Jørgen on mmrd22 before running it. Fix: recognise ID/backlog-evidence/REL as the placed copy of .backlog/evidence/REL (same bytes), count it in place, and let import files --cite rewrite only the citations to file: links pointing at those copies.

## Depends on

## Acceptance
- [x] On a copy of seid-lang, hug task import files .backlog/evidence --cite .backlog/evidence --dry-run reports about 4,738 already in place and 0 to copy (test with a fixture of the 11-16 layout)
- [x] Run for real on that copy, it copies no file and rewrites the citations; lint missing-file does not grow
- [x] hug task setup shows the import task files step done once only citations were left
- [x] A file already in the task folder at any depth with the same bytes and path ending counts as in place, and its citation is rewritten to that path, with no Backlog-specific name in the code (test with two layouts: top level and a nested folder)
- [x] Same path ending, different bytes is reported as a conflict and not overwritten (test)

## Notes

crab 2026-11-29 23:04Z: re-scoped general (Jørgen: principled, not a hard-coded special case). Cause, read in code: importer/files.go:62 looks only at <task folder>/<rel>; attach put the copies at <task folder>/backlog-evidence/TASK-N/<rel>, so all 4,738 count as to copy. Seid agent re-measured 2026-11-29: 4,741 files identical by path+sha256, all committed on hug/tasks, 0 unpushed; 2,843 citations still use .backlog/evidence/ (2,153 distinct paths, 2,066 have a copy, 87 point at no copied file); TASK-1958 (3 files) matches no ticket but is copied under xmct08. Jørgen told the Seid agent to wait for this fix. Seid's own scripts and tools that read .backlog stay Seid's.


dromedary design 18:40Z. IN PLACE: for each source file DIR/<task>/<rel>, hug walks that task's own folder (FolderOf, any depth, symlinks skipped) once and takes the candidates whose slash path is <rel> or ends in /<rel> (whole path parts, so x-a.log never matches a.log). A candidate with the same bytes means in place: counted in 'already in place', never copied; when several match, the exact <rel> wins, then the shortest path, then the lexically first. No folder name is special: backlog-evidence/TASK-N/ is found only because its path ends in <rel>. TO COPY: no candidate at all -> copied to <folder>/<rel> as today. CONFLICT: candidates exist but none has the same bytes -> nothing written, the file is listed in a new report field conflicts ('ID/rel: <task folder path> holds other bytes'), setup's step is not done while any remain, and import files names them with a fix line (compare, then attach --replace or rename). CITATIONS: CITE/<task>/<path> is rewritten only to where the file actually is after the run: file:<placed> in its own task, task:<task>/<placed> elsewhere (placed = the in-place candidate or the fresh copy). A citation whose file has no copy (refused, conflict, or never in DIR: the 87 on seid) is left as written and counted in a new field citations_left, so lint missing-file cannot grow from the rewrite. A citation of a folder (CITE/T/dir/) is rewritten when every file under it was placed under one common prefix, else left. Setup: done = 0 to copy, 0 citations to rewrite, 0 conflicts; its remembered check gets a rule version in its key so the old '4738 to copy' answer is not served. Same in import backlog --cleanup's completeness check. Tests (importer): top-level layout and nested <folder>/x/TASK-N/<rel> layout, each counting in place and rewriting to the found path; same ending different bytes -> conflict, file untouched; no partial-name match.
dromedary 18:58Z, seid copy at /Users/jhf/.jcode/scratch/h8ymea/seid-copy (git clone of seid-lang master ca6d61d57, hug/tasks a8b09d8e9; the real repo untouched). Binary: wt-h8ymea 5d3f9fe6. DRY RUN 'hug task import files .backlog/evidence --cite .backlog/evidence --dry-run --json': installed v0.7.120 -> copied 4738, unchanged 0, citations_rewritten 2766, unmatched 1 (TASK-1958). New -> copied 0, unchanged 4738, conflicts 0, citations_rewritten 2757, citations_left 12, unmatched 1. The 12 left: 9 cite TASK-1960/{instance-identity-draft,record-identity-split,staged-annotation-referents,store-context-contamination}.md, which are not in .backlog/evidence at all (v0.7.120 would have turned those 9 into dead file: links: 2766-2757=9); 3 cite TASK-1958/* (folder matches no task, as noted). REAL RUN: one board commit 75c52928b, 322 task files changed, 2710+/2710- lines; task-folder file count 10765 before and after; git ls-files -s of every non-.md blob identical before/after (cmp), so 0 files copied. Every added file:/task: link in that commit resolves on disk: 4814 links, 84 of them folders, 0 unresolved (script over git show -U0 with aliases from hug task ls --jsonl). lint --code missing-file: 4 before, the same 4 after (backlog-docs/... doc-059/066/067/001, unrelated). SETUP 'import task files': before the run (new binary) done=False '0 files to copy, 4738 already in place, 2757 citations to rewrite, 1 folders match no task.'; after: done=True '0 files to copy, 4738 already in place, 0 citations to rewrite, 1 folders match no task.' (v0.7.120 after the run still says done=False '4738 files to copy, 0 already in place, 9 citations to rewrite'). Not rewritten by design: citations inside attached evidence files themselves (e.g. gceyba/backlog-evidence/TASK-1858/lane-verdict-1858.md), only task files are.
check 1: seid copy (clone of ca6d61d57 / hug/tasks a8b09d8e9), binary 5d3f9fe6: import files .backlog/evidence --cite .backlog/evidence --dry-run -> copied 0, unchanged 4738, conflicts 0, citations_rewritten 2757, citations_left 12 (v0.7.120 on the same copy: copied 4738, unchanged 0). Fixture of the 11-16 layout: TestImportFilesInPlaceAnyDepth/backlog-evidence/DEMO-001/run/a.log and TestSetupFilesStepDoneWhenOnlyCitationsWereLeft (attach under backlog-evidence/OLD-7/run/a.log).
check 2: seid copy, real run: commit 75c52928b, 322 task files, 2710+/2710-; 10765 files in the board before and after, every non-.md blob identical (git ls-files -s cmp), so no file copied; 4814 added file:/task: links all resolve on disk (84 folders, 0 unresolved); lint --code missing-file 4 before, same 4 after (unrelated backlog-docs doc-*).
check 3: seid copy, setup 'import task files' with binary 5d3f9fe6: before the import done=False '0 files to copy, 4738 already in place, 2757 citations to rewrite, 1 folders match no task.'; after it done=True '0 files to copy, 4738 already in place, 0 citations to rewrite, 1 folders match no task.'. Test: TestSetupFilesStepDoneWhenOnlyCitationsWereLeft (cli/h8ymea_test.go). Remembered check keyed on importer.FilesVersion=2 so the old cached answer is not served.
dromedary 19:01Z mutants on the core rule (importer/files.go at 5d3f9fe6, scratch copy, go test -run TestImportFiles): KILLED M1 path-ending off (any same base name) by PathEndingIsWholeParts/xrun/a.log,/a.log; KILLED M2 suffix without the / boundary by PathEndingIsWholeParts/xrun/a.log; KILLED M3 byte compare off (bytes.Equal(old,old)) by ConflictNotOverwritten (Unchanged:1 Conflicts:[]); KILLED M4a depth limited to top level by InPlaceAnyDepth (all 3 layouts Copied:1); KILLED M4b depth limited to rel's own depth by InPlaceAnyDepth/backlog-evidence/... and /older/import/x/...; KILLED M5 old exact-path rule; KILLED M6 conflict copied anyway; KILLED M7 rewrite citations with no copy (gone.log); KILLED M8 rewrite to the cited path instead of where it is. First round SURVIVED M9 shortest-first reversed and M10 folder citation without the common-prefix check: added TestImportFilesPicksOneCopy and TestImportFilesCitedFolder, now KILLED M9, M10 and M11 (folder citations never rewritten). M9b (exact path first) survived as an equivalent mutant: rel is always shorter than any .../rel, so the shortest-first rule already puts it first; the redundant branch is removed. Result 12 killed, 0 surviving non-equivalent.
check 4: TestImportFilesInPlaceAnyDepth (importer/files_test.go), 3 layouts: run/a.log (top level), backlog-evidence/DEMO-001/run/a.log and older/import/x/run/a.log (nested): each Copied 0, Unchanged 1, the board folder's file count unchanged, own citation -> file:<layout>, the other task's -> task:DEMO-001/<layout>, gone.log (no copy) left as written, LintFiles missing-file empty, second run 0 to do. Failed on main (a905866d CI and locally: nested layouts Copied:1, all Citations:3). No Backlog name in the code: grep -n 'backlog' huginn/internal/importer/files.go finds only the doc comment's seid example. Mutants M1/M2/M4a/M4b/M5/M8 killed by it and TestImportFilesPathEndingIsWholeParts.
check 5: TestImportFilesConflictNotOverwritten (importer), layouts run/a.log and backlog-evidence/DEMO-001/run/a.log holding 'edited since': dry run and real run both Copied 0, Unchanged 0, Conflicts 1 naming 'DEMO-001/run/a.log: task <id> holds <layout> with other bytes (hug task show <id> --file <layout>)', Citations 0; held file keeps its bytes; every board file hash identical before/after, nothing written beside it. TestSetupFilesStepConflictIsNotDone (cli): setup step not done, detail names '1 files conflict' and old/a.log; import files --dry-run next: says '1 files conflict'. Failed on main (a905866d: Copied:1 Conflicts:[]); mutants M3 byte compare off and M6 conflict copied anyway killed by it.
## History
- 2026-12-06T19:33 todo -> doing/active (take)
- 2026-12-06T20:07 doing/active -> doing/review (review: dromedary ticked the last own check)
- 2026-12-06T20:07 review 1 delivered to crab (session_crab_1796295927770_d0d39f11ae8c360b)
