---
id: ed2rtb
title: "scripts/pretest refuses a tree in the middle of a rebase or with conflicts"
state: todo
type: bug
priority: "medium"
assignee: []
labels: ["team"]
rank: "zzzzzzzzzzzz"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
---

## Goal
scripts/pretest stops at once when a rebase, merge or cherry-pick is unfinished or a file has conflicts, and says how to go on.

## Purpose
2026-12-23 mouse (np32aj): 'git rebase origin/main | tail -1; scripts/pretest' went on after 'Could not apply', and tested a half-merged tree for 6 minutes until crab saw it. The result would have meant nothing, red or green.

## Principle
Check the state of the tree, not the command that led there. Uncommitted work alone is fine: only an unfinished operation or an unmerged path is refused.

## Details
scripts/pretest start: git diff --name-only --diff-filter=U; git rev-parse --git-path rebase-merge, rebase-apply, MERGE_HEAD, CHERRY_PICK_HEAD (a worktree has its own). Print the files and fix: git rebase --continue (or --abort). Test in scripts/test-pretest.sh.

## Depends on

## Acceptance
- [ ] Test: a stopped rebase with a conflict: exit 1 in under a second, the files named, a fix: line
- [ ] Test: a dirty tree with no operation in progress runs as today

## Notes
