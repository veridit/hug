---
id: d45avf
title: "Editing keys in the answer and request box: ctrl+left/right and a key table"
state: "done"
type: feature
priority: "high"
assignee: ["sheep"]
labels: ["tui"]
rank: "00000i"
created: 2026-11-22
updated: 2026-11-22
budget: "3.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
done_at: "2027-01-01T20:54"
---

## Goal
Every common line-editing key works in the answer and request box, as in a shell, and F1 lists them.

## Purpose
Jørgen 2026-11-22 21:37Z: regular ctrl+w and others should work to navigate while answering or making a request.

## Principle
Shell and readline keys, nothing invented; Enter still sends. Test each key in tmux, not only in the model.

## Details
crab 21:43Z tested v0.7.108 in tmux (iTerm2 sends the same keys) on hug's board, box opened with r on hd74ct, text 'alpha beta gamma', '|' typed after the key to show the cursor:
WORKS: ctrl+w -> 'alpha beta |'; ctrl+a / Home -> start; ctrl+e / End -> end; ctrl+u, ctrl+k, ctrl+h; alt+b / alt+left -> 'alpha beta |gamma'; alt+f / alt+right; alt+d; alt+backspace; ctrl+b; ctrl+f; Left.
DOES NOTHING: ctrl+left, ctrl+right (cursor stays at the end).
These are bubbles textarea v1.0.0's KeyMap (textarea.go:76-95); ctrl+left/right are not in it.
On a big task every key takes 0.8-1.4 s (1tjq11), so a ctrl+w there looks like it does nothing until the page catches up; that is 1tjq11, not this task.
Which key failed for Jørgen is asked in question 1.

## Depends on

## Acceptance
- [x] Jørgen names the keys that did not work for him (question 1)
- [ ] ~~ctrl+left and ctrl+right move a word in the box, and every key Jørgen names works (tmux test per key)~~ (not relevant: macOS takes ctrl+left/right for Spaces, so the terminal never sees them (Jørgen 2026-11-25); replaced by check 5, alt+left/right, crab, crab, 2026-11-25)
- [x] F1 in the box lists the editing keys
- [x] Jørgen edits an answer with his keys after release
- [x] In the box, alt+left and alt+right move a word too, since macOS takes ctrl+left/right for switching Spaces; F1 names them (tmux test)

## Questions
- 2026-11-22T23:10 question 1 by crab to jhf (check 1):
  In hug's answer and request box these already work in v0.7.108 (tested in tmux): ctrl+w, ctrl+a, ctrl+e, ctrl+u, ctrl+k, alt+b, alt+f, alt+backspace, Home, End. Only ctrl+left and ctrl+right do nothing. Which keys failed for you, and in which board? If it was in Seid on p39w4a, every key there takes about a second (1tjq11), so the edit may have looked missing until the page caught up.
  answered 2026-11-25T11:16 by jhf:
    It works But notice that control left and control right don't do anything because they are tied to switching spaces
- 2027-01-01T20:11 question 2 by crab to jhf (check 4):
  Jørgen edits an answer with his keys after release
  withdrawn 2027-01-01T20:17 (withdrawn by crab: crab: no steps in it)
- 2027-01-01T20:17 question 3 by crab to jhf (check 4):
  Do the editing keys feel right when you write an answer?
  
  In a newly opened `hug tui`:
  
  1. Open this task and press `a`, as you do to answer
  2. Write a few words
  3. Option+Left and Option+Right jump a word, Option+Backspace deletes one
  4. F1 lists all the keys
  5. Esc leaves without writing anything
  
  Tick the check if it is right, or say which key is not.
  answered 2027-01-01T20:54 by jhf:
    a b c 
    one two three
    looks good to me!

## Sessions
- 2026-12-26T07:22 session pig:01a2b199-134b-73cf-bf0e-49593c235afa by sheep from pig:hug-base-engineer-1d940fdc

## Reviews
- 2026-12-31T21:06 review 1 by crab: approve f412a9889ce108f3dfb4416883499f4b2e624805, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: Jørgen 2026-11-25: 'It works. But notice that control left and control right don't do anything because they are tied to switching spaces' (macOS takes them before the terminal)
crab, 26 December: what is left is checks 3 and 5. The box has changed since (6729a8, v2612.1.7): csiuReader translates kitty keys, Shift-Enter and Alt-Enter start a new line, Ctrl-X opens the editor; F1 and the bottom line name those already, so the editing keys join that list and no second one. Alt+left arrives as ESC b, ESC[1;3D or, with the kitty mode on, the same CSI with modifiers: test each form in the box and in real tmux.
at f412a9889 (branch d45avf, red tests at e1111b96f, pushed). Finding: every editing key already works in each arrival form; only F1 did not name them. TestEditingKeysInTheBoxInEachForm (tui/editkeys_d45avf_test.go, 28 cases through boxRun, the real input path) passes at the red commit: ctrl-w/a/e/u/k/h/b/f, Home/End (ESC[H, ESC[1~, ESC[F), alt-b/f/d, alt-backspace (ESC DEL and kitty ESC[127;3u), alt-left/right as ESC b/f, ESC[1;3D/C, with Caps/Num Lock bits (1;67D, 1;131C) and kitty CSI u (98;3u, 102;3u). Red was only TestHelpInTheBoxListsTheEditingKeys ('F1 in the box lacks alt-left'); fix: five rows in helpkeys.go prompt section (one list, with ctrl-x etc). Real tmux (own server, built binary, scratch board /tmp/sheep-d45avf-board): r, typed 'alpha beta gamma', ESC[1;3D -> 'alpha beta |gamma'; ESC[1;3C at the end stays; F1 shows the five rows. Ran: tui whole 331 s ok, repocheck ok, GOOS=windows vet ok (before the battery rule). Changelog changelog.d/d45avf.md. Not run: scripts/pretest, cli. Open: check 4 is Jorgen's after release.
check 3: at f412a9889: TestHelpInTheBoxListsTheEditingKeys (red at e1111b96f), tmux F1 shows the five rows
check 5: at f412a9889: TestEditingKeysInTheBoxInEachForm alt-left/right in ESC b/f, CSI 1;3D/C, lock bits, kitty forms; real tmux ESC[1;3D moved a word; F1 names alt-left alt-right
hug land (crab): step: replayed f412a9889ce108f3dfb4416883499f4b2e624805 as 33e6eb1ffc74a766c516ea7e2dbc5370d24b680d onto origin/main 4a4be6694cf29cec0b9ff82701ee21ad94451deb
hug land (crab): step: pushed 8b00f182f22aec1d2341cdc39587360304d8aa99 to ci/d45avf-tyc8f8-vj1wrm-7df33r-land
hug land (crab): step: CI run 53173839290 on 8b00f182f22aec1d2341cdc39587360304d8aa99
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 extras
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 macos1
hug land (crab): step: local green 8b00f182f22aec1d2341cdc39587360304d8aa99 macos3
hug land (crab): on main 33e6eb1ffc74a766c516ea7e2dbc5370d24b680d (CI RUN 53173839290, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed e1111b9 on main 2026-12-26: d45avf: red tests: editing keys in the answer box in each form, F1 lists them
landed f412a98 on main 2026-12-31: d45avf: F1 in the answer box lists the editing keys
landed 33e6eb1 on main 2027-01-01: Land d45avf on main (d45avf)
shipped in v2701.0.1 (e1111b9)
check 4: Jørgen, 1 January 2027, typing in the box itself: 'looks good to me!'
Reflection (unanswered, 2027-01-01, crab)
## History
- 2026-11-22T23:10 todo -> todo/design (ask)
- 2026-11-25T11:16 answered design (check 1), by jhf, for crab (todo/design -> todo/ready):
  > In hug's answer and request box these already work in v0.7.108 (tested in tmux): ctrl+w, ctrl+a, ctrl+e, ctrl+u, ctrl+k, alt+b, alt+f, alt+backspace, Home, End. Only ctrl+left and ctrl+right do nothing. Which keys failed for you, and in which board? If it was in Seid on p39w4a, every key there takes about a second (1tjq11), so the edit may have looked missing until the page caught up.
  It works But notice that control left and control right don't do anything because they are tied to switching spaces
- 2026-11-25T11:16 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-25T13:02 crab read the answer: hug task set d45avf
- 2026-12-09T12:54 answer 1 acknowledged by crab
- 2026-12-26T07:22 todo/ready -> doing/active (take)
- 2026-12-31T21:06 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-31T21:06 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-31T21:06 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE f412a9889ce108f3dfb4416883499f4b2e624805. Every editing key is tested in each form it can arrive in, and F1 has one list.
- 2026-12-31T21:06 answer 2 delivered to sheep (01a2b199-134b-73cf-bf0e-49593c235afa): hug's PiG extension, pid 65339
- 2027-01-01T18:56 doing/active -> doing/waiting (wait)
- 2027-01-01T20:11 doing/waiting -> doing/asked (ask); was waiting_on: the next release; waiting_since: 2027-01-01T18:56
- 2027-01-01T20:17 withdrew question 2 of jhf (doing/asked -> doing/active)
- 2027-01-01T20:17 doing/active -> doing/asked (ask)
- 2027-01-01T20:54 answered asked (question 3, check 4), by jhf, for crab (doing/asked -> doing/active):
  > Do the editing keys feel right when you write an answer?
  >
  > In a newly opened `hug tui`:
  >
  > 1. Open this task and press `a`, as you do to answer
  > 2. Write a few words
  > 3. Option+Left and Option+Right jump a word, Option+Backspace deletes one
  > 4. F1 lists all the keys
  > 5. Esc leaves without writing anything
  >
  > Tick the check if it is right, or say which key is not.
  a b c 
  one two three
  looks good to me!
- 2027-01-01T20:54 answer 3 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 90295
- 2027-01-01T20:54 crab read the answer: hug task check d45avf 4 "Jørgen, 1 January 2027, typing in the box itself: 'looks good to me!'"
- 2027-01-01T20:54 doing/active -> done (done); was doing_since: 2026-12-26T07:22
