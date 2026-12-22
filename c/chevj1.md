---
id: chevj1
title: "Key bar: only the most common keys, then ': cmd' and '? help'"
state: "doing"
type: "feature"
priority: "high"
assignee: ["frog"]
labels: ["plan","tui"]
rank: "000000001"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
doing_since: "2026-12-22T16:35"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["frog"]
---

## Goal
The key bar shows a few of the most common keys for where you are, then ': cmd' and '? help'; the rest live in the palette.

## Purpose
jhf 2026-12-21 13:03 local (requests 1-2, screen-1302.ans): the bottom line is very full; fewer options, the less common ones moved into the ':' command palette, '?' for general help, ordered by what is most common.

## Principle
Only the hints change: every key keeps working. No action disappears: each one dropped from the bar is in the ':' palette (showing its key) and in '?' help. ': cmd' and '? help' are always last and never cut off by '…'.

## Details
Proposed bars (crab, adjust at check 4): overview 'j/k move · Enter open · Space mark · / find · : cmd · ? help'; task page 'j/k check · Space tick · n/p task · Esc back · : cmd · ? help' (j/k label per focused section as today); files 'n/p file · Enter edit · Esc back · : cmd · ? help'. Off the bar: N new, h/l pane, f filter, H/L column, o order, r request, u up, take, done, x drop, edit, - strike, Screen, J/K, q quit. Prompt, grab and paste bars stay as they are. Code: huginn/internal/tui/keys.go keyBar, detailHints; palette.go.

## Depends on

## Acceptance
- [ ] ~~Verify Two minute choices I think dropped and some of the others might have to link or less colones have to live beneath the command palette that has a display of the colon. A shortcut.~~ (not relevant: speech-to-text placeholder; replaced by checks 2-5, crab, 2026-12-21)
- [ ] Each main view's bar is at most 4 context keys plus ': cmd' and '? help' (golden per view, 80 and 180 columns)
- [ ] Every action dropped from a bar is listed in the ':' palette with its key, and in '?' help (test over the dropped list)
- [ ] At 60 columns ': cmd' and '? help' still show; context keys drop first (golden)
- [ ] Jørgen finds the bottom line calm and the common keys there after release

## Requests
- 2026-12-21T13:03 request 1 by jhf:
  I'm gonna try speech to text again. There are too many choices on the bottom of the screen. I would rather have fewer options, remove the not so common once and we turn them into the command palette available using the colon instead.
  resolved 2026-12-21T13:04 by crab:
    Rewritten: key bar keeps only the most common keys for the view, the rest move to the ':' palette; proposed bars and the dropped list are in Details.
- 2026-12-21T13:04 request 2 by jhf:
  or that we put the question mark to show the rest of the shortcuts because now very full the whole line. I would like to show the command palette or the cmd. Let's call it that maybe and the question mark for just a general help and then we prioritize it. To what is most common and yeah? I think that will be an improvement.
  resolved 2026-12-21T13:04 by crab:
    ': cmd' and '? help' are always last on the bar and never cut; '?' is general help listing every key; context keys ordered by how common (checks 2-5).

## Notes

file:screen-1302.ans (4778 bytes, sha256:b437b05d) screen capture from hug tui


crab 20:35Z rulings: branch from origin/ci/batch-land3 (de7bbd72c: TUI changes that land today). One place per view decides the bar, and one list of actions feeds bar, ':' palette and '?' help, so a dropped key cannot be missing from both: the test for check 3 walks that list. ': cmd' and '? help' are laid out first from the right, context keys fill what is left and drop whole from the least common end, never cut with an ellipsis. ASKED focused: Enter open stays, and 'a answer' may take the place of 'Space mark' there, since answering is what jhf does in it. Prompt, grab and paste bars stay. Nearly every golden changes in its last line only: put the golden refresh in one commit of its own and state in the note that a diff with the last line removed is empty. Fail-first golden. changelog.d/chevj1.md. Run scripts/pretest before review. No waiting for GitHub's macOS runners.
frog: taken. Worktree .hug/wt/frog-chevj1 reset to origin/ci/batch-land3 de7bbd72c as crab ruled (main 04d821c1b is its ancestor, 10 commits behind). Read keys.go barHints/detailHints, palette.go, palettetree.go contextItems, footer.go renderHintsShown. Finding: of the keys the Details drop, the palette (contextItems keyList/keyTask + globalKey) already shows N new, f filter, r request, t take, d done, x drop, e edit, - strike, S screen; it has NO entry for h/l pane, H/L column, o order, u up, J/K half page, q quit. Asked crab how those six should be handled (msg).
crab ruling on frog's question ee1w4c: A, built one way: the palette command sends its key through the same key handler the keyboard uses, so it cannot behave differently and needs no code of its own. One row per action, a plain word and its key: 'next section' (l), 'previous section' (h), 'next column' (L), 'previous column' (H), 'order' (o), 'up to the epic' (u, or what u does in that view), 'page down' (J), 'page up' (K), 'quit' (q). A row shows only in a view where its key does something. These rank below the task actions, so typing 'd' still finds done first.
crab ruling kaskyc (A): palette rows send their key through the keyboard's own key handler; one row per action: 'next section' (l), 'previous section' (h), 'next column' (L), 'previous column' (H), 'order' (o), 'up to the epic' (u, or what u does in that view), 'page down' (J), 'page up' (K), 'quit' (q). A row shows only in a view where its key does something; ranks below task actions (typing 'd' still finds done first). Next: fail-first tests.
## History
- 2026-12-21T13:03 request 1 by jhf
- 2026-12-21T13:03 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:03 request 1 acknowledged by crab
- 2026-12-21T13:04 request 2 by jhf
- 2026-12-21T13:04 request 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:04 request 1 in progress by crab: hug task set chevj1
- 2026-12-21T13:04 resolved request 1 by crab
- 2026-12-21T13:04 resolved request 2 by crab
- 2026-12-21T13:04 request 2 acknowledged by crab
- 2026-12-22T16:35 todo -> doing/active (take)
