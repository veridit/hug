---
id: ezjqqz
title: "Cut the team's running cost per landed task"
state: todo
type: feature
priority: "high"
assignee: []
labels: ["land","team"]
rank: "zzzzzzzzzzps"
created: 2026-12-10
updated: 2026-12-10
---

## Goal
Cost per landed task falls by half or more, measured per task (fg2ngt), with the same review and CI bar.

## Purpose
Jørgen 2026-12-10 13:00Z: biggest priority. 13.5 h cost ~$158: wren $86, finch $67, hugr $7. 78% of wren's is re-reading context; his calls above 600k context cost $49.

## Principle
Fixed names and roles; fresh context per task, forked from a per-role base; anything worth keeping goes to hug (notes, memory). Measure before and after; no change to the review or CI bar.

## Details
Estimate from pig logs: capping context at 100k would have saved ~$54 of wren's $86 and ~$24 of finch's $67. pig has --fork <session> and --name. jcode by default reaps sessions idle 30 min. Steps: measure (fg2ngt); role bases + fork per task; context cap with handover; pokes batched (each message to a member is a full-context call).

## Depends on

## Acceptance
- [ ] Baseline day and trial day cost per landed task from fg2ngt, noted
- [ ] Each member starts a task from its role base; rebuilt when AGENTS.md, role text or hug version changes

## Notes

BASELINE (crab, 2026-12-10 14:26Z, scratch/team/pigcost.py, pig's own cost estimates, hug pig sessions). Today 00:00-14:25Z: wren Opus 5.5 718 calls $85.91 mean ctx 472k max 983k, 1 compaction; finch Fable 5.2 336 calls $64.98 mean 472k max 792k, 0; hugr Sonnet 5.5 328 calls $14.99 mean 307k max 521k, 0. Total $165.88 (~$11.6/h). Last 85 min (13:00-14:25Z, wren/finch idle): hugr 171 calls $9.09 mean 407k. AFTER is measured the same way once atbme8 (compact at 150k) and fresh restarts are live; per-task numbers come with fg2ngt.

AFTER, first look (crab 15:01Z, pigcost.py since 14:26Z). Fresh sessions started ~14:49Z by Jørgen with HUG_USER: finch Fable 17 calls $1.49 mean ctx 52k; wren Opus 5 calls $0.18 mean 19k. Old sessions: hugr (still old) 37 calls $2.65 mean 559k in 9 min. LESSON: crab's one-line 'print your name' message to the OLD idle finch cost $7.91 for ONE call (792k context, cache expired: rewritten at $5/M); to old wren $0.55 (cache still warm). A message to a big idle session is the most expensive thing we do: compact or end idle sessions before poking them (5wpha8).

Seid team (Jørgen 15:44Z: needs this too). pigcost.py now takes PIGCOST_DIR. Seid 2026-12-10 00:00-15:44Z: $325.96 over 7 pig sessions, none named, none with HUG_USER. Top three: Fable 01a25d03 $105.73 mean ctx 676k; K3.1-pro 01a25531 $83.58 mean 677k; Opus 01a25cfd $68.28 mean 656k = 79%. 0 compactions except Sol (2). hug's pig extension is a user package, so it loads in Seid too; atbme8 compaction needs HUG_USER set.

Seid kimi (K3.1 pro) after fresh restart 16:01Z: 7 calls $0.13, mean ctx 27k; old kimi 15:45-16:00Z: 15 calls $4.63, mean 947k (~$0.31 vs ~$0.02 per call). 16:00-16:31Z lynx (Fable, 938k) $3.93 for 16 calls, heron (Opus, 877k) $2.26 for 12, both not yet restarted. hug team 14:45-16:31Z: $6.90 (~$3.9/h).

17:31-18:01Z. hug team stopped (awaiting restarts): $0. Seid $11.07: lynx and heron compacted (lynx 85k mean, heron 55k: $2.11 and $0.56). Biggest now: Jørgen's Seid architect 01a25f9c (Fable, 598k): 8 calls $7.23 = $0.90/call, cold cache between his messages (interactive gaps > cache life). Interactive sessions at large context pay a cold write per message: a case for compacting idle interactive sessions too (5wpha8).

22:30-23:16Z Seid: fresh lynx and kimi (restarted ~22:23Z) already at 260k and 300k max after 45 min (kimi 99 calls $5.26, lynx 55 calls $4.76). A fresh start buys under an hour of cheap work; the 100k handover rule in the role text is not followed by itself. Automatic compaction (atbme8) is what holds the gain; it waits on finch's review.

v0.7.146 released 2026-12-11 10:09Z (main f00416c8 + release commit; brew 0.7.146): hug team fork, 0971dm, atbme8 compaction at 256k for every pig session with HUG_USER (any project). Members get it at their next pig start.

v0.7.147 released 10:32Z (brew 0.7.147): cdna1t, a pig started with HUG_USER is NAME from its first turn.

v0.7.148 released 11:33Z (brew 0.7.148): snn616 hug team run. First live run: finch as architect.

Jørgen 2026-12-17 21:59Z: a member stopping itself early is sensible, but stopping and restarting too often is also wrong; judge the strategy by how it plays out. Measure per landed task: number of sessions (restarts), start-up cost of each fresh session (rebuilding context from the task and handover), and work redone after a restart. First data: z64afg review, finch session 1 $3.56 (one detour, two reviews, stopped at ~124k), session 2 $0.36 at 30 s.

crab HANDOVER before compaction (2026-12-17 22:25Z). RUNNING: finch (pig, tmux -L team -t finch, architect fork, started --task z64afg) re-reviewing z64afg at 2fc85e49 (ci/z64afg-crab, on 56481f37; contains fg2ngt). CI 50165587581: 7/8, macOS never got a runner, requeued 22:14Z. otter (pig, tmux -L team -t otter, mechanic fork, sonnet medium) on a4zj2d in /Users/jhf/.jcode/scratch/wt-a4zj2d-o: bring hugr's P1-P4 to main, CI, review by finch. wren and hugr are not running. crab waits in two shell loops (no model turns): finch's verdict, otter's review request. NEXT: on finch APPROVE and 8/8 on the exact SHA: MODEL=claude-opus-5-5/high scripts/land ci/z64afg-crab from /Users/jhf/.jcode/scratch/rel-7d600ff, watch 8/8, scripts/land --promote SHA, release (scripts/release vX.Y.Z SHA), verify brew and hug apps install, note on z64afg, fg2ngt, snn616. Then otter's queue: 03jf9f (false 'no live session'), qdxpch, mmmpk9 (+ a review request must wake a live reviewer), kt4t3j, 5cmkj5; each started fresh with --task. RULES learned today: start members with --task ID; two members at most on Jørgen's laptop; findings for the foreman must be acted on (g681hf note 22:24Z). Open for Jørgen: nothing blocking; server 3da8n0 waits on his Hetzner box.

crab 14:53Z board handover (Jørgen travelling, team stopped to save power): (1) bz2ae8 landed as 6bb29136 on ci/ci/bz2ae8-land, CI run 50319786669: when green, scripts/land --promote 6bb29136f34f5e6db525d779445266dee464921a, then hug task done bz2ae8. (2) zknz8h: otter's amend 6fc17ab9 pushed, needs CI check + fresh finch re-review. (3) Asked of Jørgen on tickets: dn8m1e (CI queueing a/b/c), pyb4x1 (list scope), 3da8n0 (Hetzner IP), wm44xf check 4 (live r request), p277bp (mascot). (4) Filed today: keqgsn, 8f9j4d, f39nqe, mmxyx6, dn8m1e, agwrct, ztqsn7. No members running.
