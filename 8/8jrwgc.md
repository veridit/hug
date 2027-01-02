---
id: 8jrwgc
title: "Land and test folders live where no file sync reaches them"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["land"]
rank: "zzzzzzzzzzs3"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T02:10"
---

## Goal
hug land's work folder is in the user's cache folder, so a file sync cannot empty it in the middle of a land.

## Purpose
2026-12-25 04:10Z: a land lost 1864 files in .git/hug-land/replay and ran the macOS tests again. The files left had names with sync-conflict-20261225-041059-WFF4CNJ: Syncthing syncs the home folder with a server, .git/hug-land included. Very likely the same cause as the emptied folder of 2026-12-23 (nc3z5e).

## Principle
A folder that hug can make again belongs in os.UserCacheDir()/hug, per repository. Git worktree links keep working. The rebuild of nc3z5e stays as the safety net. hug never edits the user's sync settings.

## Details
huginn/internal/land/land.go: wt := filepath.Join(common, 'hug-land', 'replay'). Logs may stay in .git/hug-land. An old folder in .git/hug-land/replay is removed at the next land when nobody works in it. Members' worktrees in .hug/wt are synced too: say in the report what would be needed to move them, do not move them in this task.

## Depends on

## Acceptance
- [x] Test: the replay folder of a land is under the user cache folder, one per repository, and two repositories do not share it (red first)
- [x] Test: a land finds and removes the old .git/hug-land/replay, and git worktree list has no dead entry

## Notes


check 1: red c11bab046 TestReplayFolderIsUnderTheCacheOnePerRepository ('replay folder .../.git/hug-land/replay is not under the cache folder', 'is inside .git'); green 02128afb0: Env.CacheDir (cli: os.UserCacheDir()/hug, App.LandCache for tests), folder CACHE/KEY/hug-land/replay, KEY = sha256 of the common dir; two repositories differ. Mutant: CacheDir ignored = the red run
check 2: TestLandRemovesTheOldReplayFolderInGit: an old registered worktree in .git/hug-land/replay is removed and git worktree list has no hug-land entry; mutant (old folder not removed) fails it. It passed before the move (same path was removed anyway), so no red; hug-land.lock stays at common/hug-land.lock, tcarja lock tests unchanged and pass
hug land (crab): step: replayed 02128afb06e2c631fd1293ab79d31da9ded84a41 as 51e3752908f30deccd06a1742cd7b68fd153d454 onto origin/main 58d4bdf825ce5339a722803688dda1021f0ddb17
hug land (crab): step: pushed c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-land
hug land (crab): step: CI run 51731709463 on c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e
hug land (crab): step: local green c7e2f0b68ac6d1581b6868b3ac1af3c56ff6f65e extras
hug land (crab): not landed: batch yyz3es, 8jrwgc, ywbp42, tykdwy, xf91ra: CI run 51731709463 is red: test (windows 5/8)=failure; main unchanged
fix: fix the defect on the branch of yyz3es 8jrwgc ywbp42 tykdwy xf91ra, push it, then hug land yyz3es 8jrwgc ywbp42 tykdwy xf91ra   (a red job is never rerun)
hug land (crab): step: replayed 02128afb06e2c631fd1293ab79d31da9ded84a41 as e97d5de170b2fce41262c6b5da4a2faa7a7623e3 onto origin/main a8fd45fec8efcd6e810e743691c492fc08849cb7
hug land (crab): step: pushed 63cbca3ef686b4a1db912cc615917e8f12e344f1 to ci/yyz3es-8jrwgc-ywbp42-tykdwy-xf91ra-p3jy2y-9xy2pf-land
hug land (crab): step: CI run 51733204806 on 63cbca3ef686b4a1db912cc615917e8f12e344f1
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 extras
hug land (crab): step: local green 63cbca3ef686b4a1db912cc615917e8f12e344f1 macos
landed c11bab0 on main 2026-12-25: Red tests: the replay folder is under the cache, one per repository (8jrwgc)
landed db3dac8 on main 2026-12-25: hug land's replay folder lives in the user cache folder (8jrwgc)
landed e97d5de on main 2026-12-25: Land 8jrwgc on main (8jrwgc)
hug land (crab): on main e97d5de170b2fce41262c6b5da4a2faa7a7623e3 (CI RUN 51733204806, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.44 (c11bab0)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T00:43 todo -> doing/active (take)
- 2026-12-25T00:55 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T00:55 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T00:55 review 1 acknowledged by crab
- 2026-12-25T00:55 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 02128afb06e2c631fd1293ab79d31da9ded84a41. Read whole. Same lock, old folder removed, rebuild kept as the net.
- 2026-12-25T00:55 answer 1 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T02:04 doing/active -> doing/review (review)
- 2026-12-25T02:04 panda read the answer: hug task review 8jrwgc
- 2026-12-25T02:04 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:04 outcome 1 acknowledged by crab
- 2026-12-25T02:10 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 5c99cab4fa88054425a0f1bde4f2248c98dd8e5f. Landed and released in v2612.0.44.
- 2026-12-25T02:10 answer 2 delivered to panda (01a2ab48-f707-767e-bdd6-2649d7791aa6): hug's PiG extension, pid 34344
- 2026-12-25T02:10 doing/landing -> done (done); was doing_since: 2026-12-25T00:43
