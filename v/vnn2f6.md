---
id: vnn2f6
title: "Budget gate follow-ups from finch's z64afg review"
state: "doing"
type: feature
priority: "high"
assignee: ["otter"]
labels: []
rank: "zzzzzzzzzzzj"
created: 2026-12-17
updated: 2026-12-17
parent: "ezjqqz"
doing_since: "2026-12-18T06:22"
stage: "active"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Close finch's round-6 SHOULDs and survivors on the budget gate, each with a fail-first test.

## Purpose
z64afg landed with these open (finch APPROVE 57a20757); none changes who may spend, S1 misleads a stopped agent.

## Principle
One small commit per item; no new rules; tests pin what each line does.

## Details
From finch's verdict 6 on z64afg (files /Users/jhf/.jcode/scratch/finch-z64afg/r6/): S1 bare 'hug task people' (a read) refused to a stopped name; refuse only people add. S2 askFix names the stopped actor itself; skip the actor. S3 lib-land default job count pinned by no test (test-land exports 8): one promote case with LAND_CI_JOBS unset and ci.yml's count. S4 team texts (common.md:9, architect.md:7, engineer.md:4) and ci.yml:74-82 still say 8 jobs / two shards. S5 CHANGELOG z64afg line: a person on the board who held the task may revise too. Survivors N1 (verified agent on people list must stay stopped: finch's TestFinch6VerifiedAgentOnBoardStopped), N3 (board person exempt also in todo). Round-4 S4: held_by for a task budgeted while todo.

## Depends on

## Acceptance
- [ ] Each item has a fail-first test or a doc change, landed with CI green
- [ ] finch's r6 tests pass on main

## Notes


## History
- 2026-12-18T06:22 todo -> doing/active (take)
