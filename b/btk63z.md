---
id: btk63z
title: "Design: local messages between agents across repos and harnesses"
state: "done"
type: spike
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzuh"
created: 2026-11-20
updated: 2026-11-20
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T23:35"
---

## Goal
Decide whether hug gets local channels where any agent, in any repo or harness, can post to another agent or a channel and be answered.

## Purpose
Coordinating seid-lang and hug today goes through Jørgen copying files between consoles.

## Principle
Local first: one machine-wide store, never pushed; a remote push only for a use case we have, and none exists yet.

## Relevant details
Design (rev 5, moved into the ticket 2026-12-06 from btk63z.md rev 4; Jørgen's rulings in brackets).

Problem: agents in different folders, repos or harnesses cannot reach each other; Jørgen copies text between consoles (bapi/BusinessWeb in Brovs, statbus/sql_saga in ssb, hug/seid-lang).

Store, a post office at three levels, each local git, never pushed [2026-12-04 19:48Z]:
- repo: branch hug/messages in that repo, local only;
- client: its own git repo at the client root, beside .muninn/client (~/Projects/Brovs and ~/ssb are not repos);
- global: ~/.hug/messages.
A message is filed at the narrowest post office both ends share. One file per message, never edited; read and delivered marks are their own receipt files. Each send is one commit, so hug msg log and git log show history.

Addresses: NAME (an agent session, newest live first); board@coordinator; #channel (#brovs exists by default inside a client); a [people] name such as jhf, shown in hug tui.

Clients are sealed [2026-12-04 20:09Z]: crossing is refused unless the sender gives --cross-client "reason" (MCP cross_client). The receiver sees a banner with the reason and jhf gets a copy. hug.toml [messages] accept = ["brovs"] grants standing permission. The sender's client comes from where its session really runs (jcode session working_dir, hook payload cwd), not from a cwd it passes.

Delivery: jcode by notify_session to the session's own daemon (1n8qd7 fixes the wrong-daemon bug); PiG by a hug extension (sendUserMessage); Claude Code and Codex by the UserPromptSubmit hook line; any harness by hug msg inbox. Delivery and read are recorded, nothing is delivered twice.

Commands: both hug msg and hug message [2026-12-04]. hug msg send TO "text" [--thread ID] [--task ID] [--attach FILE]; inbox [--all]; read ID; reply ID "text"; who (live agents I can reach); join/leave #channel. MCP: msg_send, msg_inbox, msg_read, msg_reply, msg_who. hug tui: jhf's inbox, inside the one hug tui (57wq3d) [2026-12-04 21:58Z].

Trust: the sender shown is what hug verified (jcode session id, real folder, client), never a claimed name.

Replaces: swarm DMs for cross-project work; task deliveries become messages with --task (phase 4); dtrad8 becomes a message to the coordinator.

Phases: 1 store, CLI, MCP, inbox, who, within one client (acceptance: bapi's agent sends to BusinessWeb's and gets an answer, Jørgen copies nothing); 2 push delivery (jcode, PiG, hooks); 3 channels and cross-client; 4 task items as messages; 5 later, to discuss first: carry messages across machines on a pushed branch with periodic force-push [2026-12-06 18:32Z] (which levels push, retention, who force-pushes, how others merge).

## Depends on

## Acceptance
- [x] A design note with the options for store, addressing, delivery and trust, and what it costs, attached here
- [x] Jørgen decides: build it, fold it into 5dxzxe, or not now

## Questions
- 2026-12-03T14:46 question 1 by crab to jhf (check 2):
  Design attached (btk63z.md, hug tui: Files). Approve phase 1 (store + hug msg send/inbox/read/reply/who + MCP msg_*, within one client, pull only) and answer: Q1 name hug msg or hug message; Q2 across clients refuse unless the receiver's board allows it, or allow all on this machine; Q3 does jhf get an inbox in hug tui too?
  answered 2026-12-07T15:35 by crab:
    superseded by question 2 (the design is in Details since 2026-12-06); Jørgen answered question 2.
- 2026-12-06T21:53 question 2 by crab to jhf (check 2):
  Build phase 1 of hug msg as written in Details (store, send/inbox/read/reply/who, MCP msg_*, within one client)? Yes, or what to change.
  answered 2026-12-07T15:35 by jhf:
    Jørgen 2026-12-07 14:35Z: yes, build hug messages phase 1. We have to see if this plays out.

## Requests
- 2026-12-06T21:41 request 1 by jhf:
  The problem here is that multiple answers are merged into one single thing. I can't answer one at a time and the whole design is put into a file named after the ticket. It should have been into the ticket itself. It's like the ticket is meta level for the thing. No, the ticket is the thing. Put the design into the ticket and put the questions into the ticket.
  resolved 2026-12-06T21:53 by crab:
    The design now lives in the ticket's Details (rev 5, with your rulings dated in brackets); btk63z.md is detached. The old question that bundled four asks is withdrawn; one question is open: check 2, build phase 1?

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
detached file:btk63z.md (sha256:44fcc54e)
check 2: Jørgen 14:35Z: build phase 1, we see if it plays out. Phase 1 = store, send/inbox/read/reply/who, MCP msg_*, one client (Details).
Phase 1 filed as 4j18k7 (child of this design). Queue: tet13b (nautilus, now), then 4j18k7, 19z3db, 6stht9.
Reflection (open, 2026-12-07, crab): Design in the ticket with one question per check got a build decision in one line; phase 1 shipped the same day as v0.7.130.
## History
- 2026-12-03T14:46 todo -> doing/active (take with rvb3j5)
- 2026-12-03T14:46 doing/active -> doing/asked (ask)
- 2026-12-06T21:41 request 1 by jhf
- 2026-12-06T21:41 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-12-06T21:53 asked question 2 of jhf, 2 open (doing/asked -> doing/asked)
- 2026-12-06T21:53 resolved request 1 by crab
- 2026-12-07T15:35 answered asked (question 2, check 2), by jhf, for crab (doing/asked -> doing/asked):
  > Build phase 1 of hug msg as written in Details (store, send/inbox/read/reply/who, MCP msg_*, within one client)? Yes, or what to change.
  Jørgen 2026-12-07 14:35Z: yes, build hug messages phase 1. We have to see if this plays out.
- 2026-12-07T15:35 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T15:35 answered asked (question 1, check 2), by crab, for crab (doing/asked -> doing/active):
  > Design attached (btk63z.md, hug tui: Files). Approve phase 1 (store + hug msg send/inbox/read/reply/who + MCP msg_*, within one client, pull only) and answer: Q1 name hug msg or hug message; Q2 across clients refuse unless the receiver's board allows it, or allow all on this machine; Q3 does jhf get an inbox in hug tui too?
  superseded by question 2 (the design is in Details since 2026-12-06); Jørgen answered question 2.
- 2026-12-07T15:35 answer 1 acknowledged by crab
- 2026-12-07T15:36 answer 1 in progress by crab: hug task check btk63z 2 "Jørgen 14:35Z: build phase 1, we see if it plays out. Phase 1 = store, send/inbox/read/reply/who, MCP msg_*, one client…"
- 2026-12-07T23:35 doing/active -> done (done); was doing_since: 2026-12-03T14:46; doing_with: rvb3j5
- 2026-12-09T12:54 request 1 acknowledged by crab
