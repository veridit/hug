---
id: ayjnq5
title: "Plan the move to one name: folder, upgrade, cleaning up"
state: "doing"
type: feature
priority: "high"
assignee: ["heron"]
labels: ["docs"]
rank: "zzzzzzzzzzzq"
created: 2027-01-02
updated: 2027-01-02
budget: "4.00"
doing_since: "2027-01-02T14:17Z"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["heron"]
---

## Goal
A plan a builder can land in steps: hug upgrade works again, the data folder is tidy and is called hug.

## Purpose
Jørgen, 2 January 2027: 'Everything else can be done of going to just one name and one tool, hug.'

## Principle
Plan only, no code. His live folder is read, never written.

## Details
The assignment is crab's newest note on y5vjc9 (covers z4nxvy, he85eg, y5vjc9 in that order). Limit 4 dollars.

## Depends on

## Acceptance
- [x] Note: why hug upgrade fails here and the fix, shown on a copy
- [ ] Note: the list of what may be tidied, with sizes, as Jørgen will read it
- [ ] Note: the move in steps with a red test each, old hugs still running, undo, and the questions for Jørgen

## Sessions
- 2027-01-02T14:17Z session pig:01a2d6a5-d797-74d5-b485-b03f10cd54be by heron from pig:hug-base-architect-730bac55

## Notes


heron z4nxvy CAUSE (read on origin/main 0a63e79df; reproduced on a COPY: ~/.jcode/scratch/heron-ayjnq5/home = config.json, legacy-folders.json, the memories/ folder with its .migrated marker, memories.json.bak-20261226; no database, nothing written in the live folder). REPRODUCED: 'HUG_HOME=copy hug upgrade' prints 'hug mem upgrade failed: hug mem: hug: this store is memory files now; memories.json is not the store; fix: hug upgrade (this command has not moved to the memory files in this version; ...)' then 'fix: hug mem upgrade'; 'hug mem upgrade' alone prints the first with 'fix: hug upgrade'. THE CIRCLE: two fix lines that name each other. huginn/internal/cli/hooks.go:736 wraps ANY failure of the child with a fixed 'Fix: hug mem upgrade' (the command that just failed); muninn/internal/ingest/lock.go:37 ErrMigrated says 'fix: hug upgrade' (right for a legacy command typed alone, wrong when hug upgrade itself called it). THE CAUSE: muninn/run/upgrade.go:56 calls ingest.FoldTwins(path, true), which takes LockNative(path) (lock.go:26, refuseIfFiles) and LoadNative(path) (native.go:91): both refuse memories.json once memories/.migrated exists (fr2205 moved the store to files on 26 Dec; FoldTwins did not move). The two steps before it in the same command (moveConceptGraph, migrateJcodeHooks) ran first, so an --apply would have done those before failing. THE FOLD HAS NOTHING TO DO HERE: a twin (5sc5rw) is a memory whose origin is repo:PROJECT/ID with ID the id of another memory in the same scope. I counted them in the 33,916 memory files of the copy (python over the .md front matter): 0 twins (the fold was applied on 17 Nov, backup memories.json.bak-upgrade-20261117T230203Z exists; the migration on 26 Dec carried 33,675 memories without any). Files mode already has the write side: FileStore.retireWithTwins (filemode.go:287) makes a forget retire its copy. THE FIX (builder): 1) red test on a files store (marker present, no memories.json): hug mem upgrade ends 0 and says 'memory: nothing to do'; the same with ONE planted twin file: ends 5, says 'memory: would fold 1 copies ...'; with --apply the twin is retired through the files writer (not memories.json, which must not be created), exit 0. The fold over files reads memory files (FileStore walk), never memories.json: one function FoldTwinsFiles beside FoldTwins, chosen by FilesMode(path) in FoldTwins itself so no caller changes; mutant: calling LoadNative in the files branch. 2) red test: hug upgrade, whose child fails, prints a fix: line that is neither 'hug upgrade' nor 'hug mem upgrade' (hooks.go:736 takes the child's own fix: line when it names a different command, else 'hug version --running'); mutant: the fixed string back. 3) ErrMigrated's own text stays for commands typed alone but drops 'hug upgrade' as the fix when HUG_UPGRADING is set? NO: simpler, leave lock.go alone; step 2 decides. CHECK 2 (every hug mem command on a files store): on the copy, WITHOUT an index, I ran list, stats, search, recall, show, related, types, config, store, tidy, gc, rescope, sync, forget, remember --help with HOME and HUG_HOME in the scratch: none printed the refusal (their exit codes are not shown by my loop: I piped through head). By reading: every other caller of LoadNative/LockNative (app/holds.go, rescope.go, rescope_batch.go, capture_batch.go, correction.go, tidy_duplicates.go, binding.go, tidy.go, run/syncgate.go) has a FilesMode branch; muninn/internal/index/indexer.go:381 IndexNative calls LoadNative with none (I did not find who calls it on a files store). NOT CHECKED: hug mem index/dream/capture/hook/jcode/install/uninstall/tui (they write outside the copy or need the index), the windows paths, hug upgrade --apply --machine (writes configs); whether another command than upgrade fails on his Mac (I can only see the copy).
check 1: note above: cause at muninn/run/upgrade.go:56 -> ingest/lock.go:26 and native.go:91; circle at hooks.go:736 vs lock.go:37; reproduced on a copy of the small files; fix with 2 red tests
## History
- 2027-01-02T14:17Z todo -> doing/active (take)
