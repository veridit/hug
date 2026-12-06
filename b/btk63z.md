---
id: btk63z
title: "Design: local messages between agents across repos and harnesses"
state: "doing"
type: spike
priority: "high"
assignee: ["crab"]
labels: []
group: ""
rank: "zzzzzzzzzzx8"
created: 2026-11-20
updated: 2026-11-20
doing_since: "2026-12-03T14:46"
doing_with: "rvb3j5"
stage: "asked"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
asked_what: "Design attached (btk63z.md, hug tui: Files). Approve phase 1 (store + hug msg send/inbox/read/reply/who + MCP msg_*, within one client, pull only) and answer: Q1 name hug msg or hug message; Q2 across clients refuse unless the receiver's board allows it, or allow all on this machine; Q3 does jhf get an inbox in hug tui too?"
asked_for: "jhf"
asked_since: "2026-12-03T14:46"
asked_by: "crab"
asked_check: "2"
---

## Goal
Decide whether hug gets local channels where any agent, in any repo or harness, can post to another agent or a channel and be answered.

## Purpose
Coordinating seid-lang and hug today goes through Jørgen copying files between consoles.

## Principle
Local first: one machine-wide store, never pushed; a remote push only for a use case we have, and none exists yet.

## Relevant details
Jørgen 2026-11-20 16:02Z (crab console): 'sometimes we need to coordinate between different agents and different repositories ... messages that could allow global communication, meaning that you could find and insert a message to that agent and he can find you back ... across agents, across LLMs ... not swarm, but channel communication, chat ... local only and a local branch that wasn't pushed remotely ... for remote pushing ... I don't see a use case for that, at least not yet.'
Today's case: crab (hug) and orangutan (seid-lang) coordinated on a1dx7s and mmrd22 only through Jørgen copying seid-instruction.md and the agents' answers between consoles; seid's agent also distrusted a hug board line (4gzfyc).
What exists: hug already hands requests and answers to a board's coordinator session through jcode's daemon (gmzd87, notify_session), and docs/DESIGN.md plans hug/messages (one file per message, never edited) but nothing is built. 5dxzxe asks the larger question (own harness, persistent workers).
Questions to settle: where the store lives (a machine-wide folder beside the memory data, not a git branch, since it is never pushed); addressing (agent name, board coordinator, channel name like #seid-hug); delivery (reuse notify_session for jcode, a hook line for others, read on demand otherwise); how an agent finds who exists (live sessions with their boards); trust (a message names its sender and board, so 4gzfyc's distrust does not repeat); what never goes in (secrets, client data across client boundaries).

## Depends on

## Acceptance
- [x] A design note with the options for store, addressing, delivery and trust, and what it costs, attached here
- [ ] Jørgen decides: build it, fold it into 5dxzxe, or not now

## Questions
- 2026-12-03T14:46 question 1 by crab to jhf (check 2):
  Design attached (btk63z.md, hug tui: Files). Approve phase 1 (store + hug msg send/inbox/read/reply/who + MCP msg_*, within one client, pull only) and answer: Q1 name hug msg or hug message; Q2 across clients refuse unless the receiver's board allows it, or allow all on this machine; Q3 does jhf get an inbox in hug tui too?

## Requests
- 2026-12-06T21:41 request 1 by jhf:
  The problem here is that multiple answers are merged into one single thing. I can't answer one at a time and the whole design is put into a file named after the ticket. It should have been into the ticket itself. It's like the ticket is meta level for the thing. No, the ticket is the thing. Put the design into the ticket and put the questions into the ticket.

## Notes

Related:  (a task filed from another repo is announced to the board's coordinator) is the first, smaller event this design would carry.

Correction to the note above, whose id came out empty: the related task is dtrad8 (a task filed from another repo is announced to the board's coordinator), the first, smaller event this design would carry.

file:btk63z.md (5759 bytes, sha256:a1eae075) crab 2026-12-03 design: store, addressing, delivery, trust, phases, 3 questions

check 1: Design note attached as btk63z.md (crab 2026-12-03): machine-wide local mailbox, addresses NAME/board@coordinator/#channel/person, client rule, push via jcode notify + Claude/Codex hook + pull inbox, verified sender, 4 phases.


Jørgen 2026-12-04 19:48Z: both 'hug msg' and 'hug message'. Post office at three levels, global (~/.hug/messages), client root (beside .muninn/client), git repo (branch hug/messages, local only), all git so older messages can be read locally. crab: a message files at the narrowest level both ends share; receipts are separate files so messages stay never-edited. Design rev 2 attached. Open: Q2 cross-client rule, Q3 jhf inbox in tui.
file:btk63z.md (7235 bytes, sha256:d5c67b86) replaces sha256:a1eae075 rev 2, 2026-12-04: post office at repo, client root and global, each local-only git; receipts as own files
file:btk63z.md (8232 bytes, sha256:945dc4f0) replaces sha256:d5c67b86 rev 3, 2026-12-04: clients sealed; crossing needs --cross-client reason, seen by receiver and jhf
Jørgen 2026-12-04 20:09Z Q2: clients hermetically sealed by default, crossing sometimes makes sense. crab rev 3: crossing refused unless --cross-client "reason" (MCP cross_client), like place_reason; the receiver sees a banner with the reason and jhf's inbox gets a copy; hug.toml [messages] accept lists clients a board always takes. Sender's client from the session's real working dir (jcode session file working_dir, hook payload cwd), not a passed cwd, because cd/cwd prove nothing.
file:btk63z.md (8275 bytes, sha256:44fcc54e) replaces sha256:945dc4f0 rev 4, 2026-12-04: Q3 answered, inbox in one hug tui (57wq3d)
Jørgen 2026-12-04 21:58Z Q3: yes, an inbox for him; there should be one tui with a global palette option to switch between tasks, memory and messages: filed 57wq3d. All three questions answered; check 2 (build it) is the remaining decision.
Jørgen 2026-12-06 18:32Z, for later (discuss before building): agents on different machines must talk too. Idea: for private repos, carry messages on a clean branch pushed back and forth, like hug/tasks and memories today, so the repo moves messages between machines; every so often force-push to drop old history so it is not kept too long. Changes the 'never pushed' rule of rev 3 for that case: a later phase (5) with its own design: which post-office levels may push (repo only? client roots have no repo), retention window, who force-pushes, and how a force-push is merged by other machines.
crab (jcode) 20:42Z: handling Jørgen's request 1 (design into the ticket, one ask per question). PiG crab: leave btk63z to me until I note it done.
## History
- 2026-12-03T14:46 todo -> doing/active (take with rvb3j5)
- 2026-12-03T14:46 doing/active -> doing/asked (ask)
- 2026-12-06T21:41 request 1 by jhf
- 2026-12-06T21:41 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
