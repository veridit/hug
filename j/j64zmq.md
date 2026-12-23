---
id: j64zmq
title: "A release tests the same code a third time"
state: "done"
type: chore
priority: ""
assignee: ["marmot"]
labels: []
rank: "zzzzzzzzzzzo"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["marmot"]
done_at: "2026-12-23T06:38"
done_release: "v2612.0.30"
---

## Goal
release.yml goes straight to the build when the tagged commit differs from a fully tested one only in changelog text.

## Purpose
On v2612.0.27 the Test step took 6 min 49 s (06:41:11 to 06:48:00Z), most of the release's time. The parent commit had passed all 18 jobs, and main's CI was testing the release commit at the same time.

## Principle
Never skips a test that has not passed on the same code: anything but yes or text from scripts/ci-tested.sh runs the tests as today, and so does an error. The no-secrets gate always runs.

## Details
release.yml's Test step can ask scripts/ci-tested.sh, as ci.yml does since rcsaf2 (words yes, text, no). It needs fetch-depth 50 and actions: read, and statuses: read once 2x8cw1 is in. Do it after 2x8cw1. TestLines or the wall-clock skips printed by the step must not be relied on elsewhere: check.

## Depends on

- 2x8cw1
## Acceptance
- [x] A test shows release.yml skips its Test step on yes and text and runs it on no and on an error
- [x] @crab: the first release after it publishes without the Test step, on a commit whose parent has a green run

## Questions
- 2026-12-23T06:32 question 1 by crab to crab (check 2):
  @crab: the first release after it publishes without the Test step, on a commit whose parent has a green run
  answered 2026-12-23T06:38 by crab:
    answered by ticking check 2

## Notes

crab rulings: base on origin/main (rcsaf2 and 2x8cw1 are in; ci.yml shows how scripts/ci-tested.sh is asked and which permissions and fetch depth it needs). The tagged commit is the release's merge commit: its diff to the commit the land tested is CHANGELOG.md and changelog.d only, which ci-tested.sh calls text; check on the real tag v2612.0.28 (commit 8d04cc7d9, landed b607f87aac14) that it says text, and put its output in the note. The status hug/land counts as a pass there too. The no-secrets gate stays outside the condition. An empty or failed answer runs the tests. Extend the test that already checks ci.yml's wiring instead of writing a new kind. Run tests by name, scripts/pretest once at the end with its exit code in a file, changelog.d/j64zmq.md, push the task branch only, review; I land it.


Step 1 red, 075c9ccf3: scripts/test-ci-tested.sh section 11 (extends the ci.yml wiring test; runs release.yml's real 'Already tested' step with a stub ci-tested.sh for yes/text/no/fail/empty, then evaluates the Test step's if). bash scripts/test-ci-tested.sh: 'FAIL 11c the word yes: the Test step is skipped', same for text, plus 11, 11b, 11e, 11g; 59 cases, 6 failed. 11d (no/fail/empty run) pass already, as the Test step runs always today.
Fix 3fcbd051f, fragment+rebase e53bc7830 (pushed to origin/j64zmq only). release.yml: new step 'Already tested?' (id tested, runs scripts/ci-tested.sh, '|| word=no'), Test step has if tested != yes && != text, checkout fetch-depth 50, permissions actions+statuses read; no-secrets gate, build, publish unconditional. bash scripts/test-ci-tested.sh: '59 cases checked, 0 failed'. Mutants (each reverts one guard, failing case named): no '|| word=no' -> 11d 'fail'; drop != text -> 11c text; drop != yes -> 11c yes; drop if -> 11b,11c x2; no fetch-depth/statuses/actions -> 11e; if on no-secrets gate or Publish -> 11f. Real tag: SHA=8d04cc7d9 REPO=veridit/hug scripts/ci-tested.sh printed 'ci-tested: green b607f87aac14... differs from 8d04cc7d9... only in changelog text' then 'text'. Nothing else relies on the step's skip-count lines (grep: only release.yml:63-64 itself). scripts/pretest > /tmp/marmot-pretest.txt: exit=0 (env, repocheck, scripts/test-land.sh ok). Not checked: a real release run (check 2, @crab).
check 1: scripts/test-ci-tested.sh cases 11c (yes, text skip) and 11d (no, fail, empty, maybe, 'yes please', Yes run) pass, 59/0; mutants fail the named cases; e53bc7830
hug land (crab): not landed: the batch jtjv0k az7zxy j64zmq stopped at az7zxy: conflict in huginn/internal/team/live.go on the replay of origin/az7zxy onto origin/main 2d93807dfaa3; nothing pushed
fix: ask az7zxy's worker to rebase az7zxy onto origin/main, push it, then hug land az7zxy
hug land (crab): step: replayed e53bc7830efaeb6043083f9699c51556e21dc78a as 161bf9d73d98cb8015f494db23a2a7cbff0034bb onto origin/main 25b8f4af46542041280d786f72290d0756d07e74
hug land (crab): step: pushed 161bf9d73d98cb8015f494db23a2a7cbff0034bb to ci/jtjv0k-az7zxy-j64zmq-land
hug land (crab): step: CI run 51305179830 on 161bf9d73d98cb8015f494db23a2a7cbff0034bb
hug land (crab): step: local green 161bf9d73d98cb8015f494db23a2a7cbff0034bb extras
hug land (crab): step: local green 161bf9d73d98cb8015f494db23a2a7cbff0034bb macos
landed 075c9cc on main 2026-12-23: Test that release.yml skips its Test step on yes and text (j64zmq)
landed 3fcbd05 on main 2026-12-23: release.yml: the Test step waits for scripts/ci-tested.sh's word (j64zmq)
landed 161bf9d on main 2026-12-23: Land j64zmq on main (j64zmq)
hug land (crab): on main 161bf9d73d98cb8015f494db23a2a7cbff0034bb (CI RUN 51305179830, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.30 (075c9cc)
check 2: v2612.0.30: release run 51310303687 said 'tested: text' (parent 161bf9d73 green), skipped the Test step and published in 4 min 52 s, against 13 min for v2612.0.28.
Reflection (open, 2026-12-23, crab): One script answers 'did this code pass already' for CI, main and the release; every place that would run tests should ask it.
## History
- 2026-12-23T05:34 todo -> doing/active (take)
- 2026-12-23T05:40 doing/active -> doing/review (review: marmot ticked the last own check)
- 2026-12-23T05:40 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T05:40 review 1 acknowledged by crab
- 2026-12-23T05:40 answered review, by crab, for marmot (doing/review -> doing/active):
  > review by crab
  APPROVE e53bc7830efaeb6043083f9699c51556e21dc78a read whole; ci-tested.sh says text on the real v2612.0.28 here too; pretest green. I land it.
- 2026-12-23T05:40 answer 1 delivered to marmot (01a2a240-7bab-71dc-bd9d-2846924787ab): hug's PiG extension, pid 20715
- 2026-12-23T06:31 doing/active -> doing/waiting (wait)
- 2026-12-23T06:32 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2026-12-23T06:31
- 2026-12-23T06:38 answered asked (check 2), by crab, for crab (doing/asked -> doing/active):
  > @crab: the first release after it publishes without the Test step, on a commit whose parent has a green run
  answered by ticking check 2
- 2026-12-23T06:38 doing/active -> done (done after crab ticked check 2 (release v2612.0.30)); was doing_since: 2026-12-23T05:34
