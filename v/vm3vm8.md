---
id: vm3vm8
title: "A message sits on the key bar, not as the body's last line"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzxt"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-21T13:23"
---

## Goal
The message line draws right above the key bar, with any blank row above it, and the idle reload says so in the version corner.

## Purpose
jhf 2026-12-21 (screenshot, statbus overview): 'reloaded hug v2612.0.12 (idle 1h)' read as part of the body: footLines draws the message line, then the empty input line, then the keys, so a blank row cuts the message off from the footer and it joins LINT above.

## Principle
One place per kind of news: version news in the bottom-right corner (cv7nwz); other messages touch the key bar. No new keys.

## Details
render.go footRows/footLines: footer (message) then input. When input is empty, draw it first. reload.go:161 builds the idle reload text.

## Depends on

## Acceptance
- [ ] ~~Golden: with a message and no prompt, the message is the row right above the key bar and the blank row is above it~~ (not relevant: jhf 01:14: no blank row at all; replaced by check 4, crab, 2026-12-20)
- [x] Golden: after an idle reload the corner reads the version with 'reloaded', and the message line stays free
- [x] @jhf: a message reads as footer, not body
- [x] Test + golden: with no prompt the message is the row right above the key bar and the body has the input line's row; a prompt takes exactly that row back

## Questions
- 2026-12-20T21:30 question 1 by crab to jhf (check 3):
  hug v2612.0.13: does a message (e.g. after s) now read as footer, sitting on the key bar, with no blank row? An idle reload shows in the version corner.
  answered 2026-12-21T13:23 by jhf:
    yes

## Notes


jhf 2026-12-21 01:14 (screenshot): 'is it really worth it to waste one line at the bottom always?' crab: folded in: the input line takes a row only while a prompt, confirm, edit notice or fix: uses it; otherwise the body gets it and the message sits on the key bar. Check 1's 'blank row above it' is replaced by: no blank row at all.
check 2: d9328ef5c: TestIdleReloadSaysSoInTheCorner, golden testdata/vm3vm8/reloaded-120x30.txt: the key bar ends 'hug v0.7.34 · reloaded (idle 1h)', the message line is empty; j keeps it, Enter (another screen) clears it; after R 'hug v0.7.34 · reloaded'. Fail-first at e57613d03: 'the message line says "reloaded hug v0.7.34 (idle 1h)", want it free'. tmux: TestTmuxReload waits for 'hug v0.0.2 · reloaded'.
check 4: d9328ef5c: TestMessageSitsOnTheKeyBar + golden testdata/vm3vm8/message-100x30.txt: 'saved 000001' is the row right above the key bar; bodyHeight with no prompt is one more than with N's prompt, screen height the same. Fail-first at e57613d03 ('the row above the key bar is "   ...", want the message'). go test tui ok 95.168s; tmux ok but for TestReloadFramesSettle, fixed by updating its 2 recorded after-reload frames; repocheck, env ok.
crab: on main 04b39982cba9c459f5ba270a5842d3ced2811348 (CI 50712324296 18/18).
landed 04a3a29 on main 2026-12-20: vm3vm8: tests first: a message sits on the key bar; an idle reload says so in…
landed d9328ef on main 2026-12-20: vm3vm8: the message sits on the key bar, the free input row is the list's; a…
shipped in v2612.0.13 (04a3a29)
check 3: jhf 2026-12-21 13:23 local: 'yes' (answer 1)
Reflection (open, 2026-12-21, crab): Messages sit on the key bar, no blank row; idle reload in the version corner. jhf confirmed.
## History
- 2026-12-20T20:11 todo -> doing/active (take with zq6pwa)
- 2026-12-20T21:30 doing/active -> doing/asked (ask)
- 2026-12-21T13:23 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > hug v2612.0.13: does a message (e.g. after s) now read as footer, sitting on the key bar, with no blank row? An idle reload shows in the version corner.
  yes
- 2026-12-21T13:23 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:23 answer 1 acknowledged by crab
- 2026-12-21T13:23 crab read the answer: hug task check vm3vm8 3 "jhf 2026-12-21 13:23 local: 'yes' (answer 1)"
- 2026-12-21T13:23 doing/active -> done (done); was doing_since: 2026-12-20T20:11; doing_with: zq6pwa
