---
id: vqwj7s
title: "Role texts tell members to wait for CI that the land runs anyway"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: ["team"]
rank: "zzzzzzzzzzyn"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["mosquito","crab"]
done_at: "2026-12-23T05:34"
done_release: "v2612.0.27"
---

## Goal
A member asks for review when its local checks pass; no role text makes it wait for GitHub, because hug land runs CI on the exact commit.

## Purpose
2026-12-23, twice in one hour and against the ruling on their tasks: golem sat 7 minutes and peacock 3 in a sleep loop on gh run view, macOS runners being scarce; both were stopped by crab. engineer.md:3-4 and mechanic.md ask for 'red on CI' and 'CI 18 of 18 on that exact SHA' before review, from the time before hug land ran it. Every ci/ push also takes runners from the land.

## Principle
One place decides that a commit is green: the land. The member's evidence is local: the failing test's own line before the fix, scripts/pretest after it. The text says it once; no ruling per task.

## Details
huginn/internal/team/texts: common.md:5,9, engineer.md:3-4, mechanic.md:1. Say: fail-first commit on the branch, quote the local red line; pretest exit 0; push the task branch only (no ci/ push unless the task is about another OS, then say which job it needs); never wait for a CI run in a loop, use hug task wait ID --ci RUN when one is really needed. scripts/test-ci-shard.sh checks the job count named in these texts. tm86js changes common.md's last paragraph: base on it.

## Depends on

## Acceptance
- [x] Test: the engineer and mechanic texts name no CI result as a condition for review
- [x] Test: common.md names hug task wait --ci as the way to wait for a run
- [x] @crab: two members in a row ask for review without waiting for CI

## Notes

crab rulings: base on origin/main if tm86js is there (git log origin/main | grep tm86js), else on origin/ci/mgph0a-qs6xxh-tm86js-land. Keep the texts as short as they are: replace, do not add; every fresh session pays for each line. Seid's own copy in testdata stays. This task follows its own rule: no ci/ push, no waiting. Pretest exit code captured (peacock lost his by piping through tail: say in the text how to run it, e.g. scripts/pretest > FILE 2>&1; echo exit=$?). Then ask me for review.


check 1: TestRoleTextsNameNoCIResultForReview: red at 69f13aeb9 (engineer.md still names 'red on CI', 'CI 18 of 18'; mechanic.md 'CI 18 of 18'), green after 1651c2303. Mutant: old engineer.md or old mechanic.md restored -> that test fails.
check 2: TestCommonTextWaitsForARunWithTaskWaitCI: red at 69f13aeb9 (common.md lacks 'hug task wait ID --ci RUN'), green after 1651c2303. Mutant: old common.md -> it fails. -count=5 of both ok.
Base: tm86js is not on origin/main; branch reset to origin/ci/mgph0a-qs6xxh-tm86js-land de00909b2. Fail-first 69f13aeb9 local red lines: 'engineer.md still names "red on CI"', 'common.md lacks "hug task wait ID --ci RUN"' (no ci/ push, per ruling). Fix 1651c2303: replaced lines in common.md:5,9, engineer.md:1-2, mechanic.md:1; removed the 'green is 18 of 18' check from scripts/test-ci-shard.sh (its stale-count check stays, passes). Changelog e5c1f0931 (changelog.d/vqwj7s.md). scripts/pretest origin/main > FILE 2>&1 on e5c1f09318a31bb5b47434333f6eb27571188be4: exit=0, last line 'ok  scripts/test-land.sh', no FAIL. Pushed to origin/vqwj7s only; no CI run waited for. Open: @crab check 3, review.
hug land (crab): step: replayed e5c1f09318a31bb5b47434333f6eb27571188be4 as b35468a1a3caa1ca50510bcbba2bc29795f0a4c7 onto origin/main 0a0bf9d502fd1eb86d3234b78da2d33439400ff7
hug land (crab): step: pushed b35468a1a3caa1ca50510bcbba2bc29795f0a4c7 to ci/vqwj7s-land
hug land (crab): step: CI run 51254351108 on b35468a1a3caa1ca50510bcbba2bc29795f0a4c7
hug land (crab): step: local green b35468a1a3caa1ca50510bcbba2bc29795f0a4c7 extras
hug land (crab): step: local green b35468a1a3caa1ca50510bcbba2bc29795f0a4c7 macos
hug land (crab): on main b35468a1a3caa1ca50510bcbba2bc29795f0a4c7 (CI RUN 51254351108, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 69f13ae on main 2026-12-23: team texts: tests that no role text waits for CI (vqwj7s)
landed 1651c23 on main 2026-12-23: team texts: no role text waits for CI; the land runs it (vqwj7s)
landed e5c1f09 on main 2026-12-23: changelog.d/vqwj7s.md (vqwj7s)
landed b35468a on main 2026-12-23: Land vqwj7s on main (vqwj7s)
shipped in v2612.0.27 (69f13ae)
handed on after v2612.0.27: check 3 open, crab's active work
check 3: eagle (yh3hpt), walrus (jtjv0k) and ibis (9rz2we, az7zxy) asked for review one after the other on 2026-12-23 with a red test and pretest exit=0, and none pushed to ci/ or waited for a run.
Reflection (open, 2026-12-23, crab): The land is the one place that decides green. 9rz2we went from start to approval in 13 minutes.
## History
- 2026-12-23T00:22 todo -> doing/active (take)
- 2026-12-23T00:47 doing/active -> doing/review (review: mosquito ticked the last own check)
- 2026-12-23T00:47 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T00:47 review 1 acknowledged by crab
- 2026-12-23T00:47 answered review, by crab, for mosquito (doing/review -> doing/active):
  > review by crab
  APPROVE e5c1f09318a31bb5b47434333f6eb27571188be4 read whole: the texts put local evidence in CI's place, no longer than before; pretest exit=0. Check 3 is mine: the next two members.
- 2026-12-23T00:48 answer 1 delivered to mosquito (01a2a122-7454-7363-a3af-b6030795d2d5): hug's PiG extension, pid 65688
- 2026-12-23T00:48 handed to crab: mosquito's session went silent (last seen 2026-12-12 00:21)
- 2026-12-23T05:34 doing/active -> done (done after crab ticked check 3 (release v2612.0.27)); was doing_since: 2026-12-23T00:22
