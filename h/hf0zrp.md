---
id: hf0zrp
title: "Task text is written for people: edit the Markdown file, then lint"
state: todo
type: feature
priority: ""
assignee: []
labels: ["tui"]
rank: "zzzzzzzzzzxl"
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

## Acceptance
- [ ] lint test: the statbus Details text (one paragraph, A. to F.) gets a wall-of-text finding whose fix: line shows how to set it from stdin as a list
- [ ] hug task set ID --details - and hug task note ID - read multi-line text from stdin (test)
- [ ] the rules appear in hug task help new, the AGENTS.md block and MCP task_new/task_update descriptions (golden)
- [ ] @jhf: a week of new tasks reads well on a task page
- [ ] test: an agent edits a task file on disk, hug task edit ID --no-editor commits it and prints its lint findings; a file changed by another writer meanwhile is refused with a fix: line
- [ ] AGENTS.md block and task help say: write sections in the file, then hug task edit ID --no-editor (golden)
- [ ] test: the same wall-of-text section written by set --details -, by MCP task_update set and by a file edit then edit --no-editor gives the same finding
- [ ] hug task help set and the wall-of-text fix: line show a <<'EOF' heredoc example (golden)
- [ ] test: set --details with a 200-character single line succeeds and the reply suggests the heredoc and the file edit, each as a runnable command
- [ ] test: hug task edit ID with no mode exits at once with both choices as fix: lines; --open with no terminal refuses; --save commits and lints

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
