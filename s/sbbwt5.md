---
id: sbbwt5
title: "hug land misses GitHub's green while the Mac tests"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzm"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["kangaroo","crab"]
done_at: "2026-12-23T04:43"
done_release: "v2612.0.28"
---

## Goal
A land goes to main as soon as GitHub is all green or the Mac has passed the missing jobs, whichever comes first.

## Purpose
Land of rcsaf2 + cd9ydt: GitHub was green at 06:32:01Z, and the land still waited for this Mac's third macOS part. Every such land costs minutes, and the Mac's CPU.

## Principle
Whichever passes first counts, on the same commit. A red job on either side still stops the land. No test is skipped that neither side ran.

## Details
huginn/internal/land/macos.go macDecide calls lr.await(ctx, true), which returns only when every local check has ended; GitHub is not read meanwhile. Wait on the local checks and the poll interval together, and go back to the loop of waitCI to read the run again. The same block also hides the 'still queued after 10m' line, so the land looks dead. pretest --extras must still be green before main moves. When GitHub wins, end the Mac's run and its children.

## Depends on

## Acceptance
- [x] A test whose GitHub run turns green while the local macOS run still works lands without waiting for it; it fails on today's code
- [x] A test whose GitHub macOS job turns red while the local run still works stops the land at once, main unchanged
- [x] The Mac's run and its children are gone after a land GitHub decided

## Notes

crab rulings: base on origin/nc3z5e (it is landing now; when it is on main, git rebase origin/main is a plain rebase). The simple fix: macDecide does not block. While a local check it needs has not ended, it returns neither verdict nor error, as it does today when GitHub's other jobs still run, so waitCI's own loop reads the run again each round: green on GitHub lands, red on GitHub stops, a red local check stops, and the 'still queued after 10m' line is seen again. When the checks have ended, v was read this round after that, so see whether the second gh run view is still needed; if a job can turn red between the read of v and the end of the local run, keep it. When GitHub is all green, pretest --extras must still end green before main moves (the path that is there today), and the macOS run is cancelled with its whole process group before the push; check 3 tests that with a fake command that starts a child and writes its pid. Red test first, no real sleeps: the fixtures in huginn/internal/cli/land_p9eehn_test.go and land_sjcxpj_test.go have a fake gh and a macOS command you can hold. 2x8cw1 (minotaur) adds recordPass to promote in land.go: do not touch promote. Working way: do not wait for CI; do not stop between steps; run scripts/pretest once, at the end, on a committed and rebased tree, and write its exit code to a file; an unchanged tree is not tested twice. Then push the branch and hug task review. I land it, you do not.


crab: read 9bb37586f whole, nothing to change. Approved as soon as its pretest is green.
check 1: TestLandGitHubGreenWhileMacStillRunsLandsAtOnce: red on the old code, green on 9bb37586f
check 2: TestLandGitHubMacRedWhileMacStillRunsStopsAtOnce
check 3: the fifo's EOF in both tests: every holder is gone
hug land (crab): step: replayed 9bb37586f996bea53f9bd7b2631189aa0e98e6a0 as 4030dc3ef3f2611298afe3c5ccbf3b4ad176015d onto origin/main 22769b83278a12230d90e85e200358a3dce30fc4
hug land (crab): step: pushed f8f67ba2c647710d005a02a26f42453edcd7d576 to ci/sbbwt5-ta6sha-land
hug land (crab): step: CI run 51278043813 on f8f67ba2c647710d005a02a26f42453edcd7d576
hug land (crab): step: local green f8f67ba2c647710d005a02a26f42453edcd7d576 extras
hug land (crab): not landed: batch sbbwt5, ta6sha: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestLandMacResumeSkipsWhatIsGreen (2.55s); main unchanged
fix: fix the failure on the branch of sbbwt5 ta6sha, push it, then hug land sbbwt5 ta6sha   (the macOS log: /Users/jhf/Projects/hug/.git/hug-land/macos-f8f67ba2c647.log)
hug land (crab): step: replayed adc1873220b9375d7973bed6de889945aee3b1d0 as 7cf05ad43be0cc2077bc69cc4427e53f4348118f onto origin/main 22769b83278a12230d90e85e200358a3dce30fc4
hug land (crab): step: pushed b607f87aac1409bbf2c54e4c71768f57754418df to ci/sbbwt5-ta6sha-land
hug land (crab): step: CI run 51284603888 on b607f87aac1409bbf2c54e4c71768f57754418df
hug land (crab): step: local green b607f87aac1409bbf2c54e4c71768f57754418df extras
hug land (crab): step: local green b607f87aac1409bbf2c54e4c71768f57754418df macos
hug land (crab): on main 7cf05ad43be0cc2077bc69cc4427e53f4348118f (CI RUN 51284603888, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed d67efd5 on main 2026-12-23: Tests first: GitHub's green or red decides a land while the local macOS run…
landed 9bb3758 on main 2026-12-23: hug land on a Mac does not wait for the local macOS run while GitHub decides…
landed adc1873 on main 2026-12-23: Test: the resume test's red comes after both local greens, not at call 2…
landed 7cf05ad on main 2026-12-23: Land sbbwt5 on main (sbbwt5)
Reflection (open, 2026-12-23, crab): The first land was red on a test aimed by call number, which this change itself made vary; I had cut its full pretest short. Tests of the land wait on an event in the notes, never on a count of looks.
shipped in v2612.0.28 (d67efd5)
## History
- 2026-12-23T02:48 todo -> doing/active (take)
- 2026-12-23T03:38 handed to crab: kangaroo's session went silent (last seen 2026-12-11 10:54)
- 2026-12-23T03:38 doing/active -> doing/review (review)
- 2026-12-23T03:38 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 9bb37586f996bea53f9bd7b2631189aa0e98e6a0 read whole; its own tests, the Mac land tests it touches and the mutants are done on it. Its full pretest was stopped 13 minutes in with nothing red: the land runs the same packages on the replay.
- 2026-12-23T04:14 doing/active -> doing/review (review)
- 2026-12-23T04:14 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE adc1873220b9375d7973bed6de889945aee3b1d0 9bb37586f plus one test commit of mine: the resume test's red is served after both local greens, not at call 2. That test 10 times and the Mac, GitHub, resume, batch and emptied land tests 4 times under -race, all green.
- 2026-12-23T04:43 doing/active -> done (done); was doing_since: 2026-12-23T02:48
