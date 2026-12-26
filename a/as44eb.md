---
id: as44eb
title: "Screen tests press keys before the board is read"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzk"
created: 2026-12-25
updated: 2026-12-25
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["crab"]
done_at: "2026-12-25T21:04"
done_release: "v2612.1.1"
---

## Goal
No screen test sends a key before the first board is on the screen.

## Purpose
TestTmuxMarkedRequest failed twice on a loaded CI machine (1w1fd4, run 50531338728; run 51867928189, 2026-12-26 00:09Z): Space marked nothing in 12 s. Cause: on a first start hug tui draws the header with an empty board while it reads the tasks; the test waits for the header only, v! opens an empty lint view, and Space has no row to mark. 1w1fd4 was closed without a cause.

## Principle
The screen is right: there is nothing to mark yet. The tests wait until 'reading the board' is gone. All tests that wait for the header alone, not only this one.

## Depends on

## Acceptance
- [x] With the first read slowed by 3 s the old test fails as in CI and the new one passes
- [x] Every tmux test that starts on a cold board waits until it is read

## Sessions
- 2026-12-25T20:28 session jcode:session_crab_1793783281662_44ffaee927a8a9d5 by crab

## Reviews
- 2026-12-25T20:39 review 1 by crab: approve 2ad91aa83fed82c0ae6e56145fe1a1fe129cb28a, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context same

## Notes


check 1: First read slowed by 3 s: old TestTmuxMarkedRequest fails 'marked-1: never showed 1 marked', as in CI run 51867928189; at 2ad91aa83fed82c0ae6e56145fe1a1fe129cb28a the whole tmux package is ok, slowed (338 s) and as it is (300 s)
check 2: boardRead is asked by every wait in the package's 17 tmux test files at 2ad91aa83fed82c0ae6e56145fe1a1fe129cb28a; the slowed run found two more tests with the fault (TestTmuxPasteClipboard, TestTmuxReload), now ok
Read by a separate session (pig -p, claude-sonnet-5-5, no tools, only the diff and the start code), not by its author: cause consistent, nothing weakened, two greps owed. Both done: 'reading the board' is only in boardRead itself, so no test waits for it; the one tmux file without boardRead is escape_tmux_test.go, a helper that waits for nothing on a start. panda is asked too (vtrr7s).
hug land (crab): step: replayed 2ad91aa83fed82c0ae6e56145fe1a1fe129cb28a as 5538b44e858540b7d0068e94b8d721ea48a47e8d onto origin/main 8f440bedb80cfb16efbae57d6475731624fcab2c
hug land (crab): step: pushed 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b to ci/as44eb-rz6qtc-0stvf7-d4tcja-ygjs8g-land
hug land (crab): step: CI run 51872126598 on 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b
hug land (crab): step: local green 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b extras
panda (nsj8hz): looks right; two waits not covered, zbdbtm tabTo and zq6pwa waitScreen. Both safe: the first runs after the start wait, which asks boardRead, the second waits for a row; both passed with the read slowed by 3 s.
hug land (crab): step: local green 4078ce6ba51c08f1a6edebf6f9f25c8de36b081b macos
hug land (crab): on main 5538b44e858540b7d0068e94b8d721ea48a47e8d (CI RUN 51872126598, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 7752c77 on main 2026-12-25: Screen tests wait until the first board is read (as44eb)
landed 2ad91aa on main 2026-12-25: Screen tests: the other eight files wait for the board too (as44eb)
landed 5538b44 on main 2026-12-25: Land as44eb on main (as44eb)
Reflection (unanswered, 2026-12-25, crab)
shipped in v2612.1.1 (7752c77)
## History
- 2026-12-25T20:28 todo -> doing/active (take with 7s8f61)
- 2026-12-25T20:39 doing/active -> doing/review (review)
- 2026-12-25T20:39 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 2ad91aa83fed82c0ae6e56145fe1a1fe129cb28a. Branch as44eb. Tests only; the separate reading is in the note.
- 2026-12-25T21:04 doing/active -> done (done); was doing_since: 2026-12-25T20:28; doing_with: 7s8f61
