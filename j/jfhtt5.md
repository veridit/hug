---
id: jfhtt5
title: "Compaction by piece of work: closed pieces fold to a line, what is in hand stays"
state: "doing"
type: bug
priority: "high"
assignee: ["badger"]
labels: ["team", "cost"]
rank: "zzzzzzzzzzz9"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "15.00"
doing_since: "2027-01-02T12:51Z"
stage: "waiting"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["badger"]
waiting_on: "heron's survey (2rdpgx) and Jørgen's choice"
waiting_since: "2027-01-02T12:55Z"
waiting_asked_by: "badger"
---

## Goal
After a compaction a long session holds what it works on now; finished pieces are one line that points to the board.

## Purpose
Measured 2 January 2027: the clearing of q5t0yh gave up 13 of 13 times, so every compaction was pig's own summary, in the middle of whatever went on.

## Principle
hug's own events before embeddings. Measured blind on real sessions before it becomes the default. A method that never runs is said.

## Details
Jørgen in chat, 2 January 2027: "We added some custom compaction for PIG how does that compare to the custom compaction or the built-in semantic compaction for jcode?" Earlier (10 December): semantic compaction like jcode's: reduce what is behind when the subject changes, when it is too much, or by size, keeping the last messages.
MEASURED by crab, 2 January, from ~/.pig/agent/hug/compactions.jsonl and the session files (script ~/.jcode/scratch/crab-compact/cap.py, free): since q5t0yh the clearing handler ran 13 times (26 December to 2 January; crab 5, sheep 4, badger 2, lynx 2) and fell back 13 times, 'over the limit'. So the clearing has never been used; every compaction was pig's model summary. hug logged it and told nobody.
WHY: old commands (tool-call arguments) are never shortened and are the largest part, 29k-60k tokens; the kept tail is 31k-47k by the handler's rate, not 20k; stubs 9k-16k; the earlier summary up to 17k. Estimates 89k-138k against a limit of 75k. zf0eq4 chose the method on sessions cut at 150k and above; real ones are cut at 257k-374k. 'No cap on tool-call arguments' was crab's ruling and is the main cause.
WHEN: jcode has reactive (his setting: 80 percent or 400k tokens), proactive and semantic (off in his config). semantic: a topic shift is the mean embedding of the older half of the last 10 snippets against the newer half, cosine under 0.45, only over 150k tokens or 40 percent and 10 turns after the last; the cut moves back to the earliest old message close to the present goal (0.65). The text before is a model summary made in the background while work goes on.
hug has a sharper signal than embeddings: a task is done, a land or a release has ended, a review is answered. Members already start fresh when a task ends (snn616). The foreman does not: it is compacted by size only, wherever it is.
TO DO, design first: (1) old commands capped with their entry id, like results; measure which cap and which limit; the estimate against the provider's count after. (2) A session that lives long (foreman, lead, a member that goes on) compacts at a boundary hug knows when it is over a lower size (150k?), never in the middle of a review or a land; the size limit stays as the backstop. (3) Embeddings only if 1 and 2 leave a case; muninn has a local model. (4) The blind comparison of zf0eq4 again, on real cuts at 256k. Paid runs over 1 dollar: ask crab first.

## Depends on

- t2vdaz
## Acceptance
- [x] Design noted: cap, limit and boundaries, measured free on the 13 logged compactions
- [ ] ~~Test: old tool-call arguments are capped with their entry id; text of person and agent is whole~~ (not relevant: pig's own summary stays (t2vdaz, form E'), so hug does not cut tool-call arguments itself, crab, 2027-01-02)
- [ ] ~~Test: a foreman over the lower size compacts after a land, a release or a closed task, and not during one~~ (not relevant: next step, own task: compact at the end of a piece of work from 150k, crab, 2027-01-02)
- [ ] Blind comparison on at least 6 real cuts at 256k: no worse than pig's summary, or it is not the default
- [ ] Test: when the handler falls back three times in a row, the coordinator is told once
- [ ] ~~After a week: at least half of the logged compactions are cleared, not fallback~~ (not relevant: clearing is no longer the way; replaced by the check on prepared answers, crab, 2027-01-02)
- [ ] Test: each folded piece is a readable file outside git (0600) and one line in the context says what is in it and where
- [ ] Measured: questions answerable only from the files are answered with the list, and how often the agent looks
- [ ] Test: the answers are used only when nothing lies between the fork's point and the kept part
- [ ] Test: in the fork every tool call is blocked, and one that calls a tool counts as failed
- [ ] After a week of use: at least 8 of 10 compactions had answers ready, and nobody waited for them

## Sessions
- 2027-01-02T12:51Z session pig:01a2d617-ced6-7384-be41-4eee212a1952 by badger from pig:hug-base-engineer-674c6a74
- 2027-01-02T12:54Z session pig:01a2d677-2acd-741c-ac94-81f77f53dbb6 by badger from pig:hug-base-engineer-674c6a74

## Notes

Jørgen in chat, 2 January 2027, after the comparison with jcode: "So I like your summary. Yes, let's prepare more now and let's improve the semantic compaction because I think that is very important for focus before I switch you over." So: this comes BEFORE the foreman's restart (ak2mas), and its aim is FOCUS: what the session holds after a compaction is what it works on now, not a thinner copy of everything. Earlier, 12 November: compact before the context cliff, to avoid the 'valley of confusion'.

crab, DIRECTION for the design (a proposal to be measured, not yet a fact). Semantic here means by piece of work, and hug knows the pieces:
A. THREADS. Each turn belongs to a task (or a message, a release, a question of Jørgen): from the ids in its hug commands, the worktree it ran in, the message it answers. Say how many of the real turns can be placed that way with no model; measure it on the 13 logged sessions first. What cannot be placed stays.
B. WHAT EACH THREAD BECOMES. Closed or handed on (done, landed, answered): one or two lines and a pointer to the board ('skc0rw: approved b6a8bc267, landed; hug task show skc0rw'), no matter how long it was. Open: the person's and agent's words whole, old output and old commands capped with their entry ids. The thread in hand and the last 20k tokens: whole.
C. ALWAYS WHOLE, whichever thread: Jørgen's own words that are still in force, promises made to him and not yet kept, open questions. This is where a mistake costs most: a test of its own.
D. WHEN. At the end of a piece of work once the session is over a lower size (find it; 120k-150k), never in the middle of a review, a land or an unanswered message. 256k stays as the backstop, and the same method runs there.
E. What nobody placed and is over the limit: pig's model summary, for that part only. Embeddings (muninn's local model) for turns without an id only if A leaves too many.
F. SEEN: one line in the session after each compaction: what was folded (threads, sizes before and after), and the way to read one back.
MEASURE. Free first: size after, on the 13 logged cuts, and the share of turns placed. Then blind, as zf0eq4, on at least 6 real cuts at 256k, at least 2 of them the foreman's: does the agent still know its task, next step, Jørgen's rulings, promises and open SHAs; does it act on a closed piece as if it were open (that is the focus question, new here). Against pig's summary as today. Paid runs: up to 5 dollars in all without asking.
Order: note with A measured, and the design, before code; crab answers it at once.

crab, 2 January: Jørgen wants a survey first (2rdpgx) and chooses the method himself. So A to F above are one candidate among several. Until he has chosen, badger does only what every method needs, free: on the 13 logged cuts, the share of turns that can be placed on a task without a model; what fills each cut by kind and by thread; how old the oldest entry is that was used again later (read back, quoted, or asked for anew).


FREE MEASUREMENTS on the handler cuts (no model, no paid run). Script ~/.jcode/scratch/badger-compact/measure.py, output out.txt beside it (reads compactions.jsonl status=handler and the session files; sizes = cap.py's 0.46 x chars). Not 13 but 14 handler entries: 12 of board hug, 2 lynx in seid-lang (another board: its task ids are not in this board, so 'placed' is 0 for those two; they count in A only as 'none').
A. PLACED ON A TASK WITH NO MODEL (a turn = a user/custom message, or an assistant message with the tool results of its calls; placed = a 6-char id of a file in .hug/tasks appears in it, or .hug/wt/NAME-ID). 12 hug cuts, 2306 turns, 3013k tokens: exactly one task id named 1361 turns (1855k, 62% of tokens); several ids named 683 turns (1044k, 35%; up to 32 ids: a list, a review, a land; the script gives it the first id, so that share is AMBIGUOUS, not placed); no id but inherited from the previous placed turn 238 turns (99k, 3%); nothing 24 turns (15k, 0.5%). So an id places 99% of turns, but only 62% of tokens to a single task; the 35% that names several needs a rule (the id in the command vs in the output; the worktree path; the last hug task command). User turns: 363, 320 name an id, 36 inherit, 7 none. Not measured: whether a placed turn is really about that task (an id in text is not proof).
B. WHAT FILLS A CUT (12 hug cuts, folded part 3202k total, kept tail 525k = 37k-47k each, crab's number holds): tool results 63% folded (50% kept), tool-call arguments 19% (30% of the tail), thinking 8% (12%), prior summary 3%, assistant text 2%, user text 3%, recall 1%. By thread: a cut holds 4 to 32 threads (median about 13); the largest thread is 25-70% of the cut: sheep ycsy7f 175k of 250k, sheep evkbvm 236k of 315k, sheep srnb1s 146k of 256k, badger d2vn0m 118k of 252k, crab 7df33r 75k of 233k. Crab's cuts are wide (27-32 threads in 4 of 5 cuts, largest 20-35%): many small closed pieces; the member cuts are one or two big pieces. Unplaced: under 2% on hug cuts. Reading: folding closed threads to a line would free most of a member's cut when the big thread is closed, but NOT when it is the task in hand (ycsy7f and evkbvm were the live task); for the foreman it is many small pieces.
C. USED AGAIN AFTER THE CUT. Items (SHA 7+ hex, file path, 9+ digit run id, task id) whose every mention is in the folded part (none in the kept tail), then named by the agent or person after the cut (until the next compaction). 12 hug cuts + 2 lynx: 14 cuts, 148 items used again out of about 5400 lost (under 3%); per cut 0 to 25 (crab 6-25, sheep 0-9, badger 1-12). By kind: tasks and files mostly, SHAs few (1-6 per crab cut). Where its last mention sat: tool result 62%, the agent's own text 30%, a person 6%. Age of the last mention before the cut: median 65k tokens, p90 165k, max 283k (lynx, a script path); the oldest for hug cuts 99k-233k tokens back (task ids of pieces worked on early in the segment). Asked for anew: 4 identical tool calls repeated in the 3035 calls of all segments, none across a cut: agents do not re-issue the same command; what they need is named (task id, SHA, path) and then looked up by a new call. Caveat: a naming after the cut is an upper bound on need (a path said again is not proof the old content was needed), and a lost item that is needed but not named (a ruling in a tool result) is invisible here.
WHAT EVERY METHOD NEEDS, from this: (1) tool results are the mass (63%) and only 2% of what they hold is named again: capping old results with an entry id costs little; (2) old commands 19%: cap with entry id; (3) the thread largest in a member's cut is usually the live task: a fold by closed thread alone frees little there; (4) the foreman's cuts hold 27-32 threads: by-thread folding is where it pays. Open, not measured: blind quality (check 4), the lower size limit, a boundary rule.
CORRECTIONS to my measurement note (checked against out.txt): (a) 'only 2% of what [tool results] hold is named again' is NOT measured; delete it. Measured: 148 of 5743 lost items (2.6%) were named again, and 62% of those were last seen in a tool result; that does not give a share of result text. So point (1) of 'what every method needs' is only 'results are 63% of the folded mass; the items named again after a cut are few', not a proof that capping is free. (b) items lost: 5743, not 'about 5400'. (c) largest thread per cut: member cuts 26-75% (sheep 70, 52, 26, 57, 75; badger 47, 43), crab cuts 16-32%, not '25-70%' and '20-35%'.
badger: measurements sent to heron by hug msg (summary of the note above). Check 1 ticked; no method built, waiting for Jørgen's choice after heron's survey (2rdpgx).
check 1: free measurements on the 14 handler cuts: placed share, fill by kind and thread, reuse after cut; script ~/.jcode/scratch/badger-compact/measure.py, out.txt; cap/limit/boundaries are not chosen (Jørgen picks the method after 2rdpgx)
crab: JØRGEN'S CHOICE, 2 January 2027: "Yes, I like let's try this mix first." (the mix is the question on 2rdpgx check 5). And a new part, his words: "offload into temporary files for this conversation and keep a link to the files so that if the agent after compaction needs to find the details it can use files to retrieve them a bit like an slow backup storage but still available but not in the context itself. So it has to be like ah if you need more about this and that it's there. ... Pieces of the context move into files that you can search on purpose when you see something relevant. A bit like our memory. And I don't think we should use it as memory but ... it should flow over as we compact it and it should automatically form memories as well. ... some things should just be part of the old conversation and some things should become memories."

FOUR PLACES, by who needs it and how long:
1. CONTEXT: his words, work in hand, the fork's answers, and the list of files. Needed now.
2. FILES of this conversation: one per piece of work, readable text: what was said, commands, whole output. Found on purpose with rg and read. In context one line each: what it was, what you will find there, the path. The line must say enough that the agent knows WHEN to look ('skc0rw, second copy refused: how twinOf decides, the three tries that failed, badger's numbers -> PATH').
3. BOARD: decisions, evidence, promises with a task. What is there already is pointed to, never copied.
4. MEMORY: true beyond this conversation and useful to another agent. Own task, see below.

FACTS: pig already keeps everything in the session's .jsonl (the foreman's: 13.4 MB, 12 compactions), so nothing is lost today, but nobody can search it: one line can be a whole command's output as JSON. So the files are a readable copy cut by piece; they can be made again from the .jsonl and may be deleted. Where: hug's data folder, never in the repository, never in git, mode 0600 (output can hold secrets). When deleted: propose it in the design.
FROM THE SURVEY: Cursor points to the history file, Manus keeps the path when it drops the text (both vendors' word, not measured by others). Known danger, OpenCode #59321: an agent edits a file from a read it can no longer see, so the context says: read again before you edit.
MEASURE: does the agent look when it should? Questions whose answer is only in the files: with the list, without it, and with pig's summary.
crab: memories from a compaction: 8vgv2e.
crab, 2 January 2027: BUILD ORDER for jfhtt5. This replaces the older notes above, check 1 included (it was ticked for the first design, which the survey overturned; hug cannot untick). The design is t2vdaz, note 'heron design FINAL' (E'), with these rulings:
A. ONE FORM FIRST: pig's own summary stays as it is. hug adds to it: the person's words whole, the fork's answers, the list of files and the search line. Result on three cuts (judge 1 / judge 2): today .58/.47, this .74/.61, without pig's summary .83/.64. The last was best but lost a standing rule ('one task per session'), so it is not taken yet.
B. NO COLD FORK, EVER, and no wait for the person. The fork runs only at agent_end, when the cache is warm: from 30k under the limit; and when one run jumped over the limit with no answers made, the fork first, then the compaction (the window is 1M, there is room). At a cut without usable answers (/compact after a pause, a fork that failed): pig's summary, the person's words and the files, no answers, one line in the log. That drops the cold run in the handler, its 95-118 s and $0.77-0.85.
C. Answers only when the fork's point is at or after firstKeptEntryId; the message opens with 'as of ...; what comes after is newer and wins'.
D. The fork cannot act: every tool call blocked in it, a tool call = failed. Test it with the real guard.
E. Each real compaction now has both, pig's summary and the answers: log enough (sizes, seconds, cost, whether a file was opened in the 50 calls after) to settle later, on real use, whether pig's summary can go.
F. Files: hug's data folder, 0700/0600, one folder per conversation, gone after 30 days untouched, rebuilt from the .jsonl. Never in git.
G. Members and foreman alike. HUG_COMPACT_ANSWERS=off turns it off.
STEPS, each pushed green before the next: 1 the files and list; 2 the fork runner; 3 ahead of the cut; 4 the message; 5 the log and the 'three times in a row' notice; 6 a live try in crab's rig /tmp/j32 (fake model), then one real compaction on a copy of a session (about 1 dollar, allowed), with a picture of what the person sees.
Not in this task: compacting at the end of a piece of work at 150k (Jørgen's wish too; next, when this runs), memories (8vgv2e reads the 11th answer from its file).
Limit 15 dollars; tell crab at 8.
## History
- 2027-01-02T12:51Z todo -> doing/active (take)
- 2027-01-02T12:55Z doing/active -> doing/waiting (wait)
