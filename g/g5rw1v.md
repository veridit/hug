---
id: g5rw1v
title: "Land fails when an artifact download is retried"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["land"]
rank: "zzzzzzzzzzzu"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "0.60"
held_by: ["panda"]
done_at: "2026-12-25T00:34"
done_release: "v2612.0.42"
---

## Goal
A shard download that times out and is retried succeeds, so a green land is not lost at its last step.

## Purpose
2026-12-25, land of fr2205 and h98fb0: everything was green, the first gh run download timed out after 20s on a poor network, and the retry failed with 'openat ran-windows-4.txt: file exists'. Nothing landed.

## Principle
Each try starts with an empty folder. A download gets a limit that fits a poor network. Other gh calls keep theirs.

## Details
huginn/internal/land/macos.go localShards makes one temp folder and e.gh (resilience.go) retries into it; the 20s limit is ghrun.Output's.

## Depends on

## Acceptance
- [x] Test: the first download writes a file and times out, the second succeeds, and the land goes on (red first)
- [x] Test: a download that takes over 20s but under its own limit is not cut

## Notes

Measured by crab: the 12 shard artifacts take 22.6 s here, over ghrun.Timeout's 20 s, so every land that uses the local macOS run fails at its last step on this network, twice on 2026-12-25. Fixed for now with a temporary build with a 180 s limit.


check 1: 7751ed5b3 red: TestRetriedDownloadStartsInAnEmptyFolder 'the retried download failed: openat ran-windows-4.txt: file exists'; 1c83049d6 green. Mutant: folder not emptied -> it fails
check 2: TestDownloadHasItsOwnLimit (gh query limit 600ms, a 2s download, own limit 20s: not cut; red 7751ed5b3 'was cut: second try'); TestOtherGhCallsKeepTheQueryLimit. Mutant: download uses ghrun.Timeout -> TestDownloadHasItsOwnLimit fails
panda: branch g5rw1v at 1c83049d6 (from origin/main 8fde9c008). ghrun.OutputWithin(limit); land.DownloadTimeout 5 min; downloadShards empties dl before each try. Ran: go test ./huginn/internal/land ./huginn/internal/ghrun ok; cli -run Land ok (498s). Not run: whole cli, pretest.
hug land (crab): step: replayed 1c83049d63b5a647c24bc10dc0c0d45c681b7fb8 as 7b99b437de34a45bf0807c6cd1915a8c7fb6baa0 onto origin/main de9b47cb3b2ccb5575d343f2e4401b43d69eb791
hug land (crab): step: pushed cd1cacd977d47912fcfb9f3d529a0d4999c83e8e to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-land
hug land (crab): step: CI run 51716993110 on cd1cacd977d47912fcfb9f3d529a0d4999c83e8e
hug land (crab): step: local green cd1cacd977d47912fcfb9f3d529a0d4999c83e8e extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9: CI run 51716993110 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9   (a red job is never rerun)
hug land (crab): step: replayed 1c83049d63b5a647c24bc10dc0c0d45c681b7fb8 as a1d2e2e91aa057a6771eeaa37b85ca3f58b14b4c onto origin/main de9b47cb3b2ccb5575d343f2e4401b43d69eb791
hug land (crab): step: pushed 80e7c046dccb0dd6060c54fba8b7f98269f47786 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-land
hug land (crab): step: CI run 51718082048 on 80e7c046dccb0dd6060c54fba8b7f98269f47786
hug land (crab): step: local green 80e7c046dccb0dd6060c54fba8b7f98269f47786 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep: CI run 51718082048 is red: test (windows 3/8)=failure, test (ubuntu 1/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep   (a red job is never rerun)
hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
hug land (crab): step: replayed 09235d79753b58605357494030d32fb55fcdecf1 as a467a9e8f75027c37cd07b8f98ea2dad88e86c07 onto origin/main de9b47cb3b2ccb5575d343f2e4401b43d69eb791
hug land (crab): step: pushed 0db978753bd9fb1afe8c6e62809a26837bf23ff7 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-e4wde3-kt4t3j-land
hug land (crab): step: CI run 51719958291 on 0db978753bd9fb1afe8c6e62809a26837bf23ff7
hug land (crab): step: local green 0db978753bd9fb1afe8c6e62809a26837bf23ff7 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep, e4wde3, kt4t3j: CI run 51719958291 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j   (a red job is never rerun)
hug land (crab): step: replayed 09235d79753b58605357494030d32fb55fcdecf1 as c6a1289bac5a715c005839b38fa4c3186fce2688 onto origin/main de9b47cb3b2ccb5575d343f2e4401b43d69eb791
hug land (crab): step: pushed bc89433f885746f5d9677b2f6431241e3781cab5 to ci/g5rw1v-s2fzxz-e4wde3-kt4t3j-sdcftn-land
hug land (crab): step: CI run 51721937463 on bc89433f885746f5d9677b2f6431241e3781cab5
hug land (crab): step: local green bc89433f885746f5d9677b2f6431241e3781cab5 extras
hug land (crab): on main c6a1289bac5a715c005839b38fa4c3186fce2688 (CI RUN 51721937463 18/18)
landed 7751ed5 on main 2026-12-24: Red tests: a retried shard download starts in an empty folder, a download has…
landed 1c83049 on main 2026-12-24: hug land: a retried shard download starts empty and has its own limit (g5rw1v)
landed 09235d7 on main 2026-12-24: The query limit test reads gh's own message instead of the clock (g5rw1v)
landed c6a1289 on main 2026-12-25: Land g5rw1v on main (g5rw1v)
shipped in v2612.0.42 (7751ed5)
## History
- 2026-12-24T23:15 todo -> doing/active (take with e4wde3)
- 2026-12-24T23:26 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-24T23:26 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:26 review 1 acknowledged by crab
- 2026-12-24T23:26 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 1c83049d63b5a647c24bc10dc0c0d45c681b7fb8. Read whole. Every try starts empty, only the download has the longer limit.
- 2026-12-24T23:27 answer 1 delivered to panda (01a2aae7-741a-76fe-a9b8-398bab36705a): hug's PiG extension, pid 90180
- 2026-12-24T23:44 doing/active -> doing/review (review)
- 2026-12-24T23:44 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 09235d79753b58605357494030d32fb55fcdecf1. The old tip with the clock comparison removed from one test; internal/repocheck and the download tests pass.
- 2026-12-24T23:44 answer 2 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T00:34 doing/active -> done (done, by release v2612.0.42: every check holds); was doing_since: 2026-12-24T23:15; doing_with: e4wde3
