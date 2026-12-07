---
id: xja4ss
title: "Questions from the Seid agent's report on tasks and memory"
state: "doing"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzys"
created: 2026-11-27
updated: 2026-11-27
stage: "active"
doing_since: "2026-12-07T16:06"
doing_with: "n7jbmx"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Jørgen decides which of three changes the Seid agent's report leads to, each from its context below.

## Purpose
Jørgen 2026-11-27: write the questions up in a ticket with context, not in chat.

## Principle
One question per check, each with what we have today and what would change. Nothing is built before the answer.

## Details
The report (Seid agent, 2026-11-27): its todos had become a second activity log; it cut them to the next decisions and kept evidence on tickets. Tickets with checks and logs let it verify '12 failures disappeared' instead of trusting 'passed'. Weak spots: handing a task back, and recall showing an old September staffing memory that conflicts with the current policy. Its rule: memory says where to look, the ticket what we decided, the run what happened. Already settled, not asked: retired memories are never shown (search.go:310 active=1) and will be deleted after 30 days (1htae7). Q1 recall: when a newer memory replaces an older one, the older one should be retired at once, and recall rows could say what a memory is (standing rule or a note from one run) and where it came from (ticket or session). Each memory already stores type (rule, preference, fact, record), scope and what it supersedes (store.go:33-37); recall rows show only date, id and text (recall.go:282-283). Any recall change needs a measured, blind-judged gain on replayed messages first (AGENTS.md). Q2 show: hug task show ends with next: after all the notes; the step hug names (v0.7.117) could come first, with owner and what it waits on. Q3 give back: parking is one command (hug task wait ID 'on what'); giving a task back to todo is two (hug task set ID --state todo, then a note). One command would be: hug task give ID 'where it stands'.

## Depends on

## Acceptance
- [ ] Q1: measure recall that retires a replaced memory at once and labels each row with kind and source (yes/no)
- [ ] Q2: hug task show starts with owner, next step and what it waits on (yes/no)
- [ ] Q3: hug task give ID 'where it stands' gives a task back in one command (yes/no)

## Questions
- 2026-11-27T13:37 question 1 by crab to jhf (check 1):
  Recall: when a newer memory replaces an older one, should hug retire the older one at once, and label each recalled row as a standing rule or a note from one run, with its source? It would be measured on replayed messages before shipping. Yes or no?
  answered 2026-12-07T16:02 by jhf:
    Please, some more context and clarity in this ticket.
- 2026-11-27T13:37 question 2 by crab to jhf (check 2):
  Should hug task show (and the TUI detail) start with three lines: who has it, the next step, and what it waits on, before the notes? Yes or no?
  answered 2026-12-07T16:01 by jhf:
    This needs to be a visual question so I can look at what you mean visually comparing what we have now to what you're suggesting.
- 2026-11-27T13:37 question 3 by crab to jhf (check 3):
  Should giving a task back be one command, hug task give ID "where it stands", instead of set --state todo plus a note? Yes or no?
  answered 2026-12-07T16:02 by jhf:
    Maybe I don't understand what giving a task back means. I need more concept here.

## Notes


## History
- 2026-11-27T13:37 todo -> todo/design (ask)
- 2026-11-27T13:37 asked question 2 of jhf, 2 open (todo/design -> todo/design)
- 2026-11-27T13:37 asked question 3 of jhf, 3 open (todo/design -> todo/design)
- 2026-12-07T16:01 answered design (question 2, check 2), by jhf, for crab (todo/design -> todo/design):
  > Should hug task show (and the TUI detail) start with three lines: who has it, the next step, and what it waits on, before the notes? Yes or no?
  This needs to be a visual question so I can look at what you mean visually comparing what we have now to what you're suggesting.
- 2026-12-07T16:01 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T16:02 answer 1 acknowledged by crab
- 2026-12-07T16:02 answered design (question 3, check 3), by jhf, for crab (todo/design -> todo/design):
  > Should giving a task back be one command, hug task give ID "where it stands", instead of set --state todo plus a note? Yes or no?
  Maybe I don't understand what giving a task back means. I need more concept here.
- 2026-12-07T16:02 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T16:02 answered design (question 1, check 1), by jhf, for crab (todo/design -> todo/ready):
  > Recall: when a newer memory replaces an older one, should hug retire the older one at once, and label each recalled row as a standing rule or a note from one run, with its source? It would be measured on replayed messages before shipping. Yes or no?
  Please, some more context and clarity in this ticket.
- 2026-12-07T16:02 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T16:02 answer 2 acknowledged by crab
- 2026-12-07T16:02 answer 3 acknowledged by crab
- 2026-12-07T16:06 todo/ready -> doing/active (take with n7jbmx)
- 2026-12-07T16:06 crab read the answer: hug task take xja4ss
- 2026-12-07T16:06 answer 1 in progress by crab: hug task take xja4ss
- 2026-12-07T16:06 answer 2 in progress by crab: hug task take xja4ss
