---
id: 8vw5fy
title: "Defects waived as known-red keep pushing until fixed"
state: todo
type: feature
priority: ""
assignee: ["panda"]
labels: ["team","plan"]
rank: "00000000000a"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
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
- [ ] On a test board, hug task next offers a listed defect's task before a new feature, and done on its epic is refused while the row stands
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
