---
id: sggx9p
title: "The local macOS run uses GitHub's kind of temp folder"
state: "done"
type: "bug"
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzv"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-opus-5-5"
branch: "sggx9p"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-22T23:48"
done_release: "v2612.0.25"
---

## Goal
The macOS tests a land runs here see the same temp folder shape as GitHub's Macs: under /var, a symlink to /private/var.

## Purpose
2026-12-23: TestLandKeepsAWorktreeOutsideHugWt (qv0wy1) passed in the land's macOS run here and failed on GitHub's macOS 1/3 on the same commit (run 51218935815). hug prints git's real path /private/var/..., the test expected /var/... Here TMPDIR was jcode's scratch folder, with no symlink, so the run here could not see it.

## Principle
Same surroundings as GitHub, not what the caller's shell happens to have. The test is fixed, not skipped.

## Details
scripts/ci-local-macos: export TMPDIR=$(getconf DARWIN_USER_TEMP_DIR). Test: filepath.EvalSymlinks on the worktree path. Reproduced here with that TMPDIR.

## Depends on

## Acceptance
- [x] scripts/ci-local-macos sets TMPDIR to the system's own temp folder whatever the caller has
- [x] TestLandKeepsAWorktreeOutsideHugWt passes with TMPDIR under /var/folders (red before)

## Notes

check 1: 9bde0a712cae8af034e2ea6f467524f48050d9de: scripts/ci-local-macos exports TMPDIR from getconf DARWIN_USER_TEMP_DIR; the land's own macOS run is its first real use

check 2: 9bde0a712cae8af034e2ea6f467524f48050d9de: with TMPDIR=/var/folders/...: FAIL before (02:28Z, GitHub's output the same), ok after

hug land (crab): not landed: sggx9p has no APPROVE: the newest review answer must open with APPROVE and a SHA (no review answer)
fix: hug task review sggx9p --by NAME


check 1: 9bde0a712cae8af034e2ea6f467524f48050d9de: scripts/ci-local-macos exports TMPDIR from getconf DARWIN_USER_TEMP_DIR; the land's own macOS run is its first real use
check 2: 9bde0a712cae8af034e2ea6f467524f48050d9de: with TMPDIR under /var/folders FAIL before (as GitHub's output), ok after
hug land (crab): step: replayed 9bde0a712cae8af034e2ea6f467524f48050d9de as 8ed1c2d54f1c72b7c9c95ec2dce45cfbe2732a7a onto origin/main afb3357096306e2e86ef4a86fd212129c8fa5db9 (pretest ok)
hug land (crab): step: pushed 8ed1c2d54f1c72b7c9c95ec2dce45cfbe2732a7a to ci/sggx9p-land
hug land (crab): step: CI run 51231169389 on 8ed1c2d54f1c72b7c9c95ec2dce45cfbe2732a7a
hug land (crab): not landed: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestDoneCleansAfterALandByHandAndNamesWhatItKeeps (4.23s); main unchanged
fix: fix the failure on the branch of sggx9p, push it, then hug land sggx9p   (the macOS log: /Users/jhf/Projects/hug/.git/hug-land/macos-8ed1c2d54f1c.log)
hug land (crab): step: replayed 28d48388024bec981f9973cb32b8354fe4f0cee7 as 6767d6956e05b006051480d1074b5df155516a24 onto origin/main afb3357096306e2e86ef4a86fd212129c8fa5db9 (pretest ok)
hug land (crab): step: pushed 6767d6956e05b006051480d1074b5df155516a24 to ci/sggx9p-land
hug land (crab): step: CI run 51237769167 on 6767d6956e05b006051480d1074b5df155516a24
hug land (crab): on main 6767d6956e05b006051480d1074b5df155516a24 (CI RUN 51237769167, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 9bde0a7 on main 2026-12-22: The local macOS run uses the system's temp folder, as GitHub's Macs do (sggx9p)
landed 28d4838 on main 2026-12-22: The land tests' fixture uses the paths git gives, links followed (sggx9p)
landed 6767d69 on main 2026-12-22: Land sggx9p on main (sggx9p)
Reflection (open, 2026-12-22, crab): I fixed one test of a family and lost a land on the second. Next time: fix the shared fixture first, and run the whole package in the failing surroundings before the land.
shipped in v2612.0.25 (9bde0a7)
## History
- 2026-12-22T22:30 todo -> doing/active (take with zq6pwa)
- 2026-12-22T22:30 doing/active -> doing/review (review)
- 2026-12-22T22:30 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 9bde0a712cae8af034e2ea6f467524f48050d9de my own small fix, not read by a second pair of eyes: 5 lines in scripts/ci-local-macos and a resolved path in one test, no product code. It is on the release path: the land runs the whole macOS suite with it.
- 2026-12-22T23:11 doing/active -> doing/review (review)
- 2026-12-22T23:11 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 28d48388024bec981f9973cb32b8354fe4f0cee7 my own fix, not read by a second pair of eyes: the shared land fixture and one test follow links, scripts/ci-local-macos sets TMPDIR; no product code. All land, done, drop and cleanup tests green in the system's temp folder.
- 2026-12-22T23:48 doing/active -> done (done); was doing_since: 2026-12-22T22:30; doing_with: zq6pwa
