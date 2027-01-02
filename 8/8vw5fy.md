---
id: 8vw5fy
title: "Defects waived as known-red keep pushing until fixed"
state: "doing"
type: feature
priority: ""
assignee: ["crab"]
labels: ["team","plan"]
rank: "00000000001q"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
doing_since: "2026-12-25T12:43"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
---

## Goal
A defect parked as known-red or pre-existing keeps coming back to an agent as its next step, until it is fixed.

## Purpose
Jørgen 2026-12-25 16:08Z, on four Seid epics that each got a 'Bounded-memory & zero-waiver gate' as acceptance text: 'And this is a failure of poking - I.e. of the automated guidance of a harness to ensure quality of work - and to push trough.' An agent told to stop waiving defects wrote the ban into more tasks. Nothing pushed anyone to fix one.

## Principle
The harness pushes, not more text: hug reads the lists itself, with no model call. A waiver is an open piece of work with an owner, or it is refused. Each project names its own list files; hug knows no Seid paths. A poke names one defect and one command, is logged with what followed (g681hf check 3), and stops when it leads to nothing. Design first.

## Details
Measured read-only in Seid's checkout 2026-12-25: 8 rows left in the parity, runtest and Perceus known-red lists point at 7 tasks (30z20h, be369v twice, btbrtc, 026bax, t2yt5b, 7gbsd8, 3bf2se); all 7 are todo with nobody assigned. Row btbrtc also names pkys6b, which is dropped. The Linux nightly list has 206 rows, all owned by b6ezs6: todo, nobody, last updated 2026-11-16. The other known-red lists are empty, so the lists do get emptied when someone works on them. Proposal: (1) hug.toml names the list files and how a row names its task. (2) hug reports rows whose task is missing, dropped, done or has no assignee. (3) Those tasks go ahead of new features in hug task next. (4) An epic is not done while a row belongs to it or its children. (5) An idle agent holding such a task is poked with the row and the command that shows it red.

## Depends on

## Acceptance
- [x] A design note answers: how a project names its lists, what counts as moving, when the poke fires and when it gives up; approved by the coordinator
- [x] On a test board, a listed defect whose task is dropped, done, missing or unassigned is reported with a fix line
- [x] On a test board, hug task next offers a listed defect's task before a new feature, and done on its epic is refused while the row stands
- [ ] Live in one project: an idle agent is poked with one listed defect, and the log shows what followed

## Notes

DESIGN, draft by crab 2026-12-25, waits on orangutan's answer (message x6f09z) before check 1 is ticked.
WHY TODAY'S POKE MISSED IT. piginbox/poke.go pokes a stalled member at most twice (PokeCap) about the task it already holds: an open check, a ticked check without a note, no review. So (a) a defect nobody holds is never mentioned; (b) any note passes, also one that says '8 known-red leaks'; (c) it runs only under hug team run, and Seid's coordinator is a jcode session; (d) nobody pokes the coordinator, who is the one that can give the work out.
WHAT THE LISTS SHOW (Seid, git history): work empties them when somebody has it. runtest-known-red went from 10 rows to 3 on 2026-12-07 in one directed round; parity-known-red has the same 3 rows as the day it was made, 2026-11-01.
1. CONFIG, in hug.toml on the board, off when absent: [defects] lists = ["compiler/test/**/*known-red*.tsv"]. A row is a line that is not empty and not a # comment. Its task is the first board id, or old alias such as TASK-1939, on the line. Rows are grouped by task, so 206 rows on b6ezs6 are one defect, not 206.
2. hug task defects: one line per task: rows, state, assignee, days since anything moved. MOVING means a row left the list, or the task got a commit; a note alone does not count, or writing about the defect would silence the poke. UNOWNED means the task is missing, dropped, done or without assignee; each gets a fix line (hug task set ID --assignee NAME, or hug task new). --check exits 1 on an unowned row, so a project with its own land script can use it; hug land runs it for rows the branch ADDS, never for old ones.
3. hug task next: the foreman's plan keeps its order; then defect tasks; then the rest. hug task plan prints the defects that are not in it.
4. DONE on an epic is refused while a row belongs to it or a descendant, with the rows and hug task defects as the fix.
5. POKE. A member: when its task is finished and the plan has nothing for it, its next turn is a defect: the task, the row, the list file. The coordinator, in any app: one message a day while a defect has not moved for 3 days, naming only the one that stood longest and one command. It goes the way a timed wake goes (qsv5yk), so it works in jcode too and needs no idea of whether the session is idle.
6. GIVING UP. The same defect is named at most 3 times; then it goes as one question to the person who owns the board, with the three dates, and the next defect takes its place. hug task wait on the task, with a reason, silences it until the date. Each poke is logged with what followed (g681hf check 3).
NOT IN THIS TASK: reading evidence notes for words like 'known-red'. I counted them read-only: 93 lines of check evidence on Seid's board carry such a word, and of the 6 I read all named it to report a gate honestly ('known-red list untouched', '0 rows'). A word filter would punish that. The rows are facts; the words are not.
FIRST STEP: 1 and 2 (read only, no poke), run on a copy of Seid's lists. Then 3 and 4, then 5 and 6 live.

DESIGN, decided by crab 2026-12-25 after orangutan's answer fw1zeb (the user of this in Seid). Changes to the draft:
- Poke at once when a row is ADDED or a task's row count goes up. The other pokes: a row's task is unowned AND not in the plan; a row names a dropped or done task; a planned defect that has not moved.
- To the holder, else the coordinator. ONE message a day in all, with every due defect in it, each as row, task and next command (the draft said one defect per message; orangutan prefers one message, and it is one turn either way).
- Silent while the task carries a hug task wait on something running or on a person; it speaks again when that wait ends.
- Being in the plan silences the 'unowned' line, not the 'has not moved' line: 24 hours when a live member holds the task, 3 days when it is only planned. Otherwise putting eight tasks in a plan would silence hug for good, which is what writing a gate into four epics did.
- Moving stays a row removed or a commit on the task, not a note. orangutan proposed a note; a note is how this failure looked.
- A row that passes but is still listed (two of Seid's eight today): hug does not run a project's tests, so it cannot know. The project's gate already fails on it. Not in this task.
- Giving up is unchanged: 3 times, then one question to the board's owner with the dates.
First step for the engineer: points 1 and 2 of the draft plus --check, read only, no poke.

check 1: crab approves the draft with the changes in the note 'DESIGN, decided by crab 2026-12-25': lists in hug.toml [defects]; moving is a row removed or a commit; one message a day; gives up after 3 with one question to the owner

Addition from orangutan (65yvna), agreed by crab: a commit counts as moving on ANY branch, not only main, when it names the task (Refs: ID, or the ID in its message): Seid's commits sit on a lane branch for a day or two before they land. Test it with a commit on an unmerged branch.

STEP 1 BUILT, tip 2a3a85750 (branch 8vw5fy, main merged, pushed). Config: hug.toml [defects] lists = [globs from the repo top, ** = any folders]; off when absent (says so, with the line to add). hug task defects [--check], read only: rows = lines not empty/#; a row's task = first word that is a board id or alias, else an id-shaped word (6 of 0-9a-z with a digit) or alias-shaped (TASK-12) = MISSING task, else the row names no task (its own line). Grouped by task: 'ID  N rows  state  assignee  idle Nd  title' + 'fix:' line when UNOWNED (missing, dropped, done, no assignee; fixes: hug task set ID --assignee NAME / --state todo / hug task new ...). Idle = days since the later of: a commit naming the task on ANY branch (git log --branches --remotes, excluding hug/* so the board's own commits do not count; -F -i --grep), a commit in which a row of it left a list (one git log -p over the list files, minus lines > plus lines), else the commit that first listed it; a note does not move it. --check exits 1 with the first fix. --json: defects[], rows, unowned. Code: task/defects.go (config, glob, rows, link), cli/defects.go. Tests: task/defects_test.go (config, ** glob, comment/blank rows, alias, missing, no task), cli/defects_test.go (off; grouping + owners + fixes + --check 1; --check 0; ** lists; board folder not read; idle 20d untouched / note does not move / row removed 9d / commit on an unmerged branch 3d). Written red first (build error 'undefined: DefectListGlobs'). Mutants killed: board branch counts (M1), added row moves (M2), --check exit removed (M3), no ** (M4), board folder scanned (M5, first needed a new test). Ran: cli Help|Complete|Command|Usage|Docs|Flag|Defects|WrongArg 24 s ok, task whole + ./internal/... ok, vet ok. NOT run: the whole cli package (load 24-29, crab's rule); NOT done by design: no poke, no plan/next change, no epic refusal, no hug land hook (steps 3-6); not tried on Seid's real lists (synthetic fixtures only); the 500-commit cap on list history; idle for rows whose task id appears in a list but whose first listing is older than the cap falls back to the commit grep.

check 2: TestDefectsGroupsRowsByTaskAndNamesWhoOwnsEachOne (cli/defects_test.go): dropped, no-assignee, missing zz9q8x and a row naming no task each reported with a fix line; --check exits 1; TestDefectsCheckPassesWhenEveryRowHasAnOwner exits 0. Branch 8vw5fy tip 2a3a85750, synthetic board.

crab, review: AMEND at 2a3a85750. The shape, the fix lines, --check and the branch rule are right. I held it against Seid's real repository, read only, and four things break there.
1. MUST, the wrong owner. All 206 rows of tools/nightly_yarlung_linux_known_red.tsv read '... TASK-2057 b6ezs6 Linux-only memcheck triage ...'. TASK-2057 is an alias of n8zmjw (doing, orangutan), b6ezs6 is the task (todo, nobody). First word wins gives n8zmjw, so the biggest unowned defect of all shows as owned. Rule: a board id anywhere on the line goes before any alias; aliases only when no id is there. Same order for the missing ones. Test with that line.
2. MUST, the time. defectMoves runs one git log for every task on the board, not only the listed ones. In Seid a --grep that finds nothing takes 0.2 to 0.3 s, and the board has 3,091 tasks: over ten minutes. Ask only for tasks that have a row, and make it one git log for all of them. Test: the number of git processes does not grow with the tasks on the board.
3. MUST, which files. WalkDir goes through the whole folder, also ignored ones: Seid has other checkouts of itself in .lane/*, so a pattern that begins with ** counts each row many times. Take git ls-files -z --cached --others --exclude-standard with ':(glob)PATTERN' (0.02 s there); it knows ** itself, so GlobMatch goes away. Test: an ignored folder with a copy of the list.
4. MUST, commits by alias. Seid's older commits say TASK-1939, not 30z20h (git log finds a0d99f9cf1 for the alias, nothing for the id). A commit that names the task by an alias counts. And match whole words: an id inside a longer word or a commit hash is not the task.
5. Small: with unowned rows and no --check, next: names hug task defects itself. Give the first fix.
Then try it yourself on a clone of Seid in your scratch folder (git clone --shared, with the board branch and [defects] in the clone's board only; never the checkout itself) and put the printed lines and the seconds in the note. It should show 8 rows on 7 tasks plus 206 on b6ezs6, unless they changed since noon.


check 2: TestDefectsGroupsRowsByTaskAndNamesWhoOwnsEachOne (cli/defects_test.go): dropped, no-assignee, missing zz9q8x and a row naming no task each reported with a fix line; --check exits 1; TestDefectsCheckPassesWhenEveryRowHasAnOwner exits 0. Branch 8vw5fy tip 2a3a85750, synthetic board.
AMEND done, tip 8863eef2d (pushed, main merged). 1 OWNER: LinkRows/Linker: a board id anywhere on the line before any alias; missing: id-shaped before alias-shaped. Test TestABoardIdOnTheLineBeatsAnAliasBeforeIt ('TASK-2057 b6ezs6' -> b6ezs6). 2 TIME: only listed tasks are asked about, two git logs in all (row history; commits by id/alias); TestDefectsGitProcessesDoNotGrowWithTheBoard (2 vs 26 tasks: same count, and no unlisted id in any git argument). Also found on the real clone: LinkRows rebuilt the board index per diff line (16 s) -> Linker built once; and the --grep regex with 22 alternatives took 4.5 s on 52,000 commits -> fixed strings, one --grep each, whole-word test in Go (0.2 s). 3 FILES: git ls-files -z --cached --others --exclude-standard with ':(glob)PATTERN' and ':(exclude).hug'/.git; GlobMatch and the walk are gone; TestDefectsDoesNotReadIgnoredFolders (lane/ copies ignored, untracked list counts). 4 ALIAS COMMITS: counted, as whole words ('ab<id>cd', 'TASK-19390', 'x<id>' do not count): TestDefectsCommitsByAliasCountAndAnIdInsideAWordDoesNot. 5: next names the first fix (TestDefectsNextNamesTheFirstFix). Mutants killed: ignored files read, no whole word, no alias commits, no alias at all, alias before id, all tasks asked about. REAL CLONE (git clone --shared of seid-lang into ~/panda-scratch/seid-clone, origin removed, board worktree from hug/tasks, [defects] lists = ["**/*known-red*.tsv", "**/*known_red*.tsv"] added to the clone's board hug.toml only; Seid's checkout untouched): hug task defects prints, in 1.5 s (0.8 s with --check, exit 1): baccwm 1 row todo no assignee idle 84d; 30z20h 1 row idle 54d; 3bf2se 1 row idle 53d; btbrtc 1 row idle 17d; 026bax 1 row idle 17d; b6ezs6 206 rows todo no assignee idle 13d 'Linux-only memcheck reds: triage 114 programs from the yarlung bootstrap'; be369v 2 rows idle 12d; 7gbsd8 1 row idle 11d; each with 'fix: hug task set ID --assignee NAME'; next: hug task set baccwm --assignee NAME. That is 8 tasks, 214 rows: 8 rows on 7 tasks plus 206 on b6ezs6, and baccwm is new since noon (t2yt5b is not listed any more). Before the two speedups the same command took 16.5 s, then 5.4 s. Ran: cli Defects|Help|WrongArg and task Defects ok, vet ok. Not run: whole cli package (load).
AMEND 2 done, tip 0125f05d7 (pushed). 1 MUST: defectGit now returns git's error; defectFiles returns an OperationError naming the pattern and git's words with fix 'run git -C TOP ls-files -- :(glob)PATTERN and fix what it says, or correct the pattern'; test TestDefectsGitFailingIsAnErrorNotAnEmptyList (exit non-zero, no 'nothing is listed', fix: line; with and without --check). The two history logs stay best effort: idle shows 'idle unknown' (json idle_unknown): TestDefectsHistoryFailingShowsIdleAsUnknown. 2: a pattern matching no file is named ('pattern "moved/*.tsv" matches no file' + fix: correct or remove it in hug.toml [defects]), json patterns_without_file, next names it, --check exits 1: TestDefectsAPatternWithNoFileIsNamedAndFailsCheck. A tracked list deleted in the tree is skipped by a stat (still in ls-files --cached), not read, and counts as a pattern with no file: TestDefectsATrackedListDeletedInTheTreeIsSkippedAsGone. Red first (undefined: defectGitFail). Mutants killed: ls-files error swallowed, no stat (ErrExist variant), --check ignores patterns, idle-unknown dropped, pattern unnamed. Ran: cli Defects|Help|WrongArg ok, vet ok. Seid clone: --check still 1.4 s, exit 1, 8 tasks. One consequence: a pattern whose only list was deleted in the tree now fails --check until its line leaves hug.toml.
POINTS 3+4 built, branch 8vw5fy-next (from 0125f05d7, main merged, pushed), tip 303df978b. next: Filter.Defects (pointer, keeps Filter comparable for the TUI) ranks plan 0, listed defect 1, rest 2 in the same stable sort; every filter still applies; request/question/aging order unchanged. plan: prints 'known defects not in the plan' (open tasks, id, rows, title), json defects_not_in_plan. done on an epic: refused while a row belongs to it or a child, naming file:line (task) with 'fix: hug task defects ...'. (An epic has no grandchildren on this board: invalid-parent says an epic has no parent, so 'descendant' is the children.) COST: no [defects] = no git call (test counts calls: 0); with it = one rev-parse + one ls-files --cached, no history log (test: exactly those two). A broken list never stops next (TestNextWithAFailingListStillAnswers). Seid clone, next, best of 5 at load 30-47: 0.21 s without [defects], 0.24 s with (first version, ls-files --others over the whole tree: 0.30 s = +90 ms; so next/plan/done read TRACKED lists only, hug task defects still sees untracked ones). Tests red first (red line: with the row, next = e2nczs, want the defect jxjzp1 before the feature). Mutants killed: defects not ranked, defect before plan, git started without [defects], done not refused, children not read, planned shown among the unplanned. Ran: cli TestNext*/TestPlan*/TestDoneOnAnEpic/Defects/Help/WrongArg ok, vet ok. Not run: whole cli (Sheep measures). Not done: check 4 is live.
AMEND 3 done, branch 8vw5fy-next tip 93cd6fa4e (pushed, main merged). 1: done uses defectTasksStrict: any git or file failure refuses done with the error and 'fix: hug task defects ...'; next and plan stay best effort. TestDoneWithAnUnreadableListIsRefusedNotLetThrough (git ls-files failing, and a list file chmod 0). 2: done is refused for any task a row names, not only epics (epic: rows of its tasks too): TestDoneOnATaskWithARowIsRefusedNamingFolderAndBranch. 3: the refusal says '(read in FOLDER, branch BRANCH; in another checkout the rows may already be gone)'. TestDoneWithNoDefectsTableStartsNoGit: 0 git calls without [defects]. Red first (exit 0, want a refusal). Mutants killed: own rows not counted, error ignored, no folder/branch, read error ignored. Ran: cli TestDone*/TestNext*/TestPlan*/Defects/Help/WrongArg ok (46 s), vet ok. Not run: whole cli. HANDOVER: nothing else open on 8vw5fy except check 4 (live), crab's after landing.
hug land (crab): step: replayed 62bfa89125a3bc22f44da4de0f752dd494babf13 as 967ba5656e376647e4791ffac651f180acd9c532 onto origin/main 063bdf01db89bf75c9412cde66852b77e42f254e
hug land (crab): step: pushed 967ba5656e376647e4791ffac651f180acd9c532 to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-land
hug land (crab): step: CI run 51822720896 on 967ba5656e376647e4791ffac651f180acd9c532
hug land (crab): step: local green 967ba5656e376647e4791ffac651f180acd9c532 extras
hug land (crab): not landed: batch hptg9a, en01tv, fy8hh9, 9j9gsk, 8vw5fy: CI run 51822720896 is red: test (windows 3/8)=failure; main unchanged
fix: fix the defect on the branch of hptg9a en01tv fy8hh9 9j9gsk 8vw5fy, push it, then hug land hptg9a en01tv fy8hh9 9j9gsk 8vw5fy   (a red job is never rerun)
hug land (crab): step: replayed 7f9db2079950f5d005f1b7d07b331bbaaa89fbdb as c3ccb1e1af7f3d122dd351c017b0190e018866fc onto origin/main 7d9948fba5046ea8cce6ccf0ac5c4b66a053f982
hug land (crab): step: pushed 07918caa5e6c42270b34033e977ef3e2b8f40d0b to ci/hptg9a-en01tv-fy8hh9-9j9gsk-8vw5fy-3cxk52-land
hug land (crab): step: CI run 51825092739 on 07918caa5e6c42270b34033e977ef3e2b8f40d0b
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b extras
hug land (crab): step: local green 07918caa5e6c42270b34033e977ef3e2b8f40d0b macos
landed 52bd1d9 on main 2026-12-25: tests (red): [defects] lists, hug task defects and --check (8vw5fy step 1)
landed 09b5e4a on main 2026-12-25: hug task defects [--check]: the project's known-defect lists by task, owner and…
landed 4314b43 on main 2026-12-25: tests (red): board id before alias, ignored folders, git processes not growing…
landed 00487be on main 2026-12-25: defects: board id before alias, files from git ls-files, two git logs for all…
landed f3de838 on main 2026-12-25: defects: a Linker built once and fixed-string greps: Seid's 206+8 rows in 1.5 s…
landed 1bc9488 on main 2026-12-25: tests (red): git failing, a pattern with no file, a deleted tracked list (8vw5fy…
landed 0125f05 on main 2026-12-25: defects: a git failure is an error, a pattern with no file is named and fails…
landed e905199 on main 2026-12-25: tests (red): next offers listed defects after the plan, plan prints the…
landed 2ace451 on main 2026-12-25: hug task next offers listed defects after the plan; plan prints the unplanned…
landed 303df97 on main 2026-12-25: defects next: tracked lists only in one ls-files (30 ms on Seid, was 90); help…
landed 532436d on main 2026-12-25: tests (red): done refused for any task with a row, for an unreadable list…
landed 93cd6fa on main 2026-12-25: done: refused for any task with a row and for an unreadable list; names the…
landed 62bfa89 on main 2026-12-25: tests: the defects tests run in parallel, as hptg9a's guard asks (8vw5fy)
landed 7f9db20 on main 2026-12-25: tests: the refused done's folder in its long form (Windows), and no chance match…
landed c3ccb1e on main 2026-12-25: Land 8vw5fy on main (8vw5fy)
hug land (crab): on main c3ccb1e1af7f3d122dd351c017b0190e018866fc (CI RUN 51825092739, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 21 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2612.0.52 (52bd1d9)
handed on after v2612.0.52: check 3 open, panda's active work
Check 3, v2612.0.52 on a made-up board (~/.jcode/scratch/defects-trial): with lists = known-red*.tsv naming 7gp21f (last in order), hug task next offers 7gp21f before Feature B, which is first on the board; hug task plan lists it as not in the plan; hug task done on its epic s8pqh5: exit 1, 'its tasks have 1 row(s) in the known-defect lists: known-red.tsv:2 (7gp21f)'. Row removed: next offers Feature B.
orangutan 26 December 01:32Z (bnh2ae): Seid's gate30 landed, and hug task defects there went from 214 rows on 8 tasks to 207 on 2 (b6ezs6, 30z20h). Seven rows on six tasks had been idle for up to three months; the list and the owners set from it made them visible. Check 4 stays open: this does not say that an idle agent was poked. Asked orangutan.
orangutan (p627y4): none of the seven rows moved by a poke; Jorgen asked about the list on 25 December and orangutan set owners on six tasks that had none. Possible live case: b6ezs6 (206 rows, orangutan's, idle 13 days, waits for Jorgen's word on a Linux run). orangutan reports if poked.
crab, 1 January: check 4 needs one project with a list of known defects and an idle agent; asked orangutan whether Seid has seen one poke.
crab, 2 January: an odd single failure (exit 1, 1 of 4) while trying skc0rw was not waived: 23 repeats were right, the one difference was output to /dev/null, and that is a real defect in v2701.1.1, filed as kbtgaf.
## History
- 2026-12-25T12:43 todo -> doing/active (take)
- 2026-12-25T12:51 doing/active -> doing/review (review)
- 2026-12-25T12:52 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND at 8863eef2d, one MUST and one small; everything else is right, and trying it on the clone paid off twice. 1. MUST: a failure must not read as 'no defects'. defectGit turns every git error into an empty answer, so when ls-files fails defectFiles gives no files, the command prints 'nothing is listed as a known defect' and --check exits 0. Let defectFiles return git's error with a fix line; the two history logs may stay best effort, but then idle is shown as unknown, not left out silently. 2. A pattern that matches no file is a moved or misspelled list, or one that is gone for good: name the pattern, with the fix (correct or remove it in hug.toml [defects]), and --check exits 1. A tracked list deleted in the working tree but not yet committed is still in ls-files --cached: skip it as gone, do not fail on reading it (Seid means to delete its lists). Tests for: git failing, a pattern with no file, a deleted tracked list. Focused tests only.
- 2026-12-25T12:52 answer 1 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T12:54 panda read the answer: hug task note 8vw5fy "AMEND 2 done, tip 0125f05d7 (pushed). 1 MUST: defectGit now returns git's error; defectFiles returns an OperationError …"
- 2026-12-25T12:54 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T12:54 doing/active -> doing/review (review)
- 2026-12-25T12:58 outcome 1 acknowledged by crab
- 2026-12-25T12:58 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 0125f05d72 step 1. Branch 8vw5fy, tip 0125f05d763b003655d57498d70a4e5b4aa91984. All three are right. I land it with hptg9a, en01tv, fy8hh9 and 9j9gsk. hptg9a's guard will ask your tests for t.Parallel or a seam: the ones that set defectGitTrace or defectGitFail stay serial. Next for you, on a new branch from this tip: points 3 and 4 of the design. hug task next offers a listed defect's task after the plan and before the rest; hug task plan prints the listed ones that are not in it; done on an epic is refused while a row belongs to it or a descendant. One thing to keep in mind: next runs often, so reading the lists must cost it nothing when [defects] is absent and under 50 ms when it is there; idle days are not needed there. Red tests first, one review, at most $5. No whole cli run: Sheep is measuring.
- 2026-12-25T12:58 answer 2 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T12:59 doing/landing -> doing/review (review)
- 2026-12-25T12:59 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 0125f05d763b003655d57498d70a4e5b4aa91984. Branch 8vw5fy. The same approval with the right SHA: I mistyped it a minute ago. Nothing else changes; go on with points 3 and 4 as I wrote.
- 2026-12-25T12:59 answer 3 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T13:05 panda read the answer: hug task note 8vw5fy "POINTS 3+4 built, branch 8vw5fy-next (from 0125f05d7, main merged, pushed), tip 303df978b. next: Filter.Defects (pointe…"
- 2026-12-25T13:05 outcome 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T13:05 outcome 3 acknowledged by crab
- 2026-12-25T13:05 doing/landing -> doing/review (review)
- 2026-12-25T13:05 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND at 303df978b (branch 8vw5fy-next); next, plan and the 30 ms are right. 1. MUST: done is a gate, so there an unreadable list is not 'no rows'. defectTasks may stay best effort for next and plan, but for done it returns git's or the file's error and done is refused with its fix line. Test it. 2. MUST, the same hole one level down: done on the task a row names closes over the row just as an epic does, and then it stands there as 'done, unowned'. Refuse it for any task with a row, not only for one with children. 3. The lists are read from the folder it runs in, which may be an old checkout: say in the refusal which folder and branch the rows were read in, so nobody hunts for rows that are gone on main. Then it goes with the others. Focused tests.
- 2026-12-25T13:05 answer 4 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T13:08 panda read the answer: hug task note 8vw5fy "AMEND 3 done, branch 8vw5fy-next tip 93cd6fa4e (pushed, main merged). 1: done uses defectTasksStrict: any git or file f…"
- 2026-12-25T13:08 outcome 4 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T13:08 doing/active -> doing/waiting (wait)
- 2026-12-25T13:09 outcome 4 acknowledged by crab
- 2026-12-25T13:11 doing/waiting -> doing/active (resume); was waiting_asked_by: panda; waiting_on: amend 3 at 93cd6fa4e with crab; check 4 live after landing; waiting_since: 2026-12-25T13:08
- 2026-12-25T13:11 doing/active -> doing/review (review)
- 2026-12-25T13:11 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 93cd6fa4e8397a9d599774c43ea99747ed07a605. Branch 8vw5fy, which I moved forward to the tip of 8vw5fy-next. All three are right. Check 4 is mine after the release. One correction for 3cxk52's role text: write 'you alone talk to {owner}.', because {owner} already says who owns the board.
- 2026-12-25T13:11 answer 5 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T13:34 doing/landing -> doing/review (review)
- 2026-12-25T13:34 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 62bfa89125a3bc22f44da4de0f752dd494babf13. Branch 8vw5fy. 93cd6fa4e plus crab's test-only commit (t.Parallel in 15 tests), reviewed by sheep (8tsyar).
- 2026-12-25T13:34 answer 6 delivered to panda (01a2acdc-abf0-7046-ac1a-5ae5e5d1bc54): hug's PiG extension, pid 468
- 2026-12-25T13:53 doing/landing -> doing/review (review)
- 2026-12-25T13:53 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 7f9db2079950f5d005f1b7d07b331bbaaa89fbdb. Branch 8vw5fy. crab's test-only fixes from the red land, reviewed by panda (daa2tn).
- 2026-12-25T13:53 answer 7 delivered to panda (01a2ae51-1c49-77c5-a2a1-fa10f1f4250c): hug's PiG extension, pid 14313
- 2026-12-25T14:33 doing/active -> doing/waiting (wait)
- 2026-12-29T00:25 doing/waiting -> doing/active (woke: the date 2026-12-29 has come); was waiting_asked_by: crab; waiting_on: Orangutan tells of the first listed defect a poke moves, check 4; waiting_since: 2026-12-25T16:32; waiting_until: 2026-12-29
- 2027-01-01T20:33 crab back on it after the wait
