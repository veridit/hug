---
id: ta6sha
title: "Land regenerates generated files when only they conflict"
state: todo
type: feature
priority: "medium"
assignee: []
labels: ["land","team"]
rank: "zzzzzzzzzzzh"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
---

## Goal
A land whose replay conflicts only in files hug.toml marks generated reruns the project's regenerate command and lands, no human rebase

## Purpose
szmfs9 hit golden-only conflicts twice in one night (vhn8rt, then 2qbtmw); each cost a foreman rebase and a re-approval

## Principle
A general block: hug.toml lists generated paths and one regenerate command. Code conflicts still stop the land. The regenerated diff is shown in the land note and CI gates it as usual.

## Details
hug.toml: [land] generated = ["**/testdata/**"], regenerate = "HUG_UPDATE_GOLDEN=1 go test ./huginn/internal/tui/". The approval stays valid because only listed paths changed; the note lists them.

## Depends on

## Acceptance
- [ ] A land whose replay conflicts only in listed generated files regenerates them, commits, and lands after green CI (test)
- [ ] A conflict in any unlisted file still stops the land with today's message (test)
- [ ] The land note names each regenerated file (test)

## Notes

crab 07:16Z evidence: same night, two more lands failed not on a conflict but on pretest after a clean replay, golden-only: z93kec (TestDroppedRowShowsReason) and 5w34j6 (TestEmptyFocusedSectionHeadingTakesTheSign), both because szmfs9 had changed the progress cell. Scope then: a clean replay whose only failures are golden mismatches also regenerates, and the land note shows the regenerated lines so the approver sees them. Four foreman rebases in one night (szmfs9 twice, z93kec, 5w34j6).

crab rulings: after z31v58 lands (same land code). Take both cases together: a conflict only in listed paths, and a clean replay whose pretest fails only in listed paths. Test the second by result, not by reading test output: run regenerate, and if only listed files changed and pretest then passes, land. If regenerate changes an unlisted file, stop and name it. The regenerated diff's line count and files go in the land note, the full diff in the land's log folder. The regenerate commit is its own commit in that task's place in the batch, so a batch still names which task needed it. hug.toml for this repo: '**/testdata/**' and HUG_UPDATE_GOLDEN=1 go test ./huginn/internal/tui/ ./huginn/internal/tui/tmux/ (two packages have goldens). regenerate runs niced, bounded like pretest.
