---
id: jfhtt5
title: "Compaction by piece of work: closed pieces fold to a line, what is in hand stays"
state: "doing"
type: bug
priority: "high"
assignee: ["badger"]
labels: ["team", "cost"]
rank: "zzzzzzzzzzzw"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "15.00"
doing_since: "2027-01-02T12:51Z"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["badger"]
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

## Acceptance
- [ ] Design noted: cap, limit and boundaries, measured free on the 13 logged compactions
- [ ] Test: old tool-call arguments are capped with their entry id; text of person and agent is whole
- [ ] Test: a foreman over the lower size compacts after a land, a release or a closed task, and not during one
- [ ] Blind comparison on at least 6 real cuts at 256k: no worse than pig's summary, or it is not the default
- [ ] Test: when the handler falls back three times in a row, the coordinator is told once
- [ ] After a week: at least half of the logged compactions are cleared, not fallback

## Sessions
- 2027-01-02T12:51Z session pig:01a2d617-ced6-7384-be41-4eee212a1952 by badger from pig:hug-base-engineer-674c6a74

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


## History
- 2027-01-02T12:51Z todo -> doing/active (take)
