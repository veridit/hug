---
id: fk62dv
title: "hug task ask: refuse a second open question on the same check"
state: todo
type: feature
priority: "low"
assignee: []
labels: ["plan","board","paper-cut"]
rank: "000000003"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
---

## Goal
hug task ask refuses when the check already has an open question, naming it; an asker can withdraw a question it asked.

## Purpose
2026-12-21 10:07Z crab asked jhf hd74ct check 5 by hand after deduce had already asked it at 10:05: jhf now sees two questions (2 and 3) for one check, and nothing can withdraw one.

## Principle
The command prevents the duplicate; no doctrine for askers.

## Details
hd74ct show: 'question 2 to jhf (check 5)' (deduce afterrelease) and 'question 3 to jhf (check 5)' (crab). hug task ask --help names no withdraw.

## Depends on

## Acceptance
- [ ] a test: hug task ask ID --check N while question K on check N is open exits non-zero with 'question K already asks check N' and a fix: line
- [ ] a test: the asker withdraws its open question (hug task ask ID --withdraw K or similar); the person's ASKED no longer lists it

## Notes

crab 18:37Z: hit it: hd74ct could not close with the duplicate question 3 open; crab answered it as the asker to close. Withdraw would have been the right verb.
