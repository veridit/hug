---
id: yffd5b
title: "hug upgrade leaves an empty muninn-notes checkout on muninn-notes"
state: "doing"
type: bug
priority: "high"
assignee: ["microbe"]
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-08
updated: 2026-12-08
doing_since: "2026-12-09T00:42"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
hug upgrade renames an empty (unborn) muninn-notes memory checkout to hug/memory, as its preview says, or says plainly why not.

## Purpose
Jørgen 2026-12-08: lodgebook's .hug/memory is still on muninn-notes after upgrade, though the preview said the branch becomes hug/memory.

## Principle
The preview and the apply say the same thing, and the apply does what both said. A rename that cannot happen is an error with a fix: line, never a silent half-move.

## Details
Repro (crab, v0.7.136, scratch /Users/jhf/.jcode/scratch/unborn-repro): git init; git worktree add --orphan -b muninn-notes .muninn-notes (no commit: the branch is unborn, so refs/heads/muninn-notes does not exist). hug upgrade previews 'would: .muninn-notes/ moves to .hug/memory/, branch muninn-notes becomes hug/memory'. hug upgrade --apply prints '.muninn-notes/ moved to .hug/memory/' and exits 0. After it, git worktree list shows '.hug/memory 0000000 [muninn-notes]': moved, not renamed. A second hug upgrade says 'nothing to do', because oldMemory (huginn/board/upgrade.go:128-149) looks for the ref refs/heads/muninn-notes, which an unborn branch does not have. So the half-move is invisible from then on. Live: /Users/jhf/Projects/Hermon/lodgebook, created 2026-11-11 17:51, never committed to; worktree HEAD 'ref: refs/heads/muninn-notes'. 4 other repos (hug, Brovs/DevOps, seid-lang, statbus) are on hug/memory with commits. Fix: Upgrade (huginn/gitbranch/gitbranch.go about :1043) and the detector must handle an unborn branch: point the worktree HEAD at refs/heads/hug/memory (git symbolic-ref in that worktree), and detect a checkout whose HEAD names muninn-notes even without the ref. Also check the sibling: an unborn huginn tasks branch.

## Depends on

## Acceptance
- [ ] On an unborn muninn-notes checkout, hug upgrade --apply leaves .hug/memory on hug/memory; git worktree list shows [hug/memory] (test)
- [ ] A .hug/memory checkout whose HEAD names muninn-notes (unborn) is reported by hug upgrade's preview and by the board's pending-upgrade notice (test)
- [ ] The same for an unborn huginn tasks branch, or a note that it cannot occur, with the reason (test or note)
- [ ] After release: lodgebook's .hug/memory is on hug/memory after hug upgrade --apply, and nothing else changed there (note with git worktree list before and after)

## Notes

crab 2026-12-08 21:15Z, lodgebook: octopus, the lodgebook agent, had already fixed it at 21:43 local (20:43Z), from hug's own 'fix: git -C .../.hug/memory switch hug/memory' line. It also turned on [memory] share = true in hug.toml and pushed hug/memory ee81bee (1 memory) to origin (veridit/lodgebook, private). My symbolic-ref at 21:14Z changed nothing: the checkout was already on hug/memory. So check 4 holds for lodgebook. The defect stays: --apply leaves an unborn muninn-notes checkout unrenamed, and a second upgrade calls it 'nothing to do' (scratch repro).

Jørgen 2026-12-08 21:27Z: octopus was right to turn on lodgebook memory sharing ([memory] share = true, private veridit/lodgebook).


## History
- 2026-12-09T00:42 todo -> doing/active (take)
