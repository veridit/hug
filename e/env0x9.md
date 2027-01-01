---
id: env0x9
title: "A task that waits for the next release is not called forgotten"
state: "done"
type: bug
priority: ""
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzzr"
created: 2027-01-01
updated: 2027-01-01
budget: "2.50"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.00"
held_by: ["sheep"]
done_at: "2027-01-01T21:36"
done_release: "v2701.0.2"
---

## Goal
hug team run lets a landed task that waits on the next release rest, and pokes nobody about it.

## Purpose
1 January, messages 9hxb13 and xhg22f: sheep was poked, then the foreman told, about d45avf and 7df33r: 'its wait is over: the wait names nothing hug can see pending'. Both had just landed and waited for the release, as they should.

## Principle
An alarm means somebody must act. The release itself ends this wait (afterrelease.go).

## Details
huginn/internal/team/liveness.go waits(): no wait line and no date counts as over. task.LandWaitOn ('the next release', huginn/internal/task/afterrelease.go:268) is a wait hug itself writes and ends; treat it as live. Look for the same in the pig extension's pokes (huginn/piginbox).

## Depends on

## Acceptance
- [x] Test: an idle member whose landed task waits on the next release is not poked, and the foreman hears nothing
- [x] Test: a wait with free text that names nothing is still told, as today

## Sessions
- 2027-01-01T19:49 session pig:01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620 by sheep from pig:hug-base-engineer-99440819

## Reviews
- 2027-01-01T19:51 review 1 by crab: approve 89dadd6508637adf9c55df174856656ddfcf69a6, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: TestRunNeverPokesATaskThatWaitsOnTheNextRelease (team/afterrelease_env0x9_test.go) at 89dadd6508637adf9c55df174856656ddfcf69a6: a waiting row with waiting.on 'the next release' and a silent log for 100 min: no poke, no notice; red before (first version at the red commit: 'poked [hug: abc123 is still doing and its wait is over ... names nothing hug can see pending']); go test ./huginn/internal/team whole ok 47 s
check 2: TestRunStillPokesAFreeTextWaitThatNamesNothing: a waiting row on 'a better mood' is poked with 'names nothing hug can see pending', as today; green before and after
sheep: fix at 89dadd6508637adf9c55df174856656ddfcf69a6 (branch env0x9; ci/env0x9 run 53183394323). huginn/internal/team/liveness.go: liveRow reads waiting.on; waits() counts a wait whose On is task.LandWaitOn ('the next release', case-insensitive) as live. piginbox has no such rule (poke.go only words the poke; the classification is team's). Red commit note: the pushed red commit (env0x9 first commit) does not compile (I dropped the 'time' import in the same command); the red run itself I saw before that edit: the failure text above. changelog.d/env0x9.md. Ran: team whole ok 47.5 s, vet ok. Not run: the other suites (CI).
hug land (crab): step: replayed 89dadd6508637adf9c55df174856656ddfcf69a6 as 14ca8559cf4077067d7d18f4724251091891f6b0 onto origin/main 0725b660e95ab0c7bf7f8ccf4a1a214300f40225
hug land (crab): step: pushed fc7ac2d7ee6866333c62050e103b9ed810645c44 to ci/env0x9-m31gkd-land
hug land (crab): step: CI run 53185964202 on fc7ac2d7ee6866333c62050e103b9ed810645c44
hug land (crab): step: local green fc7ac2d7ee6866333c62050e103b9ed810645c44 extras
hug land (crab): step: local green fc7ac2d7ee6866333c62050e103b9ed810645c44 macos1
hug land (crab): step: local green fc7ac2d7ee6866333c62050e103b9ed810645c44 macos2
hug land (crab): on main 14ca8559cf4077067d7d18f4724251091891f6b0 (CI RUN 53185964202, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 25 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed 4adb566 on main 2027-01-01: env0x9: red test: a task that waits on the next release is poked
landed 89dadd6 on main 2027-01-01: env0x9: a task that waits on the next release is live, not forgotten
landed 14ca855 on main 2027-01-01: Land env0x9 on main (env0x9)
shipped in v2701.0.2 (4adb566)
## History
- 2027-01-01T19:49 todo -> doing/active (take)
- 2027-01-01T19:51 doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-01T19:51 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T19:51 doing/review -> doing/waiting (wait); was review_by: crab; review_since: 2027-01-01T19:51
- 2027-01-01T19:51 siblings of LandWaitOn at 89dadd6: 8 hits in 3 files, 2 of the files changed here; not changed: huginn/internal/task/afterrelease.go:265, huginn/internal/task/afterrelease.go:268, huginn/internal/task/afterrelease.go:273, huginn/internal/task/afterrelease.go:304, huginn/internal/task/afterrelease.go:307
- 2027-01-01T19:51 doing/waiting -> doing/waiting (review, parked)
- 2027-01-01T19:51 answered review, by crab, for sheep (doing/waiting -> doing/waiting):
  > review by crab
  APPROVE 89dadd6508637adf9c55df174856656ddfcf69a6. Read: the wait hug writes itself and the release ends is live; free text still told. Lands after run 53183394323 is green.
- 2027-01-01T19:51 answer 1 delivered to sheep (01a2ced2-9fd2-70c2-a7bf-b51f8b4d8620): hug's PiG extension, pid 61480
- 2027-01-01T15:13 sheep read the answer: hug task dep env0x9
- 2027-01-01T15:13 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T21:36 doing/waiting -> done (done, by release v2701.0.2: every check holds); was doing_since: 2027-01-01T19:49; waiting_asked_by: sheep; waiting_on: CI run 53183394323; waiting_since: 2027-01-01T19:51
