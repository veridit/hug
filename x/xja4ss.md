---
id: xja4ss
title: "Questions from the Seid agent's report on tasks and memory"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzx7"
created: 2026-11-27
updated: 2026-11-27
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-08T11:46"
---

## Goal
Jørgen decides which of three changes the Seid agent's report leads to, each from its context below.

## Purpose
Jørgen 2026-11-27: write the questions up in a ticket with context, not in chat.

## Principle
One question per check, each with what we have today and what would change. Nothing is built before the answer.

## Details
Rewritten 2026-12-07 15:10Z after Jørgen asked for more context and a visual for each question. Source: the Seid agent's report of 2026-11-27 on what worked and what did not in hug tasks and memory.

Q1 (check 1), memory: an old rule keeps coming back after a new one replaced it.
Today, live example: you ruled today (qtasrm) that a worker may start at load 30. hug mem search 'worker gate load' on this board still returned old rules saying load 10: I found 11 of them (0z5kpf, fkbk61, nz8ffc, 9jbq11, bbbj3w, c9dvtc, pprxd9, q0esb4, q3h7qf, z5w15s, w75myj), captured from separate sessions in November, each a reworded copy. I saved the new rule with --supersedes 0z5kpf, yet 0z5kpf still showed afterwards; I retired all 11 by hand with hug mem forget. An agent that is not told about the change gets 5 old rules and 1 new one, and may follow the majority. Also, a recall row today shows only date, id and text, so an agent cannot tell a standing rule from a one-off note from a run.
Proposal: (a) when a new memory replaces an old one, hug retires the old one and its near-copies at once; (b) each recalled row says what it is (rule, preference, fact, record) and where it came from (task id or session). Before shipping it would be measured on replayed real messages and judged blind (AGENTS.md).

Q2 (check 2), hug task show layout: see the attached file xja4ss-q2-show-layout.md (hug tui: Files), a real task shown today and the same task in the proposed layout. In short: the step to take (next:) is the last line today, after all notes; the proposal puts three lines at the top: who has it, the next step, what it waits on.

Q3 (check 3), giving a task back. Concept: an agent takes a task (hug task take ID: it becomes doing, with the agent's name on it). Sometimes it must stop before the task is done: its session ends, it hits something it cannot solve, or the coordinator moves it to other work. Giving the task back means: the task returns to the todo pile with no owner, so the next agent (hug task next) can pick it up, and a note says where it stands (what is done, what is next). Today that is two commands an agent must remember: hug task set ID --state todo, then hug task note ID 'where it stands'; agents often do only the first, so the next one starts blind. Parking a task that waits on something is already one command (hug task wait ID 'on what'). Proposal: one command, hug task give ID 'where it stands', that does both and refuses without the text.

## Depends on

## Acceptance
- [x] Q1: measure recall that retires a replaced memory at once and labels each row with kind and source (yes/no)
- [x] Q2: hug task show starts with owner, next step and what it waits on (yes/no)
- [x] Q3: hug task give ID 'where it stands' gives a task back in one command (yes/no)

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
- 2026-12-07T16:07 question 4 by crab to jhf (check 1):
  Rewritten with a live example (Details, Q1): today 11 old copies of the 'load 10' worker rule still came back after you set 30. When a new memory replaces an old one, should hug retire the old one and its near-copies at once, and mark each recalled row as rule/fact and its source? Measured blind before shipping. Yes or no?
  answered 2026-12-08T11:44 by jhf:
    I don't understand this. Yes if we replace something the all the obsolete things should be retired but the other one mark each recalled. I don't understand the rest of this thing. Mark each at its source measured blind before shipping. I don't understand what that means when a new memory should replace old memories after you have saved the new memory. And we see that, oh, this overlaps, Then Hug presents the AI with this memory seems to interact with these older memories. Maybe you should clean them up as appropriate and then the AI does the changes or obsolete or rewrites or whatever is appropriate. Right? Isn't that a better strategy? I can't figure out what strategy you are thinking at from this question.
- 2026-12-07T16:07 question 5 by crab to jhf (check 2):
  Visual attached: file xja4ss-q2-show-layout.md (hug tui: Files) shows hug task show today and proposed. Put who / next / waits as the three top lines? Yes or no?
  answered 2026-12-08T11:42 by jhf:
    Yes
- 2026-12-07T16:07 question 6 by crab to jhf (check 3):
  Concept now in Details (Q3): giving back = an agent stops before done, the task returns to todo with no owner plus a note on where it stands. Make that one command, hug task give ID 'where it stands'? Yes or no?
  answered 2026-12-08T11:43 by jhf:
    Yes, but the word "giving back" it's more of a giving up?

## Notes


file:xja4ss-q2-show-layout.md (2300 bytes, sha256:5128cbe4) Q2 visual: hug task show today vs proposed, on real task tet13b
crab 15:07Z evidence for Q1: hug mem remember '...30...' --supersedes 0z5kpf --category preference stored td20rd, but hug mem search 'worker gate load' still listed 0z5kpf right after, and hug mem show td20rd has no supersedes line. Retired 11 copies by hand: 0z5kpf fkbk61 nz8ffc 9jbq11 bbbj3w c9dvtc pprxd9 q0esb4 q3h7qf z5w15s w75myj; the search now shows only td20rd for the gate.
check 2: Jørgen 2026-12-08: yes. Filed as r1jd8r (hug task show starts with who, next and waits), with the visual's layout as its spec.
check 3: Jørgen 2026-12-08: yes, and 'giving back' reads more like giving up. Filed as cgxch3. crab ruling on the name: hug task leave ID 'where it stands', with giveup as an alias, because the agent leaves the task whatever the reason (gave up, session ended, moved elsewhere).
check 1: Jørgen 2026-12-08: yes, obsolete memories must be retired, by his strategy: after a save, hug shows the agent the older memories that overlap, and the agent retires or rewrites them. Filed as e7221n. The labelling part (rule/fact and source on each recalled row) was unclear and is dropped; it is not built.
Reflection (open, 2026-12-08, crab): My Q1 bundled two proposals with jargon ('measured blind'); Jørgen could not tell the strategy. One proposal per question, in his terms.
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
- 2026-12-07T16:07 doing/active -> doing/asked (ask)
- 2026-12-07T16:07 asked question 5 of jhf, 2 open (doing/asked -> doing/asked)
- 2026-12-07T16:07 asked question 6 of jhf, 3 open (doing/asked -> doing/asked)
- 2026-12-08T11:42 answered asked (question 5, check 2), by jhf, for crab (doing/asked -> doing/asked):
  > Visual attached: file xja4ss-q2-show-layout.md (hug tui: Files) shows hug task show today and proposed. Put who / next / waits as the three top lines? Yes or no?
  Yes
- 2026-12-08T11:42 answer 4 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T11:42 answer 4 acknowledged by crab
- 2026-12-08T11:43 crab read the answer: hug task check xja4ss 2 "Jørgen 2026-12-08: yes. Filed as r1jd8r (hug task show starts with who, next and waits), with the visual's layout as it…"
- 2026-12-08T11:43 answered asked (question 6, check 3), by jhf, for crab (doing/asked -> doing/asked):
  > Concept now in Details (Q3): giving back = an agent stops before done, the task returns to todo with no owner plus a note on where it stands. Make that one command, hug task give ID 'where it stands'? Yes or no?
  Yes, but the word "giving back" it's more of a giving up?
- 2026-12-08T11:43 answer 5 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T11:43 answer 5 acknowledged by crab
- 2026-12-08T11:43 crab read the answer: hug task check xja4ss 3 "Jørgen 2026-12-08: yes, and 'giving back' reads more like giving up. Filed as cgxch3. crab ruling on the name: hug task…"
- 2026-12-08T11:44 answered asked (question 4, check 1), by jhf, for crab (doing/asked -> doing/active):
  > Rewritten with a live example (Details, Q1): today 11 old copies of the 'load 10' worker rule still came back after you set 30. When a new memory replaces an old one, should hug retire the old one and its near-copies at once, and mark each recalled row as rule/fact and its source? Measured blind before shipping. Yes or no?
  I don't understand this. Yes if we replace something the all the obsolete things should be retired but the other one mark each recalled. I don't understand the rest of this thing. Mark each at its source measured blind before shipping. I don't understand what that means when a new memory should replace old memories after you have saved the new memory. And we see that, oh, this overlaps, Then Hug presents the AI with this memory seems to interact with these older memories. Maybe you should clean them up as appropriate and then the AI does the changes or obsolete or rewrites or whatever is appropriate. Right? Isn't that a better strategy? I can't figure out what strategy you are thinking at from this question.
- 2026-12-08T11:44 answer 6 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T11:44 answer 6 acknowledged by crab
- 2026-12-08T11:46 crab read the answer: hug task check xja4ss 1 "Jørgen 2026-12-08: yes, obsolete memories must be retired, by his strategy: after a save, hug shows the agent the older…"
- 2026-12-08T11:46 doing/active -> doing/review (review)
- 2026-12-08T11:46 doing/review -> done (done); was doing_since: 2026-12-07T16:06; doing_with: n7jbmx; review_by: crab; review_since: 2026-12-08T11:46
