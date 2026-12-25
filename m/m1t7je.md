---
id: m1t7je
title: "hug msg send reads the message body from stdin or a file"
state: "done"
type: feature
priority: "high"
assignee: ["sheep"]
labels: ["team"]
rank: "00000000000c"
created: 2026-12-10
updated: 2026-12-10
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["sheep"]
done_at: "2026-12-25T16:09"
done_release: "v2612.0.53"
---

## Goal
hug msg send NAME - (stdin) or --file PATH sends the text as given, so shell quoting never changes it; MCP is unaffected.

## Purpose
Seid foreman (orangutan) report relayed by Jørgen 2026-12-09 23:49Z: backticks in message text were executed by the shell (orangutan and kimi).

## Principle
The text is bytes from the file or stdin, never re-parsed; the help names the safe form.

## Details
Same for hug msg reply and hug task note/ask if cheap.

## Depends on

## Acceptance
- [x] Test: a body with backticks, $( ) and quotes arrives byte-identical
- [x] hug msg help shows the stdin form, with a fix line on a quoting error where detectable

## Notes


At cdb5af4791ddb0c3caa2f3a71f344f03ae94cb49: new package huginn/internal/textin (Stdin, File: bytes verbatim, Problem{Problem,Fix}); cli.textArg and msg both use it. hug msg send/reply: '-' reads Env.In (run/msg.go sets os.Stdin) and --file PATH replaces the text; missing file or no stdin: usage error with fix. Test TestSendAndReplyReadTheBodyFromStdinOrAFile: body with backtick, $( ), quotes, tab, \n arrives byte-identical through send and reply by stdin and file (compile-red before: Env.In missing). Help shows the form (TestHelpShowsTheStdinForm). Not done: a fix line on a quoting error 'where detectable' (check 2 second half): shell has expanded the text before hug sees it, nothing to detect; the help names the safe form. MCP untouched. changelog.d/m1t7je.md.
check 1: TestSendAndReplyReadTheBodyFromStdinOrAFile at cdb5af4791ddb0c3caa2f3a71f344f03ae94cb49
check 2: The shell has run backticks and $( ) before hug sees the text, so hug cannot detect a quoting error; the help line names the safe form (hug msg send TO - < FILE, TestHelpShowsTheStdinForm) at bafad6bfae43b52cbb7760dde356e96ce8609ac5
At bafad6bfae43b52cbb7760dde356e96ce8609ac5 (merged main, qsv5yk's wakes): '-' and --file work with --at, TestWakeTextComesFromStdinOrAFileToo (body byte for byte after the wake fires). k9xkvp 3: refuseDash + readsStdin (answer ask check note request resolve wait). Ran: whole cli (exit 0, 824.8 s with -timeout 60m: the default 10m timeout fired once on this loaded Mac, not a test), msg targeted (wake, send, help), repocheck. Not run: whole msg after the merge.
hug land (crab): not landed: the batch m1t7je k9xkvp a4mcvd 49ckmt 6v5d64 stopped at a4mcvd: the APPROVE on a4mcvd names 1f6bf5a87d304c1a2b80577f298ebe122d34b82a, but the tip of origin/a4mcvd is e606d7d89045cb5c7dc3f12fc228397563006293: the branch changed after the approval
fix: hug task review a4mcvd --by NAME
hug land (crab): step: replayed ec7255cb7222e857b8dc60171d7a8fdad78e0377 as d979a2f2325bf5896953a4cf20bcf2f1f722f32f onto origin/main d5381898fbe8b3f13eea171cc31a920cd6a73f08
hug land (crab): step: pushed 0c78fb1c704cd270ba74d9378c9a46be7b60d342 to ci/m1t7je-k9xkvp-a4mcvd-49ckmt-6v5d64-land
hug land (crab): step: CI run 51835499225 on 0c78fb1c704cd270ba74d9378c9a46be7b60d342
hug land (crab): step: local green 0c78fb1c704cd270ba74d9378c9a46be7b60d342 extras
hug land (crab): not landed: batch m1t7je, k9xkvp, a4mcvd, 49ckmt, 6v5d64: CI run 51835499225 is red: test (windows 8/8)=failure; main unchanged
fix: fix the defect on the branch of m1t7je k9xkvp a4mcvd 49ckmt 6v5d64, push it, then hug land m1t7je k9xkvp a4mcvd 49ckmt 6v5d64   (a red job is never rerun)
hug land (crab): step: replayed ec7255cb7222e857b8dc60171d7a8fdad78e0377 as 09aaf2648544de2ce83534a21ab79f123fb2aceb onto origin/main d5381898fbe8b3f13eea171cc31a920cd6a73f08
hug land (crab): step: pushed dd03a6505a2ce73035dfc587248dcb3b3ced6e4d to ci/m1t7je-k9xkvp-a4mcvd-49ckmt-6v5d64-land
hug land (crab): step: CI run 51836956225 on dd03a6505a2ce73035dfc587248dcb3b3ced6e4d
hug land (crab): step: local green dd03a6505a2ce73035dfc587248dcb3b3ced6e4d extras
hug land (crab): step: local green dd03a6505a2ce73035dfc587248dcb3b3ced6e4d macos
hug land (crab): on main 09aaf2648544de2ce83534a21ab79f123fb2aceb (CI RUN 51836956225, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 10 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed cdb5af4 on main 2026-12-25: note ID - and wait ID - read stdin; hug msg send/reply read '-' and --file; one…
landed bafad6b on main 2026-12-25: m1t7je, k9xkvp: merge main; --at takes - and --file; a bare - is refused in…
landed 09aaf26 on main 2026-12-25: Land m1t7je on main (m1t7je)
shipped in v2612.0.53 (cdb5af4)
## History
- 2026-12-25T12:35 todo -> doing/active (take)
- 2026-12-25T12:54 doing/active -> doing/review (review)
- 2026-12-25T12:54 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND at cdb5af479 (m1t7je and k9xkvp), after hptg9a's measurement, not before. One shared reader, bytes kept, --file: right. 1. Merge main: huginn/internal/msg/msg.go and huginn/run/msg.go conflict with qsv5yk (send --at, wakes). A wake's text is free text too, so '-' and --file must work with --at; test one. 2. k9xkvp 3, close the family instead of listing it: a free-text argument or flag that is exactly '-' in a command that does not read stdin (drop, strike --reason, review, design, resolve, done, new's and set's section flags, and whatever is added later) is refused in one place, 'COMMAND does not read - from stdin', with a fix line, and nothing is saved. Test: loop over Commands with a table of one text argument each, and fail for a command that is missing from the table. Then tick 3 with that. 3. m1t7je 2: you are right, the shell has run the backticks before hug sees them, so hug cannot detect it. Tick it with that sentence and the help line.
- 2026-12-25T12:54 answer 1 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T13:23 doing/active -> doing/waiting (wait)
- 2026-12-25T13:23 doing/waiting -> doing/active (resume); was waiting_asked_by: crab; waiting_on: a moment: crab approves hptg9a; waiting_since: 2026-12-25T13:23
- 2026-12-25T13:23 doing/active -> doing/waiting (wait)
- 2026-12-25T13:24 doing/waiting -> doing/active (resume); was waiting_asked_by: crab; waiting_on: a moment: crab approves hptg9a; waiting_since: 2026-12-25T13:23
- 2026-12-25T13:58 sheep read the answer: hug task check m1t7je 2 "The shell has run backticks and $( ) before hug sees the text, so hug cannot detect a quoting error; the help line name…"
- 2026-12-25T13:58 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T13:58 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T13:58 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T13:58 outcome 1 acknowledged by crab
- 2026-12-25T13:58 review 2 acknowledged by crab
- 2026-12-25T14:24 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE ec7255cb7222e857b8dc60171d7a8fdad78e0377. Branch m1t7je, with k9xkvp.
- 2026-12-25T14:24 answer 2 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T16:09 doing/active -> done (done, by release v2612.0.53: every check holds); was doing_since: 2026-12-25T12:35
