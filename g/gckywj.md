---
id: gckywj
title: "Land regenerates goldens a clean replay made stale"
state: "done"
type: feature
priority: ""
assignee: ["tapir"]
labels: []
rank: "zzzzzzzzzzz3"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["tapir"]
done_at: "2026-12-23T07:36"
done_release: "v2612.0.31"
---

## Goal
A land whose local check fails only because generated files are out of date regenerates them and goes one more round, with nobody rebasing.

## Purpose
z93kec and 5w34j6 merged cleanly but failed on goldens szmfs9 had changed: two rebases and two new approvals by hand in one night.

## Principle
Judged by result, not by reading test output. Only files hug.toml lists as generated may change. One such round per land. A real failure stops the land as today.

## Details
Split from ta6sha, which does the conflict case and brings [land] generated and regenerate. When a local check ends red: run regenerate once in the replay. It changed listed files only: commit that, cancel the outdated CI run as a red local check does today, push the new land commit and go one more round. It changed nothing, or an unlisted file: stop with today's message, naming the unlisted file. The land note names the files and lines, the whole diff is in the land's log folder. For this repo generated should list the TUI goldens only (huginn/internal/tui/testdata/*.txt and *.ans, and the tmux package's), not **/testdata/**.

## Depends on

- ta6sha
## Acceptance
- [x] Test: a clean replay whose local check fails until regenerate has run lands in one more round, the note naming the files
- [x] Test: a local check still red after regenerate, or regenerate changing nothing or an unlisted file, stops the land with main unchanged

## Notes

crab 2026-12-23: hug.toml [land] generated and regenerate are set since 09:04Z (the TUI's expected screens: testdata/*/*.txt and testdata/tmux/*/*.txt, not the boards used as input). Tried on clean main b607f87aa: 0 files changed, 6 min 39 s on the busy Mac at 2 processes. So regenerate only when the replay changed what the screens are made of, not on every land.

crab rulings: the place is where a local check of the running land ends red (land.go, macos.go, local.go), after nc3z5e's check that the replay folder is whole. Use ta6sha's regenerate() with no conflicted files, so nothing is removed first; a stray file stops the land as it does there. To save the 6 min 39 s: run it only when the failing step names a package or folder that holds a generated file (match the FAIL line's package against [land] generated); any other red stops at once as today. The commit it makes is new code: cancel the old CI run, push once, one more round, and never a second. A CI red on GitHub that is only goldens counts the same way. Tests aim by event in the notes, never by the count of gh calls (sbbwt5). Base on origin/main. Fail-first test committed first. Tests by name; scripts/pretest once at the end on the committed, rebased tree, exit code in a file. changelog.d/ID.md. Push the task branch only, nothing to ci/. Then review; I land it.


tapir: 7c89c5764 on origin/main (rebased). Tests first f5a7b40 (red: 4 tests failed, no regenerate ran, e.g. 'a land red only on stale goldens did not land: exit 1'). Local-red round, GitHub-red round (reads the red jobs' own logs via gh api --allow-escape-sequences .../actions/jobs/ID/logs; fake gh refuses run view --log-failed while in progress), owner folder rule (ownerOf/ownedBy, unit test with this repo's globs: tui/tmux counts, cli does not). Mutants killed: no-config guard -> TestLandRedWithoutRegenerateConfiguredStops; ownership -> TestLandRedInAPackageWithoutGeneratedFilesDoesNotRegenerate + TestLandGitHubRedInAnotherPackageStopsAsBefore; below-owner -> TestOwnerOf...+TestLandRegeneratesGoldensAfterARedLocalCheck; GH branch -> TestLandGitHubRedOnAGoldenPackageRegeneratesWhileTheLocalCheckRuns; no-package guard -> TestLandRedWithoutAFailingPackageDoesNotRegenerate+TestLandGitHubRedWithoutItsLogStopsAsBefore; clean-folder -> TestLandRegeneratesGoldensAfterARedLocalCheck; changed-nothing -> TestLandRegenerateChangingNothingStops; regenerate-error/stray -> TestLandRegenerateTouchingAnUnlistedFileAfterRedStops; GH cancel -> the GitHub test. Passed -count=5 (GitHub tests -count=25). scripts/pretest on 7c89c5764: exit=1, 44 cli tests red from the shared hug-real-git-501 folder (crab: not mine), every other package ok; those 44 by name on 7c89c5764: ok 18.8s. Not done: a red whose local check is the pre-push pretest on Linux (not beside CI) does not regenerate. Batch: regenerate commit goes on top of the last task.
check 1: TestLandRegeneratesGoldensAfterARedLocalCheck, TestLandGitHubRedOnAGoldenPackageRegeneratesWhileTheLocalCheckRuns, 7c89c5764
check 2: TestLandRegenerateThenStillRedStops, TestLandRegenerateChangingNothingStops, TestLandRegenerateTouchingAnUnlistedFileAfterRedStops, 7c89c5764
hug land (crab): step: replayed 7c89c5764de74546eb53c7d0a8dd50c96c50d2f5 as 9e92c686855b7c905779a8abcb916b59b81a7186 onto origin/main 0b82fb218f75cc3aaa2f2b9302900a4d1278747d
hug land (crab): step: pushed 68a4ae2695216e6f5f243e2f37b913a13d955ef3 to ci/bzyt7r-8fj2jx-gckywj-amq7p7-land
hug land (crab): step: CI run 51317655093 on 68a4ae2695216e6f5f243e2f37b913a13d955ef3
hug land (crab): step: local green 68a4ae2695216e6f5f243e2f37b913a13d955ef3 extras
hug land (crab): step: local green 68a4ae2695216e6f5f243e2f37b913a13d955ef3 macos
landed d941d08 on main 2026-12-23: Fail-first: a land red on stale generated files regenerates once and goes one…
landed a8ae912 on main 2026-12-23: Land regenerates generated files once after a red local check (gckywj)
landed 04b77a8 on main 2026-12-23: Regenerate after a red local check: owner folder of generated files, GitHub red…
landed e70f334 on main 2026-12-23: GitHub red: read the red jobs' own logs, which exist while the run is in…
landed 7c89c57 on main 2026-12-23: Test: the first macOS run's start is a race; assert what the landed round needs…
landed 9e92c68 on main 2026-12-23: Land gckywj on main (gckywj)
hug land (crab): on main 9e92c686855b7c905779a8abcb916b59b81a7186 (CI RUN 51317655093, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (open, 2026-12-23, crab): A land that can repair generated files itself saves a rebase and a round.
shipped in v2612.0.31 (d941d08)
## History
- 2026-12-23T06:13 todo -> doing/active (take)
- 2026-12-23T07:09 doing/active -> doing/review (review: tapir ticked the last own check)
- 2026-12-23T07:09 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T07:10 review 1 acknowledged by crab
- 2026-12-23T07:10 answered review, by crab, for tapir (doing/review -> doing/active):
  > review by crab
  APPROVE 7c89c5764de74546eb53c7d0a8dd50c96c50d2f5  Read whole; its gh log call and package pattern tried on 18 real red jobs. The 22 tests that went red in your pretest (the shared git folder, amq7p7) are all green on this commit, run by crab. crab lands it.
- 2026-12-23T07:10 answer 1 delivered to tapir (01a2a263-f107-777b-b771-60f4ffd791a5): hug's PiG extension, pid 31354
- 2026-12-23T07:36 doing/active -> done (done); was doing_since: 2026-12-23T06:13
