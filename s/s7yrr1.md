---
id: s7yrr1
title: "Epics are always visible in hug tui, with their children under them"
state: "doing"
type: feature
priority: "high"
assignee: ["s7yrr1-engineer"]
labels: []
group: ""
rank: "zzzzzzzzzzzs"
created: 2026-12-02
updated: 2026-12-02
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
doing_since: "2026-12-06T20:24"
---

## Goal
Every open epic shows in hug tui and is found by search, its children drawn under it, whatever the grouping.

## Purpose
Jørgen 2026-12-02 17:34: search finds no epics. slot.go:150-152: NEXT UP is 'never an epic', so a todo epic (7 now: 9taa9d, d634kr, gem59b, ...) sits in no overview section and / never reaches it.

## Principle
One structure, always shown: an epic is a heading with its children under it, not a grouping you switch on. An epic is still never offered as next work (it finishes through its children). No per-view special cases.

## Details
Today: grouping g cycles flat/group/epic/tag (group.go:31), epic headings only when chosen. Proposal: epic headings always on in overview and list; a child sits under its epic in the section it is in; an epic with no open child in that section still shows as a heading in its own place (NEXT UP for todo). Search matches the epic's title and shows it with its matching children. Groups vs epics (question to Jørgen, check 4): groups are folders, 16 tasks ever, 4 open (later x3, design x1); epics 75 children/42 epics. Option A: retire groups as a user concept (later -> the deferred stage, design -> a tag), keep epics + tags. Option B: keep groups as a grouping beside epics.

## Depends on

## Acceptance
- [ ] A todo epic with todo children shows as a heading in NEXT UP with its children under it, in overview and list, with no grouping chosen (test + golden at 80 and 140)
- [ ] / with an epic's title word finds the epic in overview and list; / with a child's word shows the child under its epic heading (test)
- [ ] hug task next and the NEXT UP pick never choose an epic itself (test kept)
- [x] Jørgen chooses for groups: A retire groups (later to the deferred stage, design to a tag) or B keep them as a grouping beside epics

## Questions
- 2026-12-02T17:39 question 1 by crab to jhf (check 4):
  Groups vs epics. Groups are folders: 16 tasks ever, 4 open (later x3, design x1). Epics: 42, with 75 children. A: retire groups as a user idea (later becomes the deferred stage, design becomes a tag), keep epics and tags. B: keep groups as a grouping beside epics. Which?
  withdrawn 2026-12-02T17:39 (doing/asked -> todo/ready)

## Notes


crab 17:39Z: queued after h8ymea (one worker at a time; load 16). Checks 1-3 do not wait on check 4: build epic headings always on; groups keep working until Jørgen answers.
crab 17:46Z groups vs epics, all boards on this machine (script scratch/gstats.py): seid-lang 2683 tasks: groups 33 (26 open) in 5 (tcc-memcheck 11, typed-ids 9, ctl 6, test-suite 4, tracker 3), epics 90 / 347 children (207 open), 5 in both (typed-ids: 4 of 9 are children of epic q70jjy). hug 396: groups 16 (4 open) in 9, epics 41 / 74 children, 5 both. statbus 787: groups 0, epics 2 / 6. sql_saga 50: groups 0, epics 3 / 21. dbeaver, iTerm2, frogs: empty. Tags: seid 29 tasks / 34 tags, hug 32 / 20, statbus 11 / 6, sql_saga 8 / 3.
check 4: Jørgen 2026-12-02 19:32Z: A. Groups are replaced by tags; a task is the child of at most one epic; rows that share tags are grouped automatically, inside and outside an epic; hug upgrade migrates. Work filed as its own task.
## History
- 2026-12-02T17:39 todo -> doing/active (take with rvb3j5)
- 2026-12-02T17:39 doing/active -> doing/asked (ask)
- 2026-12-02T17:39 doing/asked -> todo/ready (give back; was assignee: crab); was asked_by: crab; asked_check: 4; asked_for: jhf; asked_since: 2026-12-02T17:39; asked_what: Groups vs epics. Groups are folders: 16 tasks ever, 4 open (later x3, design x1). Epics: 42, with 75 children. A: retire groups as a user idea (later becomes the deferred stage, design becomes a tag), keep epics and tags. B: keep groups as a grouping beside epics. Which?; doing_since: 2026-12-02T17:39; doing_with: rvb3j5
- 2026-12-06T20:24 todo/ready -> doing/active (take)
