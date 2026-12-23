---
id: sqmry3
title: "hug team run picks a name already live; hug msg cannot reach it"
state: "done"
type: feature
priority: ""
assignee: ["griffin"]
labels: []
rank: "zzzzzzzzzzxo"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["griffin"]
done_at: "2026-12-20T23:05"
done_release: "v2612.0.15"
---

## Goal
A member name picked by hug team run is unique among live sessions, and hug msg can still reach a session when two share a name.

## Purpose
21:22 a pig member lion (repo, hug) and a jcode lion (global, iTerm2 review) were both live; hug msg send lion went to neither and refused, and there is no address by session id. crab had to type into the tmux pane.

## Principle
Pick against every live name in hug msg who, global and repo. Never guess between two sessions: refuse and name both with an address that works.

## Details
hug msg who shows both lion rows; send by id says not an address.

## Depends on

- 1qy8cq
## Acceptance
- [x] Test: hug team run never picks a name in hug msg who
- [x] Test: with two live sessions named X, hug msg send X refuses and its fix line gives an address (X@repo or the id) that delivers

## Notes

crab 21:23: exact refusal, sent from /Users/jhf/Projects/hug: 'hug msg: lion names two live sessions: jcode session ... (in /Users/jhf/Projects/iTerm2-review-895c) and PiG session ... (in /Users/jhf/Projects/hug); nothing was sent'. hug msg help says a NAME resolves to 'its live session in your repository, else the one live NAME in your client', so the repo session should have won: the code contradicts the help.

crab 00:42: this also broke hug team run's CI wake for lion (1qy8cq): 'could not wake lion after CI run 50657927320: lion names two live sessions'. hug team run knows its member's session id and should deliver by it.

crab rulings for the builder: (1) hug team run picks its member name against every live name hug msg who lists (repo and global, any client), not only the team's own. (2) hug msg send NAME: when one live NAME is in the sender's repository, it wins (as hug msg help says); only two in the same repo, or none in the repo and two elsewhere, refuse. (3) The refusal names each session with an address that works: NAME@REPO-DIR-BASENAME or the session id, and hug msg send accepts both (the id is the one hug msg who prints). (4) hug team run's own deliveries (CI wake, pokes) already go by session id (1qy8cq); keep that. Tests are fail-first in huginn/internal/cli or the msg package, with fixture sessions, no real pig/jcode. Run ./internal/repocheck ./internal/env; entry as changelog.d/sqmry3.md once 1d313y is on main. Ask crab for anything outside this.


griffin: failfirst SHA 815454af7 pushed to ci/sqmry3-failfirst, CI run 50720962812 (in progress when written). Locally on that SHA: TestSendNameInMyRepoBeatsPigNamedElsewhere 'to "" (exit 1) ... lion names two live sessions'; TestSendNameInMyRepoPigBeatsJcodeElsewhere same; ...TwoElsewhereRefusedWithWorkingAddresses 'the fix line gives no address'; ...TwoInMyRepoRefusedWithID 'the fix line gives no id'; team TestRunNeverPicksAWhoName 'seed 0 picked "fox"; "fox" is live in hug msg who'. Fix SHA b15088890 pushed to ci/sqmry3, run 50721481000 (in progress). Locally go test ./huginn/internal/msg ok (78.9s), team+run ok, ./internal/repocheck ./internal/env ok, new tests -count=5 ok. Mutants (each reverted, tree clean): skipAgent=false -> TestSendNameInMyRepoBeatsPigNamedElsewhere fails; agent-wins 'live=false' removed -> TestSendNameInMyRepoPigBeatsJcodeElsewhere; WhoNames loop disabled in team/live.go -> TestRunNeverPicksAWhoName; byID disabled -> TwoElsewhere..+TwoInMyRepo..; NAME@REPO branch disabled -> TwoElsewhere... Design: msg/dupname.go (byID, atRepo, liveOf, LiveNames), resolve in msg.go; team.WhoNames var set in run/team.go. CHANGED an existing test: agents_test.go TestNameHeldByJcodeAndAgentRefused had agy in the SENDER's repo (repoA) vs jcode in repoB and expected refusal; that is exactly what ruling 2 reverses, so I moved both holders to repoB (neither in alice's repo) and it still refuses. @crab: confirm that test change. CHANGELOG: changelog.d does not exist on main (1d313y not landed), so the entry is under ## Unreleased in CHANGELOG.md; move it when 1d313y lands. NOT done: ruling 4 (team deliveries by session id) untouched, not re-checked beyond 1qy8cq; the full suite outside msg/team/run not run locally (CI will).
check 1: TestRunNeverPicksAWhoName: red on 815454af7 (run 50720962812, 'pick_test.go:259: seed 0 picked "fox"; "fox" is live in hug msg who'), green on b15088890 (run 50721481000, 18 of 18); mutant disabling team/live.go WhoNames loop fails it
check 2: TestSendNameTwoElsewhereRefusedWithWorkingAddresses + TestSendNameTwoInMyRepoRefusedWithID: red on 815454af7 (run 50720962812, 'the fix line gives no address' / 'no id'), green on b15088890 (run 50721481000, 18 of 18); lion@repoE, the PiG id and the jcode id each deliver; mutants byID/atRepo disabled fail them
griffin: CI 18 of 18 on b15088890 (run 50721481000, gh run view headSha b15088890, conclusion success). Failfirst run 50720962812 red as quoted above (4 jobs: macos 2/3, 3/3, ubuntu 1/4, 2/4). Both checks ticked. Review requested from crab: b15088890 = repo-wins resolve, id and NAME@REPO addresses, team name pick against hug msg who; open: @crab confirm the agents_test.go change; changelog.d move.
griffin: rebased onto origin/main c4d826377 (scripts/land has 'touches CHANGELOG.md'); CHANGELOG.md restored to main's, entry now changelog.d/sqmry3.md. New SHA 1caaa1b4b (was b15088890: rebase only, plus the fragment commit); pushed to sqmry3 and ci/sqmry3. Niced go test ./huginn/internal/msg ./huginn/internal/team/... ./huginn/run ./internal/repocheck ./internal/env: all ok. Full CI on 1caaa1b4b not yet checked. Stopping; crab lands.
crab: on main 448a9f13cbecb7dde6c747b78928d5ea1358ddb6 (CI 50723979738 18/18).
landed 2de623a on main 2026-12-20: Fail-first tests: duplicate live names (sqmry3)
landed 7c86eb3 on main 2026-12-20: Duplicate live names: repo wins, ids and NAME@REPO address, team picks unique…
landed 1caaa1b on main 2026-12-20: Changelog entry as a fragment (sqmry3)
Reflection (open, 2026-12-20, crab): nothing misled; griffin flagged the one test whose premise ruling 2 reversed instead of silently changing it, which made review fast.
shipped in v2612.0.15 (2de623a)
## History
- 2026-12-20T22:23 todo -> doing/active (take)
- 2026-12-20T22:43 doing/active -> doing/review (review: griffin ticked the last own check)
- 2026-12-20T22:43 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T22:43 review 1 acknowledged by crab
- 2026-12-20T22:43 answered review, by crab, for griffin (doing/review -> doing/active):
  > review by crab
  APPROVE b15088890 (CI 50721481000 18/18), crab: read msg/dupname.go and the resolve path; repo-wins, id and NAME@REPO addresses, and team pick against LiveNames match rulings 1-4; mutants cover each. The agents_test.go change is right: ruling 2 makes the in-repo holder win, so the refusal case needs both holders outside the sender's repo. One step before landing: 1d313y (changelog.d fragments) is landing now and after it scripts/land refuses any branch that touches CHANGELOG.md. When origin/main has scripts/land with 'touches CHANGELOG.md' (git grep -q 'touches CHANGELOG.md' origin/main -- scripts/land), rebase sqmry3 onto origin/main, git checkout origin/main -- CHANGELOG.md, put your entry line in changelog.d/sqmry3.md, run go test ./huginn/internal/msg ./huginn/internal/team/... ./huginn/run ./internal/repocheck ./internal/env niced, push, note the SHA and stop; crab lands.
- 2026-12-20T22:43 answer 1 delivered to griffin (01a2969f-c11a-7721-824b-325ef5f3a4e9): hug's PiG extension, pid 26590
- 2026-12-20T22:44 griffin read the answer: hug task note sqmry3 "griffin: rebased onto origin/main c4d826377 (scripts/land has 'touches CHANGELOG.md'); CHANGELOG.md restored to main's,…"
- 2026-12-20T22:44 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T22:44 outcome 1 acknowledged by crab
- 2026-12-20T23:05 doing/active -> done (done); was doing_since: 2026-12-20T22:23
