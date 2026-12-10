---
id: a4zj2d
title: "Team features work in any project, not only hug (Seid team)"
state: "doing"
type: feature
priority: "high"
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-10T18:02"
doing_with: "atbme8"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
hug team fork/run, compaction and cost per member work for any project's pig team: per-project roles and names, cost by project.

## Purpose
Jørgen 2026-12-10 15:44Z: the Seid team needs the cost work too. Seid spent $326 by 15:44Z, mean context ~670k on the top three.

## Principle
One mechanism for every project; hug is only the first user. Nothing hug-specific baked in except as defaults.

## Details
Today role texts are go:embed hug roles with a DATA/team override; Seid needs its own roles (e.g. per-project folder). Compaction keys on HUG_USER: Seid members must start with HUG_USER=NAME. Cost per member (fg2ngt) must read any project's pig session folder (scratch pigcost.py uses PIGCOST_DIR). Member names must be unique across projects or keyed by project in team.compact.members.

## Depends on

## Acceptance
- [ ] A Seid member started by hug team fork with a Seid role, shown by name
- [ ] atbme8 compaction fires in a Seid session, logged in compactions.jsonl
- [ ] Cost per member reported for the Seid folder by hug, not a scratch script

## Notes

Design proposal (crab, from orangutan's questions bcwg04; finch to review): roles in the repo, .hug/team/: common.md (every member), ROLE.md (role text; front matter model, thinking), members.json {name: {role, model?, thinking?}}. Precedence repo > DATA/team > built-in. hug team fork/run NAME looks up the role, model and thinking, so launch shrinks to a name. The first message comes from the project's files, not hug's hard-coded 'on the hug team... hug task next' (team.go:155): Seid may not track in hug tasks. Handover: the role text names it; snn616's restart record stays. Skills: named in role text. Plain pig --name gets no role: only hug team fork/run injects it (Jørgen: no special pig invocations). Seid members: heron, antigravity, kimi, marten (engineer), kestrel (integrator), lynx (reviewer), osprey (operator), ravenarch (architect), orangutan (foreman, jcode).

orangutan vew2nj: Seid split roles into seid-lang/.hug/team per the proposed layout: common.md; engineer, seid-engineer, integrator, reviewer, operator, architect, foreman .md with model and thinking front matter; members.json (commits 489a26f608 and after). Real input for a4zj2d's tests.


## History
- 2026-12-10T18:02 todo -> doing/active (take with atbme8)
