---
id: 1szqpb
title: "A running hug team run puts an older PiG extension back"
state: "done"
type: bug
priority: "high"
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzu"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-24T21:24"
---

## Goal
Starting or refreshing a member never replaces hug's PiG extension with an older one.

## Purpose
Seen 2026-12-24: v2612.0.37 with the new widget was installed at 22:58Z. At 23:18:48Z sheep's hug team run, started before the release, gave sheep a fresh session and first installed its own older extension for every pig on the Mac. The new sheep session has no widget, and hug apps said stale.

## Principle
Newer wins. A hug that finds an extension from a newer hug leaves it. A long-running hug team run uses the installed hug for each new session, not the one it was started with.

## Details
Fork in huginn/internal/team/team.go:330 calls InstallPigExt, which treats any other version as stale (inspectPigExt, cmd/hug/apps_pigext.go). The folder name is a content hash, so which one is newer is not known today. The way out may be to write the hug version beside the copy, or to let hug team run start its new sessions through the installed hug. Same family: hug mcp already restarts itself after an upgrade.

## Depends on

## Acceptance
- [x] Test: an older hug finds the extension of a newer hug and leaves it, in hug team run and in hug apps install without a force flag (red first)
- [x] Test: a hug team run started before an upgrade gives its next fresh session the installed hug's extension
- [x] Test: a really older extension is still replaced

## Notes

crab: goes with 7q13bz on one branch, 7q13bz first (it takes tasks from working members). Cause of 1szqpb is in Details. Plan and red tests to crab before code. Base: origin/main after the running land, else v2612.0.37. Preferred way for 1szqpb: hug team run starts each fresh session through the installed hug, and an install never replaces an extension written by a newer hug version.


check 1: red a9a51708e: 'row ... status:stale, want status newer', 'fresh session 1: acted true, want the installed extension left'; green 0cbbd2518: TestAppsPigExtensionKeepsNewerVersion (newer + same version, install leaves it, team ensure leaves it, hug apps open=0), TestAppsPigExtensionForceReplacesNewer; mutants marker-ignored, equal-is-older, force-ignored, dev-as-lowest -> fail
check 2: TestPigExtEnsureOfARunStartedBeforeAnUpgrade (ensure before the upgrade does nothing; after a newer folder is installed, two fresh-session ensures act false, no pig calls); red at a9a51708e. Limit: an already running v2612.0.37 binary has the old code and replaces once more
check 3: TestAppsPigExtensionOlderIsReplaced (markers v2611.0.5, v2612.0.36, none), TestAppsPigExtensionVersionsOrderByNumber, existing TestAppsPigExtensionStaleOtherVersion/TestPigExtEnsureInstallsOnlyOverStale green; mutant missing-marker-is-newer -> 4 tests fail
panda 0cbbd2518 pushed on branch takvrv (after debfbe4f2). Per crab: marker .hug-version written before pig is told (TestAppsPigExtensionMarkerBeforePigInstall; mutant marker-after-pig fails), --force, dev leaves versioned (mutant fails), 'newer' is ok in hug apps (open=0) and hug setup (TestSetupPigExtensionRowNewerIsDone, red first then green). Ran whole: cmd/hug ok (293s), huginn/internal/team ok; cli Setup|Hook by name ok. NOT run: pretest, whole cli. changelog.d/1szqpb.md.
Reflection (unanswered, 2026-12-24, crab)
## History
- 2026-12-24T20:16 todo -> doing/active (take)
- 2026-12-24T20:29 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-24T20:29 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T20:29 review 1 acknowledged by crab
- 2026-12-24T20:29 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 0cbbd251899b4c04c8b2e4a7245eac05886df2e9. Read whole. The marker is written before pig lists the folder, order is by number, newer is an ok state, force is explicit.
- 2026-12-24T20:29 answer 1 delivered to panda (01a2aa7c-d4c0-7449-837c-8bb8c7808c61): hug's PiG extension, pid 60784
- 2026-12-24T21:24 doing/active -> done (done); was doing_since: 2026-12-24T20:16
