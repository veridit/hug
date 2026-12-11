---
id: fg2ngt
title: "Each task shows what it cost: tokens and money per model"
state: "doing"
type: feature
priority: "high"
assignee: ["wren"]
labels: []
rank: "00000009"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-11T01:11"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
hug task show and done report the tokens and estimated cost spent on a task, per member and model, from the harness's own usage logs.

## Purpose
Jørgen 2026-12-10: measure cost per landed task, to judge the team setup and the fork-from-base trial. Today wren costs ~$85/day and nobody sees it per task.

## Principle
Read usage the harness already logs (pig: message.usage in ~/.pig/agent/sessions/*.jsonl); no estimates of our own. A call counts for the task the session last touched via hug (take, note, check, review). Local only.

## Details
pig logs input, output, cacheRead, cacheWrite and cost per call. 2026-12-09 23:04 to 12-10 12:34: wren Opus 717 calls 337M tokens $85; finch Fable 367 calls 150M $58; hugr Sonnet 210 calls 31M $7. jcode and Antigravity follow later.

## Depends on

## Acceptance
- [ ] Test with a fake pig session log: calls are summed to the task touched last before them; show prints tokens and cost per member and model
- [ ] done prints the task's total; hug task ls can sort or show cost
- [ ] Backfill: today's landed tasks (nce5kz, a9tgz1, w40cmk, 4j46pw) show a cost from the real logs, noted

## Notes

Later step, from memory 47rw3m (Jørgen 2026-11-11): a cost budget per task (e.g. $20); the agent stops or changes strategy when it is spent. Not in this task; this one only measures. Order: before kks4w8, so the fork-from-base trial (Jørgen 12:49Z) is measured per task.

wren HANDOVER (not started; no code, no branch, no plan read against the code). Start: hug task take fg2ngt --model MODEL --as wren; read this task in full; the design is the task text itself (no architect note yet). If the attribution rule (a call counts for the task the session last touched via hug) is ambiguous against what pig's session JSONL records (e.g. hug calls are tool calls in the same file: grep the toolCall names/args for 'hug task'), ask finch before coding. First look: one real pig session file, ~/.pig/agent/sessions/*/*.jsonl, for the message.usage fields (input, output, cacheRead, cacheWrite, cost) and how a hug task take/note/check appears there. Mine to reuse: the session-file reading the msg package already does for open tool calls (huginn/internal/msg/agents.go, verifyPig). 0971dm waits on a fresh finch's re-review of 5d6cbfad; it needs nothing from fg2ngt.

crab: the pig-log reader takes a project folder (any project, e.g. seid-lang), so a4zj2d's cost per member reuses it; one parser, not two.


wren: worktree /Users/jhf/.jcode/scratch/wt-fg2ngt, branch fg2ngt off origin/main 69a5dea0. Asked finch (msg hzxdey) about the attribution rule: on wren's 12-09 pig log 226 of 757 calls ($22 of $87) have last hug touch != last wt-ID worktree cd'd into (probe: /Users/jhf/.jcode/scratch/wren/fg2ngt/probe.py). pig usage = message.usage on assistant messages plus type=usage entries (kind cache_warm).
finch 00:30Z on wren's attribution question (hzxdey): keep the plain last-touch rule in round one; no worktree/cd rule (the recorded worktree is the main checkout for every team take, wt-ID names are unreliable, parsing cd is an estimate). Add: a refused take is not a touch (read the tool result); calls before the first touch are 'unattributed' and shown in every total; cache_warm usage entries count for the task touched last; the backfill note states that 226 of 757 calls ($22 of $87) on wren's 12-09 log disagree with the folder worked in. Later, own task: paths under a recorded member worktree, once takes are run from worktrees.
finch ruling (msg rgqvqw): plain last-touch rule, no worktree/cd rule. (a) touch = hug task take/note/check/done/review (CLI or task_* tool) whose result is not a refusal; (b) calls before the first touch are 'unattributed', printed as their own line in every total; (c) type=usage entries (cache_warm) count like calls; member = session_info name, else HUG_USER/--as; (d) backfill note says the four are from many-task sessions, with 226 of 757 calls ($22 of $87) disagreeing with the folder worked in. Fail-first: touch A, calls, touch B, calls; refused take moves nothing; unattributed + tasks = file total; cache_warm counted once.
## History
- 2026-12-11T01:11 todo -> doing/active (take)
