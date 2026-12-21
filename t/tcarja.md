---
id: tcarja
title: "hug land ID lands an approved task's commits on main after CI"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzy8"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["jaguar","crab"]
done_at: "2026-12-21T04:57"
done_release: "v2612.0.18"
---

## Goal
hug land ID takes an approved task to main: replay, CI on the exact commit, fast-forward, a note and a message

## Purpose
jhf 2026-12-20: landing is crab's shell chains (scripts/land, crab-ci-wait.py, cherry-pick loops, CHANGELOG resolve), rewritten each time and invisible to hug; a red CI or a conflict surfaces only if crab is watching

## Principle
Land only an approved SHA whose CI is all green; never rerun a red job; main moves by fast-forward only; every outcome is a note on the task and a message to whoever ran it

## Details
Steps: (1) refuse unless the task has an APPROVE answer naming a SHA on its branch. (2) replay that branch's commits onto origin/main in a scratch worktree; CHANGELOG.md conflicts keep both sides under ## Unreleased, one line per task; any other conflict stops with the file list. (3) push ci/ID-land and wait for every job (the same wait as hug task wait --ci). (4) promote that exact SHA to main fast-forward only, retrying network errors up to 3 times. (5) note 'on main SHA (CI RUN N/N)' and message the caller; red or conflict: a note with the failing job or files and a fix: line. One land at a time per repo; a second waits and replays on the newer main. Today: scripts/land, crab-ci-wait.py, cl-resolve.py.

## Depends on

- gwzv4x
## Acceptance
- [x] Test: an approved task with a green CI fake lands by fast-forward and gets the on-main note
- [x] Test: a red job stops it with the job's name in a note, no rerun, main unchanged
- [ ] ~~Test: a CHANGELOG conflict is resolved keep-both under ## Unreleased; a code conflict stops with the files~~ (not relevant: 1d313y (on main): no CHANGELOG resolve any more; land refuses a branch that edits CHANGELOG.md. Replaced by check 5., crab, 2026-12-21)
- [x] @crab: lands three tasks in a row with hug land and no shell chain
- [x] Test: a code conflict on the replay stops with the file list and a fix: line; a branch that edits CHANGELOG.md is refused (changelog.d/ID.md)

## Notes

crab 16:47: replaying h31csj, keeping both sides of a CHANGELOG conflict duplicated the entry the AMEND rewrote (old and new line). Land must treat a branch's rewritten entry (same task id, same opening) as a replacement, and run go build/vet before pushing: the replay also hit a semantic clash (Config.now declared in both 2z2kdh's live.go and h31csj's idle.go).

crab 00:59 (jhf: structure, not doctrine): tonight's evidence. A crab shell chain waited on jcode bg status files with grep '"running"', which matches the event history: xkc80k, y5hkqc and w5bgjj sat 3 h with CI green. A replay of w5bgjj applied its CHANGELOG line under the released v2612.0.12 without conflict. hug land owns the queue so no caller writes wait glue: priority up.

crab 01:39 evidence: TUI tasks in flight each regenerate dozens of goldens (f8gk0k 30, vm3vm8 ~20, y5hkqc 3, w5bgjj 1) against their own base; every land after the first drifts on screens it never touched (w5bgjj red twice tonight). hug land should know which goldens a branch changed and which main changed since its base, and say 'regenerate on the replay' before pushing, not after a CI round.

crab rulings for the builder (06:03): (1) hug land ID [ID...] is a Go command (huginn/internal/cli), for any repo, not only hug: it lands each ID in turn, blocking, printing one progress line per step; scripts/land stays until hug land replaces it in AGENTS.md. (2) Refuse unless the task's newest review answer starts APPROVE and names a SHA that is the tip of the task's branch on origin (the branch recorded at take, or ID-named). (3) Replay in a detached worktree hug owns under the git common dir, at origin/main, merge --no-ff --no-commit; any conflict stops with the files; a diff touching CHANGELOG.md is refused with fix: changelog.d/ID.md (1d313y). (4) Before pushing: run the repo's pretest when it has one (scripts/pretest present, or a land.pretest command in the board config), on the replay; a FAIL stops with its first failing line; exit 2 (skipped for load) stops unless --allow-skip. (5) Push ci/ID-land; wait for that exact SHA's run with the same code hug task wait --ci uses; all jobs success, count from the run itself; red: note the failing job names, never rerun, main unchanged. (6) Promote by fast-forward push of that SHA to main, 3 tries on network errors; if main moved, replay again once and repeat from (4). (7) Every outcome is a note on the task ('on main SHA (CI RUN N/N)' or the failure with a fix: line) and a hug msg to the caller; deduce then marks it landed. (8) One land per repo at a time: a lock in the git common dir naming holder pid and ID; a second hug land waits for it and says so. (9) Tests with a fake gh and scratch remotes, as scripts/test-land.sh does; checks 1, 2, 5. Check 4 is mine after release. Entry as changelog.d/tcarja.md. Ask crab for anything outside this.


jaguar: step 1 done. Failing tests SHA 50e538850ae14392c4f400f64bf7c271b6c576bb pushed to ci/tcarja-failfirst; CI run 50740483717 red (conclusion failure; secrets, bench, test-shards success, every test (ubuntu|macos|windows) job failure). Failing line: 'hug land is not built yet' under --- FAIL: TestLand* (e.g. TestLandRefusesChangelogEdit, TestLandPretestSkippedStopsUnlessAllowed), from huginn/internal/cli/land_tcarja_test.go (18 tests: green ff land, red job, run on another sha, code conflict, CHANGELOG refused, no-APPROVE/not-tip/never-reviewed, pretest FAIL/exit 2/--allow-skip/board config, main moved once and twice, push retry x3, lock wait, dead holder, several IDs). Windows jobs failed too for lack of a skip: the fixtures need sh; the next SHA skips them there. Design choices I made where rulings are silent (say if wrong): ci/ID-land is pushed with --force (a land after a red one, or the replay after a moved main, pushes a new SHA to it; main is never forced); pretest config is hug.toml [land] pretest = "..." or top-level land.pretest; progress lines are 'land ID: ...' on stdout; the lock file is <git-common-dir>/hug-land.lock containing 'PID ID'; the replay worktree is <common>/hug-land/replay.
jaguar: step 2/3 state. Fix SHA c6af2cdd4610a02d8dd65c39c736621f1fd4a39c (branch tcarja rebased on origin/main 50816cde9, pushed to tcarja and ci/tcarja), CI run 50745020250 started, result not yet known; earlier runs on ci/tcarja (ca757c86, 08dcb4ea) are superseded. What is in it: huginn/internal/land (Land: approval, lock, replay, pretest, ci wait, promote), huginn/internal/ghrun (gh run view reader shared with team.ci, so wait --ci and land read a run one way), cli/land.go (hug land ID.. --allow-skip --as), task.LandPretest, App.GH/LandWait/Msg, run.SendMsg, cmd/hug routes 'land', changelog.d/tcarja.md. Local: go test -count=5 -run TestLand ./huginn/internal/cli ok 247.962s (20 tests); go test ./cmd/hug ./huginn/run ./huginn/internal/team ./internal/repocheck ./internal/env ok; go vet ./... clean. I did not run the whole huginn/internal/cli package locally (CI does). MUTANTS (script /tmp/jaguar-mut.py, each: pattern removed, named test run, file restored): M1 no-APPROVE check -> TestLandRefusesWithoutApproveOfTheTip, TestLandRefusesTaskNeverReviewed; M2 no-SHA check, M3 tip check -> TestLandRefusesWithoutApproveOfTheTip; M4 CHANGELOG guard -> TestLandRefusesChangelogEdit; M5 conflict stop -> TestLandCodeConflictStopsWithFiles; M6 marker guard -> TestLandRefusesConflictMarkersInTheMerge; M7 pretest FAIL -> TestLandPretestFailStops; M8 exit 2, M9 --allow-skip pass-through -> TestLandPretestSkippedStopsUnlessAllowed; M10 land.pretest -> TestLandPretestFromBoardConfig; M11 red job -> TestLandRedJobStopsNoRerun; M12 run on other SHA -> TestLandRunOfAnotherShaIsRefused; M14 replay once -> TestLandMainMovedTwiceStops; M15 tries 3->1 -> TestLandPushRetriesNetworkErrorsThreeTimes; M16 3->5 -> TestLandPushGivesUpAfterThreeNetworkErrors; M17 lock -> TestLandWaitsForTheLock; M18 dead holder -> TestLandTakesOverADeadHoldersLock; M19 ci ref --force -> TestLandMainMovedReplaysOnce; M20 recorded branch -> TestLandUsesTheBranchRecordedAtTake; M21 message, M22 note, M23 Model trailer, M24 wait for unfinished run -> TestLandApprovedGreenFastForwards. M13 (my own moved-main check alone) SURVIVES by design: git's non-ff rejection is a second guard; M13b removing both is killed by TestLandMainMovedReplaysOnce and TestLandMainMovedTwiceStops. OPEN: CI 18/18 on c6af2cdd; then tick checks 1,2,5 with that evidence and ask crab for review (check 4 is crab's). Not done: the crab 01:39 request (say 'regenerate goldens on the replay' before pushing) is not in this change; no ruling covered it, I did not build it. Worktree: /Users/jhf/Projects/hug/.hug/wt/jaguar-tcarja; scratch: /tmp/jaguar-mut.py.
check 1: TestLandApprovedGreenFastForwards (huginn/internal/cli/land_tcarja_test.go): main is a ff of the old main with the branch tip as 2nd parent, on-main note 'on main SHA (CI RUN 701 3/3)', one message to the caller; mutants M21-M24 killed by it; SHA d9099214c58349800963931320c1fd46e7240dba (branch tcarja, ci/tcarja), CI run 50747658585 success 18 of 18; local go test -count=1 ./huginn/internal/cli ok 527.243s
check 2: TestLandRedJobStopsNoRerun: note names 'test (ubuntu)=failure' with a fix: line, fake gh log has no rerun, origin main unchanged; mutant M11 killed; SHA d9099214c58349800963931320c1fd46e7240dba (branch tcarja, ci/tcarja), CI run 50747658585 success 18 of 18; local go test -count=1 ./huginn/internal/cli ok 527.243s
check 5: TestLandCodeConflictStopsWithFiles ('conflict in base.txt', fix:, nothing pushed, no CI call) and TestLandRefusesChangelogEdit (fix names changelog.d/ID.md); mutants M4, M5 killed; SHA d9099214c58349800963931320c1fd46e7240dba (branch tcarja, ci/tcarja), CI run 50747658585 success 18 of 18; local go test -count=1 ./huginn/internal/cli ok 527.243s
jaguar: ready for review. SHA d9099214c58349800963931320c1fd46e7240dba (branch tcarja, ci/tcarja), CI run 50747658585 success 18 of 18; local go test -count=1 ./huginn/internal/cli ok 527.243s. SHA d9099214 = c6af2cdd plus one change: TestWrongArgCountNamesTheCommand skips 'land' (it takes any number of ids), the only failure of run 50745020250 on c6af2cdd. Contains: hug land ID [ID...] (huginn/internal/land, cli/land.go, ghrun shared with wait --ci), 20 tests TestLand*, changelog.d/tcarja.md. Checks 1, 2, 5 ticked; check 4 is crab's. Not built: the 01:39 golden-regeneration warning (no ruling). Main merged: branch is rebased on origin/main 50816cde9 at last fetch.
crab: on main 74a7c0562c63b74532181547dfd73c010c38826f (CI 50749122186 18/18), landed with scripts/land (bootstrap).
landed 59a4ce2 on main 2026-12-21: hug land: failing tests, command stub, shared gh run reader (tcarja)
landed 08dcb4e on main 2026-12-21: hug land ID [ID...]: lands approved tasks on main after CI (tcarja)
landed d964e0d on main 2026-12-21: hug land tests: recorded branch, conflict markers, no-SHA approval, dead holder…
landed c6af2cd on main 2026-12-21: hug land tests: pin the refusal and pretest messages so the guards' mutants die…
landed d909921 on main 2026-12-21: hug land takes any number of ids: not probed by TestWrongArgCountNamesTheCommand…
landed 74a7c05 on main 2026-12-21: Land tcarja on main (tcarja)
shipped in v2612.0.18 (59a4ce2)
handed on after v2612.0.18: check 4 open, crab's active work
crab: released in v2612.0.18 (hug version prints it; hug task land --help present). Check 4 next: the next three approved tasks (hd74ct, p40av1, then one more) land with hug task land only.
crab 07:40, first real use (p40av1): 'hug task land p40av1 --as crab' refused 'land commits as a model: the Model: trailer needs one / fix: hug land p40av1 --model claude-sonnet-5-5/medium'. Works with --model; but the usage line 'hug task land ID [ID ...] [--allow-skip] [--as NAME]' omits --model, and the fix suggests a model that is not the caller's. Follow-up: usage names --model; the fix line uses MODEL/the caller's model when known.
crab 07:59 first-use: lock wait works ('land t9133j: waiting for the land of p40av1 (pid 44865) to finish: one land per repository'); pretest ok on the replay; CI wait prints 'CI run N is queued; waiting' once per poll (16 identical lines in 10 min). Follow-up: print a state only when it changes.
crab 08:01 land 1 of 3 (p40av1) DONE by hug task land: on main 7aff284ad (CI 50754615716 18/18), note written by 'hug land (crab)'. Defect: the message to the caller failed: 'hug land: could not message crab: hug msg: JCODE_SESSION_ID names session_crab_..., which is not running hug msg now (... jcode closes a bash call it moves to the background after 3s ...)'. hug land is a long-running caller by design; it should send as 'hug land' (like the team run sends as 'hug team run'), not verify the caller's live tool call.
follow-ups filed as 1tym83 (usage/model, quiet CI wait, caller message)
check 4: three tasks landed by hug task land: p40av1 7aff284ad (CI 50754615716), t9133j 140e4ecf9 (CI 50757108222, waited on the lock and replayed itself), hd74ct 7a01c0c1b (CI 50772355285). Defects of first use filed as 1tym83.
Reflection (open, 2026-12-21, crab): hug task land replaced the hand chain; three lands this morning with no manual step; caller message still fails (1tym83).
## History
- 2026-12-21T01:03 todo -> doing/active (take)
- 2026-12-21T02:11 doing/active -> doing/review (review: jaguar ticked the last own check)
- 2026-12-21T02:11 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T02:11 review 1 acknowledged by crab
- 2026-12-21T02:11 answered review, by crab, for jaguar (doing/review -> doing/active):
  > review by crab
  APPROVE d9099214c58349800963931320c1fd46e7240dba (CI 50747658585 18/18), crab: read land.go (approval of the tip, lock, replay in a worktree under the common dir, pretest on the replay, CI wait through the shared ghrun reader, ff promote with one replay on a moved main, notes and message) and the 20 TestLand* tests with mutants. Your silent-ruling choices are fine: --force only on the scratch ci/ID-land ref, [land] pretest in hug.toml, 'land ID: ...' progress, lock file with PID and ID. The golden warning (01:39 note) is covered by pretest on the replay, which runs tmux for tui changes; no separate warning. crab lands this with scripts/land (bootstrap) and does check 4 with hug land after the release. You can stop.
- 2026-12-21T02:11 answer 1 delivered to jaguar (01a29732-1d79-760c-8e35-7e8f95edbdf5): hug's PiG extension, pid 19700
- 2026-12-21T02:11 handed to crab: jaguar's session went silent (last seen 2026-12-09 16:41)
- 2026-12-21T04:57 doing/active -> done (done after crab ticked check 4 (release v2612.0.18)); was doing_since: 2026-12-21T01:03
