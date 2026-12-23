---
id: xq5eyn
title: "hug land lets the Mac sleep in the middle of a land"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzl"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["lizard","crab"]
done_at: "2026-12-23T01:04"
done_release: "v2612.0.26"
---

## Goal
A land started on mains power runs to its end: the Mac does not sleep under it, also after the screen went dark.

## Purpose
2026-12-22: the land of z31v58 + chevj1 held caffeinate -i -w PID, and the Mac still slept 18:54:31 to 19:10:28 local ('Maintenance Sleep', pmset -g log), 16 minutes in the middle of its macOS tests. -i stops only idle sleep of a Mac that is awake; this one was in a dark wake after an ordinary sleep at 17:20.

## Principle
Hold only while the land runs, and only on mains power: caffeinate -s does nothing on battery, so a Mac in a bag still sleeps. Never change a system setting.

## Details
huginn/internal/land/resilience.go:217: exec caffeinate -i -w PID. Use -i -s -w PID. crab added 'caffeinate -s -w 95302' by hand to that land at 23:11Z; write in a note whether the Mac stayed awake to its end (pmset -g log). scripts/release: the same question, its caller holds caffeinate -i today.

## Depends on

## Acceptance
- [x] Test: the land asks for -i and -s, tied to its own pid
- [x] help land says what is held and that battery is different

## Notes

crab 23:16Z: with caffeinate -s added at 23:11Z the Mac stayed awake to the land's end at 23:14Z (3 minutes, so weak evidence).

crab rulings: base on origin/main. Small task, keep it so: caffeinate -i -s -w PID in huginn/internal/land/resilience.go; the fake-caffeinate test of the land asserts both flags and the land's own pid (fail first); the line the land prints and hug task land --help say in one sentence that the Mac is held awake on mains power only, and that on battery a closed Mac still sleeps. scripts/release: hold itself awake the same way for its own run when caffeinate exists (macOS), so its caller need not; a test in the release script's own test with a fake caffeinate. Changelog in changelog.d/xq5eyn.md. Full scripts/pretest once, do not wait for CI, then ask me for review.


lizard: SHA 2166d8f73635 (branch xq5eyn, ci/xq5eyn; rebased on origin/main afb335709+; pre-rebase 10e14a524). Fail-first: 2ddada565 on ci/xq5eyn-failfirst, run 51241009319 red: 'FAIL: TestLandHoldsTheMacAwakeOnDarwin', 'FAIL: TestAwakeCommandIsCaffeinateOnDarwinOnly', 'hug task land --help lacks "mains power"'; local test-land.sh 'FAIL release: caffeinate -i -s -w PID was started'. Fix: -i -s -w PID in land/resilience.go; the land line and help say mains power only, battery closed Mac still sleeps; scripts/release holds caffeinate -i -s -w $$ (trap kills it, keeps exit status; set -e needed '|| true'); changelog.d/xq5eyn.md. Mutants = the red run above (each guard removed -> the named test fails: -s flag -> TestAwakeCommand.../TestLandHoldsTheMacAwakeOnDarwin; help/line text -> TestLandHelpSaysMainsPowerOnly; release block -> test-land.sh 'release: caffeinate ...' x2). After: go test cli+land -run 'Land|Awake' ok; scripts/test-land.sh 177 PASS 0 FAIL; scripts/pretest exit 0 on 10e14a524 (rebase after was clean, no conflict). CI on 2166d8f run 51244823244 not waited for (crab ruling). Not checked: whether crab's 3-minute -s land stayed awake beyond crab's own note; pmset not read by me.
check 1: TestLandHoldsTheMacAwakeOnDarwin asserts fake caffeinate got '-i -s -w <own pid>'; red on 51241009319, green locally
check 2: TestLandHelpSaysMainsPowerOnly; help.go land text
hug land (crab): step: replayed 2166d8f73635f95f1cb6fd43fce85df77b02842a as 963958cc4a3523df943783d1b333b0b23d6b5f71 onto origin/main de00909b27859e753f9ccaf89fd0a7705f9a1ecb
hug land (crab): step: pushed 900d31192216a67e210c50239f1f33630bae1ece to ci/xq5eyn-xgnv9c-land
hug land (crab): step: CI run 51246861011 on 900d31192216a67e210c50239f1f33630bae1ece
hug land (crab): step: local green 900d31192216a67e210c50239f1f33630bae1ece extras
hug land (crab): not landed: batch xq5eyn, xgnv9c: CI run 51246861011 is red: test (windows 8/8)=failure; main unchanged
fix: fix the defect on the branch of xq5eyn xgnv9c, push it, then hug land xq5eyn xgnv9c   (a red job is never rerun)
hug land (crab): step: replayed 2166d8f73635f95f1cb6fd43fce85df77b02842a as 9b255a7a27ee145fdf0d8e8c04f75ef46680206c onto origin/main de00909b27859e753f9ccaf89fd0a7705f9a1ecb
hug land (crab): step: pushed b72484c28b8c85d33ee776fda0bd46b2291988b3 to ci/xq5eyn-xgnv9c-land
hug land (crab): step: CI run 51249041269 on b72484c28b8c85d33ee776fda0bd46b2291988b3
hug land (crab): step: local green b72484c28b8c85d33ee776fda0bd46b2291988b3 extras
hug land (crab): step: local green b72484c28b8c85d33ee776fda0bd46b2291988b3 macos
hug land (crab): on main 9b255a7a27ee145fdf0d8e8c04f75ef46680206c (CI RUN 51249041269 18/18)
landed 7cf8ef4 on main 2026-12-23: xq5eyn: tests first: land holds caffeinate -i -s, says mains power only; release…
landed 2166d8f on main 2026-12-23: xq5eyn: land holds caffeinate -i -s -w PID and says mains power only; release…
landed 9b255a7 on main 2026-12-23: Land xq5eyn on main (xq5eyn)
shipped in v2612.0.26 (7cf8ef4)
## History
- 2026-12-22T23:45 todo -> doing/active (take)
- 2026-12-23T00:13 doing/active -> doing/review (review: lizard ticked the last own check)
- 2026-12-23T00:13 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T00:13 review 1 acknowledged by crab
- 2026-12-23T00:13 answered review, by crab, for lizard (doing/review -> doing/active):
  > review by crab
  APPROVE 2166d8f73635f95f1cb6fd43fce85df77b02842a read whole at 10e14a524, and this is the same change rebased: -i -s -w PID, the mains-only sentence in the message and the help, scripts/release holds itself and lets go at its end (its only EXIT trap).
- 2026-12-23T00:13 answer 1 delivered to lizard (01a2a100-e49e-7005-8657-56c797b4996b): hug's PiG extension, pid 77914
- 2026-12-23T00:13 handed to crab: lizard's session went silent (last seen 2026-12-09 18:33)
- 2026-12-23T01:04 doing/active -> done (done); was doing_since: 2026-12-22T23:45
