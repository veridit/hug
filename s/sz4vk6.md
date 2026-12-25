---
id: sz4vk6
title: "TUI: move an acceptance check up and down on the task page"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
doing_since: "2026-12-25T09:29"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
Jørgen moves an acceptance check with the same keys that move a task in the lists.

## Purpose
Jørgen 2026-12-25 on 7s8f61: 'I added 5. Test - but how do I move it up and down?' There is no way, not in hug tui and not on the command line.

## Principle
The keys he already uses in the lists: J and K move one step, m grabs and Enter drops. No new key. Checks are known by number, so a move must carry what points at one.

## Details
What names a check by number: asked_check and the questions, asked_show, 'check N: ...' notes, 'answered by ticking check N' in History, review texts. Old notes and History are the record and stay as written, so the design must say how a reader is not misled (for example a History line '5 -> 2'). First check what J, K and m do on the task page today. Two people may write at once: the move names the check's text, not only its number, and refuses when it has changed. Needs a command too (hug task set or check), so agents can. Design note and a mock to crab before code.

## Depends on

## Acceptance
- [ ] Test: J and K on a focused check swap it with its neighbour, focus follows it, and it is saved as one commit
- [ ] Test: m grabs a check, j/k move it, Enter saves once, Esc puts it back
- [ ] Test: an open question about a moved check still points at that check, and ticking it answers the question
- [ ] Test: a command does the same, and refuses with a fix line when the check has changed
- [ ] Golden: the ACCEPTANCE heading names the move key beside + and -, also at 80 columns
- [ ] Jørgen moves a check without looking up how, after release

## Notes


## History
- 2026-12-25T09:29 todo -> doing/active (take)
