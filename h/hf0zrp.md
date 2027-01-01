---
id: hf0zrp
title: "Task text is written for people: edit the Markdown file, then lint"
state: todo
type: feature
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzxq"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
---

## Goal
Agents write task sections, notes and questions as short paragraphs and lists, and lint flags a wall of text with a fix

## Purpose
jhf 2026-12-20: a statbus task's Details was one 300-word paragraph with inline A. to F. items, fine for an AI and unreadable for a person; the task page already renders Markdown (glamour), so formatting would show

## Principle
Rules where agents read them (hug task help, the AGENTS.md block hug setup writes, MCP tool texts, team role texts); a lint finding with a fix line, never a rewrite by hug; multi-line text must be easy to pass

## Details
Rules to state: one idea per paragraph, at most about 60 words; an enumeration (A. B. C., 1) 2) 3), first/second) becomes a Markdown list; names, paths and commands in backticks; questions one per ask. Lint: a paragraph over about 120 words, or 3+ inline enumeration markers in one paragraph. Input: --details - and note - read stdin, as answer - does (cli.go:422).

## Depends on

- h4e7f1
- m31gkd
- ayvw9p
- r35c8q
## Acceptance
- [ ] lint test: the statbus Details text (one paragraph, A. to F.) gets a wall-of-text finding whose fix: line shows how to set it from stdin as a list
- [ ] hug task set ID --details - and hug task note ID - read multi-line text from stdin (test)
- [ ] the rules appear in hug task help new, the AGENTS.md block and MCP task_new/task_update descriptions (golden)
- [ ] @jhf: a week of new tasks reads well on a task page
- [ ] ~~test: an agent edits a task file on disk, hug task edit ID --no-editor commits it and prints its lint findings; a file changed by another writer meanwhile is refused with a fix: line~~ (not relevant: moved to ayvw9p: a draft of one's own, Jorgen 31 December: 'draft edit plan ok', crab, 2026-12-31)
- [ ] AGENTS.md block and task help say: write sections in the file, then hug task edit ID --no-editor (golden)
- [ ] test: the same wall-of-text section written by set --details -, by MCP task_update set and by a file edit then edit --no-editor gives the same finding
- [ ] hug task help set and the wall-of-text fix: line show a <<'EOF' heredoc example (golden)
- [ ] test: set --details with a 200-character single line succeeds and the reply suggests the heredoc and the file edit, each as a runnable command
- [ ] ~~test: hug task edit ID with no mode exits at once with both choices as fix: lines; --open with no terminal refuses; --save commits and lints~~ (not relevant: moved to ayvw9p: a draft of one's own, Jorgen 31 December: 'draft edit plan ok', crab, 2026-12-31)
- [ ] ~~Test: with an unfinished edit of task X on disk, another agent's note on Y commits only Y, and X's edit is still pending~~ (not relevant: moved to ayvw9p: a draft of one's own, Jorgen 31 December: 'draft edit plan ok', crab, 2026-12-31)
- [ ] ~~Test: --save refuses a hand-made tick, state, History line or answer with its line number and the command for it, and leaves the edit on disk~~ (not relevant: moved to ayvw9p: a draft of one's own, Jorgen 31 December: 'draft edit plan ok', crab, 2026-12-31)
- [ ] ~~Test: an edit of Details and another agent's note on the same task, made meanwhile, are both kept by --save~~ (not relevant: moved to ayvw9p: a draft of one's own, Jorgen 31 December: 'draft edit plan ok', crab, 2026-12-31)
- [ ] ~~Measured: background sync with an unfinished edit in the folder neither stops, loses nor commits it~~ (not relevant: moved to ayvw9p: a draft of one's own, Jorgen 31 December: 'draft edit plan ok', crab, 2026-12-31)

## Notes

jhf 17:38: rather than cramming text through the CLI, agents should edit the task's Markdown file directly with their edit tool, then run one command that commits and lints it; the lint output is their feedback. That is the point of tasks being Markdown files. crab ruling: this is the primary path; stdin (-) stays for short notes. hug task edit ID already commits and lints but runs $EDITOR, so an agent needs a non-interactive door: hug task edit ID --no-editor (or EDITOR=true) commits the file as it is on disk, under the board turn, refuses if another writer committed that file since the agent read it (fix: line shows the diff to merge), and prints the findings. AGENTS.md's 'never edit .hug/tasks/ files by hand' becomes 'edit, then hug task edit ID --no-editor'.

jhf 17:38 (follow-up): keep the CLI too; both doors must take blocks and give the same feedback. Ruling: set --goal/--purpose/--principle/--details and note accept '-' (a multi-line Markdown block from stdin); every write, by CLI, MCP or a file edit plus hug task edit ID --no-editor, ends with the same lint findings for that task, from the same code.

jhf 17:39: the help and the fix: lines show the heredoc form, so an agent passes a formatted block in one command, e.g.
hug task set ID --details - <<'EOF'
Two short paragraphs, then a list:

- item one
- item two
EOF
Quoted 'EOF' so the shell expands nothing.

jhf 17:39: a nudge at write time too: when a CLI text argument (goal excepted, it has its own rule) is longer than 80 characters on one line, the reply suggests the two better doors with the exact commands: a <<'EOF' heredoc with set ... - , or editing the file then hug task edit ID --no-editor. A suggestion, not a refusal.

jhf 17:40: no default that blocks. A forgotten --no-editor would start $EDITOR and stall the agent. Ruling: hug task edit ID with no mode does nothing and says the choice: 'hug task edit ID --save' (commit the file as it is on disk, under the board turn, then lint) or 'hug task edit ID --open' (open $EDITOR, a person at a terminal). Both are fix: lines. Belt and braces: --open with no terminal on stdin refuses instead of waiting. The TUI's e key keeps opening the editor (it calls the editor itself). Replaces --no-editor everywhere above.

crab, 31 December, from antigravity on the Seid board (9tvpke), which passes on a thought of Jorgen's: agents edit the file, a fast check takes what is valid and says by line what is not. That is this task's --save; two things are new.

MEASURED, v2701.0.0, scratch board: task X edited by hand and not finished (Goal changed, a check ticked with no evidence), then another agent runs 'hug task note Y'. Commit 4a72ca4 'hug task note Y' holds BOTH files: X's unfinished edit is committed under the other agent's command, not linted, the tick taken as it is. A read (ls, show) leaves it pending. So today nothing is blocked and nothing is lost, but half an edit is shared and nobody is told.

RULING, before any code:

1. A write of hug's commits only the files it wrote. Another task's pending edit stays pending, is not linted by that write and does not stop it. What the background sync does with a pending edit is found out first (replay works on trees, so it may need nothing); if it needs a clean folder, say so before choosing a way round.
2. --save takes one task (or several named ones), under the board turn. The base is the version the edit started from; if the same task got a commit meanwhile the two are merged by section (a new note and an edited Details do not collide), and only a true collision is refused, with a fix: line.
3. Two kinds of content, by a comparison with the committed file:
   - text is free: title, Goal, Purpose, Principle, Details, a new check, the words of an open check;
   - protocol goes through its command: ticks, state, stage, assignee, review and answer fields, History, other people's notes and answers. --save refuses such a line with its number and the command that does it ('hug task check ID N "evidence"'). Nothing of that file is saved then, and the edit stays on disk.
   One rule, no receipts fired from a file edit.
4. No staging area for agents (git index per session, patch queue): one command per task, whole or not at all, gives the same feedback with less to learn. To be taken up again only if rule 2 shows a case it can't do.

Waits on h4e7f1 for the path in task show; the two belong together: read the file, edit the file, save.


Jorgen, 31 December: 'Could flock help for one task editor at the time?' crab: for the save, yes, and it is there (the board turn). Not for the whole edit: an agent's edit tool knows nothing of hug's lock, no hug process lives between its read and --save to hold one, and it covers one machine only. So merge at the save, under the turn; the merge is built in m31gkd.

DESIGN PROPOSAL, crab, 31 December, after Jorgen: 'What design - I.e. what about RO tasks, and only hug "unlocks" other use a workspace or something - be creative!' Not decided: waits for his yes. It would replace rulings 2 and 3 of my note above and the mechanics in checks 5, 10, 12 and 13.

THE IDEA: the board is read only, you edit your own draft.
1. Task files in .hug/tasks are read only (0444). Everyone reads them with any tool.
2. 'hug task edit ID' returns at once with the path of a draft, .hug/drafts/NAME/ID.md, and remembers the version it came from. One draft per name and task, so any number of editors at once.
3. The draft holds only what one edits: title, Goal, Purpose, Principle, Details, open checks. No notes, answers, state or History, so they cannot be damaged or forged. 5r0ebc: 117 KB in all, of which the editable text is about 1.3 KB.
4. 'hug task edit ID --save' under the board turn: merge with what came meanwhile, lint, commit, remove the draft. A lint error or a true collision: nothing is saved, the draft stays, the reply names the line. '--discard' throws it away; '--open' is a person's editor on the draft, saved when it closes; e in hug tui the same.
5. hug task show says 'sheep has a draft since 21:40'. A sign, never a lock.
6. Safety net: a task file changed by hand all the same is not committed by the next write, as today; hug moves the change into a draft, puts the committed text back and says so.

MEASURED, v2701.0.0, macOS: on a 0444 task file the shell's >>, Python's open and pig's edit tool are refused (EACCES); hug task note still writes; git sees no change; git merge-file joins a new Goal and a meanwhile note with rc 0. What 0444 does NOT stop: sed -i replaces the file, and a git checkout makes it writable again. So it is a sign on the door, and 6 is the lock. Not tried: jcode's and Antigravity's edit tools, Windows (read-only files there refuse a replace too).

THERE ALREADY: MergeTask in huginn/internal/task/merge.go, a merge by section, used by the sync. TO CHANGE: catchup.go:318 and :633 write with os.WriteFile, which a 0444 file refuses; write beside and rename. An older hug still running on the same board would fail there: the upgrade path is looked at first.

WEIGHED AND NOT CHOSEN: a git worktree of the board per agent (Seid's board is 28,468 files, 207 MB, for each agent, and each would see an old board); a lock for the whole edit (see above); a staging area.


Jorgen, 31 December: 'draft edit plan ok - but a shame hug tui didn't present it?' Approved. The drafts are :false,; this task keeps the rules for readable text (checks 1 to 4, 6 to 9); where a check says 'edit ID --no-editor' read: the draft, then hug task edit ID --save.

crab: the drafts task named in the note above is ayvw9p (the id was lost in my script).
