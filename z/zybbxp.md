---
id: zybbxp
title: "Page text wraps at its width, without one-word lines"
state: "doing"
type: bug
priority: "medium"
assignee: ["otter"]
labels: []
rank: "0001"
created: 2026-11-25
updated: 2026-11-25
parent: "z4azhr"
doing_since: "2026-12-19T14:42"
doing_with: "cqhn4m"
stage: "active"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["otter"]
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
- [ ] kkj0mn's page at 100x30 and 160x45 has no line with one word followed by a line that would have fit it (golden), and a test pins it
- [ ] kkj0mn's Details opens at 100 columns once it fits in 6 visible lines

## Notes

crab 2026-12-19 19:22 (repro on main): the stray words come from glamour itself, not a second wrap. renderMarkdown(kkj0mn Purpose, 100) returns lines 'Run' and 'the' alone, each padded to 98; the source is one line ('...no margin left. Run 45426056166 on feat/units-on-map (z2qt08) ... then hit the limit 11 s ...'). 'Run 45426056166 ... then hit' would fit in 98. Suspect glamour's word wrap (reflow) around tokens like feat/units-on-map or live-database. Next: minimal repro in a unit test on renderMarkdown, then fix (glamour bump, or wrap paragraphs ourselves before glamour).

mechanic: otter. crab rulings: fail-first unit test on renderMarkdown with kkj0mn's Purpose at 100 and 160 (no line that is one word when the next line's first word would fit). Fix at the root (glamour/reflow wrap), not by a second pass that rejoins lines; if a glamour bump is the fix, check every golden diff and say which changed and why. Check 2 (Details fold count) follows from the same fix; show it.


## History
- 2026-12-19T14:42 todo -> doing/active (take with cqhn4m)
