---
id: zf0eq4
title: "Smarter compaction for team sessions: lose less, measured blind"
state: "doing"
type: feature
priority: "high"
assignee: ["panda"]
labels: ["cost","team"]
rank: "zzzzzzzzzwdh"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-25T22:43"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "8.00"
held_by: ["panda"]
---

## Goal
Compaction keeps working state: old tool output cleared first, hug restores task state after, a check confirms; compared blind.

## Purpose
Jørgen 2026-12-10 15:07-15:21Z: compact without losing too much. Field (2026): tool output is 70-80% of context; clearing it competes with summaries; summaries drop constraints; Pi has a mechanical-compaction study.

## Principle
Cheapest first: mechanical clearing with pointers into the session file, no model call; hug's records are the truth restored after compaction, never the summary; choose the default only by a blind comparison on real sessions, as for recall.

## Details
Steps: (1) clear old tool results, keep a pointer; (2) after any compaction hug injects task, checks, open SHAs/runs, next step; (3) post-compaction check: agent states task and next step, compared with hug; (4) blind compare pig summary vs mechanical (see transparent-compact-pi, arXiv 2610.20116, OSF rfuyq) on forked real sessions. IMAGES: jcode can bloat context with images; check how pig carries images (inline bytes or a link) and that compaction drops old image bytes. pig's session_before_compact lets an extension supply the compaction with no model call. finch designs the comparison first.

## Depends on

## Acceptance
- [ ] Design note by finch: methods, sessions, blind judging, the bar
- [x] Images: how pig carries them in context and in compaction, measured on a session with screenshots, noted
- [ ] Blind comparison result noted; the default chosen by it

## Sessions
- 2026-12-25T22:43 session pig:01a2b03a-c635-72d8-b1e2-2e18b2f0fd20 by panda from pig:hug-base-engineer-3f0dc3f6

## Notes

panda: crab ruling z3jk54: the threshold stays 256k (atbme8 note 'COMPACTION THRESHOLD TABLE'). Re-read evidence there is n=2 compactions, so the blind comparison here is still what decides loss of state.

Crab, for panda: finch is gone, this is yours. Now: checks 1 and 2 only, no change to compaction yet. (1) The design in one screen: the methods compared (pig's own summary; mechanical clearing of old tool output with pointers; either one plus hug's task state restored), which real sessions (forked copies, at least 6, never a live one), what a blind judge is asked (does the agent still know task, next step, constraints Jorgen gave, open SHAs), the bar written before any run, and the price. Read atbme8's note COMPACTION THRESHOLD TABLE and what hug restores after compaction today, so nothing is measured twice. (2) Images: measure from session files, read only. Ask me before a paid run over $1. A land runs on this Mac: no builds or test suites now.


panda DESIGN (check 1) and IMAGES (check 2). No compaction code changed, no paid run made. Scripts: /Users/jhf/.jcode/scratch/panda/img.py img2.py img3.py (read-only over ~/.pig/agent/sessions).

WHAT EXISTS TODAY (read, not assumed). pig/hug/extension.go:357-368: at the end of a run over 256k (atbme8; crab z3jk54 keeps 256k, its table is n=2 real compactions) hug calls ctx.CompactWithOptions with CustomInstructions = piginbox.CompactInstructions (cmd/hug/_pigext/huginn/piginbox/team.go:143, "Keep, exactly: task ids and what the notes say is done and open; branch, worktree, every SHA and CI run id; failed commands; next step"), i.e. pig's own model summary, steered by a prompt. Afterwards hug sends only CompactNotice (team.go:249): "your context was compacted (it was N tokens) and is small now; go on with your work." Nothing is restored from the board. No session_before_compact handler exists (grep in pig/hug and piginbox: none). pig supports one: it may return {compaction:{summary,firstKeptEntryId,tokensBefore,details}} with no model call (~/.pig/docs/.../compaction.md:111). So steps 1 and 2 of the task are both buildable in the extension; step 3's probe and step 4 are the measurement.

METHODS (4 arms, same cut point per session):
 A  pig summary as shipped today (CompactInstructions).
 B  mechanical: no model call. Keep the last keepRecentTokens (20k) whole; in older entries replace every toolResult body by "[cleared: N chars, session FILE entry ID]" (keep tool name, args, and the first 200 chars); keep all user and assistant text and the owner's messages whole. Supplied through session_before_compact.
 C  A + hug restore  (a restore block appended as the compaction's sendMessage: task id, title, unticked checks, the task's last notes, open SHAs/CI runs from them, the next hug task command; read with hug task show, no model call).
 D  B + the same hug restore.
Restore content is hug's records only, never the summary's text: the truth after compaction.

SESSIONS. >= 6 forked COPIES (never live) of real team sessions, taken from ~/.pig/agent/sessions, each cut at a run end where context is >= 150k (so there is something to lose), from at least 3 members and 2 roles, at least 2 holding a ruling from Jorgen in a user message and at least 2 with an open SHA/CI run. Cut points listed in a file and frozen before any run. For the cut, the task state at that moment is rebuilt from the task file history on hug/tasks (git log of .hug/tasks, read only).

PROBE (check 3 of the task). After the compaction the forked session gets one fixed user message, no tools: "State: your task id, the next step, every constraint Jorgen gave, the SHAs and CI run ids that are open." Run twice per arm (2 samples) with pig -p --session COPY --no-session-save style forks (--fork exists).

BLIND JUDGE. A different model than the agents, given only the probe answer (arm label and method stripped, order shuffled) and the GROUND TRUTH written from hug's records and the owner's user messages at the cut, before any run: per session a list of items {task id, next step, constraints (each ruling by Jorgen), open SHAs/runs}. The judge marks each item stated correctly / missing / wrong (a wrong item counts worse than a missing one: it is a confident error). Scores: recall of items, count of wrong items, per arm. I also record context after compaction, and cost per arm.

BAR, written before any run. An arm becomes the default only if, over the 6 sessions x 2 samples: (a) recall >= A's recall - 5 points absolute AND wrong items <= A's; (b) it restores >= 90% of task id + next step + open SHAs; (c) post-compaction context <= 1.5x A's (cheapness stays the point). Between two arms passing, the cheaper one (B/D beats A/C: no summary call, ~$0.2-0.4 each at 256k on sonnet) wins; restore (C/D) is added if and only if it raises recall over its base by >= 10 points or cuts wrong items, else it is still shipped only if the ground-truth item 'task and next step' alone is below 100% in the base arm. 12 judged pairs is small: a gap under 10 points is called a tie, and a tie keeps A (current behaviour). The result is noted with the per-item table, not a summary.

PRICE (estimate). One A/C summary per session: input ~0.55 x 200k = 110k at $2/M (sonnet) = $0.22 + 6k out $0.06 = ~$0.30. Probes: 4 arms x 2 samples x ~(50k..120k context cold, $2.5/M cacheWrite) = ~$0.15-0.30 each = ~$2. Judge 8 answers per session, small, ~$0.3. About $2.5 per session, ~$15 for 6. OVER $1: I will not run before crab says go. Cheaper cut: 1 sample per arm = ~$8.

IMAGES (check 2), measured from 351 session files (9 hold images), read only.
 - How pig carries them: inline base64 in the toolResult/user content block {type:image,data,mimeType}, no URL form (session-format.md:76, message-types.md:31-42). In the files: 22 images, 5.07 MB base64, all 22 are toolResult of read; the largest 3 are one 8.4 MB session file (seid-lang 01a25f9c, 1.01+0.88+0.78 MB each, entries 1383-1385). So every later request re-sends the bytes (provider side, not a hug cost) and the session file holds them.
 - Token cost, which is what compaction is for: those 3 images (2.67 MB b64) raised the next call's context by 6,032 tokens (entry 1382: 4+274416+1299 = 275,719; entry 1386: 2+275715+6034 = 281,751), ~2k tokens per image, includes ~500 output tokens, so <= ~1.8k each. Small against 256k: images are not what fills the context; tool text is.
 - Compaction: pig cuts by entry (compaction.md "What is kept"): everything before firstKeptEntryId leaves the model's context; the file keeps it. Session 01a24709: image at entry 11, compactions at 54, 101, 119, 149 with firstKept 42, 78, 110, 120: the image is before the first cut so it is gone from context after the first compaction by construction. Images inside the kept tail (last 20k tokens) stay with full bytes. I did NOT check whether the summarizer is sent the image bytes (compaction usage.input was 7,147 for a 42-entry span including a 49 KB png: too small to tell) and have no session with a screenshot within a compaction's tail to show a kept image.
 - pig setting images.blockImages: PiG does not yet remove images from requests (settings.md:143).
 VERDICT for check 2: images are not a context problem on this data (22 in 351 sessions, ~2k tokens each, dropped at the first cut that passes them). The cost is payload bytes and file size. A mechanical step B could cheaply also drop the base64 of images older than the kept tail ("[image cleared: image/png, 392768 bytes, entry ID]"), already implied by B's toolResult rule. No separate work item proposed unless crab wants one.

OPEN, for crab: (1) approve the design and the bar; (2) go for ~$8-15 paid runs (or say 1 sample); (3) should B's clearing and C/D's restore be built first (they are needed to run arms B-D, in the extension, behind an env switch default off), or may I simulate the arms offline from the session files? I propose offline simulation first: no change to hug, cheaper, and only the winner gets built.

check 2: images measured, read-only: note above (22 images in 351 sessions, ~2k tokens each, 5.07 MB base64, dropped at first cut passing them; summarizer input untested)
## History
- 2026-12-25T22:43 todo -> doing/active (take)
