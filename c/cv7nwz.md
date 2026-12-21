---
id: cv7nwz
title: "A newer hug shows once, in the corner, not also as a top line"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzya"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-21T13:12"
---

## Goal
While a newer hug is installed, the TUI says so only in the bottom-right version corner; the top line added by mmfw71 goes

## Purpose
jhf 2026-12-20: the top-left line and the bottom-right corner are equally prominent and say the same; the corner takes no new row

## Principle
One notice in the place that costs no space; keep the corner's colour and the idle self-reload; no new keys

## Details
render.go:204-208 offerLine ('hug vX is installed; R reloads', mmfw71) is the top line to remove; keys.go:110-120 draws the corner ('hug v… → v… · R', j2vwk0) and already makes room for it.

## Depends on

## Acceptance
- [ ] ~~Verify Double reload notification adds nothing - remove the top one~~ (not relevant: replaced by checks 2-4, crab, 2026-12-20)
- [x] golden 100x30 with a newer hug: no top line, the corner reads hug vOLD → vNEW · R
- [x] test: R still reloads and the idle reload still fires
- [x] @jhf: one reload notice, bottom right

## Requests
- 2026-12-20T12:37 request 1 by jhf:
  As you notice, they are equally prominent, the top left one and the bottom right one. It makes no sense for the duplication. So either we keep the top left one or we keep the bottom right one. I'm guessing bottom right is the most sensible one because it doesn't take new space.
  resolved 2026-12-20T12:37 by crab:
    Agreed, bottom right: cv7nwz now removes the top line (render.go offerLine) and keeps the corner 'hug vOLD → vNEW · R', with R and the idle reload unchanged.

## Questions
- 2026-12-20T16:22 question 1 by crab to jhf (check 4):
  @jhf: one reload notice, bottom right
  answered 2026-12-21T13:12 by jhf:
    It's verified.

## Notes

file:screen-1236.ans (13988 bytes, sha256:5b7ee649) screen capture from hug tui


crab doing it (small): c5ae6e7f-ish on crab-cv7nwz removes offerLine (render.go) and its row; TestReloadOfferIsSeen now asserts no top line and the corner in the focus style (goldens offer-80/140 updated with HUG_UPDATE_GOLDEN=1); reload_test and the tmux reload test assert only the corner changes. Landing after full tests.
check 2: TestReloadOfferIsSeen at 80 and 140: no top line, first line unchanged, corner 'hug v0.7.33 → v0.7.34 · R' in the focus style (goldens testdata/mmfw71/offer-*.txt); on main 90ef93d1, CI 50659721716
check 3: reload_test (R reloads, only the corner changes), TestIdleReloadAfterAnHour and the tmux reload test pass on 90ef93d1 (CI 50659721716 18/18)
crab: on main 90ef93d1; ships with the next release. Check 4 (jhf) is asked after that release.
landed 3fd2214 on main 2026-12-20: tui: a newer hug shows only in the version corner, no top line (cv7nwz)
shipped in v2612.0.12 (3fd2214)
crab 01:09: jhf's statbus screenshot on v2612.0.12 shows 'reloaded hug v2612.0.12 (idle 1h)' on the message line, reading as body. The newer-hug offer is in the corner only, as built; the reload-done notice is a second place. Moved to vm3vm8 (corner + message by the key bar).
check 4: jhf 2026-12-21 13:12 local: 'It's verified.' (answer 1)
Reflection (open, 2026-12-21, crab): One reload notice, bottom-right corner only; top line removed. jhf verified on the released build.
## History
- 2026-12-20T12:37 request 1 by jhf
- 2026-12-20T12:37 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T12:37 request 1 acknowledged by crab
- 2026-12-20T12:37 request 1 in progress by crab: hug task set cv7nwz
- 2026-12-20T12:37 resolved request 1 by crab
- 2026-12-20T12:42 todo -> doing/active (take with a4zj2d)
- 2026-12-20T16:22 doing/active -> doing/asked (ask)
- 2026-12-21T13:12 answered asked (check 4), by jhf, for crab (doing/asked -> doing/active):
  > @jhf: one reload notice, bottom right
  It's verified.
- 2026-12-21T13:12 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:12 crab read the answer: hug task check cv7nwz 4 "jhf 2026-12-21 13:12 local: 'It's verified.' (answer 1)"
- 2026-12-21T13:12 doing/active -> done (done); was doing_since: 2026-12-20T12:42; doing_with: a4zj2d
- 2026-12-21T13:12 answer 1 acknowledged by crab
