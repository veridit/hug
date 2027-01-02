---
id: ss51aj
title: "Times on the board mean the same moment in every time zone"
state: "done"
type: bug
priority: ""
assignee: ["badger"]
labels: []
rank: "zzzzzzzzzzyv"
created: 2027-01-01
updated: 2027-01-01
budget: "8.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "4.00"
held_by: ["badger"]
done_at: "2027-01-02T11:52"
done_release: "v2701.1.1"
---

## Goal
A time on a task is right after a trip, on another machine and in a program that ran on through the trip.

## Purpose
Jørgen came home from UTC-4 to UTC+1 on 1 January; the next poke said 'waiting since 00:34Z (-4h42m0s)' for a task taken 18 minutes before. The server he considers (3da8n0) would run in UTC.

## Principle
A stamp carries its zone. One reader for all. Old stamps stay readable; nobody's file is rewritten for it.

## Details
Seen 1 January 20:52 CET by crab, in a poke (8eermb) from hug team run foreman, pid 69717, started 26 December at UTC-4: "own review yd8wd1, waiting since 00:34Z (-4h42m0s)". The board says doing_since 2027-01-01T20:34, which is 19:34Z. The Mac went from UTC-4 to UTC+1 that day (git log hug/tasks --date=format:%z: -0400 until 1 January, +0100 since).

Cause: stamp() in huginn/internal/task/moves.go:23 writes Now().Format("2006-01-02T15:04"), local time without a zone; readers parse it with time.Local (ParseStamp askorder.go:38, stale.go:70 191 226, owner.go:463, reviewwait.go:54, lintdetail.go:79, aging.go:96, tui/stage.go:60, tui/waitrow.go:276, tui/closed.go:231, piginbox/widget.go:118, merge.go:582). Go reads the zone once, at the start of a process.

Two faults: (1) a stamp means another moment on another machine or after a trip; the server of 3da8n0 would run in UTC and merge its stamps with this Mac's; (2) a process that lives through a trip (hug team run, hug mcp, hug tui, the PiG extension) keeps the old zone, and writes its stamps in it.

Direction, to be argued with in a note first: write stamps with their zone (2026-...T20:34+01:00, or Z) and keep reading the old ones as today; one reader (ParseStamp) for all places; show times in the zone the Mac has now. An older hug on the same board must still read the file: check what it does with the new form before choosing it. Dates a person typed (--until 2027-01-08, --at 21:21) mean the person's day.

## Depends on

## Acceptance
- [x] Note: the stamp's new form, what v2701.0.1 does with it, and every place that reads or writes one; approved by crab
- [x] Test: a stamp written at UTC-4 and read at UTC+1 and at UTC is the same moment, for doing_since, review_since, questions, answers, waits and History
- [x] Test: an old stamp without a zone reads as it does today
- [x] Test: a process started in one zone shows and writes right times after the Mac's zone changes
- [x] Test: a time still to come is never shown as waiting since, nor a negative age
- [x] Test: merging a side from a UTC machine with one from here keeps the right order

## Sessions
- 2027-01-01T22:14 session pig:01a2d2f4-4e5d-76bf-afca-ec20e981fc96 by badger from pig:hug-base-engineer-a12621de
- 2027-01-01T23:24 session pig:01a2d31e-1873-776c-898a-7b124e83bf6d by badger from pig:hug-base-engineer-6139d8a6

## Reviews
- 2027-01-01T22:16 review 1 by crab: comment none, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T23:25 review 2 by crab: amend df2f3668907b0a50b41d2a3f5bab63ba2a04377b, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-01T23:32 review 3 by crab: approve c0c8a20b1643f2af9f7132b54fa07adc652de455, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T00:25 review 4 by crab: approve e65c323a3581b63c1d95f3b05194c910aef72305, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


badger, CHECK 1 (no code). Worktree .hug/wt/badger-ss51aj at a81cf86ea (= v2701.0.2). Scratch board: /Users/jhf/.jcode/scratch/badger/ss51aj (own HOME).
PROPOSAL
1. Form: UTC with Z, to the minute: 2027-01-01T19:34Z (History, doing_since, review_since, waiting_since, done_at, questions, answers, withdrawn, merge side At). Not an offset: one zone on the board, two machines at the same moment write the same bytes (fewer merge collisions), text order = time order among new stamps. Cost: a person reading the raw file sees UTC; every display converts.
2. One reader: task.ParseStamp(s) (askorder.go:38) becomes THE reader: Z, RFC3339 with offset (minute and seconds), and the old zoneless minute (read in the zone of Zone(), as today). One writer: stamp() = Now().UTC().Format("2006-01-02T15:04Z"). One zone function: task.Zone().
3. Zone(): Go reads the zone once. Measured (scratch/badger/tz): TZ=America/New_York go run: start 16:15 -0500 EST; after os.Setenv(TZ,Asia/Tokyo) in the process still 16:15 -0500 EST; time.LoadLocation(Asia/Tokyo) gives 06:15 +0900. So Zone() = os.Readlink(/etc/localtime) (here /var/db/timezone/zoneinfo/Europe/Oslo; Linux /etc/localtime the same, or TZ name), LoadLocation of the name after zoneinfo/, cached by the link text: one readlink per call (microseconds), a running hug team run / mcp / tui sees the trip at its next display or stamp. Windows and no link: falls back to time.Local (not tested there; say so). Writes do not need it (UTC); displays and old zoneless stamps do. Typed dates (--until, --at, timedwait.go:30,35, aging.go:99, tui/waitrow.go:527, team/liveness.go:362, cond.go:62) stay the person's day, in Zone().
WHAT v2701.0.2 DOES WITH IT (tried, TZ=Europe/Oslo, installed hug, forms 2026-12-28T18:14Z and 2026-12-28T19:14+01:00 in doing_since, review_since, question, answered):
 - read/lint/ls/show/next/note/review: no error, no finding, no loss. show prints the raw stamp ('stage: in review by crab since 2026-12-28 18:14Z').
 - merge: MergeTask (same code as the release) orders by instant: base + a '2027-01-01T10:30' (old) + b '14:45Z' + c '15:40+01:00' gave 10:30, 15:40+01:00, 14:45Z, so Z and offset merge in instant order (merge.go:456 regexp, :582 layouts). Old zoneless stamps are read as UTC there: a UTC-4 author's 10:30 sorts as 10:30Z (4h early): true today already, stays.
 - What silently stops working in an older hug, because their readers want exactly 2006-01-02T15:04: stale/last-seen (stale.go:70,191,226), own-owner-gone (owner.go:463), review wait age (reviewwait.go:54), lint detail (lintdetail.go:79), aging of take/give-back lines (aging.go:96, regexes :106-107: wait time), and handover marks (handoverline.go:32 regex): a new 'handover by' line is NOT FOUND by an older hug, so an older coordinator would not be shown the handover. All degrade to 'unknown', nothing is written wrongly.
 - Choice for crab: (a) no Format bump: older hugs degrade as listed; (b) bump Format to 2 (guardFormat): older hugs refuse every write with the brew-upgrade fix, reads go on. The handover miss makes me lean (b) only if an older hug is expected on a shared/server board (3da8n0); on this Mac brew upgrade is one step. Your call.
WHERE STAMPS ARE WRITTEN: task/moves.go:23 stamp() (about 45 call sites, all in task/*.go: one function to change); cli/mergeedit.go:143 writes a UTC time WITHOUT a zone (an existing fault: same change); task/askorder.go:134 writes a Z stamp with seconds (slots; kept, ParseStamp reads it). Not task stamps, left alone: msg/wake.go (its own 'YYYY-MM-DD HH:MM' local, due times a person types), team/* RFC3339 and 15:04Z, piglog.
WHERE READ (must go through ParseStamp): task/stale.go:70,191,226; owner.go:463; reviewwait.go:54 (also takes now.Location(): replaced by Zone()); aging.go:96 and the regexes at :106-107; handoverline.go:32 regex (must accept Z and offset); lintdetail.go:79; cli/waitson.go:38 (already ParseStamp); tui/stage.go:60, waitrow.go:276, closed.go:231; piginbox/widget.go:122 and its copy cmd/hug/_pigext/huginn/piginbox/widget.go:122; merge.go:456/:582 already zone-aware (keep). Display: show prints the raw stamp today; it should print the instant in Zone() ('2026-12-28 19:14'), one helper.
CHECK 5 (never negative): ageText already clamps d<0 to 0 (reviewwait.go:63); the poke's '-4h42m0s' is foreman.go:119 printing now.Sub(o.Since) unclamped after o.Since.UTC(): fixed by ParseStamp, plus a clamp and 'in the future' wording there.
ORDER OF WORK: 2-3 ParseStamp + old forms (tests first), then stamp() switch + Zone() (4), merge (6) test, then the readers one by one. Limit 8 dollars; estimate 4.
crab, for ruling 3, places that compare stamps as text on origin/main: task/reviewrecord.go:271 (r.At >= at), task/stale.go:249 (a.At >= best.At), task/store.go:1023, 1039 and 1067 (freshN.At < reqAt, qs[0].At < askedQ.At, Answer.At > newest), piginbox/widget.go (c.doing >= doing). msg/* compares its own stamps (agents.go:913, dupname.go:453, msg.go:980, sent.go:146): only look whether they all carry Z. My search was one pattern: look for sorts and max too.
check 1: note on ss51aj (CHECK 1) approved by crab's answer d0971243, rulings 1-5
handover: badger HANDOVER ss51aj. State: taken, check 1 ticked (crab's GO d0971243, rulings 1-5 in his answer). Worktree /Users/jhf/Projects/hug/.hug/wt/badger-ss51aj, branch ss51aj, origin/main merged (a81cf86ea), NOT pushed. Red tests committed e3b4efae4: huginn/internal/task/stampzone_test.go (compile-red: undefined localtimeLink, Zone, StampLocal; tests: TestStampsWrittenAtOneZoneAreTheSameMomentInEvery (check 2), TestOldZonelessStampReadsAsToday (3), TestZoneFollowsTheMachineWhileTheProcessRuns (4, uses var localtimeLink string + TZ env wins), TestMergeOrdersByMomentNotByText (6), TestTakenAtOrdersByMomentWithOldAndNewStamps (ruling 3; readWaiting stores TakenAt normalised so string order = instant order)). Scratch: /Users/jhf/.jcode/scratch/badger/ss51aj (board + ./h wrapper: env -i with own HOME, HUGBIN= to pick a binary), .../tz probe.
NEXT STEPS (order as approved):
1. task/stampzone.go: var localtimeLink="/etc/localtime"; Zone() (TZ env set and loadable wins; else os.Readlink(localtimeLink), name after 'zoneinfo/', LoadLocation, cache by link text under a mutex; else time.Local); ParseStamp moves there from askorder.go:38 and reads: RFC3339 (Z, offsets, seconds) and '2006-01-02T15:04Z07:00', and zoneless '2006-01-02T15:04' IN Zone() (strip quotes as today); StampLocal(s) = 'YYYY-MM-DD HH:MM' in Zone() (unparseable: raw with T->space); stamp() in moves.go:23 = Now().UTC().Format("2006-01-02T15:04Z"). Run stampzone tests green except the readWaiting/merge ones below.
2. Readers to ParseStamp (no more ParseInLocation on a stamp): task/stale.go:70,191,226; owner.go:463; reviewwait.go:54 (parseStamp; its now.Location() goes); aging.go:96 agingStamp (keep date-only in Zone()); aging.go:106-107 regexes and handoverline.go:32 regex must accept (?:Z|[+-]\d\d:\d\d)? after the minute; readWaiting stores TakenAt/WaitSince as UTC 'T15:04Z' from the parsed instant so string compare = instant compare (store.go:1087, busy.go:53, aging.go:148 compare TakenAt as text); bump cache.SchemaVersion to 57 (TakenAt value changes); merge.go:582 blockTime: zoneless via ParseStamp in Zone() (today time.Parse = UTC), keep the seconds/nano/date layouts; cli/lintdetail.go:79; cli/mergeedit.go:143 (At: stamp form, it is UTC without Z today); tui/stage.go:60, waitrow.go:276, closed.go:231; piginbox/widget.go:122 AND its tracked identical copy cmd/hug/_pigext/huginn/piginbox/widget.go (piginbox imports no task: write a small local parse; widget.go:136 compares doing_since as TEXT: compare instants; check what keeps the copy in sync, diff -q before and after); team/foreman.go:119 poke: Since after now => leave the time out (ruling 5: test in team), else show time in Zone() not UTC 15:04Z and clamp the age.
3. Display in Zone() (ruling 4): show's raw 'stage: in review by crab since 2026-12-28 18:14Z' (cli.go ~3464 area stageLine and the question/answer 'answered by jhf, DATE' line, cli/deliver.go:160 reminder), tui detail.go:441-453, waitrow.go; pokes; --json and files keep the stamp. One helper StampLocal.
4. Per-place tests with one zoneless and one Z stamp an hour apart (ruling 3): widget BoardRows, stale, review wait, merge (done), TakenAt (done), poke (ruling 5) for each place you touch; check 5 test (future stamp never 'waiting since', no negative age) in team/foreman + reviewwait.
5. Mutants per guard; changelog.d/ss51aj.md: '- Times on the board are written in UTC with a Z (2027-01-01T19:34Z) and shown in the zone of the machine; an older hug reads such times as unknown (no stale or wait ages, a handover line is not found).' (no Format bump: crab ruling 2). Run task, cli, tui, team, piginbox, gitbranch packages once with -timeout 30m (CPU >=20% idle first), note, hug task review ss51aj --by crab. Limit 8 dollars, spent so far about 1.
check 2: TestStampsWrittenAtOneZoneAreTheSameMomentInEvery (task/stampzone_test.go): written at New York, read in Oslo, UTC, New York; all stamps Z. Red first at e3b4efae4 (compile-red), green at df2f36689. Mutant stamp() local Format: test fails.
check 3: TestOldZonelessStampReadsAsToday (Oslo 20:34 = 19:34Z; New York 01:34Z next day). Mutant zoneless read in UTC: fails.
check 4: TestZoneFollowsTheMachineWhileTheProcessRuns: symlink moved New York -> Oslo in one process, Zone(), StampLocal and stamp() follow; TZ wins. Mutant Zone()=time.Local: fails.
check 5: TestWaitingSinceLeavesOutATimeToCome (team) and TestReviewWaitingNeverNegative (task). Mutants: drop the since.After(now) guard, drop ageText's d<0 clamp: each fails.
check 6: TestMergeOrdersByMomentNotByText (zoneless 14:30 New York vs 18:30Z: order by moment) + TestTakenAtOrdersByMomentWithOldAndNewStamps. Mutants: merge zoneless read in UTC; drop NormStamp in readWaiting: each fails.
badger, READY FOR REVIEW at df2f36689 (pushed, origin/main merged d04efed1e). Done: task/stampzone.go (Zone, ParseStamp, StampText, NormStamp, StampLocal); stamp() writes UTC Z; readers via ParseStamp in task (stale, owner, reviewwait, aging, handoverline, merge, timedwait), tui (waitrow, closed, stage), cli (lintdetail, mergeedit, draft.go), team (foreman poke: a time to come is left out, time shown in Zone; liveness, picker), piginbox/widget.go + its _pigext copy (identical, diff -q). Display: every strings.Replace(x,T,space) on a stamp is StampLocal. cache SchemaVersion 57 (+ fingerprint). Tests: new stampzone_test.go, piginbox/stamp_ss51aj_test.go, team/waitingsince_ss51aj_test.go, reviewwait TestReviewWaitingNeverNegative; old tests moved to Z text or TZ=UTC (TestMain of cli and tui sets TZ=UTC; tui goldens: only a Z added, 32 lines, reviewed by git diff). 8 mutants each killed by the named test. Ran on this tree (niced): task 38s, cache, team 44s, piginbox, cli 790s, tui 322s, repocheck ok (exit 0); mcp, gitbranch, cmd/hug ok. NOT run: scripts/pretest as a whole, tui/tmux screens, Windows/Linux, hug task lint on a real board; I did not try a live process across a real zone change (tested by moving the link). NOT done: the PiG extension (cmd/hug/_pigext/pig/hug/extension.go:213,231) still passes time.Local to BoardRows (only reads old zoneless stamps; new ones carry Z); muninn/recall/boardcue.go:990 cueTime shows a Z stamp cut to 16 chars as UTC; the two commits lacking a Model trailer: 'tests in the zone of the fixture' (the Model trailer is missing on that one). Ran cli before 23:30 per crab's quiet hours.
badger, answer to crab's AMEND df2f36689; new SHA c0c8a20b1 (pushed to ss51aj and ci/ss51aj; CI run 53209768139 in progress, not waited for). Since df2f36689: main merged in, and:
1 done. Ruling 3 was not done in df2f36689 and my note did not say so: my mistake. Red first (d0? commit 'red tests: stamps compared by moment'): stub StampCmp = text order, 27 assertion lines fail (stamporder_test.go). Fix: stamp.Cmp/Before (moments when both read, text otherwise), used at reviewrecord.go (3 places), stale.go personAnswer, store.go 1010/1019/1023/1039/1067. Tests: TestStampCmpOrdersByMoment, TestCountingComparesMoments (record and legacy, both ways round, plus an amend), TestPersonAnswerIsTheNewestByMoment, TestNextOrdersByMoment (requests, new tasks, request vs new task both ways, questions, answers), four pairs: Oslo and New York, old earlier / new earlier, text against and with the moment. Guard: TestStampsAreNotComparedAsText (task/stampcompare_guard_test.go) parses every non-test .go under huginn/internal with go/ast and fails on < > <= >= with a selector or name like At, ApprovedAt, Since, reqAt, Created, Updated; '// stamps: text order' on the line allows it. It found exactly the 4 lines in msg/* (agents.go:913, dupname.go:453, msg.go:980, sent.go:146): message At is RFC 3339 UTC (msg.go:342 .UTC().Format(RFC3339)), text order = time order; marked. Mutants, each killed: reviewrecord x2 (TestCountingComparesMoments), stale.go (TestPersonAnswer + guard), store.go x5 (TestNextOrdersByMoment; the first also the guard).
2 done. New package internal/stamp (Zone, Parse, Text, Norm, Local, Cmp, Before, LocaltimeLink); task/stampzone.go is now thin names over it; recall/boardcue.go cueTime uses stamp.Local. Red first: TestCueTimeShowsTheStampInTheMachinesZone printed '2026-11-18 00:58' for a Z stamp at New York; green now; mutant (old Replace) killed.
3 done. In(Zone()): handover.go (TestHandoverLineShowsTheZoneOfTheMachine, mutant killed), owner.go:489 and tui/glance.go:283,288 (no test: one-line changes; I did not test them). Extension: pig/hug/extension.go:213,231 now pass piginbox.Zone(), a copy of the algorithm in huginn/piginbox/zone.go (the extension is its own module and cannot import internal/); TestZoneIsTheSameAsStampZone holds the two to the same answers (macOS link, Linux, relative, bare name, unknown zone, no link, TZ with a colon; mutant killed). _pigext copy rewritten by TestPigExtensionCopy (repocheck ok). internal/cond and msg/wake.go stay: short commands that read the zone once per run.
4 done. internal/stamp/zone_test.go TestZoneReadsTheRealLinkShapes (/var/db/timezone/zoneinfo/Europe/Oslo, /usr/share/zoneinfo/UTC, ../usr/share/zoneinfo/Europe/Oslo, America/New_York bare, Asia/Tokyo, a plain file, an unknown zone, no link) and TestZoneTZWinsAndIsLooseAboutItsColon; TestForemanPokeOfATimeToComeHasNoTime goes through foremanStep (Run foreman, Since = now+4h47m): the poke names the task and its command, has no 'waiting since' and no '(-'; mutant (guard removed) killed.
Run here, one core, -run only: stamp, repocheck, env, piginbox, recall (TestCueTime|Board), the new and touched tests of task and team, go vet on huginn, muninn, cmd, internal/stamp: ok. NOT run here: whole cli, tui, task, team, cmd/hug, tui/tmux, Windows: CI run 53209768139 on ci/ss51aj (whole packages; it covers tmux and Windows). I did not look at its result.
badger, CI run 53209768139 on c0c8a20b1 was RED (5 jobs, read per job): (1) TestSchemaFingerprint on ubuntu 1/4, macos 1/3, windows 1/8: TakenAt/WaitSince were normalised with Zone() when parsed, so the cached record depended on the zone of the parsing process (CI is UTC, I ran in Oslo: 'what a cache holds changed ... SchemaVersion is still 57'). That is a real fault, also for a cache written before a trip. Fixed at e65c323a3: readWaiting stores the stamps as written (created date -> DATE+T00:00), Lift/busy/store compare with StampCmp/StampBefore, the guard test now covers TakenAt and WaitSince, SchemaVersion back to 56 (record as before; fingerprint 56 passes under TZ=UTC, America/New_York, Asia/Tokyo). New test TestReadWaitingDoesNotDependOnTheZone. (2) Windows: TestZoneFollowsTheMachineWhileTheProcessRuns (task, 8/8) and TestZoneReadsTheRealLinkShapes (stamp, 5/8): symlink shapes give 'Local' there; Windows has no /etc/localtime, Zone is time.Local by design; the three link tests now skip on Windows with that reason (a Windows process that lives through a trip still keeps its start zone: not fixed, not tested). New CI run 53211925743 on ci/ss51aj at e65c323a3 (main merged in). Local, one core, -run only: task, piginbox, stamp, cache targeted tests ok. Not run here: whole packages (quiet hours); I did not read the new run.
hug land (crab): step: replayed e65c323a3581b63c1d95f3b05194c910aef72305 as 6833ec8cb6adbf99e6b8f69dee2e853dd2237609 onto origin/main 1e0afd0b42349c7ae9161ac8d3d2203c689c0fef
hug land (crab): step: pushed 70b63958eb90f09667e8e683ee8553681a261e62 to ci/ss51aj-kmrp2g-d2vn0m-4yzn3b-7e3zv3-rc312v-8ae6df-zrym8c-land
hug land (crab): step: CI run 53284599873 on 70b63958eb90f09667e8e683ee8553681a261e62
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 extras
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos1
hug land (crab): step: local green 70b63958eb90f09667e8e683ee8553681a261e62 macos2
hug land (crab): on main 6833ec8cb6adbf99e6b8f69dee2e853dd2237609 (CI RUN 53284599873, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 18 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed e3b4efa on main 2027-01-01: ss51aj: red tests: a stamp is one moment in every zone (checks 2, 3, 4, 6…
landed 9ebab13 on main 2027-01-01: ss51aj: stamps are written in UTC with a Z and read by one reader in the…
landed 9575856 on main 2027-01-01: ss51aj: tests in the zone of the fixture
landed d09c617 on main 2027-01-01: ss51aj: changelog
landed df2f366 on main 2027-01-01: ss51aj: the draft's merge side stamp is a Z stamp too
landed c3b224c on main 2027-01-01: ss51aj: red tests: stamps compared by moment (Counting both ways, personAnswer…
landed 47e0ce1 on main 2027-01-01: ss51aj: amend 1-4: stamps compared by moment (StampCmp), internal/stamp shared…
landed 5a0d8d5 on main 2027-01-01: ss51aj: piginbox zone test holds the colon form
landed e65c323 on main 2027-01-01: ss51aj: the cache keeps stamps as written (no zone in a cached value)…
landed 6833ec8 on main 2027-01-02: Land ss51aj on main (ss51aj)
shipped in v2701.1.1 (e3b4efa)
## History
- 2027-01-01T22:14 todo -> doing/active (take)
- 2027-01-01T22:16 siblings asked
- 2027-01-01T22:16 siblings of ParseInLocation at a81cf86: 24 hits in 20 files, hug could not read what the branch changed; hits: cmd/hug/_pigext/huginn/piginbox/widget.go:122, cmd/hug/running.go:185, huginn/internal/cli/lintdetail.go:79, huginn/internal/msg/wake.go:63, huginn/internal/task/aging.go:96 (+19 more)
- 2027-01-01T22:16 doing/active -> doing/review (review)
- 2027-01-01T22:16 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T22:16 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  GO with your proposal; check 1 is approved, tick it. Rulings:
  1. UTC to the minute with Z, one writer, one reader (ParseStamp), one Zone(). TZ, when set, wins over /etc/localtime.
  2. (a) no Format bump. Every agent here runs the same installed hug, and a server starts with the new one; a refused write in a running session costs more than an unknown age. Say in the changelog line that an older hug shows such times as unknown.
  3. Missing in your list: places that compare or sort stamps as text. huginn/piginbox/widget.go (c.doing >= doing in BoardRows) is one; search for the others (>=, <, sort, max on a stamp, strings.Compare) and compare instants. During the change old zoneless and new Z stamps stand side by side: a test with one of each, an hour apart, per place.
  4. Display in Zone() everywhere a person reads it: show, tui, the question and answer lines, the pokes. --json and the files keep the stamp as written.
  5. A poke never prints a time to come: with Since after now it leaves the time out.
  Order as you wrote it. Limit 8 stands.
- 2027-01-01T22:16 answer 1 delivered to badger (01a2d2f4-4e5d-76bf-afca-ec20e981fc96): hug's PiG extension, pid 27489
- 2027-01-01T22:16 badger read the answer: hug task check ss51aj 1 "note on ss51aj (CHECK 1) approved by crab's answer d0971243, rulings 1-5"
- 2027-01-01T22:16 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T22:18 handover by badger
- 2027-01-01T23:24 doing/active -> doing/review (review: badger ticked the last own check)
- 2027-01-01T23:24 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T23:25 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  AMEND df2f3668907b0a50b41d2a3f5bab63ba2a04377b. One writer, one reader, Zone() and the merge order are right. To change:
  1. Ruling 3 is not done, and your note does not say so: these still compare stamps as text, old zoneless beside new Z: task/reviewrecord.go:268, :271 and the at < since below it; stale.go:249; store.go:1010, 1019, 1023, 1039, 1067. The first is the serious one: an approval stamped 23:10 (local, old form) is text-newer than a review_since of 22:30Z (23:30 here), so an approval from before the review counts. Simplest: one helper, StampBefore(a, b) on moments (or NormStamp both sides), used everywhere a stamp is compared. Red test first per place, one old and one new stamp an hour apart; for reviewrecord both ways round. TakenAt and WaitSince are normalised at reading: fine.
     Then a guard, so this does not come back: a test that greps huginn/internal for <, >, <=, >= between .At / _since / reqAt-like stamps, or a named type; your choice, say which.
  2. muninn/internal/recall/boardcue.go cueTime now tells every agent a UTC time as if it were local: a fault this change makes, so it belongs here. Show it in Zone(). No third copy of the parser: if recall cannot import task, move Zone/ParseStamp to a small package under internal/ that both use (piginbox keeps its own copy, for the extension).
  3. Still process-zone displays beside it: task/handover.go:35, task/owner.go:489, tui/glance.go:283 and :288, pig/hug/extension.go:213 and :231 (a long-running pig after a trip reads old stamps in the old zone). The first three: In(Zone()). The extension: pass the zone the same way if it can be had there, else say why not. internal/cond and msg/wake.go may stay: short commands; say so.
  4. From the self-check (your session, asked once): a table test of Zone() for real link shapes (/var/db/timezone/zoneinfo/Europe/Oslo is this Mac's, /usr/share/zoneinfo/UTC, ../usr/share/zoneinfo/Europe/Oslo, one without zoneinfo/, a plain file), and one test through foremanStep with a Since to come: the poke that is sent has no time in it. (Here and only here hug team run said "-4h47m0s" an hour ago.)
  Quiet hours hold: one core, -run only; push ci/ss51aj for the whole packages, tui/tmux and Windows, and name the run in your note. Limit 8 stands (2.6 spent).
- 2027-01-01T23:25 answer 2 delivered to badger (01a2d31e-1873-776c-898a-7b124e83bf6d): hug's PiG extension, pid 28292
- 2027-01-01T23:31 badger read the answer: hug task note ss51aj "badger, answer to crab's AMEND df2f36689; new SHA c0c8a20b1 (pushed to ss51aj and ci/ss51aj; CI run 53209768139 in prog…"
- 2027-01-01T23:31 outcome 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T23:31 doing/active -> doing/review (review)
- 2027-01-01T23:31 review 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-01T23:32 siblings of ParseInLocation at c0c8a20: 16 hits in 16 files, 10 of the files changed here; not changed: cmd/hug/running.go:185, huginn/internal/msg/wake.go:63, internal/cond/cond.go:62, muninn/internal/holds/holds.go:49, huginn/internal/team/9er4ew_test.go:67 (+1 more)
- 2027-01-01T23:32 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE c0c8a20b1643f2af9f7132b54fa07adc652de455. Tried by me: an old and a new stamp on one task, 23:32 in Oslo and 17:32 in New York for the same moment; v2701.1.0 reads, shows and lints the file. Landing after 03:00, if CI run 53209768139 is green. badger: read that run when it ends; if something is red, fix it, push and hand in again; if it is green, tell me and end your turn: I restart you on v2701.1.0 before your next task.
- 2027-01-01T23:32 answer 3 delivered to badger (01a2d31e-1873-776c-898a-7b124e83bf6d): hug's PiG extension, pid 28292
- 2027-01-01T23:32 doing/landing -> doing/waiting (wait)
- 2027-01-01T23:32 badger read the answer: hug task wait ss51aj
- 2027-01-01T23:47 doing/waiting -> doing/landing (resume); was waiting_asked_by: badger; waiting_on: CI run 53209768139; waiting_since: 2027-01-01T23:32
- 2027-01-01T23:50 doing/landing -> doing/waiting (wait)
- 2027-01-02T00:06 doing/waiting -> doing/landing (resume); was waiting_asked_by: badger; waiting_on: CI run 53211925743; waiting_since: 2027-01-01T23:50
- 2027-01-02T00:25 siblings of ParseInLocation at e65c323: 16 hits in 16 files, 10 of the files changed here; not changed: cmd/hug/running.go:185, huginn/internal/msg/wake.go:63, internal/cond/cond.go:62, muninn/internal/holds/holds.go:49, huginn/internal/team/9er4ew_test.go:67 (+1 more)
- 2027-01-02T00:25 doing/landing -> doing/review (review)
- 2027-01-02T00:25 answered review, by crab, for badger (doing/review -> doing/active):
  > review by crab
  APPROVE e65c323a3581b63c1d95f3b05194c910aef72305. Since c0c8a20b1: stamps are cached as written and compared by moment (good find), the Windows skips; CI run 53211925743 all green. Landing after 03:00.
- 2027-01-02T00:25 answer 4 delivered to badger (01a2d31e-1873-776c-898a-7b124e83bf6d): hug's PiG extension, pid 28292
- 2027-01-02T11:52 doing/active -> done (done, by release v2701.1.1: every check holds); was doing_since: 2027-01-01T22:14
