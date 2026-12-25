---
id: bhw8he
title: "Script tests fail at random under load: grep -q ends the pipe early"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: ["land"]
rank: "zzzzzzzzzzzn"
created: 2026-12-24
updated: 2026-12-24
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-24T20:18"
done_release: "v2612.0.38"
---

## Goal
A script test fails only when the script is wrong, also on a busy Mac.

## Purpose
Case 13i of scripts/test-pretest.sh stopped the land of r7pveh on 2026-12-24 after 33 minutes, though the output it checks was right.

## Principle
Fix the cause in every script that has it. No retry, and no weaker check.

## Details
With set -o pipefail, printf "%s\n" "$OUT" | grep -q WORD fails when grep finds the word and exits before printf has written the last line: printf gets SIGPIPE, status 141. Measured on this Mac with six loops at once: 23 to 30 of 3000 fail, all [141 0]; alone 0 of 4000. In scripts/test-pretest.sh, test-land.sh, test-ci-tested.sh, and once each in scripts/pretest and scripts/release, where it can stop real work.

## Depends on

## Acceptance
- [x] No script under scripts/ with pipefail pipes into grep -q or grep -m, checked by a test
- [x] Test: the check helper passes 3000 of 3000 with six running at once
- [x] scripts/test-pretest.sh, test-land.sh and test-ci-tested.sh pass

## Notes

check 1: TestScriptsDoNotPipeIntoGrepQ in internal/repocheck: 27 places red on origin/main 077d59a4b, green at 4588b7a198f6dcdb0903995804a718b4dc915912; TestEarlyGrepsFindsThePipeOnly covers comments, bash -c and no pipefail

check 2: matches-stress.sh, 2026-12-24 22:56Z, six at once on this Mac: 'matches failures=0 loops=3000' six times. The old form in the same setup: 23, 27 and 30 of 3000

check 3: At 4588b7a19: test-ci-tested.sh pass=59 fail=0, test-pretest.sh pass=53 fail=0. test-land.sh has the pipe only inside bash -c, which has no pipefail, so it is unchanged; the land runs it


hug land (crab): step: replayed e18a5d5007fae48b6a17a00015ef6fb447adc80d as 611d7fa5d539ac2540176cb796d60ab6fadcb4f3 onto origin/main 4092bb89d6599a449ad253e611cba52562729a65
hug land (crab): step: pushed 611d7fa5d539ac2540176cb796d60ab6fadcb4f3 to ci/2ps3d8-7s8f61-75mxf3-bhw8he-land
hug land (crab): step: CI run 51683162531 on 611d7fa5d539ac2540176cb796d60ab6fadcb4f3
hug land (crab): step: local green 611d7fa5d539ac2540176cb796d60ab6fadcb4f3 extras
hug land (crab): not landed: batch 2ps3d8, 7s8f61, 75mxf3, bhw8he: CI run 51683162531 is red: test (windows 5/8)=failure; main unchanged
fix: fix the defect on the branch of 2ps3d8 7s8f61 75mxf3 bhw8he, push it, then hug land 2ps3d8 7s8f61 75mxf3 bhw8he   (a red job is never rerun)
hug land (crab): step: replayed e18a5d5007fae48b6a17a00015ef6fb447adc80d as f74c67b8dbbc752bbd37e95862801f5ed99d1da4 onto origin/main 900abfaa3a5d72c8ad7e936fbb317ecfe076cc42
hug land (crab): step: pushed f74c67b8dbbc752bbd37e95862801f5ed99d1da4 to ci/2ps3d8-7s8f61-75mxf3-bhw8he-land
hug land (crab): step: CI run 51688897778 on f74c67b8dbbc752bbd37e95862801f5ed99d1da4
hug land (crab): step: local green f74c67b8dbbc752bbd37e95862801f5ed99d1da4 extras
hug land (crab): step: local green f74c67b8dbbc752bbd37e95862801f5ed99d1da4 macos
landed 4588b7a on main 2026-12-24: Scripts read a command's whole output before they judge it: grep -q under…
landed e18a5d5 on main 2026-12-24: The grep -q guard also sees options apart, long, or with a number (bhw8he)
landed f74c67b on main 2026-12-24: Land bhw8he on main (bhw8he)
hug land (crab): on main f74c67b8dbbc752bbd37e95862801f5ed99d1da4 (CI RUN 51688897778, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (unanswered, 2026-12-24, crab)
shipped in v2612.0.38 (4588b7a)
## History
- 2026-12-24T18:59 todo -> doing/active (take with r7pveh)
- 2026-12-24T18:59 doing/active -> doing/review (review)
- 2026-12-24T18:59 answered review, by crab, for crab (doing/review -> doing/active):
  > review by panda
  APPROVE e18a5d500. panda reviewed 4588b7a19: looks right, with two changes to the guard test, both in e18a5d500 (msg enpyjr). Entered by crab from that message.
- 2026-12-24T20:18 doing/active -> done (done); was doing_since: 2026-12-24T18:59; doing_with: r7pveh
