# Ways to compact a long session, and how people fare with them

Task 2rdpgx, by heron, 2027-01-02. Research only; no hug code changed. Feeds jfhtt5, which builds nothing
before Jørgen has chosen.

How to read it. **Source says** = read in code or written docs, with a path at a commit or a URL.
**We infer** = my reading. **Vendor** = a company's claim about its own product. **Not read** = I saw it
only in a search summary or did not open it. Commits read: jcode `28ac5e603`, codex `2230d644`, hug
`83b6da01e`; gemini-cli `main` as fetched on 2 Jan 2027 (SHA not recorded). Our own numbers come from
`~/.pig/agent/sessions` (scripts in `~/.jcode/scratch/heron-2rdpgx/`, not committed).

## The half page

**What works.**
- *A same-prefix request is cheap.* A summary written by a fork of the running session reads the
  provider's cache: on our 48 real compactions of 250k+ tokens it would have cost **$13.55 against the
  $45.33 paid** (warm cache, counterfactual, section 2). 45 of 49 compactions happened within 5 minutes
  of the last assistant message, so the cache was warm.
- *Keep what the person said, word for word.* The one 2026 paper that tested it: keeping user and
  assistant prose verbatim gave recall of planted facts 94-100% after three rounds, 11-30 points above
  pig's summary, and 7-16 points fewer confident errors on commitments (arXiv 2610.20116, author built it).
- *Clearing old tool output beat a summary on our data*: 36.6% of the conversation-only items kept
  against 25.6% (zf0eq4, n=6 sessions, one judge); JetBrains found masking as good as a summary at half
  the cost of no management (arXiv 2508.21433, SWE-bench only).

**What disappoints.** Every harness that summarizes has reports of lost standing rules (7 of the 16
reports below), a lost last prompt, or a model "so confused after a /compact" that people `/clear`
instead. Clearing has its own failure: OpenCode agents editing a file from a read they could no longer
see (#59321). Artifact tracking (which files were touched) is the weakest dimension: 2.19-2.45 out of 5 for all
three methods in Factory's own test.

**What is unknown.** Nobody measured an *aimed* fork (his idea) as a compaction: Codex sends the whole
history plus one generic "checkpoint" question, Anthropic's API lets you replace the prompt with your own
`instructions`, but I found no report of aimed questions. Nobody measured one foreman-style session
(many short owner messages, few tool calls): every test is a coding agent on tool output. Our clearing
code (q5t0yh) **never ran**: 13 of 13 real compactions fell back to pig's summary.

## The table

| # | Strategy | Fires | Whole | Writer | Cost and wait | People say | Measured | Fit for hug |
|---|---|---|---|---|---|---|---|---|
| 1 | Summary of all, last N whole | 80% (jcode), 90% (Amp), ~367k (Claude Code), size reserve (pig) | last 10 messages (jcode), 20k tokens (pig), 30% (Gemini) | a fresh request with its own prompt | ours: median $0.32 sonnet, 2 min | lost rules, lost last prompt, "confused" | Factory 3.44-3.70 of 5; Woolford; zf0eq4 25.6% | what runs now |
| 2 | Aimed fork of the session | at a chosen point | the fork's answers + the tail | the same model, same prefix | $0.085 warm, $0.60 cold (sonnet, median) | nothing found | 0kk336 (review, not compaction) | best price if warm |
| 3 | Clear old tool output | after each turn (OpenCode), 256 KB (Gemini) | tool calls kept, results cut | a rule, no model | free | stale edits (#59321); too eager on 1M (#16285, #21208) | zf0eq4; JetBrains; vendor 84% | never ran here |
| 4 | By subject / by piece of work | topic shift (jcode cosine < 0.45) | the current thread | embeddings / the board | jcode: local | nothing found | jcode only, unmeasured | jfhtt5 A-F |
| 5 | Handover to a fresh session | by person, at a boundary | state outside the session | the agent, edited by a person | one call | Amp left it; people write HANDOFF.md | none | hug has it for engineers |
| 6 | Levels, sub-agents, search later | with 1 or 5 | old transcript as a file | any | small | Cursor gives a pointer to the history file | vendor only | cheap add-on |
| 7 | When | size, share, boundary, agent, person, background | | | | "worst version of your session" (tim-schipper) | panda replay: threshold matters once | 256k (atbme8) |

## 1. A model summary of all, the last N whole

**Source says (jcode, `28ac5e603`).** `crates/jcode-compaction-core/src/lib.rs`: threshold 0.80 (:9),
critical 0.95 (:13), `RECENT_TURNS_TO_KEEP` 10 (:19), applied to messages, not turns
(`jcode-base/src/compaction.rs:659,895,922,1152`). Prompt `SUMMARY_PROMPT` (:85): sections Context / What we did
/ Current state / User preferences, and "You can search the full conversation later". Emergency path: tool
results cut to 4000 characters (:25), images to 1024 (:31). Three modes (`compaction.rs:3-15`): Reactive
(default, 80% or 400k tokens), Proactive (growth estimate, floor 40% or 150k), Semantic (section 4). The
summary is written in a spawned task while the user goes on (:953) and a stale result is dropped (:1232).
The request is a new one over a serialized conversation (`build_compaction_conversation_text` :162,
"## Previous Summary" + "## New Conversation"): a fresh summarizer.

**Source says (pig, `~/.pig/docs/.../compaction.md`).** Keeps the last 20,000 tokens (`keepRecentTokens`),
reserve 16,384 (:30-31). Sections Goal / Constraints & Preferences / Progress / Key Decisions / Next
Steps / Critical Context (:72-80). Later rounds update the earlier summary (`<previous-summary>` :88). File
lists are appended. An extension hook `session_before_compact` exists (:105+).

**Source says (Codex, `codex-rs/core/src/compact.rs` at `2230d644`).** Local compaction clones the session
history, appends one user message (the prompt below) and sends it with the session's own base
instructions (`sess.get_base_instructions()`). Afterwards it rebuilds history as recent user messages, up
to `COMPACT_USER_MESSAGE_MAX_TOKENS = 20_000`, plus the summary. The prompt
(`codex-rs/prompts/templates/compact/prompt.md`): "You are performing a CONTEXT CHECKPOINT COMPACTION. Create a
handoff summary for another LLM ... Include: Current progress and key decisions made / Important context,
constraints, or user preferences / What remains to be done / Any critical data, examples, or references."
The summary is prefixed with "Another language model started to solve this problem ...". Issue #70964
(2026-12-26, open, 0 comments) asks for the 20k to be configurable: a pasted API contract does not fit.

**Source says (Gemini CLI, `packages/core/src/context/chatCompressionService.ts`).** Default threshold
0.5 of the window; a first pass writes a `<state_snapshot>`; a second "Probe" pass (the code's own words)
asks: "Critically evaluate the <state_snapshot> you just generated. Did you omit any specific technical
details, file paths, tool results, or user constraints ...? If anything is missing ... generate a FINAL,
improved <state_snapshot>." Both passes send the history with the compression prompt as system
instruction, so no shared prefix. Older retrieval tool output is collapsed to 2 KB (`COLLAPSED_FUNCTION_RESPONSE_MAX_BYTES`),
last 3 turns protected, once history passes 256 KB.

**Source says (Anthropic API docs, vendor).** On-demand compaction "uses the request's model, system
prompt, tools, and thinking settings" and reads the tool definitions but never runs a tool; a non-blank
`instructions` string (up to 16,384 characters) "replaces that prompt entirely"; recent turns can stay
word for word; it can run in the background.
<https://platform.claude.com/docs/en/build-with-claude/compaction-on-demand>. I found no sentence on
how the call is billed against the cache.

**Source says (Amp, vendor).** First removed compaction for handoff, calling it "lossy" and saying it
"encourages long, meandering threads, in which you just compact once you run out of context window,
stacking summary on top of summary" (<https://ampcode.com/news/handoff>). Later, in the rebuilt CLI:
"Today's leading frontier models are great at handling compaction ... Compaction now runs automatically
when the context window is 90% full" (<https://ampcode.com/news/neo>). No measurement in either post; the
date is not on the page as I read it.

**Measured.** Factory (vendor, 2025-12-16, hundreds of compression points over 36,611 messages of real
sessions, GPT-5.2 as judge, four probe types): overall Factory 3.70, Anthropic 3.44, OpenAI 3.35 of 5;
accuracy 4.04 / 3.74 / 3.43; artifact trail 2.45 / 2.33 / 2.19. Their reading: structure forces
preservation (sections, and merging the newly cut span into a kept summary). <https://factory.com/news/evaluating-compression>.
JetBrains: summaries made runs 13-15% longer ("trajectory elongation": "summaries act as a reinforcing signal,
encouraging the agent to keep going"); masking matched or beat the summary on cost in 4 of 5 configurations
(<https://arxiv.org/abs/2508.21433>). Ours: zf0eq4 pig summary 21 of 82 conversation-only items (25.6%), 2 wrong.

## 2. His idea: the aimed fork

**Is it done anywhere?** Half of it. Codex (above) and Anthropic's API both send the *same session* plus
one more instruction, which is a fork; both ask a generic question. Anthropic lets you write the
question. Gemini asks twice but on a fresh prefix. I found no report of the aimed set (what was
important, what did you learn, what was promised, what failed). Our own trial: 0kk336, the aimed fork as
a review question at hand-in: 5 of 12 points helped, 7 known, none wrong, against a cheap fresh model's 29
points (7 helped, 15 wrong); 7 of 10 hand-ins fixed something; twice the worst fault was missed; 2.5
cents a time.

**Price, from real rows.** Script `fork_vs_fresh.py`. Fresh = the real cost of pig's summarizer on the
48 compactions with `tokensBefore` of 250k or more (`~/.pig/agent/sessions`; `cacheRead` is 0 in 55 of
55 entries: pig's summarizer has its own system prompt and reads its input at full price). The model
is recovered from the price ratio (1x sonnet-5-5, 2x opus-5-5, 4x fable-5-2; prices per million from
atbme8: sonnet input 2, cache read 0.1, cache write 2.5, output 10; opus 4/0.2/5/20; fable 8/0.2/10/40).
Counterfactual fork = the whole context `tokensBefore` at cache-read price, 1,000 tokens for the
question at cache-write price, and the same output as the real summary. Cold = the whole context at
plain input price.

| model (rows) | median context | fresh (paid) | warm fork | cold fork | warm / fresh |
|---|---|---|---|---|---|
| sonnet-5-5 (22) | 266k | $0.323 | $0.085 | $0.596 | 0.27 |
| opus-5-5 (14) | 269k | $0.777 | $0.285 | $1.351 | 0.39 |
| fable-5-2 (12) | 279k | $1.583 | $0.615 | $2.837 | 0.37 |
| all 48, sum | | $45.33 | $13.55 | $83.18 | |

Example sonnet rows (hug): 2026-12-24T22:33, 257,916 before, 120,519 in + 5,667 out: fresh $0.298, warm
$0.085, cold $0.575; 2027-01-02T11:08, 258,215 before: fresh $0.352, warm $0.082, cold $0.573. One sonnet
row (262,248 before, only 10,413 in) cost $0.062 fresh: warm is dearer there ($0.070); it looks like a
summary of a small new span and I did not investigate it.

**What must be true.**
- *Same prefix.* The fork needs the session's own system prompt, tools and model, or there is no cache hit.
  pig's summarizer does not (cache read 0 of 55). A same-prefix call from pig is possible: 0kk336's `ask-author.py:56-57` runs
  `pig --mode json -ne -ns -nc -nt --session COPY -p QUESTION` on a copy of the session and read 122,986-282,478
  tokens from the cache at 1.8-3.4 cents (crab's review; I read the command at those lines, not the run).
  Whether a pig extension on `session_before_compact` can do the same I did not check.
- *Warm cache.* Anthropic's default cache life is 5 minutes (the usage records also carry a 1-hour write
  field; not priced here). Of 49 compactions of 250k+, 45 came within 300 s of the last assistant message,
  48 within an hour, one after 155,369 s (about 43 hours). A foreman waiting on a long task is the cold case:
  then a fork costs 1.7-2.3 times the fresh summary, because the fresh one reads only about half of the
  context (median input / `tokensBefore` 0.48).
- *Output.* I took the real summary's output (median 5.6k tokens sonnet). A fork that answers four aimed
  questions and then also writes the summary costs more output; one that only answers is smaller.
- The fork answers from the agent that did the work. In 0kk336 it was never wrong but mostly knew what
  it already knew (7 of 12). **We infer** it helps with promises and failed attempts (what the agent
  remembers but has not written down) and not with what it was blind to.

**Against a fresh summarizer.** Fresh: independent eyes (Factory: "an implementer is a worse judge of its
own work than a fresh reviewer", harness-supervision.md), no cache condition, half the input. Fork: a third
to a quarter of the price when warm, the whole context including thinking, a prompt we can aim.

## 3. Clearing old tool output

**Source says (OpenCode).** `PRUNE_PROTECT = 40_000`, `PRUNE_MINIMUM = 20_000` tokens, after each turn,
results replaced by `[Old tool result content cleared]` (#16285). **Source says (Gemini)** the 2 KB
collapse above. **Vendor (Anthropic)**: context editing clears old tool results by rule; "combining the
memory tool with context editing improved performance by 39% over baseline, context editing alone 29%"
and in a 100-turn web search "reducing token consumption by 84%"
(<https://claude.com/resources/articles/context-management>, 2025-09-29); a 2026 reading says the 84% is
against runs that would otherwise have failed by exhausting the window
(<https://dreaming.press/posts/anthropic-context-editing-84-percent-39-percent-numbers-examined.html>, not
checked further). Their docs now call server-side compaction "the primary strategy".
**Measured.** zf0eq4: 30 of 82 items kept (36.6%) against 25.6%; wrong 2 and 2; better in 6 of 6
sessions; cuts at 150k+, one compaction per session, judge DeepSeek Flash, probe asked only for
constraints. JetBrains (above). **Ours in life:** none. q5t0yh fell back 13 of 13 ("over the limit":
old tool-call arguments of 29-60k tokens, kept tail 31-47k, real cuts at 257-374k not 150k).
**Against.** #59321 (2026-10-26): a read capped at 50 KB, later cleared, and the agent edited from what
it no longer saw. **We infer** a cleared read needs a rule "re-read before you edit" or the read-files list
that pig already appends.

## 4. By subject, by piece of work

**Source says (jcode, semantic mode).** `compaction.rs:356-357`: a topic shift when the cosine of the mean
embeddings of the older and the newer half of the last 10 snippets falls below 0.45; `semantic_cutoff`
(:656) moves the cut back to keep messages with relevance of 0.65 or more to the goal; without embeddings it
falls back to proactive. Anti-signals (:501-548): already compacting, below the floor, too few snapshots,
growth stalled, cooldown. Not measured anywhere I found. **Ours:** jfhtt5 directions A-F (threads by
task, a closed thread folds to a line and a pointer to the board, Jørgen's words and promises always
whole, compact at a boundary, pig's summary for the rest). **We infer** the board already gives the
boundary (a task checked or done) that jcode guesses with embeddings.

**Measured on our 14 logged cuts (badger, note on jfhtt5, `~/.jcode/scratch/badger-compact/measure.py`,
`out.txt`; I checked that the note holds these numbers, I did not rerun the script).** 12 hug cuts, 2 lynx /
seid-lang.
- *What fills a cut* (12 hug cuts, folded part 3,202k tokens; kept tail 37-47k each): tool results 63%,
  tool-call arguments 19%, thinking 8%, prior summary 3%, agent text 2%, user text 3%. The words of the
  people are a small part; the mass is tool output, which is where clearing (section 3) acts.
- *Placing turns by task id, no model:* 99% of turns carry an id, but one task id places only 62% of the
  tokens; 35% sit in turns that name several ids (lists, reviews, lands); 3% inherited; 0.5% none.
- *Threads per cut:* 4-32, median about 13. A member's largest thread is 26-75% of the cut (usually the live
  task); the foreman's cuts hold 27-32 threads with the largest 16-32%. **We infer** folding closed threads
  pays for the foreman and little for a member on its live task.
- *Named again after the cut:* of 5,743 items (SHA, path, run id, task id) that the fold removed entirely,
  148 (2.6%) were named again before the next compaction; last seen in a tool result 62%, agent text 30%,
  a person 6%; age median 65k tokens, p90 165k, max 283k. Identical commands re-issued: 4 in 3,035
  calls, none across a cut. This is an upper bound on need: a result that was needed but not named is
  invisible to it. Not measured: whether an id in a turn means the turn is about that task; blind quality.

## 5. Handover to a fresh session

**Source says (Amp, vendor)** handoff: the user names the goal of the next thread, the agent writes a
prompt and a file list, the user edits it before sending (<https://ampcode.com/news/handoff>); Amp then
went back to compaction (above). **People:** `/clear` and a file. "I set up my directives to maintain a work
log ... When context is getting full, I do a /clear" (HN 2025-09-04, below); a `HANDOFF.md` that Claude
"can read and correct" (okhlopkov). **Ours:** hug's own handover note (this task's first line is one).
**Measured:** nothing found. **Disagreement:** Amp went both ways; the owner's instinct (what you
kept in mind last is good) is a case for the tail, not against handover.

## 6. Levels, sub-agents, search later

Cursor (vendor, 2026-01-06): after a summary "the agent gets a reference to the full chat history file"
so it can search for a detail the summary dropped; MCP tool output as files cut tokens 46.9% (their number)
(<https://cursor.com/blog/dynamic-context-discovery>). jcode's prompt says the same ("You can search the full
conversation later"). Manus (vendor, 2025-07-18): compress only what can be restored, keep the URL or file path
(<https://manus.im/en/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus>, not read in full).
Transparent-compact (arXiv 2610.20116) flags where text was stripped and gives a tool to recover it: 94-100%
recall over three rounds, 11-30 points over pig's default; the author built it and the probes removed
file and shell tools. **Measured for sub-agents:** nothing here. **We infer** the cheap piece is the pointer.

## 7. When

- *Size.* Claude Code on a 1M window: all 37 automatic compactions in okhlopkov's logs started between
  366,000 and 384,000 tokens (2026-03-31). Amp 90%, Gemini 0.5, jcode 0.8. hug: 256k (atbme8, Jørgen
  10 Dec).
- *Late is worst.* tim-schipper (2026-07-31): auto-compact fires "when you have almost nothing left, which means
  the summary gets written by the worst version of your session"; compact in the middle of a task.
- *Once is enough.* atbme8 replay (panda): the threshold matters once: 256k takes $77 of the $80 of
  savings against never compacting; 150k against 256k differs 0.5%; 100k is worse for fork sessions.
- *By the agent.* arXiv 2611.34147 (2026-11-25): with a context API the model decides when and what to
  compact: GPT 6.1 21% to 56% at a 32K budget, Kimi up to 41% fewer input tokens; models differ widely in how
  often they use it. Budgets 8K-512K, document research and ML tasks, not coding sessions.
- *Background.* jcode (:953) and Anthropic (background mode) write the summary while work goes on.
- *Boundary.* pig: `/compact` "useful when you finish one task and start another" (:54-56).

## Reports of people's own experience (16)

From issue trackers and blogs, so they over-represent failure; nobody counts the sessions that went well.
Comment counts are the thread's, not separate people. Dates are the issue's `created`.

**Standing rules lost after compaction (7).**
1. claude-code #4017, 2025-07-20, closed not planned, 18 comments: after `/compact` or auto-compress Claude "stops respecting" CLAUDE.md.
2. #6354, 2025-08-22, open, 24 comments: "forgets everything in CLAUDE.md".
3. #9796, 2025-10-17, closed not planned, 30 comments: compaction "erases" `.claude/project-context.md` instructions.
4. #10232, 2025-10-24, closed, 4 comments: auto-compact loses workarounds for a helper script and shell usage.
5. nathanonn.com, 2026-05-01 (date from a search result): rule "no parallel sub-agents" vanished at auto-compact, ten agents ran, the five-hour budget went in about four minutes. <https://www.nathanonn.com/claude-code-never-auto-compact/>
6. okhlopkov.com, 2026-03-31: an always-on agent forgot a critical rule after 200 minutes; in a test of nine compacted sessions Claude still knew 12 of 12 chat facts and 0 of 4 details from a file it had read and never mentioned. <https://okhlopkov.com/claude-code-compaction-explained/>
7. Gemini CLI #10858, 2025-10-09, closed not planned, 2 comments: after a long loop "a majority of the context is lost", 70% to 1%; the 30% preserve threshold is not honoured because of the split-point rule.

**The last prompt lost (2).**
8. claude-code #23776, 2026-02-06, closed the same day, 3 comments: the summary kept technical content and lost the instruction "revise the plan and present it for review"; the agent implemented. "Occurred multiple times over several days."
9. Codex #70964, 2026-12-26, open, 0 comments: the 20,000-token budget for recent user text drops a pasted API contract.

**Prefer a new session (2).**
10. HN item 45124327 (2025-09-04), two commenters: "I never use /compact but clear instead"; "The model is usually so confused after a /compact I also prefer a /clear", with a work-log file. <https://news.ycombinator.com/item?id=45124327>
11. tim-schipper.nl, 2026-07-31: compact in the middle of a task, not at the end. <https://tim-schipper.nl/en/blog/claude-code-context-management>

**Clearing old tool output (3).**
12. OpenCode #59321, 2026-10-26, closed not planned, 7 comments: after compaction the agent edited files from a read it could no longer see.
13. #16285, 2026-03-06, closed, 2 comments: prune at 40k protected tokens "too aggressive" on a 1M window.
14. #21208, 2026-04-06, closed not planned, 4 comments: same, "40K is only 4%".

**Summary incomplete or the summarizer overflows (2).**
15. OpenCode #20246, 2026-03-31, closed not planned, 4 comments: in a tool-heavy session the summary "only covers the beginning of the conversation".
16. #14825, 2026-02-23, closed not planned, 2 comments: the summarizer call itself can overflow; prune first.

All URLs are `https://github.com/anthropics/claude-code/issues/N`, `.../anomalyco/opencode/issues/N`,
`.../openai/codex/issues/70964`, `.../google-gemini/gemini-cli/issues/10858`.

## Where sources disagree

- **Masking or summary.** JetBrains: masking matches a summary at half the cost (SWE-bench Verified, one
  issue per run). Factory: structure beats both vendors' plain summaries. OpenCode #59321: clearing caused
  data loss. These tests differ in task (one bug against hours of work) and in what they ask (solve rate against
  recall probes); none ran a long mixed session.
- **Handoff or compaction.** Amp took out compaction for handoff, then put compaction back, each time with a
  reason and no measurement. The reasons differ: focused threads against "models are great at it now".
- **Vendor numbers.** Anthropic's 84% and 39%, Cursor's 46.9%, Factory's 3.70 are all the seller's own tests.
  The 84% is against runs that fail without it.
- **Threshold.** 50% (Gemini), 80% (jcode), 90% (Amp), ~37% of 1M (Claude Code, 367k), 256k (hug). The
  only replay that priced it is ours (atbme8): once is enough.

## Mixes worth trying

### For a foreman's session (owner's words, promises, few big tool outputs)

**F1. Words whole, aimed fork for the rest.** At a boundary (a task done, or 256k), keep every owner message
whole (Codex keeps user text up to 20k; transparent-compact keeps prose), ask the warm fork the four aimed
questions plus "what did I promise Jørgen", write the result as one block with a pointer to the board and
the transcript file. *Must be true:* the fork call can use the session's own prefix; the owner messages
fit in a budget (count them on the logs); the cache is warm at the boundary. *Against:* a waiting foreman
is cold, a fork costs 2x a fresh summary then; the fork is blind to what the agent never noticed
(0kk336: 7 of 12 were already known). *Test:* replay the 14 logged cuts (the jfhtt5 set;
`~/.pig/agent/hug/compactions.jsonl`, not opened here) with the zf0eq4 probes and frozen truth, add a
promise probe, blind judge, compare with pig's summary; price each against the table above.

**F2. Handover at a boundary, the board as the state.** When a piece of work closes the foreman writes a
handover note (hug's own) and the next session starts from the board and that note; no summary at all.
*Must be true:* the foreman (or hug) ends sessions at boundaries instead of at 256k; the board holds what
mattered. *Against:* Amp left this; a person forgets to do it; tasks and messages do not hold rulings said
in chat. *Test:* on each of the 14 logged cuts ask "was a task checked or done in the last 20 messages?"; where
yes, the boundary was available.

**F3. Baseline plus a pointer.** Pig's summary, the last 20k tokens whole, and a line "the full transcript is
at PATH, search it before you say you do not know" (Cursor; jcode already says it). Cheapest; changes
nothing else. *Against:* relies on the agent asking; the #23776 failure (last prompt lost) is not touched.
*Test:* count in the 14 cuts how often the next turn after a compaction asks something a grep of the
old transcript would have answered.

### For an engineer's session (tool output dominates, hug's handover exists)

**E1. Clear old results, keep the calls, pig's summary for the conversation.** The q5t0yh design (zf0eq4's
36.6% against 25.6%), after the fix so it runs: cap old tool-call arguments first (29-60k tokens each time
it fell back). *Must be true:* "re-read before you edit" holds after clearing (#59321). *Against:* it has
never run in life; the probe asked only for constraints. *Test:* rerun zf0eq4's frozen truths with the
cut at 257-374k, not 150k, two compactions per session.

**E2. Two passes like Gemini, aimed like his.** The fork (warm) answers the four questions; pig's summarizer
gets the old part and those answers as input. *Against:* adds about $0.02-0.04 on top of the $0.32;
the second writer is cold. *Test:* as F1.

**E3. Threshold only.** Leave the method, keep 256k, spend the effort on the handover (atbme8 says the
threshold matters once). Nothing to build.

## What I did not check

Claude Code's own compaction (closed source; no source read, only user reports); Cline, Roo, Hermes,
OpenClaw, Letta/MemGPT, the Context Folding and AgentFold papers, OSF rfuyq, Factory's 2026-09-24 article,
Amp's "stick a fork in it", the date of Amp's rebuilt CLI; the body text of claude-code #9796 and #6354
beyond their first paragraph and titles; whether a pig extension (not the CLI copy above) can make a same-prefix call; whether the
jfhtt5 14 logged cuts are among my 48 rows; the 1-hour cache price. Prices are the ones in
atbme8's note, not re-read from a provider.
