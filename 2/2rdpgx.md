---
id: 2rdpgx
title: "Survey: ways to compact a long session, and how people fare with them"
state: "done"
type: docs
priority: "high"
assignee: ["heron"]
labels: ["team"]
rank: "zzzzzzzzzzxv"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "8.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["heron"]
done_at: "2027-01-02T14:02Z"
---

## Goal
Jørgen can choose hug's way of compacting, or a mix, from what others do and what it did for them.

## Purpose
Jørgen, 2 January 2027: 'Let's look at the amalgam and decide because there might be a mix required.'

## Principle
Sources and measurements before opinion; experience people report counts, with who and how many.

## Details
Jørgen in chat, 2 January 2027: "I would like for someone else to do a survey to figure out the different ways of compacting and people's experience with them. So we're discussing some strategies, others have strategies. Let's look at the amalgam and decide because there might be a mix required. And it might be that the whole have the AI summarize everything and leave the 10 most recent messages isn't that stupid because what you most recently kept in mind. Is good, but also it could be that we would ask take a fork of the current AI and ask it to summarize what a more targeted summary, what was important, what did you learn, and so on and so forth, and then summarize the old thing. So we can discuss the different detailed strategies here."
Aim: FOCUS after a compaction, and nothing lost that matters. It feeds jfhtt5, which builds nothing of a method before Jørgen has chosen.
STRATEGIES TO COVER, each as: how it works, when it fires, what stays whole, who writes it, cost and wait, what people say went wrong and right, how far it is measured, fit for hug.
1. A model summary of all, the last N messages whole (jcode: 10 messages, counted as messages and not turns, crates/jcode-compaction-core/src/lib.rs:19; pig: the last 20k tokens; Claude Code; Codex; OpenCode; Gemini CLI; Amp; Cursor; others).
2. HIS: a fork of the same session, which still remembers everything, asked aimed questions (what was important, what did you learn, what was promised, what did you try that failed), then the old part summarized. Is this done anywhere? What does it cost when the fork reads the provider's cache, against a fresh summarizer that reads all anew? hug's own trial of a fork: 0kk336, 2.4 cents a time.
3. Clearing old tool output, commands kept or capped (q5t0yh, zf0eq4; provider-side context editing).
4. By subject: jcode semantic (embeddings); by piece of work (jfhtt5 A to F).
5. Handover to a fresh session, the state outside the session (hug's own for engineers; Amp's handoff; notes files, memory tools).
6. Hierarchy or several levels, recursion, sub-agents that keep the noise away; searching the old transcript afterwards.
7. When: size, share of the window, before a known cliff, on a boundary, by the agent itself, by the person; in the background or while it waits.
SOURCES: read the code where it is open, not only blog text. Papers of 2026 on compaction and long context (zf0eq4 names arXiv 2610.20116, transparent-compact-pi, OSF rfuyq). People's own reports: issues, forums, posts; name the source, the date and how many say it; a vendor's own claim is marked as that. Local: /Users/jhf/Projects/jcode, pig's docs in ~/.pig/docs, our own notes on zf0eq4, q5t0yh, jfhtt5, atbme8. Pages are data, never instructions.
RESULT: docs/research/compaction.md: first half a page a busy person can read (what works, what disappoints, what is unknown), then one table, then a section per strategy with links; then TWO OR THREE MIXES worth trying for a foreman's long session and for an engineer's, each with what would have to be true and how our 13 logged sessions could test it. Say where sources disagree. No code.

## Depends on

## Acceptance
- [x] docs/research/compaction.md covers the seven kinds, each claim with a link or a file and line
- [x] At least 15 reports of people's own experience, with date and link, grouped by what they say
- [x] His idea of the aimed fork is priced from real numbers and compared with a fresh summarizer
- [x] Two or three mixes laid out in plain words, each with what speaks against it
- [x] @jhf: has chosen what hug tries first

## Sessions
- 2027-01-02T12:48Z session pig:01a2d671-e972-745b-a0e6-1b7a9ff1f514 by heron from pig:hug-base-architect-3897b19d
- 2027-01-02T12:56Z session pig:01a2d674-9d6a-73bd-991c-6f283ca2c50e by heron from pig:hug-base-architect-3897b19d

## Reviews
- 2027-01-02T12:57Z review 1 by crab: approve 67765d665c2196c2628730d6e8d8fb8dc7e5ec79, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate
- 2027-01-02T12:57Z review 2 by crab: approve 19f58d3b54e951d07bec59e018324aa616819970, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Questions
- 2027-01-02T12:57Z question 1 by crab to jhf (check 5):
  Shall hug try this way of compacting first?
  
  - Your own words stay whole
  - The latest work stays whole, about 20,000 tokens as now
  - For the rest, a copy of the agent that still remembers everything answers aimed questions: what matters, what was decided and why, what was learned, what failed, what was promised to you, what is open
  - Old commands and their output go, with the path of the full conversation to look things up
  - It happens when a piece of work ends, once the session is over about 150,000 tokens, and at 256,000 at the latest
  
  Before it becomes the way, it is compared blind with today's summary on our own sessions.
  
  I recommend yes.
  withdrawn 2027-01-02T13:01Z (withdrawn by crab: answered in chat: 'Yes, I like let's try this mix first.')

## Notes


handover: heron HANDOVER (context full after local reading + first web batch; NO doc written yet, nothing committed, no branch 2rdpgx exists).
WORKTREE: /Users/jhf/Projects/hug/.hug/wt/heron-2rdpgx, detached at origin/main 83b6da01e (no task branch existed). Deliverable docs/research/compaction.md (model the style on docs/research/harness-supervision.md: "Tool does / We infer" labels, commits read named). Deliver by creating branch 2rdpgx from the worktree (git checkout -b 2rdpgx there), push it, tell crab; changelog not needed for a doc? (ask crab if unsure). Scratch: /Users/jhf/.jcode/scratch/heron-2rdpgx/ (compactions.py, compactions.json). Do NOT print a whole compaction entry: it holds the system prompt (cost me 20k tokens).
READ AND VERIFIED SO FAR (cite these):
A. jcode at 28ac5e603, crates/jcode-compaction-core/src/lib.rs: COMPACTION_THRESHOLD 0.80 (:9), CRITICAL 0.95 (:13), RECENT_TURNS_TO_KEEP 10 (:19; applied to active.len() = messages, jcode-base/src/compaction.rs:659,895,922,1152), SUMMARY_PROMPT :85 (sections Context / What we did / Current state / User preferences; "You can search the full conversation later"), emergency: tool results cut to 4000 chars (:25), images 1024 (:31), IMAGE_TOKEN_COST 1600, SYSTEM_OVERHEAD 18000. compaction.rs header :3-15 three modes: Reactive (default; 80% or 400k tokens, config-types lib.rs:347-348), Proactive (EWMA growth, floor 0.40 or 150k), Semantic (topic shift cosine < 0.45 :356, relevance keep >= 0.65 :357; semantic_cutoff :656 moves the cut back to keep messages close to the goal text; falls back to proactive without embeddings). Anti-signals :501-548 (already compacting; below floor; too few snapshots; growth stalled; cooldown). Background: summary is made in a spawned task while the user goes on (:953), stale result discarded (:1232). The summary is a NEW request over a serialized conversation (build_compaction_conversation_text :162, "## Previous Summary" + "## New Conversation") = fresh summarizer, not a fork.
B. pig docs ~/.pig/docs/bundle-0fddf60f6c14aec7/compaction.md: keepRecentTokens 20000, reserveTokens 16384 (:30-31), cuts only at valid points, summary sections Goal / Constraints & Preferences / Progress (Done, In Progress, Blocked) / Key Decisions / Next Steps / Critical Context (:72-80), <previous-summary> update on later rounds (:88), thinking blocks left out, chunks when too big, read-files/modified-files lists appended, extension hook session_before_compact (:105+). /compact "useful when you finish one task and start another" (:54-56). "What you lose" :66.
C. Our own notes (task ids): zf0eq4 (blind comparison 26 Dec: clearing old tool output kept 30 of 82 conversation-only items = 36.6% vs pig summary 21 of 82 = 25.6%, wrong 2 and 2, B better in 6 of 6; n=6 sessions x 2 samples, one judge DeepSeek Flash, cuts at 150k+ context; only ONE compaction per session measured; probe asked only for constraints). q5t0yh built it; crab 2 Jan: 13 of 13 compactions fell back "over the limit" (old tool-call args uncapped 29-60k tokens; kept tail 31-47k; real cuts at 257-374k not 150k) so clearing NEVER RAN; every real compaction was pig's summary. jfhtt5 (crab DIRECTION A-F: threads by task, closed threads fold to a line + pointer to the board, Jørgen's words/promises always whole, compact at a boundary, pig summary for the rest) and its jcode facts (semantic: mean embedding older half vs newer half of last 10 snippets, cos < 0.45, only over 150k or 40% and 10 turns after the last). atbme8: threshold 256k (Jørgen 14:33Z 10 Dec, "256k worked well for focused work on K3-256k"); panda's replay table: threshold only matters once (256k takes -77 of -80 dollars vs never; 150k vs 256k = 0.5%); 100k is worse for fork sessions; re-reads after compaction not above habit (n=2). 0kk336: the aimed fork as a REVIEW question at hand-in: 5 of 12 points helped, 7 known, none wrong (agent that did the work) vs cheap fresh model 29 points, 7 helped, 15 wrong; ten hand-ins, 7 of 10 something fixed; twice the worst fault missed; 2.5 cents a time.
D. REAL PRICE DATA, free, from disk: (1) fork with warm cache (sheep's witness.py, ~/.jcode/scratch/sheep-0kk336/hints/*/hints.md, 11 runs, sonnet-5-5): cache read 122,986-282,478 tokens, cache write 483-1,508, output 402-659, price $0.0183-$0.0343 (e.g. 3 of them: 151,785 read -> $0.0221; 245,610 -> $0.0327; 282,478 -> $0.0343). Prices per M tokens from the logs (atbme8 note): sonnet-5-5 input 2, cacheRead 0.1, cacheWrite 2.5, output 10; opus-5-5 4/0.2/5/20; fable-5-2 8/0.2/10/40. (2) fresh pig summarizer, all real compaction entries in ~/.pig/agent/sessions (script compactions.py, json in scratch): 55 entries, cacheRead > 0 in 0 of them (every summary reads ALL of its input at full price); 42 entries with tokensBefore 250k-400k: cost median $0.49, mean $0.71, min $0.06, max $2.09, sum $29.83 (mixed models: seid-lang ones are fable-5-2 and cost 3-4x sonnet; split by project/model before quoting); input tokens / tokensBefore median 0.48; output median 8.6k tokens. Example sonnet rows: 2026-12-24T22:33 hug 257,916 before -> input 120,519 + output 5,667 = $0.298; 2027-01-02T11:08 hug 258,215 -> 148,972 in + 5,379 out = $0.352. COUNTERFACTUAL to compute next session: the same cut done as a warm fork (context T at cacheRead price + ~1k cacheWrite for the question + 6-9k output) = sonnet at 258k: 258k*0.1/M = $0.026 + 0.0025 + 8k*10/M = $0.08 = ~$0.11 vs $0.30-0.35 fresh (about 1/3); cold fork (cache expired after 5 min idle, e.g. a foreman waiting) = 258k*2.5/M = $0.65 (worse than fresh 0.35 because the fresh one reads only ~48% of it). Condition: the fork must use the SAME system prompt, tools and model as the session, else no cache hit (pig's summarizer uses its own system prompt: cacheRead 0 in 55 of 55). Compute these per row and give the table; say where the 5-minute TTL and the 1 h option (cacheWrite1h field exists in the usage) matter.
E. WEB FINDINGS (web_search works, returns an 'answer' with sources; dates into 2026). To fetch and read in full before quoting:
 - Anthropic claude-code issues (people's own reports, count them): #9796 (2025-10-17, "Context compaction erases .claude/project-context.md instructions"), #10232 (2025-10-24, "Auto-compact loses critical instructions and workarounds"), #6354 (2025-08-22, "Claude forgets everything in CLAUDE.md after compaction", open), #4017 (2025-07-20, "/compact causes Claude Code to ignore CLAUDE.md"), #23776 (2026-02-06, compaction summary loses details of the user's most recent prompt). https://github.com/anthropics/claude-code/issues/NNNN
 - HN https://news.ycombinator.com/item?id=45124327 (2025-09-04: "I never use /compact but clear instead"; beefsack "model is usually so confused after a /compact", work log file). Blogs: https://www.nathanonn.com/claude-code-never-auto-compact/ (2026-05-01: rule "no parallel sub-agents" lost at auto-compact, ten agents ran, 5 h budget gone in 4 min); https://tim-schipper.nl/en/blog/claude-code-context-management (2026-07-31); https://okhlopkov.com/claude-code-compaction-explained/ (2026-03-31); https://dev.to/zly/claude-code-high-token-usage-subagents-cache-context-2abg.
 - OpenCode (anomalyco/opencode): #16285 (2026-03-06) and #21208 (2026-04-06): prune thresholds PRUNE_PROTECT 40_000 / PRUNE_MINIMUM 20_000 too aggressive on 1M models; #59321 (2026-10-26): "[Old tool result content cleared]" made the agent edit files from stale partly-read content (data loss) = a report AGAINST clearing; #14825 (2026-02-23) prune before summary; #20246 (2026-03-31) overflow compaction incomplete in tool-heavy sessions.
 - Codex (openai/codex): compact.rs COMPACT_USER_MESSAGE_MAX_TOKENS 20_000 (https://github.com/openai/codex/blob/2230d644/codex-rs/core/src/compact.rs), local compaction appends a checkpoint prompt as one more user message to a COPY OF THE HISTORY (= a fork-like same-prefix request; read prompts/templates/compact/prompt.md) and rebuilds history from the note + recent user messages; remote path returns an opaque blob; issue #70964 (2026-12-26) asks to make the 20k budget configurable. Explainers: https://codex.curionode.com/context-window/local-compaction/ , https://codex.danielvaughan.com/2026/03/31/codex-cli-context-compaction-architecture/ (secondary).
 - Gemini CLI (google-gemini/gemini-cli): chatCompressionService.ts: COMPRESSION_PRESERVE_THRESHOLD 0.3 (keep last 30% by chars), function-response budget 50_000, <state_snapshot>; issue #10858 (2025-10-09, split points so restrictive that a majority is not preserved); #22877 (2026-03-18) union-find async compaction proposal. READ the file for a second "verification/probe" pass (I saw a mention, not verified).
 - Amp: https://ampcode.com/news/handoff ("Handoff (No More Compaction)", a new thread with generated prompt the user can edit), later https://ampcode.com/news/neo ("Amp, Rebuilt": returned to compaction; READ WHY: a key disagreement), https://ampcode.com/news/stick-a-fork-in-it (fork), https://www.nicolaygerold.com/posts/how-i-built-handoff-in-amp.
 - Measured: Factory https://factory.com/news/evaluating-compression (2025-12-16, vendor; probes recall/artifact/continuation/decision, anchored iterative summarization vs OpenAI vs Anthropic; read the table) and https://factory.com/articles/coding-agent-context-compaction (2026-09-24); JetBrains "The Complexity Trap" https://arxiv.org/abs/2508.21433 (2025-08-29; observation masking as good as LLM summary, a hybrid cuts cost 60%; read numbers incl. the trajectory-elongation finding); arXiv 2610.20116 Woolford "Transparent Context Compaction..." (2026-10-14; read abstract and results); Anthropic context editing/memory tool (vendor claims, find the post); OSF rfuyq; Manus context-engineering post; Cursor dynamic context discovery; Cline/Roo condense; Hermes (0kk336 note); OpenClaw memory flush before compaction; Letta/MemGPT; Context Folding/AgentFold papers.
STILL TO DO: (1) fetch and read the E sources above for exact numbers and quotes; gather at least 15 personal reports (have ~10 already listed) with date, link, and group them by what they say (lost instructions, lost the last prompt, /clear preferred, clearing caused stale edits, auto-compact at the worst moment, loops after compaction, cost); (2) verify Amp's reversal; (3) compute the fork-vs-fresh table per real row (D) and state the conditions; (4) write docs/research/compaction.md: half page verdict (what works / disappoints / unknown), one table (7 strategies x how it works, when, whole, who writes, cost, people say, measured, fit), a section per strategy, where sources disagree (Amp left handoff vs Jørgen's own interest in handoff; JetBrains masking-as-good vs OpenCode #59321; Factory vs vendors), then 2-3 mixes for a foreman and for an engineer with what must be true, what speaks against each, and how the 13 logged sessions (jfhtt5's 13 logged compactions, ~/.pig/agent/hug/compactions.jsonl; zf0eq4 forks in ~/.jcode/scratch/panda/forks and truth/*.json, frozen sha256 in zf0eq4 note) could test it; (5) check 1-4 with file:line evidence; check 5 is Jørgen's; msg crab once with the verdict and where the file is.
check 1: docs/research/compaction.md at 67765d665 on branch 2rdpgx: sections 1-7 (## 1 ... ## 7), each claim with URL or path:line; table after the half page
check 2: 16 reports with date, link and thread comment count, grouped in 5 groups: section 'Reports of people's own experience (16)' at 67765d665
check 3: section 2: priced per real row from 48 compactions >=250k (script ~/.jcode/scratch/heron-2rdpgx/fork_vs_fresh.py): sonnet median fresh $0.323 vs warm fork $0.085 vs cold $0.596; all 48 sum $45.33 paid vs $13.55 warm; 45 of 49 within 300 s of last assistant message (gaps.py)
check 4: section 'Mixes worth trying': F1-F3 foreman, E1-E3 engineer, each with must-be-true, against, test on the 14 logged cuts
heron: DELIVERED docs/research/compaction.md at 67765d665, branch 2rdpgx pushed to origin (nothing else touched; a doc, no changelog fragment written: crab, say if you want one). Checks 1-4 ticked with evidence; check 5 is Jørgen's. Folded in badger's measurements on the 14 logged cuts (messages mveh5q, yb0s8n; I read the numbers in the jfhtt5 note, did not rerun measure.py). Not checked (listed at the end of the doc): Claude Code internals, Cline/Roo/Letta/Hermes, OSF rfuyq, Factory 2026-09-24, Amp fork post, whether a pig extension can make a same-prefix call, the 1 h cache price; claude-code #9796/#6354 read only to first paragraph. Correction to my handover: the logged cuts are 14, not 13.
heron: added crab's sentence to section 2 (same-prefix call via pig --session COPY, ask-author.py:56-57; read the command, not the run) at 19f58d3b5, pushed to 2rdpgx. Doc change only; crab lands 67765d665..19f58d3b5.
check 5: Jørgen in chat, 2 January 2027: 'Yes, I like let's try this mix first.'
hug land (crab): step: replayed 19f58d3b54e951d07bec59e018324aa616819970 as 52521406305b9c3ff892c1e00a89c5e8eba6523a onto origin/main ca045eeec81ed3077c6f4c889f820ece10f4a4ad
hug land (crab): step: pushed 52521406305b9c3ff892c1e00a89c5e8eba6523a to ci/2rdpgx-land
hug land (crab): step: CI run 53300991877 on 52521406305b9c3ff892c1e00a89c5e8eba6523a
hug land (crab): step: local green 52521406305b9c3ff892c1e00a89c5e8eba6523a extras
hug land (crab): step: cancelled CI run 53300991877 on 52521406305b9c3ff892c1e00a89c5e8eba6523a (a local check red)
hug land (crab): not landed: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: FAIL	github.com/veridit/hug/huginn/internal/cli	416.634s; CI run 53300991877 cancelled; main unchanged
fix: fix the failure on the branch of 2rdpgx, push it, then hug land 2rdpgx   (the macOS log: /Users/jhf/Library/Caches/hug/6b126eabb904a6c9/hug-land/macos-52521406305b.log)
crab: the first land was refused by hug's guard of the person's configs, not by this page: Jørgen opened Claude and ChatGPT during the run (log and times on the bug 'A test run goes red when Claude or ChatGPT is opened'). Landing again after evkbvm.
hug land (crab): step: replayed 19f58d3b54e951d07bec59e018324aa616819970 as 0a63e79df63adcec3cd85b3e939b3abf82394b1c onto origin/main ca045eeec81ed3077c6f4c889f820ece10f4a4ad
hug land (crab): step: pushed 0a63e79df63adcec3cd85b3e939b3abf82394b1c to ci/2rdpgx-land
hug land (crab): step: CI run 53304137261 on 0a63e79df63adcec3cd85b3e939b3abf82394b1c
hug land (crab): step: local green 0a63e79df63adcec3cd85b3e939b3abf82394b1c extras
hug land (crab): step: local green 0a63e79df63adcec3cd85b3e939b3abf82394b1c macos1
hug land (crab): step: local green 0a63e79df63adcec3cd85b3e939b3abf82394b1c macos2
hug land (crab): on main 0a63e79df63adcec3cd85b3e939b3abf82394b1c (CI RUN 53304137261, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 25 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed 67765d6 on main 2027-01-02: Survey of ways to compact a long session (2rdpgx)
landed 19f58d3 on main 2027-01-02: compaction survey: a same-prefix pig call is possible (2rdpgx)
landed 0a63e79 on main 2027-01-02: Land 2rdpgx on main (2rdpgx)
Reflection (unanswered, 2027-01-02, crab)
## History
- 2027-01-02T12:48Z todo -> doing/active (take)
- 2027-01-02T12:51Z handover by heron
- 2027-01-02T12:56Z doing/active -> doing/review (review: heron ticked the last own check)
- 2027-01-02T12:56Z review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:57Z answered review, by crab, for heron (doing/review -> doing/active):
  > review by crab
  APPROVE 67765d665c2196c2628730d6e8d8fb8dc7e5ec79. Just what was asked: sources read, prices from our own rows, disagreements and gaps said. Lands with the next land; no changelog line for a research page. Your open point, whether a same-prefix call can be made: yes, seen in use. 0kk336's ask-author.py runs 'pig --mode json -ne -ns -nc -nt --session COPY -p QUESTION' on a copy of the session and read 122,986-282,478 tokens from the cache at 1.8 to 3.4 cents. Add that one sentence to section 2 if you still have the page open. You are free after this: thank you.
- 2027-01-02T12:57Z answer 1 delivered to heron (01a2d674-9d6a-73bd-991c-6f283ca2c50e): hug's PiG extension, pid 92944
- 2027-01-02T12:57Z heron read the answer: hug task note 2rdpgx "heron: added crab's sentence to section 2 (same-prefix call via pig --session COPY, ask-author.py:56-57; read the comma…"
- 2027-01-02T12:57Z outcome 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 46188
- 2027-01-02T12:57Z doing/landing -> doing/review (review)
- 2027-01-02T12:57Z answered review, by crab, for heron (doing/review -> doing/active):
  > review by crab
  APPROVE 19f58d3b54e951d07bec59e018324aa616819970. Only the sentence I asked for, and its limit said.
- 2027-01-02T12:57Z answer 2 delivered to heron (01a2d674-9d6a-73bd-991c-6f283ca2c50e): hug's PiG extension, pid 92944
- 2027-01-02T12:57Z doing/landing -> doing/asked (ask)
- 2027-01-02T13:01Z withdrew question 1 of jhf (doing/asked -> doing/landing)
- 2027-01-02T14:02Z doing/active -> done (done); was doing_since: 2027-01-02T12:48Z
