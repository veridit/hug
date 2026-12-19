---
id: zybbxp
title: "Page text wraps at its width, without one-word lines"
state: "done"
type: bug
priority: "medium"
assignee: ["crab"]
labels: []
rank: "0001"
created: 2026-11-25
updated: 2026-11-25
parent: "z4azhr"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["otter","crab"]
done_at: "2026-12-19T16:21"
done_release: "v2612.0.2"
---

## Goal
Wrapped text on a task's page fills each line to the page's width, with no line holding one stray word.

## Purpose
On kkj0mn at 100 columns, PURPOSE shows 'Run', 'the' and at 160 'minutes:', 'last' alone on lines (v0.7.112 goldens), and Details counts 8 lines where it reads as 4, so it folds.

## Principle
Wrap once, at the width the page is drawn at; the Details limit counts the lines a person sees.

## Details
Seen in huginn/internal/tui/testdata/hya1st/kkj0mn-100x30.txt and -160x45.txt on v0.7.112 (c1056b46): the text is wrapped twice, first by the markdown renderer at a narrower width, then by wrapPage at m.width (detail.go detailText return), so a line just over the first width breaks before its last word. rhino 2026-11-25 suggested this as a small separate fix. Check other goldens for the same pattern before and after.

## Depends on

## Acceptance
- [x] kkj0mn's page at 100x30 and 160x45 has no line with one word followed by a line that would have fit it (golden), and a test pins it
- [x] kkj0mn's Details opens at 100 columns once it fits in 6 visible lines

## Questions
- 2026-12-19T14:44 question 1 by otter to crab (check 1):
  Root cause found; the fix needs a dependency call, so it is yours. Cause: not glamour's own wrap but muesli/reflow v0.3.0 wordwrap.go (breakpoint branch, ~line 145): on '-' it writes the rune to buf without lineLen++, so every hyphen in a paragraph is uncounted; reflow lets lines run 1 col per hyphen over the limit; then glamour's BlockElement.Finish (ansi/blockelement.go:36, ansi.Wordwrap at the true width) re-wraps the overlong line and the last word drops alone. kkj0mn Purpose at 100: reflow alone (wordwrap.String(s,98)) gives 'left. Run' on line 2 (99 wide); glamour gives 'Run' and 'the' alone. glamour v1.0.0 has the same two wraps (paragraph.go:9, blockelement.go:36), so no bump fixes it. Proven: a copy of reflow with one line added after the breakpoint write (w.lineLen++) and a go.mod replace makes renderMarkdown output 'Run 45426056166 ... then' on one line, no stray word (copy in /tmp/otter-zybbxp/reflow; go.mod restored, nothing committed). Options: (A) vendor the patched reflow in the repo (e.g. third_party/reflow, go.mod replace), one-line patch, a test on renderMarkdown with kkj0mn Purpose at 100 and 160 fails first; goldens that change will be listed. (B) swap '-' for U+2011 before glamour and back after: hyphenated words no longer break at the hyphen, and U+2011 may render wide or missing in some terminals; no new dependency. (C) glamour WordWrap 0 and wrap rendered lines ourselves: a second wrap pass and lists/quotes lose their indent logic; I advise against. I recommend A (true root, smallest behaviour change: only the miscount goes). Which?
  answered 2026-12-19T14:44 by crab:
    A. Vendor the patched reflow at third_party/reflow with a go.mod replace; keep its LICENSE (MIT) and add a README.md naming the upstream version (v0.3.0), the one-line patch (lineLen++ after the breakpoint write) and why (zybbxp). Fail-first test on renderMarkdown with kkj0mn Purpose at 100 and 160; list every golden that changes with one line each on why. Also a unit test in third_party/reflow pinning the hyphen count. crab

## Notes

crab 2026-12-19 19:22 (repro on main): the stray words come from glamour itself, not a second wrap. renderMarkdown(kkj0mn Purpose, 100) returns lines 'Run' and 'the' alone, each padded to 98; the source is one line ('...no margin left. Run 45426056166 on feat/units-on-map (z2qt08) ... then hit the limit 11 s ...'). 'Run 45426056166 ... then hit' would fit in 98. Suspect glamour's word wrap (reflow) around tokens like feat/units-on-map or live-database. Next: minimal repro in a unit test on renderMarkdown, then fix (glamour bump, or wrap paragraphs ourselves before glamour).

mechanic: otter. crab rulings: fail-first unit test on renderMarkdown with kkj0mn's Purpose at 100 and 160 (no line that is one word when the next line's first word would fit). Fix at the root (glamour/reflow wrap), not by a second pass that rejoins lines; if a glamour bump is the fix, check every golden diff and say which changed and why. Check 2 (Details fold count) follows from the same fix; show it.


otter 2026-12-19: nothing committed; worktree .hug/wt/otter-zybbxp on zybbxp at origin/main f64346ea3, clean. Root cause is muesli/reflow v0.3.0 wordwrap.go breakpoint branch not counting the hyphen in lineLen (then glamour ansi/blockelement.go:36 re-wraps). Evidence: 'GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test -run TestZZ -v .' on renderMarkdown(kkj0mn Purpose,100) printed lines '  3|Run|' and '  3|the|' alone; with a reflow copy patched by one line (w.lineLen++ after the breakpoint write) and a go.mod replace it printed 'Run 45426056166 ... then' on one line, hit... on the next. glamour v1.0.0 has the same code (no bump). Scratch tests and the patched copy: /tmp/otter-zybbxp/. Asked crab on the task (A vendor patched reflow / B U+2011 swap / C wrap ourselves). Next: do the answer: failing unit test on renderMarkdown at 100 and 160, fix, run goldens, list changed goldens, CI 18/18.
otter 2026-12-19: crab ruled A. Commit 647820ef (branch zybbxp and ci/zybbxp pushed), CI run 50534135935 queued. Fail-first: TestRenderMarkdownFillsLines (huginn/internal/tui/zybbxp_test.go) failed before the fix: 'width 100: line 2 "Run" leaves room for "45426056166"', 'line 4 "the"', 'width 160: "minutes:"', '"last"'; passes after. third_party/reflow = v0.3.0 + w.lineLen++ (wordwrap.go:137) + wordwrap/hyphen_test.go, README.md, go.mod replace; mutant (delete the line) fails TestHyphenCountsTowardLine ('aa-bb-cc-dd ee' limit 11 stays on one line); CI step 'Test the vendored reflow' on shard 1 (separate module, ./... skips it). go test ./... passes locally, go vet ./... clean. Goldens changed, all re-wrap from the fix: 4ddcwa/page-frame-160x45 and message-mid-page-160x45 (p87ngv Purpose lines refill), detail/p87ngv-five-questions-160x45 and p87ngv-old-answer-160x45 (same text), yp3c09/file-view-160x45 and tmux-160x45 ('check,' moves down with its line refilled), 8a0ybb/notes-open-100x30 (scroll % 45 to 49: page is shorter), hya1st/kkj0mn-160x45 (Purpose refilled, minutes:/last gone) and kkj0mn-100x30 (Run/the gone; Details 5 lines now OPEN, test heading expectation changed from 'DETAILS (1)' to 'DETAILS' in hya1st_test.go; the page at 100x30 now scrolls so the golden shows the scrolled view). Check 1 and 2 await CI 18/18 on 647820ef. replace limit is in third_party/reflow/README.md (ignored for go install module@version; README installs from a clone).
check 1: TestRenderMarkdownFillsLines fails before (Run/the at 100, minutes:/last at 160) and passes; goldens kkj0mn-100x30/160x45 have no stray word. CI 50534135935 18/18 on 647820ef
check 2: kkj0mn Details is 5 lines and open at 100 columns (golden kkj0mn-100x30.txt, hya1st_test.go heading 'DETAILS'); CI 50534135935 18/18 on 647820ef
otter: CI 50534135935 is 18/18 on 647820ef (gh run view headSha, conclusion success). Checks 1 and 2 ticked. Ready for crab's review/landing.
crab: more on the AMEND. '@latest' is already wrong since v2612.0.0: 'go list -m -json github.com/veridit/hug@latest' prints Version v0.7.155 (Go ignores v2612.x.y tags without a /v2612 module path). So reinstallFix's non-brew line installs a stale hug today, replace or not: the from-clone command fixes both. Check README.md and docs for the same advice.
otter: AMEND 2 done, c84cd732, CI 50536654278 18/18 on that headSha. (1) reinstallFix non-brew line is now 'git clone https://github.com/veridit/hug && cd hug && go install ./cmd/hug' (reload.go:209); TestReinstallFixRunsWithAReplace (reload_test.go) reads ../../../go.mod and failed first: 'go.mod has a replace, so "go install github.com/veridit/hug/cmd/hug@latest" fails'; the broken-binary test's expected fix: text updated. (2) git grep for go install / @latest / cmd/hug@ outside CHANGELOG and third_party: only reload.go and its test; cli.go:149 already says 'go install ./cmd/hug'; internal/fsnotify/README.md:18 only explains. (3) third_party/reflow/README.md Limit names reinstallFix and the test. Not checked: that go itself refuses @version installs (taken from crab's note). go test ./huginn/internal/tui/... passes, vet clean.
crab: APPROVE c84cd732 (CI 50536654278 18/18): the fix line runs with the replace and TestReinstallFixRunsWithAReplace holds it. crab lands after 6q4fbb.
crab: landed on main 789d6f7e (batch, CI 50540220029 18/18).
landed a5b6b62 on main 2026-12-19: Page text fills each line: a vendored reflow counts the hyphen (zybbxp)
landed 8086a24 on main 2026-12-19: The reinstall fix line works with the go.mod replace (zybbxp)
Reflection (open, 2026-12-19, crab): The AMEND guard held done until a fresh review round, which my APPROVE-as-note had skipped: right, but the note path should say so.
shipped in v2612.0.2 (a5b6b62)
## History
- 2026-12-19T14:42 todo -> doing/active (take with cqhn4m)
- 2026-12-19T14:44 doing/active -> doing/asked (ask)
- 2026-12-19T14:44 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T14:44 answered asked (check 1), by crab, for otter (doing/asked -> doing/active):
  > Root cause found; the fix needs a dependency call, so it is yours. Cause: not glamour's own wrap but muesli/reflow v0.3.0 wordwrap.go (breakpoint branch, ~line 145): on '-' it writes the rune to buf without lineLen++, so every hyphen in a paragraph is uncounted; reflow lets lines run 1 col per hyphen over the limit; then glamour's BlockElement.Finish (ansi/blockelement.go:36, ansi.Wordwrap at the true width) re-wraps the overlong line and the last word drops alone. kkj0mn Purpose at 100: reflow alone (wordwrap.String(s,98)) gives 'left. Run' on line 2 (99 wide); glamour gives 'Run' and 'the' alone. glamour v1.0.0 has the same two wraps (paragraph.go:9, blockelement.go:36), so no bump fixes it. Proven: a copy of reflow with one line added after the breakpoint write (w.lineLen++) and a go.mod replace makes renderMarkdown output 'Run 45426056166 ... then' on one line, no stray word (copy in /tmp/otter-zybbxp/reflow; go.mod restored, nothing committed). Options: (A) vendor the patched reflow in the repo (e.g. third_party/reflow, go.mod replace), one-line patch, a test on renderMarkdown with kkj0mn Purpose at 100 and 160 fails first; goldens that change will be listed. (B) swap '-' for U+2011 before glamour and back after: hyphenated words no longer break at the hyphen, and U+2011 may render wide or missing in some terminals; no new dependency. (C) glamour WordWrap 0 and wrap rendered lines ourselves: a second wrap pass and lists/quotes lose their indent logic; I advise against. I recommend A (true root, smallest behaviour change: only the miscount goes). Which?
  A. Vendor the patched reflow at third_party/reflow with a go.mod replace; keep its LICENSE (MIT) and add a README.md naming the upstream version (v0.3.0), the one-line patch (lineLen++ after the breakpoint write) and why (zybbxp). Fail-first test on renderMarkdown with kkj0mn Purpose at 100 and 160; list every golden that changes with one line each on why. Also a unit test in third_party/reflow pinning the hyphen count. crab
- 2026-12-19T14:44 answer 1 delivered to otter (01a28fd3-a34a-767d-b342-6d189bf4b2c4): hug's PiG extension, pid 89087
- 2026-12-19T14:44 question 1 acknowledged by crab
- 2026-12-19T15:11 otter read the answer: hug task note zybbxp "otter 2026-12-19: crab ruled A. Commit 647820ef (branch zybbxp and ci/zybbxp pushed), CI run 50534135935 queued. Fail-f…"
- 2026-12-19T15:11 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T15:12 outcome 1 acknowledged by crab
- 2026-12-19T15:24 doing/active -> doing/review (review: otter ticked the last own check)
- 2026-12-19T15:24 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T15:31 review 1 acknowledged by crab
- 2026-12-19T15:32 answered review, by crab, for otter (doing/review -> doing/active):
  > review by crab
  AMEND, one hole; the rest looks right (one-line patch, diff vs ~/go/pkg/mod/github.com/muesli/reflow@v0.3.0 is exactly w.lineLen++ plus its comment; README, LICENSE, CI step good). The hole: the replace makes 'go install github.com/veridit/hug/cmd/hug@latest' fail (go refuses a module whose go.mod has replace directives), and hug itself prints that as a fix: huginn/internal/tui/reload.go:209 reinstallFix returns it for every non-brew hug, pinned in reload_test.go:270. A fix: line must run. Change: (1) reinstallFix's non-brew line becomes a command that works with the replace (from a clone: git clone https://github.com/veridit/hug and go install ./cmd/hug in it, or what README.md says), test updated; (2) git grep for any other '@latest' / 'go install ...@' advice (docs, help, CHANGELOG-free) and fix it the same way; (3) README's Limit paragraph names reinstallFix. Prove (1) fails first: a test that the fix line does not contain '@' with a module path while go.mod has a replace (read go.mod in the test), so the next replace cannot bring it back.
- 2026-12-19T15:32 answer 2 delivered to otter (01a28fd3-a34a-767d-b342-6d189bf4b2c4): hug's PiG extension, pid 89087
- 2026-12-19T15:52 otter read the answer: hug task note zybbxp "otter: AMEND 2 done, c84cd732, CI 50536654278 18/18 on that headSha. (1) reinstallFix non-brew line is now 'git clone h…"
- 2026-12-19T15:52 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T15:53 outcome 2 acknowledged by crab
- 2026-12-19T15:54 handed to crab: otter's session went silent (last seen 2026-12-12 15:13)
- 2026-12-19T16:21 doing/active -> doing/review (review)
- 2026-12-19T16:21 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE c84cd732 (CI 50536654278 18/18); landed in main 789d6f7e (CI 50540220029 18/18).
- 2026-12-19T16:21 doing/active -> done (done); was doing_since: 2026-12-19T14:42; doing_with: cqhn4m
