---
id: agwrct
title: "ci-shard: kill mutant A5 (package under cli/ dropped)"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzwrh"
created: 2026-12-18
updated: 2026-12-18
parent: "ezjqqz"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-19T13:14"
done_release: "v2612.0.0"
---

## Goal
scripts/ci-shard.sh drops exactly huginn/internal/cli from the package list, never a package below it, and a test proves it

## Purpose
finch's mutant A5 (grep -vx to grep -v) survives: a future package under huginn/internal/cli/ would vanish from every shard while test-shards stays green

## Principle
Fail-first test in scripts/test-ci-shard.sh; no change to how shards are cut

## Details
finch 7s66md answer 2, scratch/finch-7s66/mut2.py A5. Kill: the fake go list in test-ci-shard.sh gets a line $CLI/sub and the test expects 'pkg .../cli/sub' in the live list.

## Depends on

## Acceptance
- [x] test-ci-shard.sh fails with A5 applied and passes without it

## Notes


crab: 335f12bc adds huginn/internal/cli/sub to the fake go list; both live checks expect 'pkg .../cli/sub'. Clean: 50 PASS, 0 FAIL. A5 applied (grep -v instead of grep -vx): 2 FAIL (live list, live plan 1 1). Land merge cc2c4547, CI 50519761838.
check 1: main cc2c4547 (CI 50519761838 18/18, attempt 2 after a Go proxy download failure on windows 6/8): A5 applied gives 2 FAIL, clean 50 PASS
Reflection (open, 2026-12-19, crab): One line in a fake go list killed the mutant. The first CI run lost a shard to a Go proxy download; filed myjd5k so CI retries downloads.
landed 335f12b on main 2026-12-19: test-ci-shard: a package below cli stays in the pkg list (agwrct, kills finch…
shipped in v2612.0.0 (335f12b)
## History
- 2026-12-19T12:50 todo -> doing/active (take with a4zj2d)
- 2026-12-19T13:14 doing/active -> done (done); was doing_since: 2026-12-19T12:50; doing_with: a4zj2d
