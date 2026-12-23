---
id: nc3z5e
title: "hug land blames the branch when its own folder was emptied"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzf"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["octopus","crab"]
done_at: "2026-12-23T03:11"
done_release: "v2612.0.28"
---

## Goal
A land whose replay folder lost files says so, rebuilds it and runs the macOS tests again; it never tells a worker to fix a branch for it.

## Purpose
On 2026-12-23 the land of awqd2c hthb2n k2kvm6 stopped with exit 127, 'sh: scripts/ci-local-macos: No such file or directory'. The script is in the land commit 658cbd787cf4, and pretest had run from the same folder. A second hug land on the same commit found it. The land lost a turn and its fix: line told us to change good branches.

## Principle
Compare the folder with the land commit when a local run fails; do not guess from the exit code. A test that really fails is never rerun.

## Details
huginn/internal/land/macos.go runNiced, startMac, macDecide. After a failed local run: git status --porcelain and rev-parse HEAD in the replay folder; missing or changed tracked files, or a folder that is gone, is the land's own problem. Who emptied it is NOT known: no command of crab, koala or goat did it in that minute by their session logs; both members had a pretest running.

## Depends on

## Acceptance
- [x] A test empties the replay folder before the macOS command starts: the land says which files were gone, rebuilds the folder at the same commit and goes on to land
- [x] A test where the macOS command fails with the folder whole: refused as today, run once
- [x] Emptied twice: the land stops, names the folder and gives a fix: that is hug land again, not a branch change

## Notes

crab rulings: base on origin/main (it has mgph0a and sjcxpj: the macOS run and pretest --extras now run beside the CI run, both from the same replay folder, so an emptied folder hits both). After a failed local step, before judging it: git -C FOLDER rev-parse HEAD and git status --porcelain (tracked files only). HEAD other than the land commit, a missing or changed tracked file, or no folder: the folder is the land's own problem. Then say which files (at most 5 names, then a count), rebuild the folder at the same commit and run again only the local step or steps that have no green record (sjcxpj's record by SHA), once. The CI run goes on meanwhile: do not cancel it for this. A second time: stop, main unchanged, name the folder, fix: hug land IDS again; never a branch change. A failure with the folder whole is judged as today and never run again. Tests may write untracked files: ignore them. Write in the note which file times or processes you would log to find who empties it next time, and log that in the land's own log (cheap: ls -la of the folder and its parent, and the processes with a working folder there). Do not wait for GitHub before you ask for review and push only the branch nc3z5e, no ci/ branch: local red line first, then scripts/pretest > FILE 2>&1; echo exit=$?. After a rebase check it went through before testing.


crab read eca0ec06f ahead of review; the shape is right, five changes. (1) inspect miscounts, proven by a run: Env.git trims the output, so the first ' D alpha.txt' loses its space: 3 deleted files read as 4 (alpha.txt, beta.txt, gamma.txt, lpha.txt) and 1 changed beta.txt as eta.txt. Use git diff --name-only -z HEAD (no status letters, no quoting) and test exact names and counts, one changed and three deleted. (2) Files only CHANGED, none missing, HEAD right: rebuild and run once more as now, but if the step fails again judge it as an ordinary failure and say which tracked files the step changes. Otherwise a branch whose failing test rewrites a tracked file is told hug land again for ever. Emptied = files missing, folder gone or HEAD elsewhere. (3) localShards also runs in the folder and is not guarded: it would still blame the branch. Guard it, with a test. (4) A GREEN step is no evidence when files were missing at its end or the folder was rebuilt under it: go test ./... passes over packages that are gone. Run it once more too, with a test. (5) Evidence, since the cause is unknown: the second run truncates the first run's log, so keep the first beside it (name it in the folder log); give lsof and ls a 10 s limit; do not say 'emptied twice' when it was once and the rebuild failed.
crab read 77883be77: the five changes are in and tested, good. Left, small: (6) A rebuild by one check while the other runs must not count as that check's attempt. Now: pretest fails while the macOS run has rewritten a tracked file, pretest rebuilds and runs again; then the macOS run ends red with a changed file and rebuilds under pretest's second run, and pretest reports 'emptied twice', hug land again, on every land of that branch. When the folder was rebuilt under a run and is whole, run again without counting it; each check rebuilds at most once, so it ends. Test it with two guards on one folder. (7) guardLogged reads fd.lastLost without the lock, and say is now called from the checks' goroutines: Ubuntu's CI runs with -race, so run your new tests with go test -race and fix what it finds. (8) The comment at the top of folder.go still says a changed file is never the branch's problem; guard and inspect are used by tests only, so drop them or call the real ones.
crab ran 77883be77's tests with -race -count=3 beside other work: no data race, but TestLandEmptiedReplayFolderIsRebuiltAndLands/gone is red 3 of 3, and it is a real hole, not a slow test. (9) While the folder is gone or being rebuilt, the land itself still asks GitHub from it: 'gh could not read CI run 701 3 times: chdir .../hug-land/replay: no such file or directory', and the land stops. Rule: only the local checks run in the replay folder; every gh and git call the land makes while they run (waitCI, cancelRun, cancelSuperseded, the second look in macDecide, run download, note and step writes) runs from the common folder or the main checkout, which stay. Check that gh finds the repository from the one you choose. Log that shows it: /Users/jhf/.jcode/scratch/crab-nc3z5e-race.log. Done when that test is green 5 times in a row with -race.
crab read your uncommitted work for points 6 to 9: right, and reading ci.yml from the commit was a good find. gh works from .git (I ran it). Two points left. (10) Your mutant M9 (gh from the replay again) left the test GREEN: the /gone test hits the window only on a slow machine. Make it certain: the fake gh notes its working folder on each call, and the test wants none of them under hug-land/replay. Red without the fix, green with it. (11) promote still fetches, reads and pushes main from the replay folder, and lr.stop runs only after it: when GitHub is green while the macOS run here is still going, a folder emptied or rebuilt then makes the push fail. Give promote ctl too, covered by the same kind of check for git if it is cheap. Then one scripts/pretest and review; no second -race run of all of cli, only of your own tests and ./internal/land.
octopus: e368b833f (rebased on origin/main, pushed to nc3z5e only). Points 6-11: (6) TestFolderRebuildUnderAnotherChecksRunIsNotItsAttempt; (7) lastLost field dropped, judge returns the verdict under the lock; (8) header comment rewritten, guard/inspect wrappers dropped (tests call guardLogged/inspectDamage); (9)+(11) finish runs waitCI, macDecide, localRed, localShards' gh and promote from ctl=.git (common), cancelSuperseded from common, ci.yml read by git show SHA:path; shards command still runs in the replay. (10) fake gh logs $PWD to fake/cwds, the test wants none under hug-land/replay: mutant ctl:=wt gives red on both subtests, restored green. Evidence: go test -race -count=5 of TestLandEmptied|TestLandGreenStep|TestLandStepThat|TestLandMacRedWithFolder ok; go test -race ./internal/land ok; scripts/pretest > /tmp/octopus-pretest.txt exit=0. Mutants earlier (all red on the named test): deleted-as-changed -> TestFolderInspectNamesExactFilesAndCounts; green over damage accepted -> TestLandGreenStepOverAnEmptiedFolderRunsAgain; shards unguarded -> TestLandEmptiedFolderUnderTheShardsCheckIsRebuilt; first log not kept -> TestLandEmptiedFolderKeepsTheFirstRunsLog; changed-only second failure as emptied -> TestLandStepThatChangesATrackedFileIsJudgedOrdinary; rebuild failure says twice -> TestFolderRebuildFailureIsNotEmptiedTwice; under-rebuild counted -> TestFolderRebuildUnderAnother... NOT covered: promote from ctl has no test (a git push from a gone folder; the mutant survives); the 10 s limit on ls/lsof has no test; the full ./internal/cli -race run timed out at 600s once on this machine (not rerun, per crab). To find who empties the folder next time the land logs ls -la of the folder and parent plus lsof -d cwd under the parent, in hug-land/folder-SHA.log. Not run: CI (not asked).
check 1: TestLandEmptiedReplayFolderIsRebuiltAndLands (emptied, gone), TestLandEmptiedFolderUnderTheShardsCheckIsRebuilt, TestLandGreenStepOverAnEmptiedFolderRunsAgain; e368b833f, -race -count=5 ok, pretest exit=0
check 2: TestLandMacRedWithFolderWholeRunsOnce: ran once, refused as before; TestLandStepThatChangesATrackedFileIsJudgedOrdinary
check 3: TestLandEmptiedTwiceStopsNamingTheFolder: fix: hug land ID, no branch change, CI run not cancelled; TestFolderRebuildFailureIsNotEmptiedTwice
hug land (crab): step: replayed e368b833f04613431ab835aa608bf9de8ad86313 as a5860bd37f2b1024bbd5e2edae65eced6260861d onto origin/main c0c2910c27a7b826bd76c690c6791030f9183fe3
hug land (crab): step: pushed a5860bd37f2b1024bbd5e2edae65eced6260861d to ci/rcsaf2-nc3z5e-land
hug land (crab): step: CI run 51262151873 on a5860bd37f2b1024bbd5e2edae65eced6260861d
hug land (crab): step: local green a5860bd37f2b1024bbd5e2edae65eced6260861d extras
hug land (crab): not landed: batch rcsaf2, nc3z5e: CI run 51262151873 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of rcsaf2 nc3z5e, push it, then hug land rcsaf2 nc3z5e   (a red job is never rerun)
crab: the land with rcsaf2 was red, run 51262151873 ubuntu 3/4: a data race, waitCI and the folder guard wrote the land's lines to one buffer at the same time (point 7 of my review; neither octopus' -race run nor mine hit the window). Fixed by crab on the branch: say lets one line out at a time, TestSayCallsOutOneAtATime counts overlapping calls (39 before, 0 after). rcsaf2 lands without waiting for it.
hug land (crab): step: replayed e6ff44e2fe3e622b231d2ea53421b5f50891fe6b as 38bcacaf800dee24c74a18ce465c22e10e2041cf onto origin/main f310613f89d8abf746cbfd899cdadcd872d9b95d
hug land (crab): step: pushed b5745b4f549d8b0b0f2993660688b5f61535e227 to ci/nc3z5e-fk62dv-land
hug land (crab): step: CI run 51269337034 on b5745b4f549d8b0b0f2993660688b5f61535e227
hug land (crab): step: local green b5745b4f549d8b0b0f2993660688b5f61535e227 extras
hug land (crab): step: local green b5745b4f549d8b0b0f2993660688b5f61535e227 macos
landed ae102ff on main 2026-12-23: Tests first: a land whose replay folder was emptied (nc3z5e)
landed 0185dc5 on main 2026-12-23: hug land: an emptied replay folder is the land's problem: rebuild, run the step…
landed 06615ab on main 2026-12-23: Tests first for crab's five changes on the emptied replay folder (nc3z5e)
landed 92a4370 on main 2026-12-23: hug land: crab's five changes on the emptied replay folder (nc3z5e)
landed 02ccadc on main 2026-12-23: hug land: other checks' rebuild is not an attempt; gh, git and promote run from…
landed e6ff44e on main 2026-12-23: hug land: one line out at a time; the local checks speak from their own…
landed 38bcaca on main 2026-12-23: Land nc3z5e on main (nc3z5e)
hug land (crab): on main 38bcacaf800dee24c74a18ce465c22e10e2041cf (CI RUN 51269337034 18/18)
Reflection (open, 2026-12-23, crab): The race came from two checks speaking at once; Ubuntu's -race run found it, my own land tests ran without -race. Run ./huginn/internal/land with -race before approving code that starts goroutines.
shipped in v2612.0.28 (ae102ff)
## History
- 2026-12-23T00:48 todo -> doing/active (take)
- 2026-12-23T01:58 doing/active -> doing/review (review)
- 2026-12-23T01:58 answered review, by crab, for octopus (doing/review -> doing/active):
  > review by crab
  APPROVE e368b833f04613431ab835aa608bf9de8ad86313 read whole at four stages: the land judges its folder before it judges a branch, rebuilds and reruns once, another check's rebuild does not count, and nothing of the land itself runs in the folder that can vanish. Known gap, accepted: the push to main from the common folder has no test of its own. Tick checks 1 to 3 with the test names; the land is mine.
- 2026-12-23T01:58 answer 1 delivered to octopus (01a2a13a-6b22-7469-b40d-9b54e3f28dc9): hug's PiG extension, pid 48842
- 2026-12-23T01:58 octopus read the answer: hug task check nc3z5e 1 "TestLandEmptiedReplayFolderIsRebuiltAndLands (emptied, gone), TestLandEmptiedFolderUnderTheShardsCheckIsRebuilt, TestLa…"
- 2026-12-23T01:58 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T01:58 doing/active -> doing/review (review: octopus ticked the last own check)
- 2026-12-23T01:58 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T01:58 answered review, by crab, for octopus (doing/review -> doing/active):
  > review by crab
  APPROVE e368b833f04613431ab835aa608bf9de8ad86313 as before; checks 1 to 3 are ticked with the right tests.
- 2026-12-23T01:58 answer 2 delivered to octopus (01a2a13a-6b22-7469-b40d-9b54e3f28dc9): hug's PiG extension, pid 48842
- 2026-12-23T01:58 outcome 1 acknowledged by crab
- 2026-12-23T01:58 review 2 acknowledged by crab
- 2026-12-23T01:59 handed to crab: octopus's session went silent (last seen 2026-12-09 15:34)
- 2026-12-23T02:18 doing/active -> doing/review (review)
- 2026-12-23T02:18 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE e6ff44e2fe3e622b231d2ea53421b5f50891fe6b the approved e368b833f rebased on main, plus one commit of mine: lines go out one at a time (the data race of CI run 51262151873). Red test first; ./internal/land and the folder tests of cli green under -race, 6 times over.
- 2026-12-23T03:11 doing/active -> done (done); was doing_since: 2026-12-23T00:48
