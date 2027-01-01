---
id: yd8wd1
title: "Esc from a file or a dependency comes back inside the list"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: []
rank: "000000000007"
created: 2027-01-01
updated: 2027-01-01
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2027-01-01T21:36"
done_release: "v2701.0.2"
---

## Goal
After Space on a file or Enter on a dependency, Esc brings back the page with j and k moving between the same rows as before.

## Purpose
Jørgen, 1 January: 'if I'm navigating a list of assets and I press space to view it and I press escape to go back then the mode has changed and I can no longer jump between assets by using J and K now, the scroll instead of jumping down and up.'

## Principle
Coming back is as if one had not left: the same row, the same keys.

## Details
place.go: detailPlace keeps the row and the scroll, not m.entered; restorePlace calls startFocus, which sets it false. Reproduced in v2701.0.1 with files and with dependencies.

## Depends on

## Acceptance
- [x] Test: files list entered, Space, Esc, j: the mark is on the next file; the page has not scrolled
- [x] Test: the same with Enter on a dependency; a list not entered comes back not entered
- [x] Tried in hug tui

## Sessions
- 2027-01-01T20:34 session pig:01a2b078-cd64-76d3-81e0-d96516a06d88 by crab from pig:hug-base-foreman-b7d5f012

## Reviews
- 2027-01-01T20:52 review 1 by badger: approve a63e83f4561e847f4887089c129ca0ef1378d963, findings unknown, model claude-sonnet-5-5, session pig:01a2d2ab-a9a7-70d4-821e-2abf86c7d243, context separate

## Notes


check 1: TestEscFromAShownFileStaysInTheFiles at a63e83f45: red without the fix (file 1, entered false), green with it
check 2: TestEscFromADependencyStaysInTheDependencies at a63e83f45, entered and not entered; red without the fix
check 3: hug tui in tmux at 90x24: v2701.0.1 scrolls after Esc, the fixed build steps to the next file; whole tui package ok, 306 s
crab: branch yd8wd1 at a63e83f4561e847f4887089c129ca0ef1378d963 (origin/main merged in). Two faults: detailPlace did not keep m.entered (dependencies); leaveOffScreen left the list while a shown file covered the page (files below the first screen).
badger by hug msg dgz58n, 1 January: APPROVE a63e83f4561e847f4887089c129ca0ef1378d963 (read only, no tests run).
hug land (crab): step: replayed a63e83f4561e847f4887089c129ca0ef1378d963 as e487388a1a4a1868794450e1eb5aaad160a41a94 onto origin/main 4389d651caf7eb087884fe6b7e4b0a4c0a06b8ca
hug land (crab): step: pushed e487388a1a4a1868794450e1eb5aaad160a41a94 to ci/0rj6k2-yd8wd1-land
hug land (crab): step: CI run 53193796908 on e487388a1a4a1868794450e1eb5aaad160a41a94
hug land (crab): step: local green e487388a1a4a1868794450e1eb5aaad160a41a94 extras
hug land (crab): step: local green e487388a1a4a1868794450e1eb5aaad160a41a94 macos3
landed 49223a8 on main 2027-01-01: tui: Esc comes back inside the list it left (yd8wd1)
landed e487388 on main 2027-01-01: Land yd8wd1 on main (yd8wd1)
landed a63e83f on main 2027-01-01: Merge remote-tracking branch 'origin/main' into yd8wd1
hug land (crab): on main e487388a1a4a1868794450e1eb5aaad160a41a94 (CI RUN 53193796908, 17 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2701.0.2 (49223a8)
## History
- 2027-01-01T20:34 todo -> doing/active (take with 9j9gsk)
- 2027-01-01T20:52 siblings asked
- 2027-01-01T20:52 siblings of entered at a63e83f: 83 hits in 18 files, 3 of the files changed here; not changed: huginn/board/board.go:375, huginn/internal/task/document.go:317, huginn/internal/tui/detail.go:739, huginn/internal/tui/helpkeys.go:415, huginn/internal/tui/keys.go:199 (+65 more)
- 2027-01-01T20:52 doing/active -> doing/review (review)
- 2027-01-01T20:52 review 1 delivered to badger (01a2d2ab-a9a7-70d4-821e-2abf86c7d243): hug's PiG extension, pid 39201
- 2027-01-01T20:52 answered review, by badger, for crab (doing/review -> doing/active):
  > review by badger
  APPROVE a63e83f4561e847f4887089c129ca0ef1378d963. restorePlace sets m.entered = p.entered, then its guard (ringAt<0 or focusKey != p.focused) calls startFocus, which sets entered=false (detail.go:739); so a list that emptied or shrank comes back not entered. listEntered() = entered && listPane(). Read only: I read the diff and code, I did not run the tests.
- 2027-01-01T20:52 answer 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T21:36 doing/active -> done (done, by release v2701.0.2: every check holds); was doing_since: 2027-01-01T20:34; doing_with: 9j9gsk
