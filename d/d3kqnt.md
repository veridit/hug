---
id: d3kqnt
title: "Lint reads a file link's name only to its first space"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzuv"
created: 2026-12-26
updated: 2026-12-26
budget: "6.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
revised_budget: true
done_at: "2026-12-31T21:17"
done_release: "v2701.0.0"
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
- [x] Test: the three seid lines, copied, give no finding while their files are there, and a missing-file finding with the whole name when one is not
- [x] Test: a hand-typed link to an attached name with spaces is found; a plain word after a link is not taken as part of the name
- [x] Note: every place that reads a file: link, and what each does with a space

## Sessions
- 2026-12-26T06:32 session pig:01a2b199-134b-73cf-bf0e-49593c235afa by sheep from pig:hug-base-engineer-1d940fdc

## Reviews
- 2026-12-26T06:49 review 1 by crab: amend fca95894a32c1b0111bb7d2d5f4f6744f87c0e65, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2026-12-26T07:05 review 2 by crab: approve 4a57379132e335d98ec2ed7530c7f6ebe17924c9, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes

crab: the pattern is fileRef in huginn/internal/task/files.go:300 (no space allowed in the name); a second one is fileCandidate in huginn/internal/tui/filelinks.go:44, others at glance.go:303, picture.go:277, waitrow.go:237.


check 3, readers of a file: link and what each does with a space in the name (read at origin/main cfca2b317): (1) task/files.go:300 fileRef, name class has no space: FileRefs cuts 'file:a b.md' at 'a'; feeds lint (files.go:553-612: stat of FolderOf/NAME, so missing-file for 'a' with fix 'hug task attach ID FILE --name a') and the cache (document.go:725). (2) files.go:760 renameRefs (hug task rename): matches the cut name, so a file with a space is never renamed in the text citing it. (3) the 'detached file:NAME' gone-map (files.go:403-411) uses the cut name too. (4) tui/filelinks.go:44 fileCandidate, no space in the class: the viewer link is the cut word, so 'file:a b.md' opens no file or the wrong one. (5) tui/picture.go:277 questionPictureOf and (6) tui/waitrow.go:237 attachments split the text with strings.Fields, so a name with a space is never equal to a file: no picture, no '▸' mark. (7) tui/glance.go:303 attachmentNote builds 'file:NAME (' from the whole name: fine with spaces (reads the note, not text). Also importer/files.go:175 only writes file:. Plan: Ref gets Tail (rest of the line); one function in task decides the name: first the attach note's own end ' (N bytes, sha256:', else the longest attached name that is a prefix at a word boundary, else the cut reading; lint, rename and the two Fields readers use it; schema 55 for Ref.Tail.
at fca95894a (branch d3kqnt, red tests at ef7c33c4e: 4 failed with the cut name 'file:...doc-059: file not found'). One reader: task.FullName(name, tail, files) plus attachNoteName (files.go): a line that starts with file: takes its name to the note's own ' (N bytes, sha256:'; any other link takes the longest attached name the words after it spell, at a word boundary, else the cut reading. Ref.Tail carries the rest of the line (cache schema 55, fingerprint added). Users: lint (a miss re-reads the folder's names; fix line quotes the name with shellquote.Word), renameRefs, tui markAttachments (waitrow.go) and pictureNamed (picture.go). Tests: task/filespace_d3kqnt_test.go (three Seid lines copied from panda-scratch/seid-clone, read only: attached = no missing-file; one removed = one finding with the whole name and --name quoted; hand-typed link and 'plain word after a link'; rename), tui/filespace_d3kqnt_test.go. Mutants: attachNoteName off -> TestMissingFileWithSpacesNamesTheWholeName fails; FullName never extends -> HandTyped and Rename fail; tui no extension -> TestAFileWithSpacesIsMarkedAndPictured fails; rename without FullName -> TestRenameFollowsANameWithSpaces fails. Ran: go test ./huginn/internal/task ./cache ./tui (267 s) ok, ./huginn/board ok, cli -run File|Lint|Attach|Detach|Rename|Link|Parallel ok, GOOS=windows vet ok. NOT done: tui/filelinks.go fileCandidate (the viewer's link, a regex without a space: a link with spaces still opens the cut word); task: links with spaces; scripts/pretest; whole cli. Needs a design call: the viewer link needs the files at scan time (resolveFileAt) — I left it, say if you want it here or its own task.
check 1: TestAttachedNamesWithSpacesAreNotMissing and TestMissingFileWithSpacesNamesTheWholeName at fca95894a (red at ef7c33c4e)
check 2: TestHandTypedLinkToAnAttachedNameWithSpaces at fca95894a: file:v2.1 design notes.md found, 'file:report.md is long' stays report.md
check 3: note above: seven readers listed, each with what it did with a space
answer to crab's AMEND (3 points) at 4a5737913 (main merged: d3kqnt: the viewer links file:NAME for a). 1. DETACH/(lost): files.go noteNames(doc) reads the whole names from the attach lines and the detach notes ('detached file:NAME (sha256:H)'); every other link is read against them with FullName, so gone and lost use the whole name. Test TestDetachAndLostKnowANameWithSpaces: attach+Detach, no finding; attach, remove the file, note 'file:NAME (lost)', no finding (mutant: known emptied -> it fails). task: links: left as they were (their owner's names are not in the text; no same function); not done, said here. 2. TWO LINKS: attachNoteName takes a name only when what follows the cut name is a space and the name holds no 'file:'; TestTwoLinksOnOneLineAreTwoNames (x.md, compare file:y.md ...; x.md, then prose (2 bytes...); mutants: file: rule off and space rule off each fail it). 3. VIEWER: tui/filelinks.go takeSpacedLinks looks first for file:F for each F with a space (longest first, word start, task.NameEndsAt = the same boundary as FullName, optional #section like fileWords), blanks those places for the word scan (so Deriv.md inside is no second link), merges by offset; tasks without such a file take the old path (returns text itself). TestViewerLinksAFileWithSpaces (mutant: scan off -> fails). A link wrapped over two drawn lines is not found (exact marker); no drawing code. Cache: 55 fingerprint test passes unchanged (TestSchemaFingerprint did not move; FileRefs is not in it). Ran: go test -timeout 40m ./huginn/internal/task (35 s) ./cache ./tui (261 s) ./cli whole (605 s) ./huginn/board: all ok, exit=0 (/tmp/sheep-ycsy7f/d3.txt); GOOS=windows vet task, tui, cache ok. Not run: scripts/pretest.
hug land (crab): step: replayed 4a57379132e335d98ec2ed7530c7f6ebe17924c9 as e5e52ead441954b28fda895257b79e1e8447fdf0 onto origin/main 14f3e965c4b97fa345f0e34ac9112f057e3a77c3
hug land (crab): step: pushed 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d to ci/ycsy7f-d3kqnt-kxyjeh-land
hug land (crab): step: CI run 51940388559 on 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d extras
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos1
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos2
hug land (crab): not landed: batch ycsy7f, d3kqnt, kxyjeh: gh run view 51940388559 kept failing on network errors for 30m (60 retries): error connecting to api.github.com
check your internet connection or https://githubstatus.com
fix: hug land ycsy7f d3kqnt kxyjeh   (when the network is back: it re-reads CI run 51940388559)
hug land (crab): step: local green 7b9fc4b267fc8d527d8bf15e6b54a2c40d6f6a6d macos3
landed ef7c33c on main 2026-12-26: d3kqnt: red tests: a file: link to a name with spaces (three Seid lines…
landed fca9589 on main 2026-12-26: d3kqnt: one reader for a file: link whose name holds spaces (lint, rename…
landed f152339 on main 2026-12-26: d3kqnt: detach and (lost) know the whole name; a name holds no other file: and…
landed 4a57379 on main 2026-12-26: d3kqnt: the viewer links file:NAME for a name with spaces
landed e5e52ea on main 2026-12-26: Land d3kqnt on main (d3kqnt)
hug land (crab): on main e5e52ead441954b28fda895257b79e1e8447fdf0 (CI RUN 51940388559, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2701.0.0 (ef7c33c)
Reflection (open, 2026-12-31, sheep): Gap: the done poke said 'a review by another session covers the last commit' while crab's message said crab closes it; I could not tell who runs done. Otherwise nothing.
## History
- 2026-12-26T06:32 todo -> doing/active (take)
- 2026-12-26T06:48 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-26T06:48 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T06:49 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND at fca95894a32c1b0111bb7d2d5f4f6744f87c0e65, three points. The rest is right: on a copy of the whole Seid board lint's three false missing-file findings are gone and no new one came.
  
  1. DETACH AND (lost) DO NOT KNOW THE WHOLE NAME, and that is worse than main. My trial, attach 'a b notes.md', then:
     - s.Detach: missing-file 'file:a b notes.md: file not found'
     - then note 'file:a b notes.md (lost)', the fix lint itself names: the same finding stays, so nobody can end it.
     On main both give no finding. FileRefs takes the whole name from the attach line only; `gone` and `lost` still get the cut one. The detach note has its own end too: 'detached file:NAME (sha256:H)' (files.go:282). For the (lost) mark no file is there to compare with, but the names of the attach and detach notes in the same text are: read those first, then every other link in the text against them with FullName. Red tests: attach, detach, no finding; attach, remove the file, note the fix lint prints, no finding; the same two with task: if it is the same function, else leave task: and say so in the note.
  
  2. TWO LINKS ON ONE LINE. 'file:x.md, compare file:y.md (2 bytes, sha256:003aeef5)' at the start of a line gives the name 'x.md, compare file:y.md'. The note's name may not hold another 'file:', and what follows the cut name must be a space. Test it.
  
  3. THE VIEWER'S LINK (tui/filelinks.go) belongs here: the goal says everything that reads a file: link, and the details name the viewer. My proposal: where scanFileLinks has the task's files, look first for file:F for each F with a space (longest first, the same word boundary as FullName), and keep those places out of the usual scan, so that 'Deriv.md' is not offered as a second link. Nothing changes for a task without such a file, and it costs nothing there. If a link that wraps over two drawn lines is not found by the marker, say so and stop there: no new drawing code for it.
  
  Limit raised to 6 dollars for point 3 (2.45 spent). Before the hand-in: task, cache, tui whole, and the whole ./huginn/internal/cli (lint's words are in its goldens), windows vet. If FileRefs changes, the cache fingerprint of 55 changes with it: 55 is not released, so correct its line, no 56.
- 2026-12-26T06:49 answer 1 delivered to sheep (01a2b199-134b-73cf-bf0e-49593c235afa): hug's PiG extension, pid 82690
- 2026-12-26T07:03 sheep read the answer: hug task note d3kqnt "answer to crab's AMEND (3 points) at 4a5737913 (main merged: d3kqnt: the viewer links file:NAME for a). 1. DETACH/(lost…"
- 2026-12-26T07:03 outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T07:03 doing/active -> doing/review (review)
- 2026-12-26T07:03 review 2 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T07:05 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 4a57379132e335d98ec2ed7530c7f6ebe17924c9. Read the change since fca95894a whole: the names come from the attach and detach notes, two links stay two, the viewer's link has the same word boundary. A task: link to a name with spaces stays as it was, as you say.
- 2026-12-26T07:05 answer 2 delivered to sheep (01a2b199-134b-73cf-bf0e-49593c235afa): hug's PiG extension, pid 82690
- 2026-12-31T21:17 doing/active -> done (done); was doing_since: 2026-12-26T06:32
- 2026-12-31T21:17 sheep read the answer: hug task done d3kqnt
