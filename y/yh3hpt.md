---
id: yh3hpt
title: "Low priority tasks are not skipped forever: rank ages with time"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["plan","board"]
rank: "00000000i"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
---

## Goal
hug task next and the rank order lift a task the longer it waits, so low priority paper cuts come up instead of piling up.

## Purpose
jhf 2026-12-21 13:42 local: low priority tasks must not always be skipped; they build up like paper cuts.

## Principle
One general rule in rank, not a special queue: effective rank = priority plus age since created or last touched. Visible: hug task next says when age lifted a task. Tunable in hug.toml, a default that brings a low task up within about a week.

## Details
Code: huginn/internal/rank. Today rank order is priority then position; nothing ages.

## Depends on

## Acceptance
- [ ] Test: a low task untouched for the aging span ranks above a fresh medium one in hug task next and the NEXT UP order
- [ ] hug task next names the reason when age lifted the pick (test)
- [ ] The aging span is set in hug.toml with a sensible default (test)

## Notes
