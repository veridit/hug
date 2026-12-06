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
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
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
- [ ] On a copy of seid-lang, hug task import files .backlog/evidence --cite .backlog/evidence --dry-run reports about 4,738 already in place and 0 to copy (test with a fixture of the 11-16 layout)
- [ ] Run for real on that copy, it copies no file and rewrites the citations; lint missing-file does not grow
- [ ] hug task setup shows the import task files step done once only citations were left
- [ ] A file already in the task folder at any depth with the same bytes and path ending counts as in place, and its citation is rewritten to that path, with no Backlog-specific name in the code (test with two layouts: top level and a nested folder)
- [ ] Same path ending, different bytes is reported as a conflict and not overwritten (test)

## Notes

crab 2026-11-29 23:04Z: re-scoped general (Jørgen: principled, not a hard-coded special case). Cause, read in code: importer/files.go:62 looks only at <task folder>/<rel>; attach put the copies at <task folder>/backlog-evidence/TASK-N/<rel>, so all 4,738 count as to copy. Seid agent re-measured 2026-11-29: 4,741 files identical by path+sha256, all committed on hug/tasks, 0 unpushed; 2,843 citations still use .backlog/evidence/ (2,153 distinct paths, 2,066 have a copy, 87 point at no copied file); TASK-1958 (3 files) matches no ticket but is copied under xmct08. Jørgen told the Seid agent to wait for this fix. Seid's own scripts and tools that read .backlog stay Seid's.


dromedary design 18:40Z. IN PLACE: for each source file DIR/<task>/<rel>, hug walks that task's own folder (FolderOf, any depth, symlinks skipped) once and takes the candidates whose slash path is <rel> or ends in /<rel> (whole path parts, so x-a.log never matches a.log). A candidate with the same bytes means in place: counted in 'already in place', never copied; when several match, the exact <rel> wins, then the shortest path, then the lexically first. No folder name is special: backlog-evidence/TASK-N/ is found only because its path ends in <rel>. TO COPY: no candidate at all -> copied to <folder>/<rel> as today. CONFLICT: candidates exist but none has the same bytes -> nothing written, the file is listed in a new report field conflicts ('ID/rel: <task folder path> holds other bytes'), setup's step is not done while any remain, and import files names them with a fix line (compare, then attach --replace or rename). CITATIONS: CITE/<task>/<path> is rewritten only to where the file actually is after the run: file:<placed> in its own task, task:<task>/<placed> elsewhere (placed = the in-place candidate or the fresh copy). A citation whose file has no copy (refused, conflict, or never in DIR: the 87 on seid) is left as written and counted in a new field citations_left, so lint missing-file cannot grow from the rewrite. A citation of a folder (CITE/T/dir/) is rewritten when every file under it was placed under one common prefix, else left. Setup: done = 0 to copy, 0 citations to rewrite, 0 conflicts; its remembered check gets a rule version in its key so the old '4738 to copy' answer is not served. Same in import backlog --cleanup's completeness check. Tests (importer): top-level layout and nested <folder>/x/TASK-N/<rel> layout, each counting in place and rewriting to the found path; same ending different bytes -> conflict, file untouched; no partial-name match.
## History
- 2026-12-06T19:33 todo -> doing/active (take)
