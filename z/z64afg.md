---
id: z64afg
title: "Tasks carry a cost estimate and budget; hug projects and warns"
state: "doing"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "00000009h"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-16T16:42"
stage: "active"
model: "gpt-6.1-sol"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Each task has a cost estimate and budget; hug projects the total from progress and stops the agent to discuss when it runs over.

## Purpose
Jørgen 2026-12-10 13:01Z: AI is bad at cost estimates; record them so we learn what things and strategies cost, then give budgets and stop early when a task drifts.

## Principle
Estimate at take (agent's own guess, kept unchanged); actual from fg2ngt; projection is linear: spent / checks ticked x checks total. Over budget or projection over 1.5x estimate: the agent stops and asks, it does not grind on.

## Details
Builds on fg2ngt (actual cost per task). Memory 47rw3m (2026-11-11): budget per problem, e.g. $20. Later: estimate error per member, model and task kind, shown so estimates improve.

## Depends on

## Acceptance
- [x] take --estimate $N records it; show prints estimate, spent, projection and budget
- [x] Test: a task over its budget makes the agent's next hug call answer 'over budget: stop and ask' with a fix: line
- [ ] A week of landed tasks: estimate vs actual listed per member, noted

## Notes


check 1: 56481f37: TestBudgetStopAndRecovery verifies estimate $80, spent $94, projection pending then $94, budget $90 then $100. TestTakeRecordsAgentAndModel verifies MCP round trip.
check 2: 56481f37: TestBudgetStopAndRecovery refuses check with stop and ask plus fix, TestBudgetProjection stops at $188 vs $100 estimate, TestBudgetVerifiedAgent identifies PiG without HUG_USER. Passed on schema 39.
2026-12-16 solo branch ci/z64afg-crab 56481f37 on add0e08b. CI 49852168006 in progress. Full CLI, MCP, task suites passed at 43efe1fc. Cache fingerprint caught the new fields; bumped schema to 39, cache suite and focused CLI/MCP tests passed. Scope: PiG logs only, task commands, not a provider cap. Check 3 needs a week of landed tasks after release.
2026-12-16 17:13Z: verified CI 49852168006 on 56481f37 directly after watcher disconnect. 7 passed. macOS 153614240688 cancelled, no runner acquired. Finish review and CI before release. Validate with real tasks over one week, including whether the stop prompts lead to useful decisions.
2026-12-17: built 56481f37 and ran isolated CLI probe budget-probe-dec17.py. $10 estimate, $12 budget and $13 synthetic PiG usage refused check and left it unticked. A second user revised budget to $15. Original holder then ticked it, original $10 estimate retained, $13 projection. Not the week-long live check.
2026-12-17 16:32Z: CI 49852168006 on 56481f37 success 8/8 (macOS job 154463824207 passed on attempt 2 after a runner was acquired). 56481f37 contains fg2ngt add0e08b, so this one SHA covers both tasks. Needs an independent review before landing.
## History
- 2026-12-16T16:42 todo -> doing/active (take)
