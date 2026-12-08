---
id: hpqt99
title: "Design: imported data pass"
state: "done"
type: spike
priority: "low"
assignee: ["crab"]
labels: ["design"]
rank: "zz"
created: 2026-11-10
updated: 2026-11-10
model: "claude-opus-5-5"
branch: "hpqt99"
worktree: "/Users/jhf/.jcode/scratch/hpqt99"
done_at: "2026-12-08T11:28"
done_release: "v0.7.136"
---

## Goal
Jørgen decides which client owns an imported memory, and whether jcode memories are imported once or read live.

## Purpose
Imported memories can land in the wrong client's scope, and jcode memories live in two places, so forget and sync have no single source of truth.

## Principle
Decide first, build later; imports and sync never cross a client boundary.

## Relevant details
Decision 2, option 2D (Jørgen 2026-11-20 12:43Z, request 8: 'import and remove, then export to get it back'):
- hug mem import jcode --apply copies every jcode memory into hug, then moves jcode's memory files out of jcode (to an archive folder, ~/.jcode/memory.imported-DATE/), so only one copy is live.
- hug mem export jcode writes hug's memories back in jcode's format, if you ever turn jcode's own memory on again or move away from hug.
- Today jcode's memory files are small: ~/.jcode/memory is 1.6 MB, frozen since 2026-11-05 (jcode's own memory is off in all 6 instances).
- Compared with 2B (import once, keep the files, stop reading them): 2D also removes them, so nothing can be read twice by mistake; the archive folder keeps them until you delete it, and export is the way back. Cost: about 2 days for import plus remove, about 1 more day for export.

Engram's axes, read from ~/.engram/engram.db (read-only, 2026-11-20 12:41Z), for Decision 1 (Jørgen request 7: 'does engram separate private vs public, project vs global?'):
- Engram has two fields: scope, either 'project' or 'personal', and project, a name such as seid-lang, statbus, frogs. It has no global, no client, and no shared-vs-private flag.
- In practice: 3,692 of 3,703 live observations are scope 'project', 11 are 'personal'; every one names a project (seid-lang 1,827, statbus 903, frogs 342, devops 269, ...).
- So engram's 'project' means 'about this project', not 'share it'. Nothing in engram says a memory is public.
hug's axes for comparison: where it is recalled (global, client:NAME, a project, personal) and, separately, whether a project's memories are shared on its branch (the repo's [memory] share switch, rnpdnm). Mapping on import: engram personal -> hug personal; engram project + name -> that hug project, client if the project sits under a client folder; shared stays off until the repo turns it on. That is option 1B.

Decision 3 (Jørgen 2026-11-20 12:02Z, request 6): call it import and export, never sync, and make import one-way and final.
Today: hug mem import jcode|engram copies memories in (with --dry-run), keeps each one's origin, and running it again only adds what is new. Nothing marks the source as done, and jcode's files are also read live (Decision 2), so two copies can drift.
Proposal:
- hug mem import SOURCE shows a preview by default: how many new, how many already imported, by scope.
- import --apply imports, records each imported origin with its date (so a later import never brings back an old state), then offers to clean up the source: for jcode, switch off live reading and move its memory files to an archive folder; for engram, leave its database alone and record it as imported.
- hug mem export TARGET writes everything hug holds in that system's format, for someone moving away; a preview by default, --apply writes it. Export never deletes from hug.
- sync stays the name only for the repo's hug/memory branch (Personal vs shared, rnpdnm), which really goes both ways.
This answers Decision 2 as 2B with a cleanup step: import once, then stop reading live.

Decision 1: which client owns an imported memory.
- 1A Keep today: the owner rescopes by hand. Cost none. Risk: engram project notes written in a client folder are visible to every session until someone notices.
- 1B Recommended. Keep the scope the source states (engram personal stays personal); when it states none, place by the folder it was written in, client included. Cost about 1 day. Risk: a folder that became a client later narrows old notes; fails closed, rescope undoes it.
- 1C Hold for review: client-folder rows go to a scope nobody recalls until the owner places them. Cost about 2 days plus a review screen. Risk: unseen memories and one more chore for the owner.

Decision 2: jcode memories imported once, or read live.
- 2A Keep reading live. Cost none. Risk: two sources of truth for good; forget is a suppression list; muninn depends on jcode file format.
- 2B Recommended. Import each instance once (dry-run must match the live index exactly), then stop reading it live; files stay on disk, setup can switch live reading back on. Cost about 2 days. Risk: scope mapping is the one place a client row could leak; the zero-difference dry-run is the gate.
- 2C Import on touch (copy a row when edited, forgotten or synced). Cost about 2 days across every write path. Risk: two sources of truth for an unknown time.

Facts (2026-11-18, read-only): 17,089 memories are read live from 128 jcode files frozen since 2026-11-05 (jcode memory is off in all 6 instances); 8,758 of them sit under a client root. Engram: 3,703 observations, 1,526 written under a client root, all but one already in a client scope. Full evidence: design.md in Files.

After the decision, only the decision goes into docs/DESIGN.md.


Earlier text:
The design proposal is attached as design.md (moved out of docs/DESIGN.md on branch hpqt99 at 32ed02dd; it never reached main). Once Jørgen decides, the decision, not the proposal, goes into docs/DESIGN.md.

Today: hug setup turns jcode's own memory off per instance and routes saves to muninn's MCP, while jcode's existing memory files stay and are indexed read-only (muninn/internal/harness/jcode_takeover.go). A jcode memory both read live and imported shares one short id; recall shows it once and forget removes both (1tz1yn). Only admin 'rescope <id> --to <scope> --cross-client' moves memories across client boundaries.

Background (the former Purpose): Jørgen 2026-11-05 17:00Z (crab session), in the same breath as personal vs shared (gav9nw): 'Imported data. Okay, we have to do that again later and write into the to-dos' (memories 5zwpx7, 1c49sh). Two points are open. (1) Imported data (e.g. Engram) does not record client origin, so it becomes client-only only through the explicit cross-client admin rescope (fqdv6k, 2026-11-06; muninn/docs/ROADMAP.md). (2) jcode memories are both read live and imported, and Jørgen wants muninn to own all memories eventually: import jcode memories once, stop jcode writing, stop reading jcode files live, so forget and sync work on one source of truth (b97h8c).

Former Principle: A design decision first, written down, no code in this task. Keep the client boundary that shipped 2026-11-05: imports and sync can never bypass it, and harness files stay read-only (ROADMAP.md). The direction is Jørgen's (one source of truth in muninn); the task decides how and when to get there, and he makes the call.

## Depends on

## Acceptance
- [ ] ~~decision in DESIGN.md~~ (not relevant: split into checks 2 and 3, one decision each, asked on the ticket (Jørgen request 3, 2026-11-20), crab, 2026-11-20)
- [x] Decision 1 (client of an imported memory): Jørgen picks 1A, 1B or 1C
- [x] Decision 2 (jcode memories): Jørgen picks 2A, 2B or 2C
- [x] The decision is written in docs/DESIGN.md and the build tasks are filed
- [x] Decision 3 (import and export): Jørgen agrees with the proposal in Details, or changes it

## Questions
- 2026-11-18T23:30 question 1 by piglet to jhf (check 1):
  Imported data (docs/DESIGN.md, 'Imported data', branch hpqt99 9c8fb6a1). Recommend both: (1B) an import places a memory by the folder it was written in, so a memory written under a client folder lands in that client's scope (narrowing only; one leak today: 2kb574, written in ~/Projects/frogs, sits in global). (2B) import each jcode instance's memories once (17,089 rows; jcode files frozen since 2026-11-05), gated by a dry-run whose per-scope counts must match the live read, then stop reading jcode files live. Approve 1B+2B, or name another option (1A/1C, 2A/2C)?
  withdrawn 2026-11-18T23:32 (doing/asked -> doing/active)
- 2026-11-18T23:32 question 2 by piglet to jhf (check 1):
  Imported data, see docs/DESIGN.md section 'Imported data' (branch hpqt99, 32ed02dd): do you approve 1B-amended plus 2B? 1B-amended: an import keeps the scope the source states (engram personal stays personal) and places by the folder it was written in only when the source states none. 2B: import each jcode instance's memories once, then stop reading jcode files live. The alternatives are 1A (as today, the owner rescopes by hand) and 2A (keep reading jcode files live). I recommend 1B-amended plus 2B.
  withdrawn 2026-11-20T09:56 (doing/asked -> doing/active)
- 2026-11-20T09:56 question 3 by crab to jhf (check 1):
  Imported data (design.md in Files, Space shows it): do you approve 1B-amended plus 2B? 1B-amended: an import keeps the scope the source states (engram personal stays personal) and places by the folder it was written in only when the source states none. 2B: import each jcode instance's memories once, then stop reading jcode files live. The alternatives are 1A (as today, the owner rescopes by hand) and 2A (keep reading jcode files live). I recommend 1B-amended plus 2B.
  withdrawn 2026-11-20T09:57 (doing/asked -> doing/active)
- 2026-11-20T09:57 question 4 by crab to jhf (check 2):
  Decision 1, which client owns an imported memory: 1A keep today (you rescope by hand), 1B keep the scope the source states and otherwise place by the folder it was written in (recommended, ~1 day), or 1C hold client-folder rows for your review (~2 days)? Trade-offs are under Decision 1 in Details.
  answered 2026-12-08T10:53 by jhf:
    1B - If it comes form a project it still belongs to the same project? Not enough details in to determine if that is the case?
- 2026-11-20T09:57 question 5 by crab to jhf (check 3):
  Decision 2, jcode memories: 2A keep reading jcode files live, 2B import each instance once and stop reading live (recommended, ~2 days, gated by an exact dry-run match), or 2C import a row only when it is touched (~2 days)? Trade-offs are under Decision 2 in Details.
  answered 2026-11-20T13:44 by crab:
    Withdrawn by crab 2026-11-20: Decision 2 gained option 2D (request 8); question 7 asks again with it.
- 2026-11-20T13:02 question 6 by crab to jhf (check 5):
  Import and export (Decision 3 in Details): import previews by default, --apply imports, records what came in so old states never return, and offers to archive the source; export writes everything out for moving away and never deletes from hug; sync is kept only for the repo branch. Is that the shape you want?
  answered 2026-12-08T10:53 by jhf:
    Yes, if idempotent is part of the design, else run it by me again.
- 2026-11-20T13:44 question 7 by crab to jhf (check 3):
  Decision 2, jcode memories: 2A keep reading jcode's files live, 2B import once and stop reading them (files stay), or 2D import, move jcode's files to an archive, and add hug mem export jcode to get them back (your proposal, about 3 days)?
  answered 2026-12-08T10:52 by jhf:
    2D

## Requests
- 2026-11-20T09:55 request 1 by jhf:
  So here you're referencing a file design.md which happens to have the details for this very task inside the file that is now part of our documentation, which makes no sense. It should have been an attachment to this ticket and I can't navigate to this design file from the ticket. So I'm going to break up my whole work life to go to another editor, open it, load the file and so on. So I think we have to one be able to reference files and open them from the ticket with the embedded viewer and two be able to navigate to them when I jump to different anchors and three it this specific document should have been attached to this ticket not be part of general documentation and then I can look at this ticket again
  resolved 2026-11-20T09:56 by crab:
    (3) Done on this ticket: the proposal is attached as design.md (Files, Space shows it), taken from branch hpqt99 32ed02dd; it never reached main's docs. Details now point to the attachment and say only the decision goes into docs/DESIGN.md. The question is re-asked naming design.md. (1) and (2) are filed as zbdbtm: any file a task names opens from the task in the embedded viewer at its section, Tab stops on every file link, Esc returns; and AGENTS.md tells agents to attach per-task documents.
- 2026-11-20T09:56 request 2 by jhf:
  The purpose for this ticket is also not clear enough. This is too wordy, quoting me. So you can write all those lengthy things in some notes or some details somewhere on the bottom, but try to lead with clarity
  resolved 2026-11-20T09:56 by crab:
    The top now leads with clarity, one sentence each. Goal: you decide which client owns an imported memory, and whether jcode memories are imported once or read live. Purpose: imported memories can land in the wrong client's scope, and jcode memories live in two places, so forget and sync have no single source of truth. Principle: decide first, build later; imports and sync never cross a client boundary. The quotes and history moved word for word to the end of Details.
- 2026-11-20T09:57 request 3 by jhf:
  This ticket should truly write things in the ticket in the details and have maybe the questions with each relevant piece and it is too verbal. It has to be succinct to the point saying for this do that we can choose between so-and-so with these trade-offs and then the questions are inside the ticket not buried inside the document. I can't answer them. I have to do requests to talk about things that are so I can't respond where it happens
  resolved 2026-11-20T09:57 by crab:
    The ticket now carries the decision itself. Details opens with Decision 1 (1A/1B/1C) and Decision 2 (2A/2B/2C), one line per option with cost and risk, recommendations marked, then three lines of facts; design.md in Files keeps the full evidence. The old single check 'decision in DESIGN.md' is split: check 2 is Decision 1, check 3 is Decision 2, each with its own question on the ticket, so you answer each where it sits (a on the check). Check 4 writes the decision into docs/DESIGN.md and files the build.
- 2026-11-20T11:40 request 4 by jhf:
  So this ticket would have been so much better if we had the inline editing system because now you list something one place, you ask questions another place and things are kind of disconnected, don't you think?
  resolved 2026-11-20T11:40 by crab:
    Yes, agreed: options in Details and the questions under checks 2 and 3 are disconnected. That is what p87ngv (inline marks) fixes, and the look and mock are both approved now. This ticket becomes its first real use: p87ngv check 17 rewrites hpqt99 with each question marked on its Decision's options and answered there. If you want to decide before that ships, questions 4 and 5 (under checks 2 and 3) restate the options in full, so each can be answered on its own.
- 2026-11-20T11:41 request 5 by jhf:
  I attach two screenshots where you see all the listings and options A1, A2, A, B, and so on. And then below you see the questions which are so they're disconnected. And when there are multiple options, why wouldn't we just render them inline so I can go and pick the options like it's A, B, C, or other or something? I mean, we're doing a pretty nice interaction system that's in the works now, I think
  resolved 2026-11-20T11:41 by crab:
    Yes. Added to p87ngv, the inline-marks task: check 18 lets a question carry its options (1A, 1B, 1C), drawn as choices right under the options text in this ticket, so you move with j/k and pick with Space, or choose 'other' to write your own answer. The pick is recorded as the answer. Check 19 is your look at frames of hpqt99's Decision 1 drawn that way before it is built. Your two screenshots stay attached here as the before picture.
- 2026-11-20T13:01 request 6 by jhf:
  I would love for this task to have the inline questions. It would be so much better. But I also wonder if we should have an import and export rather than synchronize. So you can synchronize and that's a nice design, but then where does it live? Then we have to flag it as synchronized and then update accordingly, meaning that the other one is the source. I think synchronize seems to imply it goes both ways. I think we're actually doing an import and we should suggest to do a cleanup so you don't have to do the import again and lose the states. And we would need to store a state of what we imported so that we don't import and change back to the previous states, the old states from the import. So we suggest to clean up. I think import and then it says I would like to do import as a preview and when you import apply you remove it from where you read it and then you can have an export which is a preview and if you export apply then you remove it maybe that's the way to do it but export apply would be to remove it from ourselves that's weird I'm not sure if that makes sense for us to do but it would be an export with everything we have is available in the other system as well if you're going to switch away from our system which is fair enough let's discuss this possibly
  resolved 2026-11-20T13:02 by crab:
    Added Decision 3 at the top of Details: import and export instead of sync. Import previews by default; --apply imports, records each imported origin with its date so a later import never restores an old state, and offers to clean up the source (jcode: stop reading live and archive its files). Export writes everything out in the other system's format, preview by default, and never deletes from hug, so it fits leaving hug. 'sync' stays only for the repo's hug/memory branch, which really goes both ways. This also settles Decision 2 as 2B plus cleanup. New check 5 asks if that is the shape you want. The inline-question version of this ticket is p87ngv check 17.
- 2026-11-20T13:41 request 7 by jhf:
  For question number one, does engram Separate different memories, like it's a private memory or it's a public memory, or if it's a project memory, or a global memory, maybe that's the axis? I.e. project private vs. shared  and project vs global|client?
  resolved 2026-11-20T13:41 by crab:
    Checked engram's own database: it has two fields, scope (only 'project' or 'personal') and project (a name like seid-lang). No global, no client, and nothing that says shared or private: of 3,703 memories, 3,692 are 'project' and 11 'personal', all naming a project. So yes, your two axes are right, but engram only fills one of them: 'about which project' (plus personal). Whether something is shared is a separate switch per repo in hug (rnpdnm), and engram has nothing to say about it. Added at the top of Details with the mapping that follows (personal stays personal; project goes to that project, or its client if under a client folder; sharing stays off), which is option 1B.
- 2026-11-20T13:43 request 8 by jhf:
  For Q2 - what about import and remove, then export to get it back+
  resolved 2026-11-20T13:44 by crab:
    Added as option 2D at the top of Details: import --apply copies jcode's memories into hug and moves jcode's files to an archive folder, so only one copy is live; hug mem export jcode writes them back in jcode's format if you need them again. Compared with 2B it also removes the files, so nothing is read twice; the archive keeps them until you delete it. About 3 days. Question 5 is withdrawn and question 7 asks Decision 2 again with 2D. I also closed old questions 1-3, which the split questions had replaced.

## Notes


Design pushed: 9c8fb6a1 on hpqt99 + ci/hpqt99 (docs/DESIGN.md, 'Imported data'). Read-only counts on this machine 2026-11-18 22:25Z: 17,089 live jcode rows / 128 files (none newer than 2026-11-05 22:04), 14,258 native; 0 native rows from 'import jcode'; 25 tidy keepers share a sid with a live row; 8,758 jcode rows under client roots (brovs 5,992, ssb 2,766); engram 3,703 obs, 1,526 written under a client root, 1,525 in client scope, 1 leak (2kb574, frogs -> global). Recommend 1B + 2B; asked jhf on check 1.
Amended before answer (crab review): 1B now keeps a scope the source states (engram personal stays personal/global, never narrowed by directory); directory placement only when the source states no place (engram project, jcode project files). 2kb574 is NOT a leak: Jørgen's writing rule ('lead with the positive'), engram personal, injected into 6 sessions, stays global. Counts of the 1,526 client-root engram rows: 1,525 project (all already in client scope: ssb 903, frogs 341, brovs 282; 1B-amended leaves them), 1 personal (2kb574; 1B-amended keeps global). All engram: 11 personal, 3,692 project. Commit: see hpqt99 branch head.
file:design.md (7506 bytes, sha256:2480b561)
file:screen-1140.ans (53232 bytes, sha256:7c1b06a7) screen capture from hug tui
file:screen-1140-2.ans (47336 bytes, sha256:19bfc305) screen capture from hug tui
check 3: Jørgen picked 2D on 2026-12-08 (question 7). hug mem import jcode --apply copies every jcode memory into hug, then moves jcode's memory files to an archive folder (~/.jcode/memory.imported-DATE/). hug mem export jcode writes them back in jcode's format. About 3 days.
crab 2026-12-08: Decision 2 = 2D (Jørgen, question 7). It also fits Decision 3's shape (import --apply then clean up the source; export never deletes from hug). Still open: check 2 (Decision 1: 1A/1B/1C, question 4) and check 5 (Decision 3 shape, question 6). Check 4 (DESIGN.md plus build tasks) waits for both.
check 5: Jørgen 2026-12-08: yes, with idempotence as part of the design. It is: (1) import is keyed by each memory's origin. A second import of the same source changes nothing, and the file stays byte-identical (TestMergeImportIsIdempotent, muninn/internal/ingest/importer_test.go:11). (2) A memory forgotten or edited in hug is never brought back or overwritten by a re-import (MergeImport counts it as a kept local edit, importer.go:160-163). (3) With 2D, a second --apply finds jcode's files already archived and imports nothing. (4) Export writes the same file from the same memories, so a second export changes nothing. The build tasks carry each of these as a test.
check 2: Jørgen 2026-12-08: 1B. His question: does a memory from a project still land in that project? Yes. Engram keeps the folder of every memory (3,717 of 3,717 rows, sessions.directory). The import places it by that folder as hug itself would: the git project there becomes project:<id>, and with 1B a client folder becomes that client's scope. One folder is gone: ~/ssb/statbus_speed (143 memories). For those, the build uses engram's project name (statbus) when exactly one hug project has that name, else leaves them in engram:statbus for a rescope. jcode project files are named by a hash of their folder, which hug maps back the same way.
Decision written: docs/DESIGN.md 'Imported data (hpqt99, decided 2026-12-08)', commit 7ced34ba on ci/hpqt99-doc (lands with the next merge to main). Build tasks: gkq9bh (import preview, --apply, archive jcode's files, 1B placement, idempotent) and 9c6m9t (export jcode, depends on gkq9bh).
check 4: docs/DESIGN.md 'Imported data (hpqt99, decided 2026-12-08)' landed: 7ced34ba, CI 48036864072 8/8, fast-forwarded to main (2c2fbe0a..7ced34ba). Build tasks filed: gkq9bh (import preview/--apply/archive, 1B placement, idempotent), 9c6m9t (export jcode, depends on gkq9bh).
landed 7ced34b on main 2026-12-08: DESIGN.md: imported data decided (hpqt99)
shipped in v0.7.136 (7ced34b)
## History
- 2026-11-18T23:18 todo -> doing/active (take)
- 2026-11-18T23:30 doing/active -> doing/asked (ask)
- 2026-11-18T23:32 doing/asked -> doing/active (resume); was asked_by: piglet; asked_check: 1; asked_for: jhf; asked_since: 2026-11-18T23:30; asked_what: Imported data (docs/DESIGN.md, 'Imported data', branch hpqt99 9c8fb6a1). Recommend both: (1B) an import places a memory by the folder it was written in, so a memory written under a client folder lands in that client's scope (narrowing only; one leak today: 2kb574, written in ~/Projects/frogs, sits in global). (2B) import each jcode instance's memories once (17,089 rows; jcode files frozen since 2026-11-05), gated by a dry-run whose per-scope counts must match the live read, then stop reading jcode files live. Approve 1B+2B, or name another option (1A/1C, 2A/2C)?
- 2026-11-18T23:32 doing/active -> doing/asked (ask)
- 2026-11-20T02:45 handed to crab: piglet's session went silent (last seen 2026-11-19 02:41)
- 2026-11-20T09:55 request 1 by jhf
- 2026-11-20T09:55 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-20T09:55 request 1 acknowledged by crab
- 2026-11-20T09:55 request 1 in progress by crab: hug task attach hpqt99 /Users/jhf/.jcode/scratch/hpqt99-design.md
- 2026-11-20T09:56 doing/asked -> doing/active (resume); was asked_by: piglet; asked_check: 1; asked_for: jhf; asked_since: 2026-11-18T23:32; asked_what: Imported data, see docs/DESIGN.md section 'Imported data' (branch hpqt99, 32ed02dd): do you approve 1B-amended plus 2B? 1B-amended: an import keeps the scope the source states (engram personal stays personal) and places by the folder it was written in only when the source states none. 2B: import each jcode instance's memories once, then stop reading jcode files live. The alternatives are 1A (as today, the owner rescopes by hand) and 2A (keep reading jcode files live). I recommend 1B-amended plus 2B.
- 2026-11-20T09:56 doing/active -> doing/asked (ask)
- 2026-11-20T09:56 request 2 by jhf
- 2026-11-20T09:56 request 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-20T09:56 resolved request 1 by crab
- 2026-11-20T09:56 request 2 acknowledged by crab
- 2026-11-20T09:56 request 2 in progress by crab: hug task set hpqt99
- 2026-11-20T09:56 resolved request 2 by crab
- 2026-11-20T09:57 request 3 by jhf
- 2026-11-20T09:57 request 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-20T09:57 request 3 acknowledged by crab
- 2026-11-20T09:57 request 3 in progress by crab: hug task set hpqt99
- 2026-11-20T09:57 doing/asked -> doing/active (resume); was asked_by: crab; asked_check: 1; asked_for: jhf; asked_since: 2026-11-20T09:56; asked_what: Imported data (design.md in Files, Space shows it): do you approve 1B-amended plus 2B? 1B-amended: an import keeps the scope the source states (engram personal stays personal) and places by the folder it was written in only when the source states none. 2B: import each jcode instance's memories once, then stop reading jcode files live. The alternatives are 1A (as today, the owner rescopes by hand) and 2A (keep reading jcode files live). I recommend 1B-amended plus 2B.
- 2026-11-20T09:57 doing/active -> doing/asked (ask)
- 2026-11-20T09:57 asked question 5 of jhf, 2 open (doing/asked -> doing/asked)
- 2026-11-20T09:57 resolved request 3 by crab
- 2026-11-20T11:40 request 4 by jhf
- 2026-11-20T11:40 request 4 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-20T11:40 request 4 acknowledged by crab
- 2026-11-20T11:40 resolved request 4 by crab
- 2026-11-20T11:41 request 5 by jhf
- 2026-11-20T11:41 request 5 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-20T11:41 request 5 acknowledged by crab
- 2026-11-20T11:41 resolved request 5 by crab
- 2026-11-20T13:01 request 6 by jhf
- 2026-11-20T13:01 request 6 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-20T13:01 request 6 acknowledged by crab
- 2026-11-20T13:02 request 6 in progress by crab: hug task set hpqt99
- 2026-11-20T13:02 asked question 6 of jhf, 3 open (doing/asked -> doing/asked)
- 2026-11-20T13:02 resolved request 6 by crab
- 2026-11-20T13:41 request 7 by jhf
- 2026-11-20T13:41 request 7 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-20T13:41 request 7 acknowledged by crab
- 2026-11-20T13:41 request 7 in progress by crab: hug task set hpqt99
- 2026-11-20T13:41 resolved request 7 by crab
- 2026-11-20T13:43 request 8 by jhf
- 2026-11-20T13:43 request 8 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5)
- 2026-11-20T13:43 request 8 acknowledged by crab
- 2026-11-20T13:44 request 8 in progress by crab: hug task set hpqt99
- 2026-11-20T13:44 answered asked (question 5, check 3), by crab, for crab (doing/asked -> doing/asked):
  > Decision 2, jcode memories: 2A keep reading jcode files live, 2B import each instance once and stop reading live (recommended, ~2 days, gated by an exact dry-run match), or 2C import a row only when it is touched (~2 days)? Trade-offs are under Decision 2 in Details.
  Withdrawn by crab 2026-11-20: Decision 2 gained option 2D (request 8); question 7 asks again with it.
- 2026-11-20T13:44 asked question 7 of jhf, 3 open (doing/asked -> doing/asked)
- 2026-11-20T13:44 resolved request 8 by crab
- 2026-12-08T10:52 answered asked (question 7, check 3), by jhf, for crab (doing/asked -> doing/asked):
  > Decision 2, jcode memories: 2A keep reading jcode's files live, 2B import once and stop reading them (files stay), or 2D import, move jcode's files to an archive, and add hug mem export jcode to get them back (your proposal, about 3 days)?
  2D
- 2026-12-08T10:52 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T10:52 answer 2 acknowledged by crab
- 2026-12-08T10:52 crab read the answer: hug task check hpqt99 3 "Jørgen picked 2D on 2026-12-08 (question 7). hug mem import jcode --apply copies every jcode memory into hug, then move…"
- 2026-12-08T10:53 answered asked (question 6, check 5), by jhf, for crab (doing/asked -> doing/asked):
  > Import and export (Decision 3 in Details): import previews by default, --apply imports, records what came in so old states never return, and offers to archive the source; export writes everything out for moving away and never deletes from hug; sync is kept only for the repo branch. Is that the shape you want?
  Yes, if idempotent is part of the design, else run it by me again.
- 2026-12-08T10:53 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T10:53 answer 3 acknowledged by crab
- 2026-12-08T10:53 answered asked (question 4, check 2), by jhf, for crab (doing/asked -> doing/active):
  > Decision 1, which client owns an imported memory: 1A keep today (you rescope by hand), 1B keep the scope the source states and otherwise place by the folder it was written in (recommended, ~1 day), or 1C hold client-folder rows for your review (~2 days)? Trade-offs are under Decision 1 in Details.
  1B - If it comes form a project it still belongs to the same project? Not enough details in to determine if that is the case?
- 2026-12-08T10:53 answer 4 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T10:54 answer 4 acknowledged by crab
- 2026-12-08T11:02 crab read the answer: hug task check hpqt99 5 "Jørgen 2026-12-08: yes, with idempotence as part of the design. It is: (1) import is keyed by each memory's origin. A s…"
- 2026-12-08T11:02 answer 3 in progress by crab: hug task check hpqt99 5 "Jørgen 2026-12-08: yes, with idempotence as part of the design. It is: (1) import is keyed by each memory's origin. A s…"
- 2026-12-08T11:28 doing/active -> doing/review (review)
- 2026-12-08T11:28 doing/review -> done (done); was doing_since: 2026-11-18T23:18; review_by: crab; review_since: 2026-12-08T11:28
