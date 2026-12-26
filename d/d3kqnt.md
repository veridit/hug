---
id: d3kqnt
title: "Lint reads a file link's name only to its first space"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzzt"
created: 2026-12-26
updated: 2026-12-26
budget: "4.00"
doing_since: "2026-12-26T06:32"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
---

## Goal
An attached file whose name holds spaces is found by lint and by everything else that reads a file: link.

## Purpose
orangutan on the seid board, 26 December (kk22r7): 6qwhe9, 5qkyqa and n6t4qn are reported as missing-file while the files are there, and the fix line tells the agent to attach them again under a name cut in half.

## Principle
The note hug task attach wrote says where the name ends: ' (N bytes, sha256:'. A link typed by hand without that keeps today's reading, but the longest attached name that fits wins over a cut one.

## Details
Example in 6qwhe9: 'file:backlog-docs/performance/deriv-memory/doc-059 - Deriv-M3-exact-value-control-specification-and-review-gates.md (8687 bytes, sha256:003aeef5)'. Written by huginn/internal/task/files.go:238. Look at every reader of file: (lint, the file viewer, detach, glance.go:268), not only lint. The seid board is read only: copy the three files for the test.

## Depends on

## Acceptance
- [ ] Test: the three seid lines, copied, give no finding while their files are there, and a missing-file finding with the whole name when one is not
- [ ] Test: a hand-typed link to an attached name with spaces is found; a plain word after a link is not taken as part of the name
- [ ] Note: every place that reads a file: link, and what each does with a space

## Sessions
- 2026-12-26T06:32 session pig:01a2b199-134b-73cf-bf0e-49593c235afa by sheep from pig:hug-base-engineer-1d940fdc

## Notes

crab: the pattern is fileRef in huginn/internal/task/files.go:300 (no space allowed in the name); a second one is fileCandidate in huginn/internal/tui/filelinks.go:44, others at glance.go:303, picture.go:277, waitrow.go:237.


check 3, readers of a file: link and what each does with a space in the name (read at origin/main cfca2b317): (1) task/files.go:300 fileRef, name class has no space: FileRefs cuts 'file:a b.md' at 'a'; feeds lint (files.go:553-612: stat of FolderOf/NAME, so missing-file for 'a' with fix 'hug task attach ID FILE --name a') and the cache (document.go:725). (2) files.go:760 renameRefs (hug task rename): matches the cut name, so a file with a space is never renamed in the text citing it. (3) the 'detached file:NAME' gone-map (files.go:403-411) uses the cut name too. (4) tui/filelinks.go:44 fileCandidate, no space in the class: the viewer link is the cut word, so 'file:a b.md' opens no file or the wrong one. (5) tui/picture.go:277 questionPictureOf and (6) tui/waitrow.go:237 attachments split the text with strings.Fields, so a name with a space is never equal to a file: no picture, no '▸' mark. (7) tui/glance.go:303 attachmentNote builds 'file:NAME (' from the whole name: fine with spaces (reads the note, not text). Also importer/files.go:175 only writes file:. Plan: Ref gets Tail (rest of the line); one function in task decides the name: first the attach note's own end ' (N bytes, sha256:', else the longest attached name that is a prefix at a word boundary, else the cut reading; lint, rename and the two Fields readers use it; schema 55 for Ref.Tail.
## History
- 2026-12-26T06:32 todo -> doing/active (take)
