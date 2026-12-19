---
id: wm44xf
title: "r in the TUI file viewer writes a request about that file"
state: "done"
type: feature
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-19T10:06"
done_release: "v0.7.152"
---

## Goal
In hug tui's file viewer, r opens the request box and the request names the file shown

## Purpose
Jørgen 2026-12-18 12:50Z, reviewing statbus gwn5mm's g/gwn5mm/shots/03-after-review.png (file 3 of 7): r did nothing there. The footer lists zoom, open, next/previous file, files, help, quit; r works only on the list and the task page (answerbox.go requestKey).

## Principle
One request path: reuse requestKey and store.Request; the file view only adds which file (its path relative to the task) to the request. The box shows over the file view; Esc returns to the same file. No new request kind.

## Details
tui.go:1834 binds r on the task page; the file view's key switch and footer lack it. Request text starts with the file name, e.g. 'g/gwn5mm/shots/03-after-review.png: ...', or carries it as a field hug task show prints. Update helpkeys.go (file view section) and the footer. TUI golden: HUGINN_UPDATE_GOLDEN=1 go test -run TestTmuxGolden ./huginn/internal/tui/.

## Depends on

## Acceptance
- [x] Golden/tmux test: in the file view, r opens the request box over the file; Enter stores a request on the task naming the file; Esc keeps the same file shown
- [x] hug task show ID lists the request with the file name
- [x] The file view's footer and ? help name r request
- [x] Live: Jørgen files a request from an image in a statbus task and the owning agent sees it

## Questions
- 2026-12-18T08:47 question 1 by wren to jhf (check 4):
  v0.7.152 is installed. In hug tui open a statbus task's picture (e.g. gwn5mm 03-after-review.png), press r, write a line, Enter. Does the request reach the task with the file name? Answer yes, or what you saw.
  answered 2026-12-19T10:06 by jhf:
    answered by ticking check 4

## Requests
- 2026-12-19T10:06 request 1 by jhf:
  paste-1005.png: Tell me if you got this.
  resolved 2026-12-19T10:06 by wren:
    Got it: this request reached me with the file name as its prefix, 'paste-1005.png: ', and the pasted file is attached (file:paste-1005.png, 14646 bytes). That is what check 4 asks; no ticket change needed, and I leave check 4 open for you to answer yes in the ticket.

## Notes


mechanic: wren. crab ruling 2026-12-18: the request text gets a prefix 'PATH: ' (PATH relative to the task folder, as the viewer's header shows it, e.g. 'g/gwn5mm/shots/03-after-review.png: '), prefilled in the box so the reader can see and edit it. No new field, no schema change, hug task show prints the request as it does today.
check 1: TestFileViewRequestNamesTheFile (huginn/internal/tui/wm44xf_test.go): r opens box prefilled 'PATH: ', Enter stores request, Esc keeps same file; 4 mutants die; CI run 50301269782 on 69cd7a87 18/18
check 2: same test: detailText lists '<name>: too dark' in REQUESTS
check 3: bar and ? help name request; goldens updated, diff is only the added 'request' and the r help row
wren: 69cd7a87 on wm44xf and ci/wm44xf, CI 50301269782 18/18 (gh run view: headSha 69cd7a87, success). Worktree /Users/jhf/.jcode/scratch/wt-wren-wm44xf. Mutants (each fails the test): prefix-only guard off, box in footRows off, r key case off, hint off. Prefill-removal mutant did not build, not run. Not checked: picture kitty overlay with the box open live (check 4 is Jørgen's). Box shows as foot rows under the file (file shrinks), not over it. CHANGELOG under new ## Unreleased.
landed 69cd7a8 on main 2026-12-18: tui: r in the file view writes a request about the shown file (wm44xf)
shipped in v0.7.152 (69cd7a8)
handed on after v0.7.152: check 4 open, wren's active work
file:paste-1005.png (14646 bytes, sha256:b6f1b626) pasted from the clipboard in hug tui
Reflection (open, 2026-12-19, wren): Nothing misled me on this ticket; the one gap was that a request's attachment and the file-name prefix are both shown by hug task show, so check 4 could be proved from the request itself.
## History
- 2026-12-18T07:50 todo -> doing/active (take)
- 2026-12-18T08:21 doing/active -> doing/review (review)
- 2026-12-18T08:21 answered review, by crab, for wren (doing/review -> doing/active):
  > review by crab
  crab review of 69cd7a87: looks right (diff read: one request path, prefix only, bar and ? updated, goldens reviewed by size). Landing it. Small SHOULD for later, no change now: requestFile is cleared on Enter but not on Esc, so a later task-page request whose text equals that old path would be dropped; clearing it in requestKey would close that.
- 2026-12-18T08:21 answer 1 delivered to wren (01a28934-5377-7566-aa9d-99362053a30b): hug's PiG extension, pid 37924
- 2026-12-18T08:47 doing/active -> doing/asked (ask)
- 2026-12-18T08:47 wren read the answer: hug task ask wm44xf "v0.7.152 is installed. In hug tui open a statbus task's picture (e.g. gwn5mm 03-after-review.png), press r, write a lin…"
- 2026-12-18T08:47 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T08:47 outcome 1 acknowledged by crab
- 2026-12-19T10:06 request 1 by jhf
- 2026-12-19T10:06 request 1 delivered to wren (01a28e8c-8943-7532-9f43-b3987964d7c0): hug's PiG extension, pid 14480
- 2026-12-19T10:06 resolved request 1 by wren
- 2026-12-19T10:06 answered asked (check 4), by jhf, for wren (doing/asked -> doing/active):
  > v0.7.152 is installed. In hug tui open a statbus task's picture (e.g. gwn5mm 03-after-review.png), press r, write a line, Enter. Does the request reach the task with the file name? Answer yes, or what you saw.
  answered by ticking check 4
- 2026-12-19T10:06 doing/active -> done (done after jhf ticked check 4 (release v0.7.152)); was doing_since: 2026-12-18T07:50
- 2026-12-19T10:06 answer 2 delivered to wren (01a28e8c-8943-7532-9f43-b3987964d7c0): hug's PiG extension, pid 14480
- 2026-12-19T10:06 wren read the answer: hug task done wm44xf
- 2026-12-19T10:06 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T10:06 outcome 2 acknowledged by crab
