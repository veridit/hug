---
id: pzxk8s
title: "TUI: a prompt on a task page shifts its scroll by a row, closing leaves it"
state: "done"
type: "bug"
priority: ""
assignee: ["robin"]
labels: []
rank: "zzzzzzzzzzzh"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
model: "claude-opus-4-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["robin"]
done_at: "2026-12-19T20:33"
done_release: "v2612.0.4"
---

## Goal
Opening and closing any prompt on a task page leaves the page scrolled exactly where it was

## Purpose
tern on d3br33 2026-12-19: tmux showed 39% before a prompt and 42% with it open, and closing it does not shift back

## Principle
The prompt takes its row from the view's height, not from the reader's place

## Details
Found while making Esc return to the page N was pressed on (d3br33 takes the place at the N press to avoid it).

## Depends on

## Acceptance
- [x] tmux test: on a task page scrolled mid-way, open and Esc a prompt (N, :, /), the scroll percent and first line are unchanged (fail-first)

## Notes

mechanic: robin. crab rulings: (1) Fail-first tmux test as written in the acceptance: a task page scrolled mid-way, open and Esc each of N, : and /; the first line on screen and the scroll percent are unchanged. (2) Find the cause (the prompt row taken from the body's height, viewport resize clamping YOffset, or similar) with file:line in a note before the fix; fix the cause, not by restoring a saved offset after the fact unless the cause note shows that is the design. (3) d3br33 works around it by taking the place at the N press; leave that in. (4) CHANGELOG; GOMAXPROCS=2 nice -n 19.


robin: CAUSE (written after the fix, found before it). Not a viewport clamp: the shift is by design and only the way back was missing. A prompt takes a row from the page (render.go pageHeight/footRows, 4ddcwa) and ':' shortens it by the palette (viewHeight, 05r3pg); fitPage (render.go) and syncDetail+revealAcceptance (tui.go Update, ~l.548) move YOffset so the focused check stays in sight (e >= YOffset+h -> SetYOffset(e-h+1)). On close the height returns (tui.go comment: 'grows back when it closes, so its rows are where they were') but nothing moved YOffset back. Model repro (h=15, Main's page, focus on last row): N: y 1->2 then Esc stays 2; ':' 1->4, Esc 4; '/' 1->2, Esc 2. Fix (not a bare saved offset after the fact: it is keyed to the height shrinking and returning): model.home pageHome (render.go) set when a step shrinks the open page, restored by keepPlace (called after fitPage in Update) when the height returns, only if no step moved the offset since and the same task is open. SHA 541ef913d on pzxk8s and ci/pzxk8s. Tests: huginn/internal/tui/pzxk8s_test.go (3, model), tmux/pzxk8s_tmux_test.go (fail-first: N Esc 39%->44%, ':' Esc 39%->100%; now ok). Mutants each fail a test: keepPlace call removed -> TestPromptClosedLeavesThePageWhereItWas; restore guard 'now.y == home.left' -> true: ...KeepsWhereTheReaderMoved...; id guard dropped: ...DoesNotGiveAnotherPageThePlace. Local: go test ./internal/tui/... ok (tui 92s, tmux 157s). CHANGELOG entry added. CI run 50564556840 pending; not yet checked 18/18.
check 1: tmux/pzxk8s_tmux_test.go: failed first (N Esc 44% vs 39%, ':' Esc 100% vs 39%), ok at 541ef913d; CI run 50564556840 headSha 541ef913d, 18 of 18 success
robin: CI 50564556840 on 541ef913d: 18 of 18 success. Ready for review; branch pzxk8s, worktree .hug/wt/robin-pzxk8s.
Reflection (unanswered, 2026-12-19, robin)
crab: APPROVED 541ef913; stacked on cahk58 as crab-pzxk8s 0cb0c35a; lands after cahk58 promotes.
landed 6e472a1 on main 2026-12-19: tui: closing a prompt on a task page gives the page back its place (pzxk8s)
crab: on main ebe2bb4a (CI 50566555631 18/18).
shipped in v2612.0.4 (6e472a1)
## History
- 2026-12-19T20:08 todo -> doing/active (take)
- 2026-12-19T20:33 doing/active -> doing/review (review: robin ticked the last own check)
- 2026-12-19T20:33 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T20:33 doing/review -> done (done); was doing_since: 2026-12-19T20:08; review_by: crab; review_since: 2026-12-19T20:33
- 2026-12-19T20:33 review 1 acknowledged by crab
