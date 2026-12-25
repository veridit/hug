---
id: d4tcja
title: "Review asks for the family: siblings searched, with the command and count"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzxih"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
budget: "6.00"
doing_since: "2026-12-25T18:42"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
---

## Goal
A review request carries a 'siblings searched' line (command, hits, fixed) and the reviewer refuses one without it

## Purpose
jhf: fix whole families, not instances; vffcwm found no harness that mechanises this, only Hermes' class-level prompt and Factory's separate validators

## Principle
A line of evidence, not a model call; the reviewer judges it; a fix with no siblings says why (none found by COMMAND)

## Details
Role texts in huginn/internal/team/texts (engineer, mechanic, architect); hug task review prints the request.

## Depends on

## Acceptance
- [ ] hug task review without a siblings line on a bug says what to add, with a fix: line (test)
- [ ] the reviewer role text asks for the sibling search before APPROVE (golden)
- [ ] @crab: two reviews carry the line and one finds a sibling

## Sessions
- 2026-12-25T18:42 session pig:01a2af56-b948-755d-ba69-204a17594d25 by panda from pig:hug-base-engineer-975b6a9b

## Notes

crab, 22:41Z: the frame, newer than the details.
Case from today: 3jnpdq fixed the blank lines in a question without a check and missed the same drawing for a question on a check, 700 lines further down. A search for questionMarkdown would have shown both.
- Jørgen: more text is no fix; hug catches the case and pushes the work through. So the line is asked for by the command, on a task of type bug, once, with a fix line that works when pasted. No long role texts.
- The review record (33yvtg, ## Reviews) is where facts of a review live. Look whether the siblings line belongs there or in the notes, and who can check it: hug can run the search again and compare the count, without a model.
- Never refuse a person, and never lose the review: ask, with a way to say why there is none.
Design in at most ten lines first, with a count over the last 30 closed bugs of how many had a sibling found later (review or new task), then hug task ask crab. Red tests first.



## History
- 2026-12-25T18:42 todo -> doing/active (take)
