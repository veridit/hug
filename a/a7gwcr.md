---
id: a7gwcr
title: "import files rewrites old Backlog paths inside the copied files too"
state: "doing"
type: feature
priority: ""
assignee: ["jcode-a7gwcr"]
labels: []
rank: "zzzzzzzzzzzw"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-08T08:52"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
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
- [ ] a copied text file citing PREFIX/<task>/<path> gets file:/task: links like task files; a binary file is untouched (test)
- [ ] re-running on a board that already imported rewrites the old paths in files in place, and a second re-run changes nothing (test)
- [ ] on a seid copy, the 48 mentions in 4 files become links; count of citations left reported

## Notes


## History
- 2026-12-08T08:52 todo -> doing/active (take)
