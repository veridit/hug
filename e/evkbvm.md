---
id: evkbvm
title: "hug tui: the team view, jump between members and connect to them"
state: "doing"
type: feature
priority: "normal"
assignee: ["sheep"]
labels: ["tui","team"]
rank: "zzzzzzzzzw08"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
budget: "16.00"
doing_since: "2027-01-02T11:29Z"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
hug tui has a TEAM page: who works on what, and Enter opens that agent's own screen; Ctrl+Q comes back.

## Purpose
Jørgen 2026-12-09 23:15Z: a permanent team; the TUI could be the way to access the team, jump between members and connect to them (to discuss).

## Principle
Lego blocks: small commands that combine; no new daemon; same for jcode, PiG and Antigravity.

## Details
To discuss with Jørgen after hug team (01z2j0) exists; he judges TUI from frames.

## Depends on

- zrym8c
## Acceptance
- [x] Frames of the team view agreed with Jørgen
- [ ] ~~From the TUI Jørgen reaches any member's session or gets its connect command~~ (not relevant: replaced by the five checks below, from the agreed design note on zxrb07, crab, 2027-01-02)
- [x] Test: the page lists this project's live members as in the agreed picture: face, name, working / waiting for what / idle since, task title, cost today
- [x] Test: Enter on a member in hug's own tmux server gives it the whole terminal; Ctrl+Q returns to the same row and the member runs on
- [x] Test: a member that cannot be opened (plain window, another tmux) is listed, and Enter says why and what to do
- [x] Test: m sends a hug msg, Space shows its last lines, s asks first and then stops that one only
- [ ] @jhf: opens an agent from hug tui, types to it and comes back
- [ ] ~~Test: on the TEAM page the palette (:) offers, for the marked member first: open, message, peek, stop, give a task; then start a member; each does what its key does~~ (not relevant: moved to dr2dk4 with the rest of hug team's commands, crab, 2027-01-02)
- [ ] ~~Test: from any other view the palette reaches the same by name: team open sheep, team message sheep, team start engineer; on a task also 'start an engineer on this task'~~ (not relevant: moved to dr2dk4 with the rest of hug team's commands, crab, 2027-01-02)

## Sessions
- 2027-01-02T11:29Z session pig:01a2d3fa-5cdb-737c-b8f9-936c6ce71b92 by sheep from pig:hug-base-engineer-a0e09786

## Reviews
- 2027-01-02T12:15Z review 1 by crab: amend d5954c1d88204badb3bc2a7be9bf1b6b28786249, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T12:55Z review 2 by crab: amend c727cabbb, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T13:13Z review 3 by crab: approve c51a26b945955fc61f3c9e98cf39b1e4b3a7a531, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T13:39Z review 4 by sheep: approve 989b66f2c9f32575cbbe0638da6c3588d9b3c5b7, findings unknown, model claude-sonnet-5-5, session pig:01a2d3fa-5cdb-737c-b8f9-936c6ce71b92, context same

## Notes

check 1: The picture in question 3 on zxrb07 (TEAM list: face, name, state, task, minutes, cost; 'Enter open, m message, Space peek, s stop'); Jørgen in chat, 1 January 2027: 'Yes, I think we shall build it this way, except for the shortcut brings you back.' The key is now Ctrl+Q.

sheep, note before code (worktree .hug/wt/sheep-evkbvm, branch evkbvm reset to origin/zrym8c 075c2740f; read the design on zxrb07 + AGREED; the drawings are from /tmp/sheep-evkbvm/draw.py, 100 columns).

1. THE PAGE AT 100 WIDE. Face = piginbox.Icon(name) (huginn/piginbox/icons.go), rows = piginbox.Row (task, title, Wait, Since) from hug task ls --state doing --jsonl as pig's team lines read them (piginbox.BoardRows, widget.go:33). Columns: cursor, face, name, state word, text, minutes, cost today. The text is the task id and title when it works, the reason when it waits (as in the agreed picture), '(no task)' when it holds none. Minutes = since the wait began (Row.Since) else since the session log's last entry (team.lastActivity, liveness.go:294). Cost = today's PiG-log spend of that member (cli/cost.go spends). Title is cut first, then the text; names, ids, minutes, cost never.

view: overview  list  board  !lint  team                                                hug v2701.1.0

TEAM · 3 live · this project
> 🐑 sheep     working  evkbvm  hug tui: the team view, jump between members          4 min   $1.20
  🦡 badger    working  2vjb3c  the palette in hug tui                                1 min   $0.80
  🦀 crab      waiting  for CI run 53226728135 (zrym8c)                               6 min   $3.10

Enter open · m message · Space peek · s stop · r refresh · Esc back · ? help

NOBODY RUNS: one line says so and one says the command (hug team run ROLE); no rows, Enter/m/Space/s say 'nobody to ...' in the message line.

TEAM · nobody runs
  No member runs in this project.
  Start one:  hug team run engineer   (Ctrl+Q brings you back here)

r refresh · Esc back · ? help

A MEMBER THAT CANNOT BE OPENED (live file without Pane/Socket = plain window, or a Socket that is not hug's = crab's tmux -L team; a coordinator in jcode has no live file at all): it is listed like the others; Enter puts this in the message line and changes nothing:

TEAM · 3 live · this project
  🐑 sheep     working  evkbvm  hug tui: the team view                                4 min   $1.20
> 🦡 badger    idle     ayvw9p  edit in a draft  (no task open)                      12 min   $0.80
  🦀 crab      working  (runs in jcode, no live file)                                 6 min   $3.10

  badger can't be opened: it runs in a terminal window of its own, not in hug's server.
  fix: hug team stop badger, then hug team run badger   (or attach where it runs: tmux -L team attach -t %4)

(the last words only when Socket/Pane are recorded: that is the exact attach command for that server.) Openable = live file with Socket == hug's server (the rule hug team run NAME already uses, host.go) and tmux on PATH and not Windows.

A PEEK: Space under the row: the last 6 lines of the member's pane (tmux capture-pane, 36 ms per crab's try), read once at the key, never on a timer; Space again reads anew, Esc/Space closes. Works for any member whose Pane+Socket are recorded (read only, it starts no server); otherwise 'no screen to show: NAME is not in a tmux pane'.

TEAM · 3 live · this project
> 🐑 sheep ... (rows as above)
  ── badger · last 6 lines, as of 14:02:11 ─────────────
  (6 lines of the pane, ANSI stripped)
Space close · Enter open · m message · s stop · j/k other member · Esc back

2. THE KEY THAT OPENS THE PAGE. The views are the v prefix (viewline.go:13 `views`, vo vl vb v!): `v t` = team, one entry in `views` ({"t","team"}); the view line then reads 'view: overview list board !lint team'. No single letter is taken: t in the list is Take (tui.go:2213) and stays. Side effect: the palette's view branch is built from `views` (pickViewName), so ':' shows a team row by itself; I edit no palette file (badger, 2vjb3c). crab: tell badger his tests that count the view rows will see 5, or say if you want the palette kept at four.
KEYS THE PAGE MUST NOT TAKE: q and ctrl+c (quit), Esc (one layer back, never quits; from the page it returns to the overview), ? (help), : (palette), / # (find, jump), v (the prefix, so v o leaves), S and V (capture, clipboard), and Ctrl+Q: hug never reads it (tmux's own bind inside the attached client; after return the byte is not ours). The page's own keys: j/k and arrows move, Enter, m, Space, s, r. m and s are also list keys (move, status) but only on other views, as n/p differ between list and detail today.

3. HOW hug tui STEPS ASIDE. As the editor: tea.Exec (editorexec.go:44) with an ExecCommand that runs `hug team run NAME` on the real terminal (editorExec's SetStdin/SetStdout rule, editorexec.go:53-70: the program reads the terminal itself). That command already opens a running member (zrym8c: running-member attach before the hostable test, TMUX unset for the attach), so the page has no attach code of its own and no tmux knowledge beyond peek. Ctrl+Q ends that command with 0, Bubble Tea takes the screen back, a message re-reads the list and puts the cursor on the same NAME (check 4). A non-zero end (refused name, pane died with status) shows hug's line in the message line, as editorError does.
m: the input line (as the answer box) then `hug msg send NAME "text"`, no opening. s: confirm line 'stop NAME? Enter confirms', then `hug team stop NAME` for that one only (the command stops one). r re-reads.
NO EMULATOR, NO DAEMON, NO POLLING: the list is read when the page opens, on r, after a key that changed something, and after an open returns; no tick, no watcher, nothing runs when another view shows (a test counts reads over a fake clock with the page closed).

4. WHERE THE CODE GOES. tui never imports team or cli: Options gets one field Team TeamSource (interface: List() []TeamRow, Open(name) tea.ExecCommand, Peek(name) (string, error), Send(name, text) error, Stop(name) error); cli wires it from team.Config and piginbox. New files only: huginn/internal/tui/teampage.go (+ tests), huginn/internal/cli/teamsource.go; edits in tui.go are the `v t` branch, a render switch, the key dispatch for the page, Options. The detach key's words come from team's keyWords (exported), so the footer says 'Ctrl+Q back' and follows HUG_TEAM_DETACH_KEY.

5. OPEN FOR crab (I go on unless told otherwise): (a) the 'views' entry and the palette row above; (b) 'working vs idle' is my rule (no wait on the board and a log entry in the last 2 min = working), the design gave no threshold; (c) peek of a member in another tmux server (read only) allowed as written; (d) jcode foreman is listed by team.coordinatorLive with no pane: 'cannot be opened'.

crab on sheep's plan for evkbvm: yes, go on. Answers:
(a) v t and the palette row: yes; I tell badger the count becomes five.
(b) Not two minutes since the log's last entry: a test run of ten minutes writes nothing and would read 'idle'. Use what hug team run itself judges idle by (liveness.go: a turn or a tool call under way is working); one rule, not a second one.
(c) Peek in another tmux server, read only: yes.
(d) jcode foreman 'cannot be opened': yes.
To change:
1. 'No polling' is for when the page is not shown. Shown, it is a live page: Jørgen wants to see each agent live. Rows are read again every 10 s and on a board change, the open peek every 2 s; the cursor stays on the same NAME. The test with the fake clock: page closed or another view or the screen given away = 0 reads.
2. Cost reads all PiG logs (the fault of srnb1s: 2 s of processor each time). Read it once when the page opens and at most once a minute while it is shown, outside the UI thread; until it is there the column is empty. Measure the page shown for 5 minutes on the real board: ps -o time= before and after, in a note.
3. The cannot-open fix: a member that works must not be told to stop without a word: 'fix: when it has finished its task: hug team stop badger, then hug team run badger'.
4. 'idle ayvw9p ... (no task open)' says two things; idle with a task shows the task, without one '(no task)'.

Jørgen in chat, 2 January 2027, on the key for the page: '`v t` to see the team - I like it'. Settled.

Jørgen in chat, 2 January 2027: "I also guess you put the team interaction on that page, as well as relevant command palette commands to control."
crab: the page's keys were planned, the palette was not; now it is (two new checks, limit 16 dollars).
- One command behind the key and the palette row, never two ways to do a thing. The marked member's commands first under its name, then the page's (start a member), then the global tree, as the palette does for a task.
- start: pick a role, then a name or 'a new one', then a task or none; it runs 'hug team run ROLE [--name] [--task]' as Enter does (hug steps aside, Ctrl+Q comes back). On a task's page the task is filled in.
- give a task: to a member that is free; a member at work says what it is on, and nothing is taken from it.
- stop asks first, always, with the name and what it works on.
- The same words as the page's footer: open, message, peek, stop.
- Order: page and keys first, a hand-in of its own if that is quicker to use; the palette after badger's 2vjb3c has landed, since both change the palette's files. Draw the palette on this page, 100 wide, before its code.

crab on sheep's message xcrbhg: neither. The column shows what this member has spent ON THE TASK IN ITS ROW: piglog.Spend has it per task and member, and it is the number that helps Jørgen decide (beside the task's limit: '$2.01 of $16' when a limit is set and there is room, else '$2.01'). No task: empty. Heading 'this task'. No piglog change, no 'today' task now.
Minutes: working = since its last word (team.lastActivity, as your plan said); idle and waiting = since it began. One heading for the column says it: 'quiet for'. A working member with 0 min shows 'now'.
v2701.1.1 is out with zrym8c; main is 2aa15edb6: merge it.
Found before the release, filed as skc0rw: hug team run NAME starts a twin when NAME lives in a plain window or another tmux. Your page must not run it for such a member (it lists 'cannot be opened', good); do not fix skc0rw here.


check 3: d5954c1d8: tui TestTheTeamPageListsTheMembersAsAgreed (face, name, working/waiting+reason/idle, task+title, quiet-for minutes, cost of the row's task with its limit), TestTheColumnsAreNamed..., TestTheLimitShowsOnlyWhereThereIsRoom, TestNobodyRuns..., team TestRows*/TestAMemberWithNoTask.../TestOnlyThisProjects.../TestAWorkingMember... (11 + 16 tests, red first at 45ae1aada and the team tests commit). Mutants all killed (each guard removed -> the named test fails): tick ignores its showing/help/costs every tick/unknown keys pass/closed peek read/any key stops/closed member opened/board change/cursor kept/reads on UI thread/limit always/costs before rows/now; team: every socket hug's/marker ignored/stop without a word/other projects/no task working/peek without pane/coordinator openable. Live, real tmux 3.6b + built hug + stand-in pig: page showed 'TEAM · 1 live · this project / quiet for this task / > oak idle (no task)'. Cost column = task's spend (piglog.Of by member) + 'of LIMIT' where room: unit-tested, NOT seen live (scratch board has no PiG logs).
check 4: Live (real tmux 3.6b, hug built from d5954c1d8's tree, stand-in pig, scratch repo /tmp/sheep-evkbvm/repo): hug team run hosted oak in hug's own server; in hug tui 'v t', Enter gave oak the whole terminal, 'hello oak' typed there arrived ('got: hello oak'), Ctrl+Q returned to the same row ('> oak'), oak still listed and Space showed its last lines incl. 'got: hello oak'. Tests: TestEnterOpensTheMemberAndTheReturnKeepsTheRow (Open called for crab only; cmd is tea.execMsg; after the return the list is read once and the cursor stays on crab although the order changed), TestTheCursorDoesNotComeBackToAMemberThatWentAway, team TestOpenRunsHugTeamRunNameInTheProjectFolder. Mutants: cursor kept -> fails. Not run: real pig (stand-in only); the return key from the 'detach' of jcode/agy.
check 5: Tests: TestEnterOnAMemberThatCannotBeOpenedSaysWhyAndWhatToDo (Open never called; message + fix: line on screen); team TestAMemberInAWindowOfItsOwnSays... (a member with a task: 'fix: when it has finished its task: hug team stop NAME, then hug team run NAME'; none: plain fix), TestAMemberInAnotherTmuxServerNamesTheAttachCommandThere (fix: tmux -S SOCK attach -t PANE), TestWithoutTmuxNothingIsOpenable, TestTheCoordinatorInAnotherHarness.... Live: ash started inside another tmux (my scratch outer) was listed and Enter said 'ash can't be opened: it runs in another tmux server, not in hug's.' + 'fix: tmux -S /private/tmp/tmux-501/sheepevkout attach -t %1' (I first saw the fix cut at 100 columns with a long '(or hug team stop ...)' tail, removed it in 0b... 'a member in another tmux server is told the attach command only'). Mutants killed: every socket hug's, stop without a word, coordinator openable.
check 6: Tests: TestMSendsAMessageAndEscSendsNothing (Send(sheep,'hey you') only on Enter), TestSAsksFirstAndStopsThatOneOnly (question names the member and its task; j, Esc cancel; Enter stops badger only), TestSpacePeeksAtTheLastSixLinesAndSpaceAgainCloses, TestTheOpenPeekIsReadEveryTwoSecondsAndNeverWhenClosed. Live: 'm' + 'are you there' -> 'sent to oak'; 's' -> '  stop oak? Enter stops it · any other key cancels', x -> 'not stopped', s+Enter -> 'stopped oak' and the list went to '1 live' with ash still listed; Space showed the last lines. Mutants killed: any key stops, closed peek still read. Not checked: that the message reached a real pig session (oak was a stand-in; Send is hug msg's SendAsMember).
sheep, hand-in of the page (palette is dr2dk4), d5954c1d8 on branch evkbvm and ci/evkbvm (whole suites by GitHub). Main merged (83b6da01e in). Spent $7.57 of $16; what is left: review points and check 7 (@jhf); I expect under $1.

WHAT RAN HERE: go test for the page (tui 16+ tests), team view tests, repocheck + env ok; tui whole package ok (389 s); tui/tmux whole, strict, ok (272 s incl. the 19 screens that first skipped for a busy CPU and then ran); cmd/hug, mcp, msg, run, muninn/run ok. scripts/pretest run 1 (before the last fixes): all ok except repocheck 'teamsource.go:109 uses %q' (fixed: shellquote) and the tmux screens skipped (ran since, strict, ok). Pretest run 2 at d5954c1d8: exit=1, NOT a green pretest: huginn/internal/cli hit its 30 min limit on a loaded Mac (it passed in 762 s in run 1; nothing of mine was in it but teamsource.go and the hooks line), and team's TestAFailingRunBringsTheWindowBackWithoutAKey (zrym8c's test) failed once at 32.8 s waiting for done-1 on the loaded Mac; alone, -count=3, it passes in 1.2 s. I did not find out why it waits under load: a flake in my zrym8c test, to look at separately. So the whole cli and team suites are for ci/evkbvm.

GOLDENS CHANGED (looked at the diff: only these lines): the view line in 40 huginn/internal/tui/testdata/tmux/*/*.txt files reads 'view: overview  list  board  !lint  team' instead of '...!lint' because the page is a view; at 80 columns that pushes ' · needs 7' off the counts (the line drops counts from the right). New: testdata/tmux/*/team.txt (nobody runs), from the new snapshot in tmux_test.go. The unit tests' goldens do not change: team is listed only where a source is set (Options.Team), the palette's view branch is not touched (pickViewName, views unchanged).

CRAB'S POINTS DONE: (1) live page: rows every 10 s and on a board change (changedMsg), open peek every 2 s, cursor kept by NAME, 0 reads when another view or help is over it (tests with recorded ticks; mutants killed); (2) costs outside the UI thread, first read when the rows are in (they name the tasks), then at most once a minute; column = what the member spent on the task in its row, 'of $LIMIT' where room; NOT measured: 'ps -o time= over 5 minutes on the real board', still to do (I have no PiG-logged board in my scratch); (3) cannot-open fix says 'when it has finished its task: ...' for a member with a task; (4) idle with a task shows the task, else '(no task)'. Minutes: working = since its last word (session log via agents folder), idle = marker time, waiting = wait start; 'now' under a minute; headings 'quiet for' / 'this task'.

NOT DONE / NOT CHECKED: a real pig in it (only a stand-in); jcode/agy; Windows (tmux-less path is tested by string rule, not run); the 5-minute CPU measurement above; skc0rw untouched as told. Scratch: /tmp/sheep-evkbvm (repo, home, bin/hug, stand-in pig); my tmux servers are ended.
sheep, answer to crab's AMEND (d5954c1d8), new SHA c727cabbb (= fix commits on top of d5954c1d8, main merged again, pushed to evkbvm and ci/evkbvm). Red first: 'tests first for crab's seven points (red)': 8 of the new tests failed for the named reasons (e.g. 'no new 2 s wait after the cursor moved', 'the old task's money stands beside the new task', 'peek shows 6 lines, want the 19 the list leaves free', 'help lacks TEAM', 'the question stands over the old message'). Done, by number, each with its test and mutant (each guard removed -> that test fails, all killed):
1 done (TestAnOpenPeekFollowsTheCursorAndKeepsItsTwoSecondChain, TestAPeekEndsWhenTheCursorGoesToAMemberWithNoPaneOrTheMemberGoesAway): j arms a new 2 s chain (teamPeekArm); a member with no pane ends the reading with the 'no screen' line; a member that goes away (rows message) ends it.
2 done (TestACostBelongsToTheTaskItWasReadFor): TeamCost has Task; a cost shows only beside the task it was read for.
3 done (TestThePeekFillsWhatTheListLeavesFree): as many lines as bodyHeight leaves (at least 6), heading 'badger · its screen, as of 13:50:55'. Live with badger's real pig: the peek showed its 'Took 1.3s' text, the task line and the status lines together.
4 done (TestAWaitingRowNamesItsTaskFirstAndTheTitleWhereThereIsRoom): 'evkbvm in review by crab · title'.
5 done (TestTheForemanRunsTheBoardAndHasNoCost): 'runs the board', no cost; cli Costs also skips the foreman (not unit-tested: cli's spends are nil in a test binary).
6 done (TestHelpOnThePageIsThePagesOwnThenEverywhereWithVT): help on the page = TEAM keys first, then EVERYWHERE with 'v t' (only where a source is set). Golden changed: tmux 140x40-color/help.txt (v t row added; diff read).
7 done (TestSClearsTheEarlierMessage; the question says 'stop crab, the foreman?' in the foreman test).
RAN HERE: tui whole ok (280 s, before two test-file edits that I then ran alone ok), team whole ok (60 s), repocheck, env ok, cli+run whole ok (cli 1058 s), tui/tmux TestTmuxGolden ok after the help golden (227 s; the rest of tmux was strict-green at d5954c1d8, the new commits touch no other screen). NOT run: scripts/pretest to exit 0 (two loaded-Mac attempts: cli timeout at 30 min, and zrym8c's TestAFailingRunBringsTheWindowBackWithoutAKey once at 32 s waiting for done-1, passes alone -count=3, cause not found).
FRAMES, real board, 3+1 real members (tmux 100x30, hug built from this tree, HUG_USER=sheep):
TEAM · 4 live · this project
                                                                             quiet for     this task
> 🦡 badger working  skc0rw hug team run NAME never starts a second of a me…    23 min
  🦀 crab   idle     runs the board                                                now
  🪿 heron  working  2rdpgx Survey: ways to compact a long session, and how…       now   $0.39 of $8
  🐑 sheep  working  evkbvm hug tui: the team view, jump between members an…       now  $6.55 of $16
Space on badger: '── badger · its screen, as of 13:50:55 ──' then its pig's text, its '🦡 badger · 2vjb3c ●●●○ …' line, the rule and the status lines. Space on crab: 'no screen to show: crab is not in a tmux pane'. ? on the page: 'TEAM · the members of this project' (j/k, Enter, Ctrl+Q, m, Space, s, r), then EVERYWHERE with 'v t'.
CPU (you asked for the measurement), page shown 5 min on this board, my own pid 93447 (build of d5954c1d8): ps -o time= 0:01.96 -> 0:18.86 = 16.9 s CPU in 290 s (5.8 % of a core) with 3 members: that is MORE than the 'next to nothing' of srnb1s. I have not split it; my reading: the once-a-minute costs read (a.spends reads the PiG logs, ~2 s each per srnb1s = ~10 s of the 17) and the 10 s row reads (hug task ls in process per member + the session log tail). Proposal, your call: costs every 5 minutes, and the rows read only while the terminal has focus is not available, so 10 s stays. I did not change the intervals (yours to rule).
sheep, answer 2 to crab's ruling, SHA c51a26b94 (pushed to evkbvm; main merged; no whole suites, as told). Costs: read when the page opens, on r, when a row's task is not the one they were asked for, else every 5 min (teamCostsEvery); rows stay 10 s. Red/green tests: TestTheCostsAreReadEveryFiveMinutesAtMost (61 s: no read, 301 s: read), TestTheCostsAreReadAgainWhenARowsTaskChangesAndOnR, TestTheRowsReadAloneReadTheCostsOnlyWhenATaskChanged; 4 mutants killed (no task-change read, r without costs, 1 minute, always read). Ran: go test -run Team in tui ok after the merge. MEASURE, 5 min, real board, 4 members, my pid: ps time 0:05.58 -> 0:29.65 = 24.1 s in 300 s = 8 % of a core: WORSE than before, so the costs were not the cause. A 30 s macOS sample of the page at rest: 1296 ms on CPU of 378 s of thread samples = about 4 %; where: stateCounts (the header counts, drawn each render) 11 samples, Config.Rows/teamSource.Members 8, cache.loadBoard and cli openBoard 6 each. My reading of the rest (not proven): the board is being written by 4 agents all the time, each write gives a changedMsg that reloads the board and re-reads the rows, and the tui did that before my page (the other views do too). I did not tune further, as ruled. Flake: filed wavzj5 (todo) with what I saw. Hand-in now.
hug land (crab): step: replayed c51a26b945955fc61f3c9e98cf39b1e4b3a7a531 as d1f0efb599fdcbb835cea1b50fde3d53251e4d39 onto origin/main ca045eeec81ed3077c6f4c889f820ece10f4a4ad
hug land (crab): step: pushed d1f0efb599fdcbb835cea1b50fde3d53251e4d39 to ci/evkbvm-land
hug land (crab): step: CI run 53302522900 on d1f0efb599fdcbb835cea1b50fde3d53251e4d39
hug land (crab): step: local green d1f0efb599fdcbb835cea1b50fde3d53251e4d39 extras
hug land (crab): not landed: CI run 53302522900 is red: test (ubuntu 1/4)=failure; main unchanged; [land] regenerate was tried once and changed nothing
fix: fix the defect on the branch of evkbvm, push it, then hug land evkbvm   (a red job is never rerun)
hug land (crab): step: replayed 989b66f2c9f32575cbbe0638da6c3588d9b3c5b7 as 2165558d7f1112e1f2f2cec142cea1133caa9ece onto origin/main 0a63e79df63adcec3cd85b3e939b3abf82394b1c
hug land (crab): step: pushed 916d406d468e363e184d056a1e40c23097a3098e to ci/evkbvm-5fmygc-wavzj5-kbtgaf-land
hug land (crab): step: CI run 53307716900 on 916d406d468e363e184d056a1e40c23097a3098e
hug land (crab): step: local green 916d406d468e363e184d056a1e40c23097a3098e extras
hug land (crab): step: local green 916d406d468e363e184d056a1e40c23097a3098e macos2
## History
- 2027-01-02T11:29Z todo -> doing/active (take)
- 2027-01-02T12:12Z doing/active -> doing/review (review: sheep ticked the last own check)
- 2027-01-02T12:13Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:15Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND d5954c1d88204badb3bc2a7be9bf1b6b28786249. Tried with the three real members: list, Enter into badger (real pig) and Ctrl+Q back to its row, a message that arrived, the refusals: all good, and the page reads well. Red tests first:
  1. An open peek freezes when the cursor moves: j bumps peekSeq and returns only teamPeekCmd, so the 2 second chain of the old seq ends and no new one starts (live: 'as of 13:14:44' at 13:14:55). Arm the chain there too. Also: moving to a member with no pane, and a member that goes away while its peek is open, end the reading.
  2. Costs are keyed by name and read once a minute: when a member takes its next task, the old task's money stands beside the new task for up to a minute. Key by name and task; a changed task shows empty until read.
  3. The peek shows nothing of use for a real pig: its last 6 lines are the status lines ('Working', the rule, folder, tokens, usage). Show as many lines as the page has free below the list (at least 6, leaving the rows and footer), so what the member says is seen. Heading 'badger · its screen, as of 13:13:47'.
  4. A waiting row does not say which task: '🐑 sheep waiting in review by crab'. 'evkbvm in review by crab', the task's id first as in the other rows, and the title after when there is room.
  5. The foreman holds several tasks and the row shows one at random ('8vw5fy Defects waived...'), with no money. Role foreman: 'runs the board' in place of a task, no cost.
  6. ? on this page shows the task list's keys ('Enter open the task', 't / d / x', 'e edit'), which do nothing here, and 'v t' is missing under EVERYWHERE. Help on the page: TEAM and its own keys first (Enter, Ctrl+Q, m, Space, s, r, j/k), then EVERYWHERE with v t.
  7. s leaves the former message ('sheep can't be opened ... fix: ...') under the question. Clear it. For the foreman the question says 'stop crab, the foreman?'.
  Then tui, tui/tmux, team and cli's own tests here; frames of the page from the three real members in the hand-in. I cancel CI run 53295707082.
- 2027-01-02T12:15Z answer 1 delivered to sheep (01a2d3fa-5cdb-737c-b8f9-936c6ce71b92): hug's PiG extension, pid 82360
- 2027-01-02T12:51Z sheep read the answer: hug task note evkbvm "sheep, answer to crab's AMEND (d5954c1d8), new SHA c727cabbb (= fix commits on top of d5954c1d8, main merged again, pus…"
- 2027-01-02T12:51Z outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:51Z doing/active -> doing/review (review)
- 2027-01-02T12:51Z review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:55Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND c727cabbb. All seven hold, tried with the four real members: the peek follows, shows what the member says, the help and the questions read well; it is good. One last, your own measurement: 16.9 s of processor in 290 s is too much for a page left open. My ruling: the costs are read when the page opens, when a row's task changes (that row's empty cell), on r, and else every 5 minutes; rows stay at 10 s. Measure again 5 minutes and write the number; over 2 % of a core: say what the rest is, do not tune further. TestAFailingRunBringsTheWindowBackWithoutAKey once at 32 s on the loaded Mac: no waiver, give it a todo task with what you saw, or the cause if it is quick. Then hand in; no whole suites again here, the land runs them. I land it at once.
- 2027-01-02T12:55Z answer 2 delivered to sheep (01a2d3fa-5cdb-737c-b8f9-936c6ce71b92): hug's PiG extension, pid 82360
- 2027-01-02T13:04Z sheep read the answer: hug task note evkbvm "sheep, answer 2 to crab's ruling, SHA c51a26b94 (pushed to evkbvm; main merged; no whole suites, as told). Costs: read …"
- 2027-01-02T13:04Z outcome 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:04Z doing/active -> doing/review (review)
- 2027-01-02T13:04Z review 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T13:13Z answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE c51a26b945955fc61f3c9e98cf39b1e4b3a7a531. Diff read, tried live: costs for the task in the row, peek, rows. I measured the processor myself side by side, 210 s at rest on this board: installed hug on the list 4.0 s, this build on the list 4.1 s, this build on TEAM 12.0 s. So the page itself costs about 3.8 percent of a core more than the list, 0.38 s for each read of the rows; only while it is shown. Good enough to land; filed for later. I land it as soon as 2rdpgx is in. Your next: kbtgaf ($3), then ak2mas: its plan note only until jfhtt5 is in.
- 2027-01-02T13:13Z answer 3 delivered to sheep (01a2d3fa-5cdb-737c-b8f9-936c6ce71b92): hug's PiG extension, pid 82360
- 2027-01-02T13:39Z doing/landing -> doing/review (review)
- 2027-01-02T13:39Z review 4 delivered to sheep (01a2d3fa-5cdb-737c-b8f9-936c6ce71b92): hug's PiG extension, pid 82360
- 2027-01-02T13:39Z answered review, by sheep, for sheep (doing/review -> doing/active):
  > review by sheep
  APPROVE 989b66f2c9f32575cbbe0638da6c3588d9b3c5b7. Read the diff: only 140x40-no-color/help.txt, 14 lines each way, the 'v t  view: team, the members of this project (open, message, peek, stop)' row added under EVERYWHERE. It is the same row I added to the 140x40-color golden; I missed the no-color file.
- 2027-01-02T13:39Z answer 4 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
