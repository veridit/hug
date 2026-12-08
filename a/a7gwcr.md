---
id: a7gwcr
title: "import files rewrites old Backlog paths inside the copied files too"
state: "done"
type: feature
priority: ""
assignee: ["iwazaru"]
labels: []
rank: "zzzzzzzzzzzt"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-08T10:14"
---

## Goal
hug task import files --cite rewrites old Backlog paths in every copied text file, not only in task files.

## Purpose
Jørgen 2026-12-07 15:47Z on caew87: when importing from Backlog we copy the thing and modify the path to it, and not only for evidence: evidence is one use of Backlog assets.

## Principle
One rule for any imported folder (DIR is any Backlog asset folder); text files get the same rewrite as task files; binary files are copied byte-exact; a path with no copy stays as written and is counted.

## Details
Today (v0.7.121, h8ymea, huginn/internal/importer/files.go:134-170): --cite rewrites PREFIX/<task>/<path> only in task .md files; copied files keep old paths. On the seid copy 4 evidence files cite 9 old paths, 48 mentions. Seid's board already ran the import, so a re-run must also fix files already in place (same bytes rule still applies to the copy, then the rewrite).

## Depends on

## Acceptance
- [x] a copied text file citing PREFIX/<task>/<path> gets file:/task: links like task files; a binary file is untouched (test)
- [x] re-running on a board that already imported rewrites the old paths in files in place, and a second re-run changes nothing (test)
- [x] on a seid copy, the 48 mentions in 4 files become links; count of citations left reported

## Notes


design (iwazaru 08:15Z). WALK: one pass classifies every DIR/<task>/<rel> as today (copy, in place, conflict, refused); nothing is written until placement is final, because a copied file's links depend on where every file ends up. Then: copies are written, then every PLACED file (fresh copy or in place, i.e. a copy of a DIR file; not other files in the task folder) that is text gets the --cite rewrite, then the task .md files as today. Seid copy example: r/rjnhw7/sqrwp4-source-correction-result.json mentions an old path but is not a copy of a DIR file, so it is not touched. TEXT RULE: the rule hug already uses at attach (task.CheckText, task/files.go:133): no image signature (PNG/JPEG/GIF), no NUL byte, valid UTF-8, over the whole file (files are <=256 KiB, so whole-file is cheap and nothing past 8 KB can be binary). Images are copied byte-exact and never rewritten; other binaries are refused as today. FILE: vs TASK: the owner is the task whose folder the copied file sits in (by id, so two folder names aliasing one task are one owner): a citation of a file of that task becomes file:<where it is>, any other task:<folder name>/<where it is>, paths relative to the task folder root, exactly as in task files; a citation with no copy stays as written and counts in citations_left. BOUNDARY (new, both file kinds): a match preceded by a path character (letter, digit, _ - . / ~ $ } : @) is not a citation and stays: on the seid copy 15 mentions are /Users/.../seid-lang/.backlog/evidence/... or \$ROOT/.backlog/evidence/..., which the current regex would turn into /Users/.../seid-lang/file:x; ':' also keeps an existing file:/task: link from being matched again. Seid's task .md files have 0 such prefixed mentions, so their result does not change. RE-RUN: a placed file is in place when the task folder holds, at the same path ending, the source bytes (the seid case today: 4738 identical copies, rewritten in place on this run) OR the source bytes after the rewrite under this run's placement (an earlier run with this rule). Same-bytes candidates are found first; the rest are retried against rewrite(source) until no more match (placement only grows, so this ends); what is left is a conflict as today. A second re-run then finds every file in place, rewrites nothing, writes nothing. REPLY: citations_rewritten and citations_left count task files and copied files together (so setup's 'N citations to rewrite' and --cleanup's completeness check stay honest without new rules), new files_rewritten = copied files whose links change (dry run: would change). FilesVersion 2->3 so setup's remembered dry run is recomputed. Seid copy (clone of 3efc41410, hug/tasks 3e720af65, push URL /dev/null) BEFORE: 43 files under task folders mention .backlog/evidence/<folder>/ 91 times (grep, prefixes and globs included), 42 of them copies of .backlog/evidence files; v0.7.134 dry run: copied 0, unchanged 4738, citations_rewritten 2756, citations_left 12. Not the task's 48-in-4; check 3 will report the binary's counts.
iwazaru 08:40Z: fail-first f6772444 pushed to a7gwcr + ci/a7gwcr, CI 48018385015 failure on test ubuntu/macos/windows: 'files_copied_test.go:97: dry run: {Copied:4 ... Citations:2 ... CitationsLeft:1 FilesRewritten:0}' (want Citations 6, left 2, files 2). Code a88f7096 pushed, CI 48021393936 running; local niced go test ./... exit 0. Mutants (importer tests, scratch worktree off a88f7096): a binary rewritten KILLED (files_copied_test.go:97, Citations:7 FilesRewritten:3); b copied files skipped KILLED (:97 Citations:2 FilesRewritten:0); c1 re-run with bytes.Equal only KILLED (:182, conflicts on the rewritten notes.md); c2 boundary off KILLED (:97 Citations:8, :182 re-run rewrites file:ev/... again); c3 in-place copies not rewritten KILLED (:97, :173); d no-copy path rewritten KILLED (:97 Citations:8 CitationsLeft:0); d2 left but not counted KILLED (:97 CitationsLeft:0); e pending copy rewritten twice KILLED (:244 TwoFoldersOneTask); f dry run writes KILLED (:92 '4 files before, 8 after'). 0 survived.
design amend (iwazaru 08:41Z), RE-RUN as built: instead of retrying against rewrite(source), a text copy is in place when the held file and the source are the same text once every citation and every file:/task: link counts as one word (sameModuloLinks, importer/files.go). The in-place file is then rewritten itself: old citations still in it become links, links stay. So a re-run fixes seid's 4738 old copies and a run after that finds nothing to rewrite. An edit other than a link is still a conflict (TestImportFilesEditedCopyIsConflict). Exact bytes are tried first over all candidates, so h8ymea's rule wins where it applies.
check 1: TestImportFilesRewritesCopiedFiles (importer/files_copied_test.go:78), layouts top-level, backlog-evidence/<T>/ and ev/<T>/: notes.md in DEMO-001 gets file:<at> for its own run/a.log and task:DEMO-002/<at> for DEMO-002's b.log; b.log in DEMO-002 gets file: for itself and task:DEMO-001/ for a.log (owner = task whose folder holds the copy); gone.log (no copy) and /home/x/repo/ev/... and $ROOT/ev/... stay as written; shot.png (PNG with an old path) byte-exact; Citations 6, CitationsLeft 2, FilesRewritten 2, dry run = run and writes nothing; every link resolves via task.FileRefs; lint missing-file empty. Fail-first CI 48018385015 failed at :97 on 3 OSes; code a88f7096 CI 48021393936 success 8/8. Mutants a (binary rewritten) and b (copies skipped) killed at :97.
check 2: TestImportFilesRerunFixesCopiedFilesOnce (files_copied_test.go:165), held old copies (the seid case) and fresh: first run rewrites in place, then dry run + 2 real runs each Copied 0, Unchanged 4, Citations 0, FilesRewritten 0, every board file hash identical. TestImportFilesEditedCopyIsConflict: an edit other than links stays a conflict, never overwritten. Seid copy: second run citations_rewritten 0, board HEAD f89e41675 unchanged, worktree clean. Mutants c1 (bytes.Equal only), c2 (boundary off), c3 (in-place not rewritten) killed at :182/:173/:97.
check 3: Seid copy /Users/jhf/.jcode/scratch/a7gwcr/seid-copy (clone of seid-lang 3efc41410 ^ before a71qfj deleted .backlog, 4741 files in .backlog/evidence; hug/tasks b19125d22; push URL /dev/null, both syncs failed 'the remote is unreachable'). Numbers differ from the task's 48-in-4: by grep, BEFORE 91 mentions of .backlog/evidence/<folder>/ in 43 non-task files under task folders (42 copies + r/rjnhw7/sqrwp4-source-correction-result.json, no copy, untouched). Binary a88f7096 dry run: copied 0, unchanged 4738, citations_rewritten 2819 (v0.7.134: 2756), citations_left 16 (v0.7.134: 12), files_rewritten 22. Real run: commit f89e41675, 344 files, 2770+/2770-, 22 copied files changed; 63 links added in them, 1 a folder, 0 unresolved (script over git diff -U0 with ids+aliases of 2701 tasks); 2819 = 2756 task-file + 63 copied-file. AFTER 28 mentions in 19 files: 15 inside another path (/Users/.../seid-lang/.backlog/..., $ROOT/.backlog/...: not citations), 8 folder only with no file name, 4 citations left with no copy (TASK-1844/rerun-2026-10-25/swift_addr.swift, TASK-1858/rev2-, TASK-1868/rev-, TASK-1468/r3-), 1 in the non-copy json. lint missing-file 3 before, the same 3 after. Second run: citations_rewritten 0, HEAD unchanged f89e41675.
crab: my 5 mutants on a88f7096 all killed (inpathcolon files_copied_test.go:182, inpathslash :97, imagetext :97, normlinks :182, nocite panic). Real seid-lang untouched by this task (only untracked p.sd from 31 Oct). The 91-in-43 vs task's 48-in-4: the task's count was from a narrower grep; the seid copy run is the evidence. released: v0.7.135. Tested SHA a88f7096, CI 48021393936 8/8, main 2c2fbe0a, release.yml 48026285273 success, brew hug v0.7.135 (hug version --running).
Reflection (open, 2026-12-08, crab): Asking Jørgen from the outcome ('copy and fix the path') instead of the code's terms got a clear rule; the worker found the in-path boundary case the spec missed by running on a real copy.
## History
- 2026-12-08T08:52 todo -> doing/active (take)
- 2026-12-08T09:50 doing/active -> doing/review (review: iwazaru ticked the last own check)
- 2026-12-08T09:50 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T09:50 review 1 acknowledged by crab
- 2026-12-08T10:14 doing/review -> done (done); was doing_since: 2026-12-08T08:52; review_by: crab; review_since: 2026-12-08T09:50
