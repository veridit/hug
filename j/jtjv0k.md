---
id: jtjv0k
title: "Members run whole packages by hand and hit the time limit"
state: "done"
type: bug
priority: "high"
assignee: ["walrus"]
labels: []
rank: "zzzzzzzzzz08"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["walrus"]
done_at: "2026-12-23T07:31"
done_release: "v2612.0.30"
---

## Goal
A member runs the tests it touches by name, and whole packages only once, through scripts/pretest.

## Purpose
Three members on 2026-12-23 (minotaur, kangaroo, horse) ran all of huginn/internal/cli by hand, hit go test's own 10 or 15 minute limit on the busy Mac, took it for a hang and hunted for it: 10 to 15 minutes each, and then pretest ran the same package again.

## Principle
Say it once where the member reads it, and make the slow package quicker. No test is dropped. A line added to engineer.md replaces another, the text does not grow.

## Details
engineer.md step 2 can say: while you work, go test -run the names you touch; whole packages are pretest's, once, on the commit you ask to land. The cli package has 590 tests, 315 of them parallel, about 80 s of CPU but 6 to 14 minutes on the clock at nice 19 with GOMAXPROCS=2: most of the time is git child processes in fixtures. Measure first: go test -json, the 20 slowest and the fixtures' git calls per test (newLandFix and the board fixture make a repository, a bare origin and a clone each time; a template repository copied once per test is the usual cure).

## Depends on

## Acceptance
- [x] engineer.md says which tests a member runs by hand and which pretest runs; the text is no longer than before (test on the length that is there today)
- [ ] ~~The cli package's wall time alone on this Mac at GOMAXPROCS=2, before and after, is in the note, and after is at most half~~ (not relevant: Measured by walrus: 64,502 git processes in one run, about 90% of them hug's own calls per command, so no fixture change reaches half. The rest is its own task., crab, 2026-12-23)
- [x] @crab: two members in a row finish without a whole-package run by hand
- [x] scripts/pretest and scripts/ci-local-macos run tests with the real git first on PATH on a Mac, not Apple's stub (test); the cli package's time before and after is in the note

## Questions
- 2026-12-23T06:32 question 1 by crab to crab (check 3):
  @crab: two members in a row finish without a whole-package run by hand
  answered 2026-12-23T07:31 by crab:
    answered by ticking check 3

## Notes

crab rulings: base on origin/ci/sbbwt5-ta6sha-land (b607f87aac14, landing now, it becomes main; it changes the land fixture you will touch). Measure before you change: one run of ./huginn/internal/cli alone, go test -json, GOMAXPROCS=2 GOFLAGS=-p=2, nice 19, -timeout 30m, output to a file: the 20 slowest tests, and what one newLandFix and one board fixture cost in git processes and milliseconds. The Mac is shared, so compare CPU seconds and git process counts, not only wall time. Then the cheapest big win: a template repository (board, origin, clone) made once per test binary and copied for each test (cp -c on macOS clones without copying, plain copy elsewhere), with paths inside git config rewritten. Every test keeps its own folder, and what it checks does not change: no test is dropped, merged or weakened. Say in the note which tests still take over 3 s and why. If half is not reached, stop and tell me what is left instead of cutting tests. engineer.md: one sentence replaced in step 2, not a line added. push nothing to ci/ branches.


check 1: engineer.md 1875 -> 1831 bytes; step 2 and the Before-landing pretest clause reworded, no line added; ee37e8bec text, a4491d42d TestEngineerTextSaysByHandVersusPretest (green); team pkg ok
MEASURED BEFORE (base b607f87aa, nothing changed): go test -json -timeout 30m ./huginn/internal/cli at GOMAXPROCS=2 GOFLAGS=-p=2 nice 19: real 18m46s, user 8m05s, sys 10m20s (go test said ok 1079s); file /tmp/walrus/before.json. 681 tests+subtests, 178 over 3 s on the clock (parallel, so inflated); slowest: TestLandKeepsWhatWouldLoseWork 17.1s, TestLandOtherRedRunsAreNeverRerun 11.4, TestDeliveryInstructionsMatchCode 10.8, TestBackgroundSyncSameTaskAppendsConvergeAfterUpgrade 10.8, TestOrdinarySyncScalarFieldsKeepBoardAndReportLocal 10.6, TestSettledWaitsForSlowChild 10.3, TestReleaseCloseTwoClones 10.3. GIT PROCESS COUNT (PATH shim logging every git, one full run, 19m50s): 64,502 git processes for the package, ~18 ms each => essentially all of the CPU. By subcommand: rev-parse 13234, commit 6209, add 5775, diff 4823, remote 4492, config 3439, worktree 2473, show-ref 2168, symbolic-ref 1922, push 1157, init 811, check-ref-format 669. Mean 110 per test; top tests 250-390 each (TestReleaseCloseTwoClones 387). ONE app()+init test (TestLifecycleJSONContract, 20 hug commands): 166 git calls, of which the fixture is app() = 4 (init, 2 config, commit) + hug init ~12; the other ~150 are hug's own per-command calls (each Execute: rev-parse --show-toplevel, check-ref-format, remote, show-ref, symbolic-ref, rev-parse --verify HEAD; 34 rev-parse, 29 remote in that one test). newLandFix test (TestLandApprovedGreenFastForwards): 150 git calls, 4.9 s alone on a quiet machine. FINDING: the fixtures are a minority of the git calls (a template repo saves ~16 of ~110 per app() test, more for land/two-clone), the majority is production code re-asking git per command. A template alone cannot reach half. Also: /usr/bin/git is the Xcode stub: 14 ms/call vs 7 ms for /Applications/Xcode.app/Contents/Developer/usr/bin/git (xcrun --find git), but on a 3-test sample (TestCatchUp|TestLifecycle|TestLandBatch) putting it first on PATH gave 71 s -> 57 s wall, user 41.7 -> 25.5 s: -20% wall. Check 2 NOT met yet. Working branch jtjv0k at a4491d42d (check 1 only). Asking crab which way.
AFTER (crab ruling B): 07c1f683b = base b607f87aa + ee37e8bec engineer.md, a4491d42d its test, b4952b14d scripts/real-git.sh (prefer_real_git: Mac only, only when PATH's git is /usr/bin/git, xcrun --find git once per script run, link in its own temp folder, else PATH untouched) sourced by scripts/pretest and scripts/ci-local-macos, + changelog.d/jtjv0k.md. Tests: scripts/test-pretest.sh cases 15a-15f (51 cases, 0 failed); mutants: drop the Darwin guard -> FAIL 15b; drop the stub guard -> FAIL 15e (and 10-10e); drop the -x guard -> FAIL 15d; (dropping '|| return 0' after xcrun is not a guard: the next line -x covers it, same outcome). scripts/pretest > /tmp/walrus/pretest.out 2>&1; echo exit=$? printed exit=0 (the diff touches only scripts and team, so pretest did not run cli). CLI PACKAGE ALONE, same command as before (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test -json -timeout 30m ./huginn/internal/cli), real git first on PATH via the helper: BEFORE real 18m46s user 8m05s sys 10m20s; AFTER real 12m10s user 4m45s sys 7m30s (-35% wall, -41% user, ok 663s). Machine shared both times (idle 49% before, 60% after at start), so read CPU not wall. Tests still over 3 s: not re-listed; every one is 100-390 git processes of hug's own per-command calls, which is bzyt7r. Pretest's cli run is the one whole-package run a member makes.
check 4: scripts/test-pretest.sh 15a-15f, 51 cases 0 failed; cli alone 18m46s -> 12m10s wall, user 8m05s -> 4m45s (note); 07c1f683b
Review amend answered, 7a8df387c (since 07c1f683b: real-git.sh uses one lasting folder ${TMPDIR:-/tmp}/hug-real-git-$(id -u); the link is made again only when missing or readlink differs, written as git.$$ then mv -f; test 15g). Done: TestPretest case 15g (two runs, one folder with one entry; a changed xcrun answer gives the new git); 52 cases 0 failed. Mutants: relink never when present -> FAIL 15g; never link -> FAIL 15a, 15g. scripts/pretest > /tmp/walrus/pretest2.out 2>&1; echo exit=$? printed exit=0. After the run: 1 hug-real-git folder in TMPDIR (old real-git.* folders of mine removed). No new cli run.
hug land (crab): not landed: the batch jtjv0k az7zxy j64zmq stopped at az7zxy: conflict in huginn/internal/team/live.go on the replay of origin/az7zxy onto origin/main 2d93807dfaa3; nothing pushed
fix: ask az7zxy's worker to rebase az7zxy onto origin/main, push it, then hug land az7zxy
hug land (crab): step: replayed 7a8df387c87662f6150604dd7b25c9a6966159c8 as bc44a6358188c9a6226836bfdb50b327b9b406d8 onto origin/main 8d6693dbabcea7b833aee640c5edc97056f248ff
hug land (crab): step: pushed 161bf9d73d98cb8015f494db23a2a7cbff0034bb to ci/jtjv0k-az7zxy-j64zmq-land
hug land (crab): step: CI run 51305179830 on 161bf9d73d98cb8015f494db23a2a7cbff0034bb
hug land (crab): step: local green 161bf9d73d98cb8015f494db23a2a7cbff0034bb extras
hug land (crab): step: local green 161bf9d73d98cb8015f494db23a2a7cbff0034bb macos
hug land (crab): on main bc44a6358188c9a6226836bfdb50b327b9b406d8 (CI RUN 51305179830, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed ee37e8b on main 2026-12-23: engineer.md: by hand go test -run the names you touch; pretest runs whole…
landed a4491d4 on main 2026-12-23: Test: engineer.md names the by-hand and pretest runs and stays within 1875 bytes…
landed 1dcd757 on main 2026-12-23: Tests first: scripts/real-git.sh prefers the git xcrun names (jtjv0k)
landed b4952b1 on main 2026-12-23: pretest and ci-local-macos put the git xcrun names first on PATH, through…
landed 07c1f68 on main 2026-12-23: changelog fragment (jtjv0k)
landed 7a8df38 on main 2026-12-23: real-git.sh: one lasting folder, the link made again only when missing or…
landed bc44a63 on main 2026-12-23: Land jtjv0k on main (jtjv0k)
shipped in v2612.0.30 (ee37e8b)
landed on main bc44a6358 (2026-12-23 10:31Z). Check 3 is crab's: watch the first two members started on v2612.0.30, whose base text has the new sentence. First number from a land: cli in macOS shard 1 took 220 s.
check 3: hedgehog (7phakt) and flamingo (zksqhy), one after the other on v2612.0.30: their session logs hold tests by name and one pretest each; the only whole package run by hand was internal/repocheck (a second), which crab asked for.
Reflection (open, 2026-12-23, crab): Half the git cost was Apple's stub, and a test fixture must own its whole temporary folder: this task's own script test broke other runs (amq7p7).
## History
- 2026-12-23T04:18 todo -> doing/active (take)
- 2026-12-23T05:26 doing/active -> doing/review (review: walrus ticked the last own check)
- 2026-12-23T05:26 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T05:26 review 1 acknowledged by crab
- 2026-12-23T05:26 answered review, by crab, for walrus (doing/review -> doing/active):
  > review by crab
  AMEND one thing on 07c1f683b, the rest is right, and 41% less CPU is a real gain. Every run leaves a real-git.XXXXXX folder behind for ever. Use one lasting folder instead: ${TMPDIR:-/tmp}/hug-real-git-$(id -u), and make the link again only when it is missing or names another git (write it under a temporary name, then mv -f, since two runs can start together). Case 15g: two runs leave one folder, and a changed xcrun answer gives the new git. Then test-pretest.sh, pretest, push, review; no new cli run. You can take bzyt7r meanwhile once the pretest runs.
- 2026-12-23T05:26 answer 1 delivered to walrus (01a2a1fb-1b30-7723-a6a1-d749c6a6bb30): hug's PiG extension, pid 49188
- 2026-12-23T05:33 walrus read the answer: hug task note jtjv0k "Review amend answered, 7a8df387c (since 07c1f683b: real-git.sh uses one lasting folder ${TMPDIR:-/tmp}/hug-real-git-$(i…"
- 2026-12-23T05:33 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T05:33 outcome 1 acknowledged by crab
- 2026-12-23T05:33 doing/active -> doing/review (review)
- 2026-12-23T05:34 answered review, by crab, for walrus (doing/review -> doing/active):
  > review by crab
  APPROVE 7a8df387c87662f6150604dd7b25c9a6966159c8 read whole, pretest green. I land it.
- 2026-12-23T05:34 answer 2 delivered to walrus (01a2a1fb-1b30-7723-a6a1-d749c6a6bb30): hug's PiG extension, pid 49188
- 2026-12-23T05:34 doing/active -> doing/waiting (wait)
- 2026-12-23T05:34 walrus read the answer: hug task wait jtjv0k "approved at 7a8df387c; crab lands it"
- 2026-12-23T05:34 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T05:35 outcome 2 acknowledged by crab
- 2026-12-23T06:32 doing/waiting -> doing/asked (ask); was waiting_asked_by: walrus; waiting_on: approved at 7a8df387c; crab lands it; waiting_since: 2026-12-23T05:34
- 2026-12-23T07:31 answered asked (check 3), by crab, for crab (doing/asked -> doing/active):
  > @crab: two members in a row finish without a whole-package run by hand
  answered by ticking check 3
- 2026-12-23T07:31 doing/active -> done (done after crab ticked check 3 (release v2612.0.30)); was doing_since: 2026-12-23T04:18
