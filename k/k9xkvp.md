---
id: k9xkvp
title: "hug task note ID - reads the note from stdin, as answer ID - does"
state: "done"
type: bug
priority: ""
assignee: ["sheep"]
labels: []
rank: "000000000013"
created: 2026-12-25
updated: 2026-12-25
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T16:09"
done_release: "v2612.0.53"
---

## Goal
hug task note ID - keeps the text from stdin, so a long note is not saved as a bare dash.

## Purpose
crab 2026-12-25: hug task note qsv5yk - < file said nothing and saved '-'. answer, check, request and resolve read - as stdin, so note is expected to.

## Principle
Same rule and same code as hug task answer ID -. Empty stdin is refused with a fix line and writes nothing.

## Details
Look for other commands that take free text and save a bare '-': ask, drop, wait, strike --reason.

## Depends on

## Acceptance
- [x] Test, red first: note ID - with text on stdin keeps the text verbatim over several lines
- [x] Test: empty stdin is refused with a fix line, and nothing is written
- [x] A note lists each command that takes free text and what it does with -, and those that save a bare dash are fixed

## Notes


At cdb5af4791ddb0c3caa2f3a71f344f03ae94cb49 (branch m1t7je, shared with m1t7je): TestNoteDashKeepsStdinVerbatim red before (note saved '-'), green; empty stdin refused with a fix line, task file unchanged (TestNoteDashWithEmptyStdin...). Survey of text commands with '-' on stdin (scratch test, since removed): ask reads stdin already; wait saved a bare dash: fixed (TestWaitDashReadsStdin; survey showed savedDash=true before). Not surveyed properly: strike --reason, drop, review, design, done: my arguments were refused (exit 2 / unknown flag), so I cannot say what they do with '-'. Ran: textin, msg (whole), repocheck, cli -run Note|Answer|Ask|Help|Request|Resolve|Check|Wait|PersonQ. Not run: whole cli.
check 1: TestNoteDashKeepsStdinVerbatim at cdb5af4791ddb0c3caa2f3a71f344f03ae94cb49
check 2: TestNoteDashWithEmptyStdinIsRefusedAndWritesNothing at cdb5af4791ddb0c3caa2f3a71f344f03ae94cb49
check 3: refuseDash (cli.go, one place after parse): TestEveryCommandIsInTheDashTable fails for a command missing from dashTable, TestDashInACommandThatDoesNotReadStdinIsRefusedAndSavesNothing: new, done, strike, review, design, set, take, search, dep refuse with a fix and the task file is unchanged; mutant (call disabled) failed 9 rows; at bafad6bfae43b52cbb7760dde356e96ce8609ac5
Review answered at 70c1213ff2ce6909b65c9642ff056b12ca1f2a89: refuseDash now also refuses a '-' flag value in the readsStdin commands, except note --handover, which reads stdin (empty refused before anything is written or the session ends). Red first (30 failure lines on the old code): TestDashAsAFlagValueOfAStdinCommandIsRefused (built from allowedFlags minus bool flags, so a new flag is covered by itself), TestHandoverDashReadsStdinAndRefusesEmpty. drop: usage is drop ID "reason" (help.go:20), so its dashTable row is now {drop, id, -}, refused; was wrongly nil. Ran by name: Note|Handover|Ask|Withdraw|Wait|Check|Request|Resolve|Answer|Dash|Help: ok. Whole cli not run, as asked.
Merged main (07918caa5) at ec7255cb7: dashTable row defects:nil (usage defects [--check], no free text). Ran by name: Dash|Handover|Help|Note|TestEveryTestIsParallel ok. Not run: whole cli.
hug land (crab): not landed: the batch m1t7je k9xkvp a4mcvd 49ckmt 6v5d64 stopped at a4mcvd: the APPROVE on a4mcvd names 1f6bf5a87d304c1a2b80577f298ebe122d34b82a, but the tip of origin/a4mcvd is e606d7d89045cb5c7dc3f12fc228397563006293: the branch changed after the approval
fix: hug task review a4mcvd --by NAME
hug land (crab): step: replayed ec7255cb7222e857b8dc60171d7a8fdad78e0377 as d979a2f2325bf5896953a4cf20bcf2f1f722f32f onto origin/main d979a2f2325bf5896953a4cf20bcf2f1f722f32f
hug land (crab): step: pushed 0c78fb1c704cd270ba74d9378c9a46be7b60d342 to ci/m1t7je-k9xkvp-a4mcvd-49ckmt-6v5d64-land
hug land (crab): step: CI run 51835499225 on 0c78fb1c704cd270ba74d9378c9a46be7b60d342
hug land (crab): step: local green 0c78fb1c704cd270ba74d9378c9a46be7b60d342 extras
hug land (crab): not landed: batch m1t7je, k9xkvp, a4mcvd, 49ckmt, 6v5d64: CI run 51835499225 is red: test (windows 8/8)=failure; main unchanged
fix: fix the defect on the branch of m1t7je k9xkvp a4mcvd 49ckmt 6v5d64, push it, then hug land m1t7je k9xkvp a4mcvd 49ckmt 6v5d64   (a red job is never rerun)
hug land (crab): step: replayed ec7255cb7222e857b8dc60171d7a8fdad78e0377 as 09aaf2648544de2ce83534a21ab79f123fb2aceb onto origin/main 09aaf2648544de2ce83534a21ab79f123fb2aceb
hug land (crab): step: pushed dd03a6505a2ce73035dfc587248dcb3b3ced6e4d to ci/m1t7je-k9xkvp-a4mcvd-49ckmt-6v5d64-land
hug land (crab): step: CI run 51836956225 on dd03a6505a2ce73035dfc587248dcb3b3ced6e4d
hug land (crab): step: local green dd03a6505a2ce73035dfc587248dcb3b3ced6e4d extras
hug land (crab): step: local green dd03a6505a2ce73035dfc587248dcb3b3ced6e4d macos
landed cdb5af4 on main 2026-12-25: note ID - and wait ID - read stdin; hug msg send/reply read '-' and --file; one…
landed bafad6b on main 2026-12-25: m1t7je, k9xkvp: merge main; --at takes - and --file; a bare - is refused in…
landed 70c1213 on main 2026-12-25: flags of the commands that read stdin refuse -, except note --handover which…
landed ec7255c on main 2026-12-25: dashTable: defects has no free text (k9xkvp)
hug land (crab): on main 09aaf2648544de2ce83534a21ab79f123fb2aceb (CI RUN 51836956225, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 10 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
shipped in v2612.0.53 (cdb5af4)
## History
- 2026-12-25T12:36 todo -> doing/active (take with m1t7je)
- 2026-12-25T13:23 doing/active -> doing/waiting (wait)
- 2026-12-25T13:24 doing/waiting -> doing/active (resume); was waiting_asked_by: crab; waiting_on: a moment: crab approves hptg9a; waiting_since: 2026-12-25T13:23
- 2026-12-25T13:58 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T13:58 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T13:58 review 1 acknowledged by crab
- 2026-12-25T13:59 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND bafad6bfa (k9xkvp and m1t7je), one hole, two places; the rest is right (I tried wait -, empty stdin, drop - and msg --file on a scratch board). refuseDash passes over the readsStdin commands whole, so their FLAGS still save a bare dash: (1) printf state | hug task note ID --handover - writes 'handover: -', and under hug team run it ends the session on it: the next one starts with nothing. A handover is a long text, so --handover - reads stdin, empty refused before anything ends. (2) hug task ask ID --withdraw 1 --reason - writes '(withdrawn by tester: -)'. Rule: in a readsStdin command a flag value '-' is refused like elsewhere; only the text argument and --handover read stdin. Red tests for both, and the table gets the flags of the readsStdin commands too, so a new flag cannot be forgotten. Also: drop is nil in dashTable as having no free text, check that against its real arguments. Then cli by name, no whole cli again. Same branch; then review.
- 2026-12-25T13:59 answer 1 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T14:03 sheep read the answer: hug task note k9xkvp "Review answered at 70c1213ff2ce6909b65c9642ff056b12ca1f2a89: refuseDash now also refuses a '-' flag value in the readsS…"
- 2026-12-25T14:03 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T14:03 outcome 1 acknowledged by crab
- 2026-12-25T14:04 doing/active -> doing/waiting (wait)
- 2026-12-25T14:24 doing/waiting -> doing/active (resume); was waiting_asked_by: sheep; waiting_on: 8vw5fy landing on main (crab tells me), then dash row for defects; waiting_since: 2026-12-25T14:04
- 2026-12-25T14:24 doing/active -> doing/review (review)
- 2026-12-25T14:24 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE ec7255cb7222e857b8dc60171d7a8fdad78e0377. Branch m1t7je, shared with m1t7je.
- 2026-12-25T14:24 answer 2 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T16:09 doing/active -> done (done, by release v2612.0.53: every check holds); was doing_since: 2026-12-25T12:36; doing_with: m1t7je
