---
id: yh6nzc
title: "A bare name crosses repos when the sender's repo has a stopped one"
state: todo
type: feature
priority: ""
assignee: []
labels: ["team"]
rank: "zzzzzzzzzwkh"
created: 2026-12-12
updated: 2026-12-12
---

## Goal
hug msg send NAME files for the sender's repo NAME, live or stopped, never for a same-named agent elsewhere.

## Purpose
2026-12-12 09:19Z: osprey (seid-lang) sent 'hug msg send crab' meaning Seid's reviewer crab, not live; hug delivered to hug's foreman crab in /Users/jhf/Projects/hug. orangutan is renaming Seid's crab.

## Principle
A name means the sender's project first; crossing repos only when the name exists nowhere in the sender's repo, and the receipt says which repo.

## Details
For: mechanic. Today (memory 6qnmxd): none of the name live in my repo -> the single live one elsewhere. Add: a stopped/recorded NAME in my repo -> file for it there (like 85a5ht check 5 for answers).

## Depends on

## Acceptance
- [ ] A test: NAME stopped in repo A and live in repo B; a send from A is filed for A's NAME, not delivered to B

## Notes
