---
id: 2z2kdh
title: "hug team run ROLE picks a member name itself"
state: "doing"
type: feature
priority: ""
assignee: ["badger"]
labels: []
rank: "zzzzzzzzzzy3"
created: 2026-12-17
updated: 2026-12-17
parent: "g681hf"
doing_since: "2026-12-20T08:52"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["badger"]
---

## Goal
Start members by role only; hug picks a pronounceable animal name not in use and shows counts per role.

## Purpose
Jørgen 2026-12-11 and 12-17: he starts roles, not named agents; hugr-style names were bad, otter was fine.

## Principle
One command, no tmux dependency; names unique on the board; members.json stays optional.

## Details
Split from a4zj2d (otter asked 2026-12-17). hug team run ROLE --task ID; hug team ls shows counts per role. hug team up (tmux) is a later task.

## Depends on

## Acceptance
- [ ] hug team run mechanic --task ID starts a member with a fresh animal name not used on the board
- [ ] hug team ls shows each role with its live count

## Notes

crab 2026-12-20, jhf: copy jcode's name list (MIT, Copyright (c) 2025 Jeremy Huang; crates/jcode-core/src/id.rs SESSION_NAMES, 124 entries at jcode 28ac5e60). Rulings: (1) one list in hug (internal/names, with the MIT notice in a header comment and THIRD_PARTY/NOTICE), shared later by je6dqa. (2) Keep animals only; drop names that are apps, harnesses or models (pig, jcode, hug, claude...) and non-animals (bug, bird, dragon, sauropod, unicorn) so every name is a pronounceable animal. (3) A name is free when no task on the board has it as assignee or note author in the last 30 days and no hug team session uses it; never a digit suffix (crab's wren2/tern2 were the hole this closes). (4) Fail-first tests per the acceptance.

crab: dependency on a4zj2d removed: 2z2kdh was split from it and needs nothing it still lacks (its open checks wait on Seid). mechanic: badger.


crab, jhf 2026-12-20 13:54 (replaces ruling 2 of my 13:52 note): not animals only; pronounceable only. Any single common word that is easy to say and survives speech-to-text (animals, plants, places, objects: otter, maple, harbor). Use a larger permissively licensed list if you find a better one than jcode's 124 (e.g. an MIT or Apache dictionary such as unique-names-generator's animals/colors), keeping its notice; say which list and why in a note. Screen every entry: one word, at most 3 syllables, no digits, no app, harness or model names (pig is out: it is a harness; also jcode, hug, claude, codex, gemini...), no two names that sound alike. Rulings 1, 3, 4 stand.
## History
- 2026-12-20T08:52 todo -> doing/active (take)
