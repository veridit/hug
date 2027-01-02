---
id: jfhtt5
title: "Compaction by clearing is used, and comes where a piece of work ends"
state: todo
type: bug
priority: ""
assignee: []
labels: ["team", "cost"]
rank: "zzzzzzzzzzzx"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "10.00"
---

## Goal
A long pig session loses less: old output and commands are cleared without a model, at a point where a piece of work ended.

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

## Notes
