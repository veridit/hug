---
id: y5vjc9
title: "Rename what users see from muninn and huginn to hug"
state: todo
type: chore
priority: "high"
assignee: ["heron"]
labels: ["team","memory"]
rank: "zzzzzzzzztt"
created: 2026-11-20
updated: 2026-11-20
parent: "9taa9d"
budget: "12.00"
---

## Goal
Every name a user sees says hug: the data folder, the database file, the config, log lines and messages, with old ones moved once.

## Purpose
Jørgen still meets 'muninn' in paths and messages, which makes it look like two tools.

## Principle
Rename what users see in one sweep with a one-time move and a backup; package folders in the code may keep their names.

## Relevant details
Seen 2026-11-20 (Jørgen, rnpdnm request 5: 'why do we have something called muninn still? Shouldn't we rename everything consistently to be hug memory?'). Today on macOS: data and config in ~/Library/Application Support/muninn/ (muninn.db 805 MB, memories.json 18.6 MB, config.json, hook.log); Linux ~/.local/share/muninn and ~/.config/muninn (muninn/internal/config/config.go:155-179). Code mentions: 460 'muninn' and 256 'huginn' in non-test Go (many are package paths, which stay). Proposal: ~/Library/Application Support/hug/ with memory/ inside (hug.db, memories.json, config.json); hug upgrade --apply moves the folder once (backup first), a symlink from the old path for a release, and every message, help text and log line says hug. The muninn/ and huginn/ code folders and Go package names are internal and may stay (users never see them); the README folder table explains them.

## Depends on

- z4nxvy
- he85eg
- ayjnq5
## Acceptance
- [ ] A list of every user-visible 'muninn'/'huginn' (paths, file names, messages, help, logs) is in a note, from a grep with the command
- [ ] hug upgrade --apply moves the data folder to the hug name with a backup, and hug mem config shows the new paths (test on a temp HOME)
- [ ] No message, help or log line a user sees says muninn or huginn, except the mascot text and the compatibility links (test greps the strings)

## Notes

crab: JØRGEN ASKS FOR THIS NOW, 2 January 2027. In chat: "I also notice /Users/jhf/Library/Application Support/muninn Contains lots of files, didn't we convert to hug? Or is there a task to complete the transition and we just run hug upgrade for each project to complete the removal of those files?" On p277bp, request 2: "I'm stuck on the selection of the image. Everything else can be done of going to just one name and one tool, hug." FACTS today: the folder holds one machine's memories, settings, logs and team state, not one project's; nothing was ever moved (internal/datadir/datadir.go names 'muninn' on all systems); so it is ONE move per machine, not one per project. The server name in the apps, the commands and the branches already say hug. Also left: the file .muninn/client in a project folder (Brovs, frogs, Gyldendal on his Mac) and the release tags' old names in README:106.
HARD PART: 14 hug processes have the database open now, and older hugs keep running for days (jcode, Antigravity, the foreman): a moved folder must not leave an old process writing into a new, empty 'muninn' folder and losing memories. Design that first: who stops writing, who waits, what an old hug meets, how it is undone; the symlink may be the answer, prove it with an old and a new hug side by side. SQLite with its -wal and lock files moves only when nobody has it open, or with a folder rename on the same disk: say which and why.
CODE FOLDERS muninn/ and huginn/: he wants one name; he has not spoken of the code. Separate last step, when no branch is open, as mechanical as possible; ask him before it.
ORDER: after z4nxvy (hug upgrade fails on his Mac) and he85eg (3.4 GB, most of it copies, should not be moved and backed up).

crab, 2 January 2027: heron takes the PLAN (architect; no code), limit 4 dollars of the 12. Jørgen: 'Everything else can be done of going to just one name and one tool, hug.' The plan covers, in this order: z4nxvy (hug upgrade fails today on this Mac and its fix: lines go in a circle: find the cause by reading, and with a COPY of the small files only), he85eg (what may be tidied, with a list Jørgen reads before anything is deleted), then the one move of the data folder: every place that names muninn/huginn for a person or on disk, what an old hug still running does during and after the move, how it is undone, what is never renamed. Read only on his live folder: no write, no upgrade, no delete there. End with steps a builder can land one at a time, each with its red test, and the questions for Jørgen laid out.
