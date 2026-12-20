---
id: 2k8hqd
title: "A member that ticks its last own check without review stays active, unseen"
state: "done"
type: "bug"
priority: ""
assignee: ["wagtail"]
labels: []
rank: "zzzzzzzzzzzj"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
model: "claude-opus-4-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["wagtail"]
done_at: "2026-12-19T20:51"
done_release: "v2612.0.4"
---

## Goal
When a member has ticked every check that is its own, the coordinator hears it the same way whatever check is left for others

## Purpose
crab 2026-12-20 01:08Z: swift finished cahk58 at 22:5x (checks 1-2 ticked, CI 18/18, check 3 Seid's for crab), stage stayed active, no review request and no message; crab's watcher waited 2.5 h. Earlier the same day heron, tern and kite were announced 'ticked the last own check ... in review by you'

## Principle
Find why this case differs (which check counts as own) and fix the rule, not the member prompt

## Details
cahk58 checks: 1 [x], 2 [x], 3 [ ] 'Seid's coordinator hands a task over with it' (no owner marked). The announcement 'X ticked the last own check of ID' moved the task to review in mmfw71, d3br33, e8x1vv.

## Depends on

## Acceptance
- [x] Fail-first test: a task whose remaining check names another party (or the coordinator) goes to review when the member ticks its last own check, with the same announcement

## Notes

mechanic: wagtail. crab rulings: (1) Fail-first test first, using cahk58's real check text ('Seid's coordinator hands a task over with it', no owner mark). (2) Find in code why mmfw71/d3br33/e8x1vv counted their last check as someone else's but cahk58's did not (file:line in a note before the fix). (3) Fix the rule so a check with no owner mark that names another party is not the member's own, and so a member that ticks its last own check is announced to review whatever is left; if the rule cannot tell, the safe fallback is: ticking any check with others still open and no own ones left announces review. (4) Don't change member prompts. CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19.


wagtail, cause (before the fix): 'own' is decided by one test, huginn/internal/task/autoreview.go:48 onlyPersonsOpen: an open check is not own only if AddressesPerson (personq.go:165) finds a [people] person (hug.toml has only jhf) addressed: 'NAME:', 'NAME's decision|answer|...' (possessive, personq.go:105 whitelist of nouns), 'NAME verb'. cahk58 check 3 'Seid's coordinator hands a task over...' matches none (Seid is not in [people]; 'coordinator' is not in the possessive noun list), so it counted as an own open check and ReviewDue returned false. mmfw71/d3br33/e8x1vv had no open check or only a [people] one left. Fail-first test: TestReviewDue cases from cahk58's real text (wagtail worktree, red: 'ReviewDue = "", false; want true'). Plan: a check that opens (after 'check N:'/'the') on a capitalised plain word + 's, or on the coordinator's name, is another party's; code-like names (TestRetry's, CI's) stay own.
check 1: f33ba376f TestReviewDue cases (cahk58 real text, coordinator-named, code-name stays own); fail-first seen red, green after; CI run 50566426680 18/18 on that SHA; mutants killed: possessive, coordinator, code-name guard
wagtail: done at f33ba376f (branch 2k8hqd, ci/2k8hqd), CI 50566426680 18/18. Rule: autoreview.go onlyOthersOpen/namesOtherParty: a check opening on the coordinator + verb, or on Capitalised-lowercase possessive ('Seid's'), is another party's; TestRetry's/CI's stay own. Ran task+cli packages green. Judgement for architect: the heuristic is narrow (names not in [people] and not possessive/coordinator, e.g. 'Seid hands over ...', still count as own); I did not add the broad fallback (ticking with any open left) as it would review while own checks remain. CHANGELOG under Unreleased. Not checked: other member prompts (untouched per ruling 4).
Reflection (unanswered, 2026-12-19, wagtail)
crab: on main e984f018 (CI 50568570724 18/18); released v2612.0.4.
landed d2e5a9e on main 2026-12-19: A member's last own check starts review when a check naming another party is…
shipped in v2612.0.4 (d2e5a9e)
## History
- 2026-12-19T20:34 todo -> doing/active (take)
- 2026-12-19T20:51 doing/active -> doing/review (review: wagtail ticked the last own check)
- 2026-12-19T20:51 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T20:51 doing/review -> done (done); was doing_since: 2026-12-19T20:34; review_by: crab; review_since: 2026-12-19T20:51
- 2026-12-19T20:57 review 1 acknowledged by crab
