---
id: 1fgspk
title: "hug team run: two members started together race on the base session"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
---

## Goal
Two hug team run started in the same second both start: one builds the base, the other waits for it or reuses it

## Purpose
crab 2026-12-19 22:06Z: kite and robin started together; robin's run failed 'building the mechanic base failed ... EEXIST ... hug-base-mechanic-6ebd1482.jsonl' and robin sat dead for 3 hours unnoticed

## Principle
Serialize on what is shared (a lock on the base build), not on a sleep; a member that cannot start must say so to the coordinator, not only in its own pane

## Details
Pane: 'hug team: building the mechanic base failed (exit status 1): ... EEXIST: file already exists, open ~/.pig/agent/sessions/--Users-jhf-Library-Application Support-muninn-team-bases--/2026-12-19T22-06-02-486Z_hug-base-mechanic-6ebd1482.jsonl'. Base dir ~/Library/Application Support/muninn/team/bases.

## Depends on

## Acceptance
- [ ] Fail-first test: two concurrent base builds for the same inputs: both runs start, one pig base build happens
- [ ] A run that fails to start sends the coordinator a hug msg with the error and fix

## Notes
