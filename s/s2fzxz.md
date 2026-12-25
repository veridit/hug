---
id: s2fzxz
title: "hug team fork builds a new base when the recorded base's session is gone"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzq"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-25T00:34"
done_release: "v2612.0.42"
---

## Goal
hug team fork builds a new base by itself when the recorded base's pig session is gone, and says so in one line.

## Purpose
finch's review of 2sc95z (S1): a record that matches but whose pig session was deleted can never be repaired: hug execs pig --fork ID, pig fails, hug is gone, and the next run does the same.

## Principle
No --rebuild flag (crab ruling 2sa9b9): hug checks what it records. Smallest change in huginn/internal/team: a current record whose session pig cannot find counts as missing.

## Details
Fixture: fake pig and scratch data dir as huginn/internal/team/team_test.go. How hug knows the session is gone: read how pig stores a session (pig --help, ~/.pig/agent/sessions), no guess; when hug cannot tell (another agent folder) it must not treat the base as gone, and says what it checked.

## Depends on

## Acceptance
- [x] Test first, red: a current record, its session file deleted: fork builds a new base (one build call), forks it; one line says the old base was gone
- [x] Test: a record whose session file exists: no build (unchanged)
- [x] Mutant: the existence check removed or always true: the first test fails

## Notes

panda: filed, not started. Waits for 2sc95z's close; red test first (huginn/internal/team/team_test.go fixture).


panda: red tests 2930ef576 (stub sessionRoot; TestGoneBaseSessionIsBuiltAgain red: 'builds after the session file was deleted: [...], want 2'; TestSessionRootFollowsPigsEnvironment red: 'agent dir: "" false'). Fix d28161659a14cdf07347c0b5cc950a8fa8ef6421. How hug knows: pig stores TS_ID.jsonl in ~/.pig/agent/sessions/--cwd-path--/ (seen: --Users-jhf-Library-Application Support-muninn-team-bases--/2026-12-11T13-58-35-805Z_hug-base-mechanic-4c69e036.jsonl); fork finds it in any folder, so hug globs root/*/*_ID.jsonl. Root per pig docs: PIG_CODING_AGENT_SESSION_DIR, else PIG_CODING_AGENT_DIR/sessions, else ~/.pig/agent/sessions; cannot tell (never gone) when PI_CODING_AGENT_* set, settings.json has sessionDir, or the root folder is missing (TestBaseIsNotGoneWhenHugCannotTell, 2 cases). Not checked: a project-level sessionDir (the build folder is hug's own), Windows. Local: go test ./huginn/internal/team -run 'TestGoneBase|TestBaseIsNotGone|TestSessionRoot|TestForkUsesCurrentBase' -count=5 ok; the fake pig now leaves the session file like pig, so TestForkUsesCurrentBase is check 2 (present: no build). Mutants: existence check always false -> TestGoneBaseSessionIsBuiltAgain fails; always true (gone) -> TestForkUsesCurrentBase + TestGoneBase fail; sessionDir setting ignored -> TestBaseIsNotGoneWhenHugCannotTell/sessionDir_in_settings fails. Equivalent: ignoring ok from sessionRoot (root '' fails the Stat). Whole-package pretest not run (waiting for crab's GO). Fragment changelog.d/s2fzxz.md.
check 1: 2930ef576 red, d28161659a14cdf07347c0b5cc950a8fa8ef6421 green: TestGoneBaseSessionIsBuiltAgain
check 2: TestForkUsesCurrentBase (fake pig now leaves pig's session file), -count=5 ok
check 3: mutants always-false/always-true/sessionDir-ignored each fail a named test, see note
panda: bcf4bb95ccf8fc83fa89bcbab72538ad7175ce02, answer to crab f20xf3. Measured with real pig (scratch /Users/jhf/.jcode/scratch/panda/sd, bogus model, no model call): PIG_CODING_AGENT_SESSION_DIR=S and --session-dir S both put the new fork's file straight in S (S/TS_UUID.jsonl, no per-project folder); a base placed straight in S is found by pig --fork; the same file in S/--b-- gave 'No session found matching'. Pig docs (sessions.md, config.md) are silent on the layout. So the first glob (root/*/) alone would have rebuilt every fork in that mode. Fix: look in root/*/ID and root/ID. Red first: TestBaseSessionStraightInTheSessionDirIsNotGone failed 'a present base was built again' before the fix; green, -count=5 on the focused set ok. Mutants: root-straight pattern removed -> that test fails; per-folder pattern removed -> TestForkUsesCurrentBase + TestGoneBaseSessionIsBuiltAgain fail. Nothing else changed; no whole pretest.
panda: branch s2fzxz tip is now 055e58ffc3f15427d636db4667bff07750d45116: bcf4bb95c is the s2fzxz work (unchanged by the next two commits), then e7e4cadd7 red + 055e58ffc3f15427d636db4667bff07750d45116 the z64afg --estimate texts.
hug land (crab): step: replayed 9f47b50ada82ff8e43c120bdae500ab42a1b5ff2 as 48ab6ec3e2482bff945e8abfa36fcde2ab51042a onto origin/main 8fde9c008b915e3f500c9e12980071308f9233b7
hug land (crab): step: pushed 48ab6ec3e2482bff945e8abfa36fcde2ab51042a to ci/s2fzxz-land
hug land (crab): step: CI run 51709418777 on 48ab6ec3e2482bff945e8abfa36fcde2ab51042a
hug land (crab): step: local green 48ab6ec3e2482bff945e8abfa36fcde2ab51042a extras
hug land (crab): not landed: CI run 51709418777 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of s2fzxz, push it, then hug land s2fzxz   (a red job is never rerun)
hug land (crab): step: replayed 30c551af5283bd9ea421e29090fc366aed1429e2 as d4a7562f6f6383ec7d42eca561acfa90752e40f5 onto origin/main 7b99b437de34a45bf0807c6cd1915a8c7fb6baa0
hug land (crab): step: pushed cd1cacd977d47912fcfb9f3d529a0d4999c83e8e to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-land
hug land (crab): step: CI run 51716993110 on cd1cacd977d47912fcfb9f3d529a0d4999c83e8e
hug land (crab): step: local green cd1cacd977d47912fcfb9f3d529a0d4999c83e8e extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9: CI run 51716993110 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9   (a red job is never rerun)
hug land (crab): step: replayed 88f1859e057efd70f7778782ce94f2a01d9d9b9f as 8bc5af0dbe1d38f758731cfb2b9af2ce951bba56 onto origin/main a1d2e2e91aa057a6771eeaa37b85ca3f58b14b4c
hug land (crab): step: pushed 80e7c046dccb0dd6060c54fba8b7f98269f47786 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-land
hug land (crab): step: CI run 51718082048 on 80e7c046dccb0dd6060c54fba8b7f98269f47786
hug land (crab): step: local green 80e7c046dccb0dd6060c54fba8b7f98269f47786 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep: CI run 51718082048 is red: test (windows 3/8)=failure, test (ubuntu 1/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep   (a red job is never rerun)
hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
hug land (crab): step: replayed 88f1859e057efd70f7778782ce94f2a01d9d9b9f as 9528574d1a3748a457187daf01e13d6c561551bb onto origin/main a467a9e8f75027c37cd07b8f98ea2dad88e86c07
hug land (crab): step: pushed 0db978753bd9fb1afe8c6e62809a26837bf23ff7 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-e4wde3-kt4t3j-land
hug land (crab): step: CI run 51719958291 on 0db978753bd9fb1afe8c6e62809a26837bf23ff7
hug land (crab): step: local green 0db978753bd9fb1afe8c6e62809a26837bf23ff7 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep, e4wde3, kt4t3j: CI run 51719958291 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j   (a red job is never rerun)
hug land (crab): step: replayed 88f1859e057efd70f7778782ce94f2a01d9d9b9f as c367434791f5ba60da28bb3e172f2dfe5d598ca1 onto origin/main c6a1289bac5a715c005839b38fa4c3186fce2688
hug land (crab): step: pushed bc89433f885746f5d9677b2f6431241e3781cab5 to ci/g5rw1v-s2fzxz-e4wde3-kt4t3j-sdcftn-land
hug land (crab): step: CI run 51721937463 on bc89433f885746f5d9677b2f6431241e3781cab5
hug land (crab): step: local green bc89433f885746f5d9677b2f6431241e3781cab5 extras
hug land (crab): on main c367434791f5ba60da28bb3e172f2dfe5d598ca1 (CI RUN 51721937463 18/18)
landed 2930ef5 on main 2026-12-24: team: red tests for a base whose pig session file is gone (s2fzxz)
landed d281616 on main 2026-12-24: team: a recorded base whose pig session file is gone is built again (s2fzxz)
landed bcf4bb9 on main 2026-12-24: team: look for the base session straight in the session dir too (s2fzxz)
landed 30c551a on main 2026-12-24: team tests: the fake pig finds its own session folder and mkdir when a test sets…
landed 88f1859 on main 2026-12-24: Role texts keep LF on Windows: CRLF made engineer.md longer than its limit…
landed c367434 on main 2026-12-25: Land s2fzxz on main (s2fzxz)
shipped in v2612.0.42 (2930ef5)
## History
- 2026-12-24T21:43 todo -> doing/active (take)
- 2026-12-24T21:45 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-24T21:45 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T21:47 review 1 acknowledged by crab
- 2026-12-24T22:20 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 9f47b50ada82ff8e43c120bdae500ab42a1b5ff2. s2fzxz as read at bcf4bb95c, plus the --estimate line of z64afg, which now names the command instead of a number.
- 2026-12-24T22:20 answer 1 delivered to panda (01a2aae7-741a-76fe-a9b8-398bab36705a): hug's PiG extension, pid 90180
- 2026-12-24T22:46 doing/active -> doing/review (review)
- 2026-12-24T22:46 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 30c551af5283bd9ea421e29090fc366aed1429e2. As approved at 9f47b50ad, plus the text within its size limit and the fake pig that works without the session variable. Whole team package ok.
- 2026-12-24T22:46 answer 2 delivered to panda (01a2aae7-741a-76fe-a9b8-398bab36705a): hug's PiG extension, pid 90180
- 2026-12-24T23:35 doing/active -> doing/review (review)
- 2026-12-24T23:35 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 88f1859e057efd70f7778782ce94f2a01d9d9b9f. The old tip plus one line in .gitattributes: the role texts keep LF on Windows (a CRLF checkout made engineer.md 1885 bytes, over its 1875 limit; with the line it is 1874).
- 2026-12-24T23:35 answer 3 delivered to panda (01a2aae7-741a-76fe-a9b8-398bab36705a): hug's PiG extension, pid 90180
- 2026-12-25T00:34 doing/active -> done (done, by release v2612.0.42: every check holds); was doing_since: 2026-12-24T21:43
