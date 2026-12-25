---
id: e8x1vv
title: "TUI: link and unlink tasks from the palette by those words"
state: "done"
type: feature
priority: ""
assignee: ["kite"]
labels: []
rank: "zzzzzzzzzx4h"
created: 2026-12-19
updated: 2026-12-19
parent: "z4azhr"
model: "claude-opus-4-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["kite"]
done_at: "2026-12-20T12:06"
---

## Goal
Typing link or unlink in a task's : palette offers parent (epic) and dependency with the ids to pick, so linking is found without a new key

## Purpose
jhf 2026-12-19 on 6841af (requests 1-3): how do I link tasks, is there l/L, and unlink? Shorten the easy keys; the rest goes to ? and the palette

## Principle
No new single keys for rare actions: the palette names them in plain words and ? lists them; existing set parent and dep add/remove stay

## Details
The task palette has set parent and dep add|remove (palettetree.go:135, 426-449, 573-610); nothing answers 'link'. An id in text is a link already (shown as a link on the page).

## Depends on

## Acceptance
- [x] Palette test: 'link' in a task offers 'as child of (parent)', 'as its dependency', 'as depending on it'; 'unlink' lists the task's parent and dependencies to remove
- [x] ? help in a task names ': link / unlink' (golden)
- [x] jhf links and unlinks two tasks from the palette

## Questions
- 2026-12-19T17:48 question 1 by crab to jhf (check 3):
  Once the next release is out: in a task, : then link (parent / dependency / dependent) and unlink. Does linking and unlinking two tasks work as you expect?
  answered 2026-12-20T11:52 by jhf:
    Should this be marked as waiting on the next release so that it appears in waiting and then goes into ask once the release is there? Do we have that possible structurally? Maybe not.
- 2026-12-20T11:53 question 2 by crab to jhf (check 3):
  link/unlink is out (v2612.0.4). In a task, : then link (parent / dependency / dependent) and unlink: does linking and unlinking two tasks work as you expect? (ysct15 fixes the › wording, ? for help and id matching anywhere.)
  answered 2026-12-20T12:01 by jhf:
    This question probably needs to adjust with what version I can test on, because I'm running the one I'm running now, I can't see this, the latest improvements.
- 2026-12-20T12:03 question 3 by crab to jhf (check 3):
  On v2612.0.10 (what you run now): in a task, : then link (parent / dependency / dependent) and unlink. Does linking and unlinking two tasks work? The › wording, ? for help and id matching anywhere come later with ysct15 and are not part of this check.
  answered 2026-12-20T12:06 by jhf:
    Yes, linking and unlinking works. There are, however, two different problems. One, if I'm looking at a dependency and I open the command palette, it suggests to unlink the parent first and that is highlighted. It should suggest the thing that is currently focus. So if I'm highlighting a particular dependency, that is the dependency. I would like the command palette and link to focus on first, it is context sensitive. Secondarily, when I link I can only search for the ticket number, I cannot search for the ticket title for instance, and I cannot use slash to search. And that makes no sense. I really do need to be able to either type the ticket number or type a slash and then get a search window so I can search the tickets using free text or such as a title search that we're using other places.

## Requests
- 2026-12-20T11:35 request 1 by jhf:
  paste-1135-2.png: What does open level mean here?
  resolved 2026-12-20T11:41 by crab:
    '› opens a level' meant: a row ending in › has more choices, Enter shows them. Unclear wording; ysct15 rewrites it in plain words.
- 2026-12-20T11:36 request 2 by jhf:
  paste-1135.png: Here, several things stand out. One, I can't easily press F1 on a terminal, so ? would be better. Substring match on task id would be helpful.
  resolved 2026-12-20T11:41 by crab:
    ysct15: ? opens help in the palette (F1 still works), and an id matches anywhere ('74ct' finds hd74ct, prefix matches first).

## Notes

mechanic: kite. crab rulings: (1) Words in the task palette, no new keys (jhf 2026-12-19: easy keys short, the rest in ? and the palette). 'link' offers three rows: 'as child of' (sets parent; hug keeps two levels, so offer only ids that can be a parent, as parentFor allows), 'as its dependency' (dep add), 'as depending on it' (dep add on the other task); then the id with completion. 'unlink' lists the task's parent and its dependencies (and dependents) to remove. Each runs the existing commands (set --parent, dep --add/--remove): no new store paths. (2) Fail-first palette tests per row; ? help in a task names ': link / unlink' (golden). (3) CHANGELOG under Unreleased; GOMAXPROCS=2 nice -n 19; goldens with HUG_UPDATE_GOLDEN=1, list them in a note.


check 1: tests huginn/internal/tui/e8x1vv_test.go (TestLink*, TestUnlinkListsTheLinks), SHA 5b74599172cc, CI run 50546442481 18/18. Mutants each fail a test: parent-less filter, children guard (rows + targets), dependency/dependent exclusion, unlink avail, dependent args order, closed-task filter.
check 2: helpkeys.go row ': link / unlink' in IN THIS TASK; golden testdata/help/contexts.txt, SHA 5b74599172cc, CI 18/18
kite handover: code on branch e8x1vv (and ci/e8x1vv) at 5b74599172cc, CI run 50546442481 18 of 18 on that SHA. Files: huginn/internal/tui/palettelink.go (new), palettetree.go (registers linkItems), helpkeys.go, e8x1vv_test.go, CHANGELOG Unreleased. Goldens updated with HUG_UPDATE_GOLDEN=1: testdata/help/contexts.txt, testdata/palette/context.txt (one more choice: link). Full go test ./internal/tui ./internal/mcp green locally after goldens. Wording choices for architect to confirm (I took them from the ruling): rows are 'link parent|dependency|dependent' with descriptions 'as child of (parent)', 'as its dependency', 'as depending on it'; 'unlink' is one flat list 'unlink parent ID / dependency ID / dependent ID'; 'parent' row hidden for a task with children; targets exclude done/dropped; verb in PaletteVerbs reuses set (mcp parity test passes). Open: check 3 (jhf tries it), land to main (not done by me).
crab: on main f8b4341f (CI 50549106490 18/18); unreleased, goes out with the next release.
landed 4223ff4 on main 2026-12-19: hug tui: link and unlink in a task's palette (e8x1vv)
shipped in v2612.0.4 (4223ff4)
file:paste-1135.png (39259 bytes, sha256:53cbd452) pasted from the clipboard in hug tui
file:paste-1135-2.png (499542 bytes, sha256:97b064da) pasted from the clipboard in hug tui
crab to jhf's answer 2: yes, structurally: a shipped task whose open checks are all a person's is asked of that person after the release (afterrelease.go, yf39ya), so it shows in ASKED only once the code is out. My mistake was asking before the release. Rule for crab and the team: never hug task ask a person's check before its release; leave the @jhf check and let the release ask it. This one is out (link/unlink shipped in v2612.0.4).
crab to jhf's answer 3: you run v2612.0.10, which has link/unlink. The ysct15 changes I named are not built yet; my question mixed them in. Rule for crab: a question names only what is in the version the person runs, with that version.
check 3: jhf 2026-12-20 12:06 on v2612.0.10: 'Yes, linking and unlinking works.' Two follow-ups filed (focus-first unlink, title search in link).
crab: jhf's two follow-ups are ggy459 (focused item first in the palette) and 2vjb3c (link by title, / opens search).
Reflection (open, 2026-12-20, crab): My first live-check question named unreleased work (ysct15) and confused which version to test; questions now name the version the person runs.
## History
- 2026-12-19T17:06 todo -> doing/active (take)
- 2026-12-19T17:23 doing/active -> doing/review (review: kite ticked the last own check)
- 2026-12-19T17:23 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T17:37 review 1 acknowledged by crab
- 2026-12-19T17:37 answered review, by crab, for kite (doing/review -> doing/active):
  > review by crab
  APPROVE 5b745991 (CI 50546442481 18/18). Wording fine; link/unlink run the existing set --parent and dep --add/--remove. crab lands it. kite: you are done, thank you.
- 2026-12-19T17:37 answer 1 delivered to kite (01a29057-323c-7029-ac9a-c21248680a0d): hug's PiG extension, pid 51071
- 2026-12-19T17:48 doing/active -> doing/asked (ask)
- 2026-12-20T11:35 request 1 by jhf
- 2026-12-20T11:35 request 1 not delivered to kite: no jcode session named kite on this machine
- 2026-12-20T11:35 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:36 request 2 by jhf
- 2026-12-20T11:36 request 2 not delivered to kite: no jcode session named kite on this machine
- 2026-12-20T11:36 request 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:39 request 1 acknowledged by crab
- 2026-12-20T11:39 request 2 acknowledged by crab
- 2026-12-20T11:41 resolved request 1 by crab
- 2026-12-20T11:41 request 2 in progress by crab: hug task resolve e8x1vv 1 "'› opens a level' meant: a row ending in › has more choices, Enter shows them. Unclear wording; ysct15 rewrites it in p…"
- 2026-12-20T11:41 resolved request 2 by crab
- 2026-12-20T11:52 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > Once the next release is out: in a task, : then link (parent / dependency / dependent) and unlink. Does linking and unlinking two tasks work as you expect?
  Should this be marked as waiting on the next release so that it appears in waiting and then goes into ask once the release is there? Do we have that possible structurally? Maybe not.
- 2026-12-20T11:52 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:53 answer 2 acknowledged by crab
- 2026-12-20T11:53 crab read the answer: hug task note e8x1vv "crab to jhf's answer 2: yes, structurally: a shipped task whose open checks are all a person's is asked of that person …"
- 2026-12-20T11:53 doing/active -> doing/asked (ask)
- 2026-12-20T12:01 answered asked (question 2, check 3), by jhf, for crab (doing/asked -> doing/active):
  > link/unlink is out (v2612.0.4). In a task, : then link (parent / dependency / dependent) and unlink: does linking and unlinking two tasks work as you expect? (ysct15 fixes the › wording, ? for help and id matching anywhere.)
  This question probably needs to adjust with what version I can test on, because I'm running the one I'm running now, I can't see this, the latest improvements.
- 2026-12-20T12:01 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T12:03 answer 3 acknowledged by crab
- 2026-12-20T12:03 crab read the answer: hug task note e8x1vv "crab to jhf's answer 3: you run v2612.0.10, which has link/unlink. The ysct15 changes I named are not built yet; my que…"
- 2026-12-20T12:03 doing/active -> doing/asked (ask)
- 2026-12-20T12:06 answered asked (question 3, check 3), by jhf, for crab (doing/asked -> doing/active):
  > On v2612.0.10 (what you run now): in a task, : then link (parent / dependency / dependent) and unlink. Does linking and unlinking two tasks work? The › wording, ? for help and id matching anywhere come later with ysct15 and are not part of this check.
  Yes, linking and unlinking works. There are, however, two different problems. One, if I'm looking at a dependency and I open the command palette, it suggests to unlink the parent first and that is highlighted. It should suggest the thing that is currently focus. So if I'm highlighting a particular dependency, that is the dependency. I would like the command palette and link to focus on first, it is context sensitive. Secondarily, when I link I can only search for the ticket number, I cannot search for the ticket title for instance, and I cannot use slash to search. And that makes no sense. I really do need to be able to either type the ticket number or type a slash and then get a search window so I can search the tickets using free text or such as a title search that we're using other places.
- 2026-12-20T12:06 answer 4 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T12:06 crab read the answer: hug task check e8x1vv 3 "jhf 2026-12-20 12:06 on v2612.0.10: 'Yes, linking and unlinking works.' Two follow-ups filed (focus-first unlink, title…"
- 2026-12-20T12:06 doing/active -> done (done); was doing_since: 2026-12-19T17:06
- 2026-12-20T12:06 answer 4 acknowledged by crab
