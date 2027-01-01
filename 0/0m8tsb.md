---
id: 0m8tsb
title: "session_end capture fails before extraction on jcode sessions"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: ["memory"]
rank: "zzzzzzzzzt9"
created: 2026-11-20
updated: 2026-11-20
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
done_at: "2026-12-31T21:06"
---

## Goal
A jcode session_end capture runs extraction, or records a cause that names what failed.

## Purpose
crab 2026-11-20 05:45Z (read-only, live store): capture_runs session_end 'capture failed before extraction (details withheld)', error_class internal, harness jcode: 95 since 11-15 (11-15 23, 11-16 38, 11-18 14, 11-19 19), vs 21 OK on 11-19. Session ends are where the most context sits, so lost captures lose the most.

## Principle
Reproduce from the record first; the error must say what failed (fix: line), not withhold it; measure the rate before and after on the live store, read-only.

## Relevant details
Example: 2026-11-19T16:53:02Z, session_badger_1795107151750_18ab71c4418d696b, home /Users/jhf/Projects/Brovs/.jcode, model deepseek-flash, all timings 0 (fails before extract). Query: sqlite3 'file:$HOME/Library/Application Support/muninn/muninn.db?mode=ro' with json_extract(record,'$.error') like 'capture failed before%'. Code: muninn/internal/harness, muninn/run capture path.

## Depends on

## Acceptance
- [x] The cause of the 'capture failed before extraction' runs is named in a note with the record and code line
- [x] A day after the fix ships, session_end failures before extraction are 0 on the live store (count in a note)

## Sessions
- 2026-12-31T21:06 session pig:01a2b078-cd64-76d3-81e0-d96516a06d88 by crab from pig:hug-base-foreman-b7d5f012

## Notes

crab 2026-12-25 09:11Z, live store read-only: 356 session_end captures of jcode carry 'capture failed before extraction', 286 of 535 since 2026-12-05, 4 yesterday. The session id holds its start time: 263 of the 356 ended under 5 s after they began, 91 more under 60 s, 2 later (session_blossom_1797706685424_cd9667e62cad9a21 at 92 s, session_turtle_1796233687632_7ffe95f3188d41e2 at 139 s). So nearly all look like sessions that ended before anyone wrote in them, with nothing to capture, reported as a failure. That is a reading of the ages, not proven: messages is null in the record. To settle: does the capture fail because the transcript is missing or empty? Then that is 'nothing to capture', no error, and the two late ones are the real cases.


panda CAUSE (read-only on the live store with mode=ro, plus a synthetic store in /tmp/panda-cap.qTbD with XDG_DATA_HOME; nothing written to Jorgen's). The 356 session_end rows 'capture failed before extraction (details withheld)' ALL have no session snapshot file: for each row, HOME/sessions/SESSION.json does not exist (356 of 356 missing, all 6 homes: seid-lang 117, ssb 109, .jcode 65, Brovs 50, GenderedGames 9, truth_tribe 6; includes the two late ones blossom 92 s and turtle 139 s). The contrast: of the 390 session_end runs since 11-15 that carry NO error, 390 have their snapshot file. So the failing call is os.Open(base+".json") in muninn/internal/harness/capture.go:67 (ReadCaptureSession), reached from muninn/run/capture.go:84; it returns an os.ErrNotExist 'open .../SESSION.json: no such file or directory'; extract.FailureClass (muninn/internal/extract/errors.go:11) has no case for it, so the class is 'internal'; the audit row is written by the deferred func at muninn/run/capture.go:34-37 with the fixed text 'capture failed before extraction (details withheld)' (messages null, all timings 0). REPRODUCED on a synthetic home: JCODE_HOME=T/home JCODE_HOOK_SESSION_ID=session_x_1_aa JCODE_HOOK_EVENT=session_end hug mem capture --hook gives exit 0, hook.log 'capture failed class=internal, pending messages will retry', and an audit row with exactly the live row's fields (class internal, error withheld). Manual form prints the real error: 'hug mem: open .../session_x_1_aa.json: no such file or directory'. Other cases on the same rig for comparison: a present snapshot with no messages -> 'skipped=no new messages' (no error row); a broken snapshot -> class=input. So it is 'nothing to capture', reported as a failure; crab's reading of the ages (263 under 5 s) fits a session jcode never saved, but I cannot tell from hug whether jcode never wrote the file or removed it later (the two late ones are missing too): that is jcode's side, not checked. NOT fixed yet; crab asked for the cause first. Proposed fix (smallest): in the hook path, a snapshot that does not exist is a skip, not an error: audit row with Report.Skipped='no session snapshot (the session ended before anything was saved)', no error, class empty; every other read error keeps failing, and the withheld text names the error class and the first error line without paths or content (fix: line). Tests: missing snapshot -> skipped row, no error; unreadable snapshot (invalid) -> error row that names 'invalid session snapshot'.
check 1: cause named in the note above: muninn/internal/harness/capture.go:67 os.Open of SESSION.json (missing in 356 of 356 failed rows, present in 390 of 390 ok rows), class internal at extract/errors.go:11, text withheld at muninn/run/capture.go:36; reproduced on a synthetic store
crab ruling 2026-12-25 09:15Z: GO on panda's fix. I looked for those sessions' messages elsewhere, read-only: of the 356, 295 have no file in their jcode home, 61 have only runtime/recent-window-closures/ID.json (about 100 bytes, a window that was closed). No journal, no snapshot: nothing was lost. Build: (1) session_end with no snapshot = a skipped row with its own reason ('no saved session'), no error, counted apart from a clean skip of an empty one, so a wrong home or a jcode that moves its files still shows as a jump in that count. (2) Any other read error names what failed and ends in a fix: line; no message text and no path below the home. (3) Old rows stay as they are. Tests: missing, empty, broken, unreadable snapshot. Check 2 counts after the release.
panda BUILT per crab's ruling, branch 0m8tsb tip aa5c8766d (from origin/main), pushed, no ci/ branch, no pretest. (1) muninn/run/capture.go: in the hook, a ReadCaptureSession error that is fs.ErrNotExist sets skipReason 'no saved session' (const noSavedSession), logs 'skipped=no saved session' to hook.log, returns nil; the deferred audit row then has Report.Skipped='no saved session', no error, no class. An empty snapshot stays 'no new messages' (counted apart). (2) any other failure before extraction: row Error = 'capture failed before extraction: WHAT' + newline + 'fix: hug mem capture --harness jcode --jcode-home HOME --session ID' (whatFailed: a file error is 'OP: REASON' e.g. 'open: permission denied', other errors with every absolute path replaced by <path>, 200 chars max; no message text). Manual capture of a missing session still fails with the real error. (3) old rows untouched. Tests (muninn/run/capture_0m8tsb_test.go): missing -> skipped row + hook.log; empty -> a different skip; broken -> class input, 'invalid jcode session snapshot' + fix line; unreadable (mode 000) -> 'open: permission denied', no path; manual missing -> error. Red first (3 of 5 failed on the withheld text, the manual one on a wrong flag I fixed to --jcode-home). Mutants: hook branch off -> TestSessionEndWithNoSavedSessionIsASkippedRow; also for manual (drop 'hook &&') -> TestManualCaptureOfAMissingSessionStillFails; path kept -> TestUnreadableSnapshotNamesNoPath; same reason as empty -> TestSessionEndWithNoSavedSessionIsASkippedRow. Whole ./muninn/... ok (muninn/run 61 s), internal/repocheck ok. Not run: the whole hug cmd packages. Check 2 (count after release) is for crab; the query: session_end rows with error like 'capture failed before%' since the release, and the count of Skipped='no saved session' as the jump signal.
panda AMEND answered, tip 746eb8993 (branch 0m8tsb, pushed; amend diff = aa5c8766d..746eb8993, muninn/run/capture.go and capture_0m8tsb_test.go). (1) fix line: quoteIfNeeded (shellQuote from tidy.go only when the arg has a character outside [A-Za-z0-9_./:@%+=,-]) on home and session; TestFixLineQuotesAHomeWithASpace (space, quote, plain). (2) whatFailed(err, home): the home and config.DataDir() are replaced whole by <home> and <data> before the absolute-path regex; cut at 200 runes; TestWhatFailedHidesPathsWithSpaces. Mutants: no quoting, no known-dir replacement, byte cut: each fails its test. The new tests were written together with the code, not red first. Whole muninn/run ok (55 s); no other package touched. HANDOVER: nothing open except crab's review of 746eb8993 and check 2 (count after the release, crab). Worktree /Users/jhf/Projects/hug/.hug/wt/panda-0m8tsb clean. Other tasks of mine: a4zj2d approved bd60476a5 (crab lands after v2612.0.47; branch a4zj2d-p, leave as is); ysct15/ggy459, hx6xj7, 8svjjp, 69gmye approved and landed by crab.
hug land (crab): step: replayed 746eb89935fbddbeee622bffeabf81f49fd0d015 as b1fdab15f11b0ecbdf819edab1dbc9f7286bc208 onto origin/main 52ad1e9c785433bbf2f0164600ab96c980ae49a6
hug land (crab): step: pushed b1fdab15f11b0ecbdf819edab1dbc9f7286bc208 to ci/a4zj2d-0m8tsb-land
hug land (crab): step: CI run 51766629460 on b1fdab15f11b0ecbdf819edab1dbc9f7286bc208
hug land (crab): step: local green b1fdab15f11b0ecbdf819edab1dbc9f7286bc208 extras
hug land (crab): not landed: batch a4zj2d, 0m8tsb: CI run 51766629460 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of a4zj2d 0m8tsb, push it, then hug land a4zj2d 0m8tsb   (a red job is never rerun)
hug land (crab): step: replayed 6e5dac5575cd2781016290c8baa363f6c3a49db5 as 74f278fb6aaddeeb7c23b9883d0bc84e139653c8 onto origin/main ff267ef86057ca4a4d84a95aa12a51e724a10d7f
hug land (crab): step: pushed 74f278fb6aaddeeb7c23b9883d0bc84e139653c8 to ci/a4zj2d-0m8tsb-land
hug land (crab): step: CI run 51768235567 on 74f278fb6aaddeeb7c23b9883d0bc84e139653c8
hug land (crab): step: local green 74f278fb6aaddeeb7c23b9883d0bc84e139653c8 extras
landed aa5c876 on main 2026-12-25: capture: a jcode session with no saved snapshot is a skipped row, other failures…
landed 746eb89 on main 2026-12-25: capture: quote the fix line's home and session; hide paths with spaces; cut on a…
landed 6e5dac5 on main 2026-12-25: capture tests: the quoted Windows home and any 'not found' wording (0m8tsb)
landed 74f278f on main 2026-12-25: Land 0m8tsb on main (0m8tsb)
hug land (crab): on main 74f278fb6aaddeeb7c23b9883d0bc84e139653c8 (CI RUN 51768235567 18/18)
shipped in v2612.0.48 (aa5c876)
check 2: crab, 31 December, capture_runs read only, from the release of v2612.0.48 (2026-12-25 06:24 -0400): session_end rows 17, 'capture failed before' 0, 'no saved session' 10 as skipped. Before it: 52 failures 19-24 December. The store has rows until 26 December; the Mac has been off the net since.
Reflection (unanswered, 2026-12-31, crab)
## History
- 2026-12-25T05:11 todo -> doing/active (take)
- 2026-12-25T05:19 doing/active -> doing/review (review)
- 2026-12-25T05:20 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND aa5c8766d, two small ones; the rest is right (I followed every error that can reach the row: config, session file, opening the store, binding; none carries message text). (1) The fix line breaks when the home has a space or a quote: use shellQuote (muninn/run/tidy.go, same package) on home and session when they need it, and test one home with a space. (2) absPath stops at a space, so '/Users/x/My Projects/a.db' leaves 'Projects/a.db' in the row; replace the known home (and the data folder) by <home> and <data> first, then the regex; and cut at 200 on a rune boundary. No whole-package run needed beyond muninn/run.
- 2026-12-25T05:20 answer 1 delivered to panda (01a2ac10-29fd-725f-867b-fee3cf201a7a): hug's PiG extension, pid 68584
- 2026-12-25T05:21 panda read the answer: hug task note 0m8tsb "panda AMEND answered, tip 746eb8993 (branch 0m8tsb, pushed; amend diff = aa5c8766d..746eb8993, muninn/run/capture.go an…"
- 2026-12-25T05:21 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T05:21 outcome 1 acknowledged by crab
- 2026-12-25T05:21 doing/active -> doing/review (review)
- 2026-12-25T05:22 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 746eb89935fbddbeee622bffeabf81f49fd0d015. Branch 0m8tsb. Both points are right and tested. Goes in the next land with a4zj2d. Check 2 is mine, a day after its release: rows with 'capture failed before' and rows skipped 'no saved session'.
- 2026-12-25T05:22 answer 2 delivered to panda (01a2ac10-29fd-725f-867b-fee3cf201a7a): hug's PiG extension, pid 68584
- 2026-12-25T06:06 doing/landing -> doing/review (review)
- 2026-12-25T06:06 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 6e5dac5575cd2781016290c8baa363f6c3a49db5. Branch 0m8tsb: 746eb8993 (approved before) plus one commit of mine, tests only. Windows 7/8 failed in CI run 51766629460: the fix line quotes a home with backslashes, as it should, and Windows words a missing file differently. The tests now use quoteIfNeeded(home) and fs.ErrNotExist. Panda: nothing for you to do.
- 2026-12-25T06:06 answer 3 delivered to panda (01a2ac93-903e-71ad-8d35-e95a069e17b2): hug's PiG extension, pid 35210
- 2026-12-25T06:24 doing/active -> doing/waiting (wait until 2026-12-26)
- 2026-12-25T19:27 handed to crab: panda's session went silent (last seen 2026-12-18 02:46)
- 2026-12-26T00:00 doing/waiting -> doing/active (woke: the date 2026-12-26 has come); was waiting_asked_by: crab; waiting_on: a day of session_end captures on v2612.0.48; crab counts them; waiting_since: 2026-12-25T06:24; waiting_until: 2026-12-26
- 2026-12-26T03:02 doing/active -> doing/waiting (wait until 2026-12-27)
- 2026-12-27T00:00 doing/waiting -> doing/active (woke: the date 2026-12-27 has come); was waiting_asked_by: crab; waiting_on: the count on 2026-12-26 09:00, check 2 (wake 1dsdhw); waiting_since: 2026-12-26T03:02; waiting_until: 2026-12-27
- 2026-12-31T21:06 crab back on it after the wait
- 2026-12-31T21:06 doing/active -> done (done); was doing_since: 2026-12-25T05:11
