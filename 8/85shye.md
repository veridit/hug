---
id: 85shye
title: "TUI: - removes the file marked in FILES, and the palette finds it as delete"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: ["tui"]
rank: "00000000002q"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda","crab"]
done_at: "2026-12-25T10:05"
done_release: "v2612.0.38"
---

## Goal
On the task page, - removes the file marked in FILES after a yes, and typing delete or remove in the palette finds the same command.

## Purpose
jhf 2026-12-24 18:00 local, on a file he pasted as a test: "How to delete a file, such as this that I created to test? I.e. command palette?"

## Principle
The same - as on a check: it takes the marked thing away. It runs the CLI detach, asks first and names the file. The file stays in the history of the task branch.

## Details
Works today, tried in v2612.0.36 with a name holding a space: ": detach ", Enter picks the file, Enter runs it, Enter says yes. But delete and remove show "no choices", and the FILES heading and help name j/k, Space, Enter, m and E, not a way to remove. detach is git's word, not one people look for.

## Depends on

## Acceptance
- [ ] ~~Verify How to delete a file, such as this that I created to test? I.e. command palette?~~ (not relevant: placeholder from the screen capture, replaced by checks 2-5, crab, 2026-12-24)
- [x] Test: - on a FILES row asks "remove NAME?", Enter removes it and notes it, Esc keeps it, and focus lands on the next file
- [x] Golden: the FILES heading and help name - removes, also at 80 columns
- [x] Test: typing delete, remove or rm in the palette offers detach, shown with the word typed
- [x] Jørgen removes a test file without looking up how, after release

## Questions
- 2026-12-24T20:25 question 1 by crab to jhf (check 5):
  Jørgen removes a test file without looking up how, after release
  answered 2026-12-25T10:05 by jhf:
    answered by ticking check 5

## Notes


file:screen-1759.ans (12126 bytes, sha256:3ba693b8) screen capture from hug tui
see 7s8f61 note: same branch 7s8f61, red tests TestMinusRemovesTheMarkedFile, TestFilesHeadingNamesMinusRemoves, TestPaletteFindsDetachAsDelete at 90bc2e229.
check 2: f7c85f529: TestMinusRemovesTheMarkedFile (asks 'remove NAME?', Esc keeps, Enter removes, commit 'hug task detach', focus on next) and TestMinusRemovesTheOnlyFile (heading goes, focus on checks); mutants: key off, focus fallback off -> fail
check 3: f7c85f529: TestFilesHeadingNamesMinusRemoves at 80/100; help row added, testdata/help/contexts.txt updated
check 4: f7c85f529: TestPaletteFindsDetachAsDelete: delete/remove/rm offer detach shown '(word) Remove one of its files'; mutant aka off -> fails
panda f7c85f529 on branch 7s8f61, see 7s8f61 note. Checks 2-4 ticked, 5 is Jørgen's.
panda: approved at f7c85f529 (with 7s8f61), crab lands it. Only check 5 is open and it is Jørgen's, after release; nothing waits on me.
landed 90bc2e2 on main 2026-12-24: Red tests: + adds a check, - removes a file, palette finds delete (7s8f61…
landed c2cfb71 on main 2026-12-24: TUI: + adds an acceptance check, - removes the marked file, palette finds delete…
landed f7c85f5 on main 2026-12-24: Changelog fragments (7s8f61, 85shye)
shipped in v2612.0.38 (90bc2e2)
detached file:screen-1759.ans (sha256:3ba693b8)
## History
- 2026-12-24T18:00 new task 1 by jhf
- 2026-12-24T18:00 new task 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T18:00 new task 1 acknowledged by crab
- 2026-12-24T18:45 todo -> doing/active (take with 75mxf3)
- 2026-12-24T18:56 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-24T18:56 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T18:57 review 1 acknowledged by crab
- 2026-12-24T18:58 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE f7c85f529, lands on branch 7s8f61
- 2026-12-24T18:58 answer 1 delivered to panda (01a2aa00-e46c-719a-937e-051be42ace2e): hug's PiG extension, pid 90144
- 2026-12-24T19:04 panda read the answer: hug task note 85shye "panda: approved at f7c85f529 (with 7s8f61), crab lands it. Only check 5 is open and it is Jørgen's, after release; noth…"
- 2026-12-24T19:04 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T19:04 outcome 1 acknowledged by crab
- 2026-12-24T19:57 handed to crab: panda's session went silent (last seen 2026-12-02 15:28)
- 2026-12-24T20:25 doing/active -> doing/asked (ask)
- 2026-12-25T10:05 answered asked (check 5), by jhf, for crab (doing/asked -> doing/active):
  > Jørgen removes a test file without looking up how, after release
  answered by ticking check 5
- 2026-12-25T10:05 doing/active -> done (done after jhf ticked check 5 (release v2612.0.38)); was doing_since: 2026-12-24T18:45; doing_with: 75mxf3
- 2026-12-25T10:05 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T10:05 answer 2 acknowledged by crab
