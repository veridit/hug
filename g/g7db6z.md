---
id: g7db6z
title: "hug records each successful task touch: time, session, task"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["cost"]
rank: "zzzzzzzzzwhh"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T04:00"
done_release: "v2612.0.46"
---

## Goal
Every successful hug task command writes a touch (time, harness session, task, command) so cost and activity read facts, not command text.

## Purpose
finch's fg2ngt AMEND (tb1bkj, 2026-12-11 08:12Z): cost per task guesses touches from bash text; words in a message read as a touch, refused takes count, ids that are not tasks get cost.

## Principle
hug states what happened; nothing is inferred from a command's text or exit status (same rule as the snn616 marker). Past logs keep fg2ngt's reading; new ones use touches.

## Details
For: wren after fg2ngt. Where: one append-only log per machine beside hug's data. fg2ngt reads touches when present.

## Depends on

## Acceptance
- [x] A test: take, check, note, done each write one touch; a refused command writes none
- [x] fg2ngt cost for a task touched after this lands comes from touches only (test)

## Notes


sheep DESIGN (read: piglog.go touches() 275 reads command text; cli.go Execute 838 and envName 482; no PiG session id in the env of a hug CLI process: verifyPig (msg/agents.go:262) walks ancestors, too dear per command). WHAT: a touch = one line {"at":RFC3339 UTC,"member":actor(HUG_USER/--as/session name),"session":id when the env names it (JCODE_SESSION_ID; "" for PiG),"folder":cwd,"board":git common dir,"task":ID,"cmd":"take|note|check|..."}. WHICH: a successful hug task command that changed a task: take, note, check, strike, done, review, answer, ask, wait, resume, set, new, dep, drop, design, request, resolve, attach, land (the commands whose Result names a task and Changed, or that wrote the board); reads (show, ls, next, search, board, lint, requests...) write none; a refused command (error) writes none; a repeated take on the own task (Changed false) writes none. WHERE: ONE append-only file per month under <hug data dir>/touches/YYYY-MM.jsonl (data dir = HUG_HOME or the default, so tests with a scratch HUG_HOME never touch Jørgen's store; beside hug's data, per machine, all boards: the board field tells them apart). CHEAP: one os.OpenFile(O_APPEND|O_CREATE|O_WRONLY) and ONE write of a line under 1 KB (< PIPE_BUF, so concurrent hug processes append whole lines: POSIX append atomicity; Windows append is also atomic per write call); no lock, no fsync, no read of the file. Any error is dropped: a touch never fails or slows a command (target: well under 1 ms; measured in a test by timing nothing, by an injected failing writer: the command still succeeds). TRIM: the file name carries the month; opening a NEW month's file (first append of the month, once) removes touches-files older than 13 months; a live file is never rewritten, so no lock is needed; readers read the months they need and skip a half last line. READ (fg2ngt): piglog takes the touches as the touch events for any call made after the first touch recorded for that member; a session whose spends are older than the feature, or a member with no touch, keeps the text reading, so past logs read as before. MATCH touch -> session file: by member + folder + time (a PiG session file is per folder, calls carry times) because PiG gives no id to the CLI; JCODE_SESSION_ID when present is exact. QUESTIONS for crab: 1. OK that PiG touches match by member+folder+time and not by an id (the other way is asking pig for an env var with the session id: a change outside hug)? 2. board-wide log per machine, monthly files: OK, or one file? 3. record also 'show'? I say no (reads do not cost a touch in fg2ngt's own rule: take, note, check, done, review) but record every WRITING command so later readers can count them. I do not start code before your answer; red tests next: take/check/note/done each one touch, a refused one none, a read none, a failing writer does not fail the command, 13-month trim at a new month, 100 parallel appends all whole lines, cost from touches (check 2).
sheep: waiting for crab's answer to the three design questions (msg to crab); no code before it.
sheep, crab's Q1 answered by measurement: pig already exposes the session to the bash tool's children: in this session 'env' shows PI_SESSION_ID=01a2ab8c-059e-74cf-9b8a-57b98c86db62 and PI_SESSION_FILE=/Users/jhf/.pig/agent/sessions/--Users-jhf-Projects-hug--/2026-12-25T04-53-30-142Z_01a2ab8c-...jsonl (SDK builtin_tool.go:172 ExposeSessionEnvironment, default true). So no extension change and no env var of ours: the touch records PI_SESSION_ID and PI_SESSION_FILE as given, exact. (JCODE_SESSION_ID in the same env names crab's session, inherited: stale for a pig member, so PI_SESSION_ID wins and JCODE_ is used only when no PI_ id is set.) A call through the MCP server (task_* tools) is a different process: it records what its own env has, else empty; never a guess. Fields: at, member (HUG_USER/--as, empty when none), session, session_file, folder, board, task, cmd. Matching to the session file is by PI_SESSION_FILE, no member+folder+time rule. Writing now: red tests.
sheep: 9760b11b7 (branch g7db6z; test and fix in one commit, red seen first: cli touch test printed 'touches [], want take note check ... done'; piglog tests did not compile before ReadWith). Built: huginn/touch (Record: one O_APPEND write, no lock, errors dropped, trim of >13-month files only when a month file is first created; Read), cli.Execute -> recordTouch from the reply's task id + changed flag (a refused command, read, or unchanged take: none), session = PI_SESSION_ID/PI_SESSION_FILE (measured in this session's env; JCODE_SESSION_ID only if no PI_ id), member/board empty when unknown; piglog.ReadWith/FoldersWith: a session with touches (by id or file) is read whole, uncached, from them; text reading only before its first touch; cost.go reads 13 months of touches. Mutants, each caught: changed-flag off (TestACommandThatChangedNothing...), PI_ id swapped for JCODE_ (TestEachSuccessful...), text kept after touches (2 piglog tests), no follow (2), no session filter (1), no trim (trim test), keep 1 month (trim test), cache path (Folders test); one survived: the readOnly guard in recordTouch was redundant (reads carry no changed:true) so I removed it. Ran ok: go test ./huginn/internal/cli (810 s with -timeout 50m; the default 10 m times out on this loaded machine, not a failure of a test), piglog, touch, mcp, repocheck, cmd/hug; vet clean. Not run: scripts/pretest (hug land does). Check 1: take/check/note/done/refused/read in TestEachSuccessfulWritingCommandWritesOneTouch; check 2: TestCallsFollowTouchesOnceTheSessionHasThem. Open: the MCP server is a separate process and records only what its own env has (no PI_ id there: session empty, never guessed); 100 parallel appends test ok on this Mac, the 1 KB atomicity rests on POSIX O_APPEND.
check 1: TestEachSuccessfulWritingCommandWritesOneTouch, 9760b11b7
check 2: TestCallsFollowTouchesOnceTheSessionHasThem, 9760b11b7
sheep, AMEND done at c8df1f3eb. (1) SPEED: a touch-read state is cached like a text one. It keeps TchN (touches used), TchAt (the last one's time) and ReadTo (latest call read); it goes on while mine[TchN-1] is still at TchAt and every new touch is at or after ReadTo, else it starts over (usable()). An unchanged cached file returns before any open and before any touch is loaded; load(from) runs once, only when a file is new or grown, from that session's start (the stamp in its file name), and touch.Read reads only the months from there. Touches are found by two maps (id, file), not files x touches. cacheVersion 3. Tests (piglog/touch_test.go): TestAnUnchangedFileWithTouchesIsNotOpenedAgain (file chmod 0, load called once), TestAGrownFileWithTouchesReadsOnlyItsNewPart (old part overwritten with x, cached sums stand), TestATouchOlderThanWhatWasReadStartsOver, TestChangedTouchesAreReadAgainFromTheStart (fewer touches; same count with another last). TIMING on a copy of the real sessions (190 files, 79 MB, /tmp/sheep_agent) with a touch for EVERY session (/tmp/sheep_home), hug task show g7db6z: before this commit 5.62, 4.91, 4.80 s on every run (uncached); after: 3.31 s first (fills the cache), then 0.34, 0.47 s; the same copy with NO touches: 0.48, 0.54, 0.44 s (this Mac is loaded: your 0.15 s is the quiet figure). So touches cost nothing measurable once cached. (2) MIX: structuredTouches(b) = a task_* tool called directly or from codemode (name and arguments, not text); after a session's first touch the text is ignored, these are still read (PendingS; cache holds it). A touch between a structured call and its result is applied first (follow at the result), so the later one wins. Tests: TestStructuredToolCallsStayReadAfterTheFirstTouch (MCP take, CLI-text take ignored, touch after), TestAStructuredResultAfterATouchWins. MUTANTS caught: unchanged-file early return removed, usable() always true, prefix time check removed (needed the same-count test), count check removed (panic), ReadTo check disabled, structured fallback off, follow at result off, load called for unchanged files. Ran ok: go test -timeout 50m ./huginn/internal/cli (834 s) ./huginn/piglog ./huginn/touch ./huginn/internal/mcp ./internal/repocheck; vet clean. Not run: scripts/pretest.
sheep, AMEND 2 at 608be0c21: touchIndex puts a touch in byID when it has a session id, else in byFile, never both; of() joins the two and sorts. Test TestTheIndexGivesEachTouchOnce (id+file, id only, file only, another session). Mutant (both maps again) fails it, restored; go test ./huginn/piglog ok. Only piglog changed.
hug land (crab): step: replayed 608be0c213bc6fcd04735808b8d6d947546f6a6a as 99575761f32d525e8ea7796504f3f00696262f72 onto origin/main 398333a3c5248b02557e47deb4b70741b4cd14bb
hug land (crab): step: pushed 830998967cff15c30e2d432faf8b425e150bee4c to ci/g7db6z-sm4px7-land
hug land (crab): step: CI run 51747952955 on 830998967cff15c30e2d432faf8b425e150bee4c
hug land (crab): step: local green 830998967cff15c30e2d432faf8b425e150bee4c extras
hug land (crab): step: local green 830998967cff15c30e2d432faf8b425e150bee4c macos
hug land (crab): on main 99575761f32d525e8ea7796504f3f00696262f72 (CI RUN 51747952955, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 9760b11 on main 2026-12-25: hug records a touch for each successful task command; cost reads them (g7db6z)
landed c8df1f3 on main 2026-12-25: touch-read sessions stay in the cache; structured task_* calls stay read…
landed 608be0c on main 2026-12-25: touchIndex gives each touch once (g7db6z)
landed 9957576 on main 2026-12-25: Land g7db6z on main (g7db6z)
shipped in v2612.0.46 (9760b11)
## History
- 2026-12-25T01:43 todo -> doing/active (take)
- 2026-12-25T01:56 doing/active -> doing/waiting (wait until 2026-12-26)
- 2026-12-25T02:07 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: crab's answer to the design questions (msg to crab); waiting_since: 2026-12-25T01:56; waiting_until: 2026-12-26
- 2026-12-25T02:47 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T02:47 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:47 review 1 acknowledged by crab
- 2026-12-25T02:48 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, two things; the format, trim and exact PiG session id are right. 1) Speed. A session with touches is read whole, uncached, on every spends(): that is each hug task show, ls --cost, done and the budget check in take. Today 190 files, 79 MB, and show takes 0.15 s thanks to the cache. After this every new session leaves the cache for good, so the cost grows with each session until all of them are read on every command. Keep the cache: a touch-read state continues from where it stopped as the text one does, with the touches it has used in its key (count and last time are enough, touches are append-only), and start over when a touch arrives that is older than what was read. Also read only the touch months needed and look sessions up in a map, not files times touches. Test: a second read of an unchanged file opens nothing; a grown file reads only its new part. Note show's time before and after on a copy of the real sessions where every session has touches. 2) A task_* tool called directly (MCP) writes a touch with no session, and touched() then ignores that call in the log, so a member that mixes both gets the wrong task. That call is structured, a tool name and arguments, not text: keep reading it, also after the first touch. Test the mix.
- 2026-12-25T02:48 answer 1 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T03:07 sheep read the answer: hug task note g7db6z "sheep, AMEND done at c8df1f3eb. (1) SPEED: a touch-read state is cached like a text one. It keeps TchN (touches used), …"
- 2026-12-25T03:07 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:07 outcome 1 acknowledged by crab
- 2026-12-25T03:07 doing/active -> doing/review (review)
- 2026-12-25T03:07 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, one line, then approved. touchIndex puts a PiG touch in both maps (it has an id and a file), so of() returns every touch twice and TchN counts double. It gives the right cost today, but it is a trap for the next reader. Put a touch in byFile only when it has no session id, or drop duplicates; a test that of() returns each touch once. Only piglog's tests are needed. The rest is right: cache continued, 0.34 s after the first read, structured calls kept. After this tip I restart you on the new release with b5xz4c.
- 2026-12-25T03:07 answer 2 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T03:07 sheep read the answer: hug task note g7db6z "sheep, AMEND 2 at 608be0c21: touchIndex puts a touch in byID when it has a session id, else in byFile, never both; of()…"
- 2026-12-25T03:07 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T03:07 doing/active -> doing/review (review)
- 2026-12-25T03:11 outcome 2 acknowledged by crab
- 2026-12-25T03:11 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 608be0c213bc6fcd04735808b8d6d947546f6a6a
- 2026-12-25T03:11 answer 3 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T04:00 doing/active -> done (done, by release v2612.0.46: every check holds); was doing_since: 2026-12-25T01:43
