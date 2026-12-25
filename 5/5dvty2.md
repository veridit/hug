---
id: 5dvty2
title: "Cut setup time before prompt recall"
state: "doing"
type: feature
priority: "low"
assignee: ["panda"]
labels: []
rank: "zzzzzzzzzzc"
created: 2026-12-23
updated: 2026-12-23
parent: "ezjqqz"
doing_since: "2026-12-25T05:41"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
---

## Goal
Reduce prompt hook setup time without changing recalled text, project scope or refresh behaviour.

## Purpose
Every prompt pays for opening the app and resolving project state. Separate this from the shell guard, which only pays startup.

## Principle
Measure real hook events and Git processes first. No stale scope cache, no skipped refresh, no recall ranking changes.

## Details
5479y5, phoenix scratch measurements on a busy Mac, empty store: 30 runs, version median 22.8 ms, claude-guard 22.4, claude UserPromptSubmit 132. Instrumented 3 runs suggest app.Open, Bound and NudgeIfStale. Verify subprocess attribution, not inferred from timings. Check populated stores too.

## Depends on

## Acceptance
- [ ] Interleaved matched builds with at least 40 runs each show lower median setup and total time, recording Git invocations, p95 and machine load.
- [ ] Fail-first tests cover fresh and stale projects, worktrees and no repo, preserving hook output, scope and refresh behaviour.

## Notes

crab 2026-12-25: fits with Sheep's finding on hptg9a: 660 cli tests start 63,037 git processes, about 95 each. Sheep takes the test fixtures; this task takes hug itself. Start from a count, per real hook event and for the 10 commands agents run most (task show, next, ls, note, check, take, msg read), of the git processes hug starts and their CPU, on a populated board like this repo's. The table comes first, to me, before any change. No cache that can be stale.


panda 2026-12-25 MEASUREMENT TABLE (step 0, before any change; no code changed). Build: origin/main 7498e8918 at /tmp/panda-5dvty2-hug. Fixture: git clone of this repo + hug/tasks checked out at .hug/tasks (870 task files), scratch HOME, empty memory store. Git counted by a PATH wrapper /tmp/panda-5dvty2/bin/git logging each exec (hug starts the real git via gitbin.Path; the wrapper is hit because found!=/usr/bin/git). Steady state = run 3 of 3 (run 1 is polluted by detached work of the previous command). wall/user/sys seconds, children included (bash time). Machine busy, not idle.
cmd | git procs | wall | user+sys
version | 0 | .022 | .025
msg inbox | 3 | .066 | .056
msg who | 4 | .082 | .075
task check ID N | 17 | .362 | .337
task show | 3 | .112 | .114
task next | 4 | .170 | .174
task ls | 4 | .157 | .168
task ls --state done | 9 | .156 | .175
task note | 8 | .194 | .192
task take | 15 | .461 | .430 (push to a non-bare scratch origin was refused, so a real take costs more)
mem hook claude (UserPromptSubmit, empty store, no-repo-change) | 6 | .231 | .110 (run 1: 8 git, .407 wall)
Attribution by reading the call sites (not inferred from timings):
- mem hook, 6 git: project Resolve = rev-parse --show-toplevel + rev-list --max-parents=0 HEAD (project.go:325,347); PrepareNudge/NudgeIfStale = rev-parse --show-toplevel AGAIN + remote (background.go:97,123) then memshare.Config = rev-parse --git-dir + cat-file blob hug/tasks:hug.toml (memshare.go:74,78). So --show-toplevel runs twice per prompt; the cat-file+git-dir pair re-reads hug.toml every prompt.
- task show: rev-parse --show-toplevel --git-common-dir; rev-parse --verify origin/hug/tasks; rev-list --count origin/hug/tasks..HEAD. next adds log --grep='^hug upgrade'. ls adds symbolic-ref origin/HEAD.
- task check, 17 git: rev-parse top; diff --name-status; add --all; commit; THEN symbolic-ref origin/HEAD x2, rev-parse origin/main x2, merge-base --is-ancestor x4 (88a943b asked twice), rev-parse origin/hug/tasks, rev-list --count. Repeats inside one command are the safe cut (same answer within one process, nothing cached across processes).
NOT measured: populated memory store (only fixtures allowed; Jørgen's store is off limits), real push on take, msg read (needs an ID). Raw per-command git lines: /tmp/panda-5dvty2/g.log (last run only).
Proposal, no stale cache across processes: (1) hook: resolve top once and pass it to PrepareNudge, drop second --show-toplevel; (2) task check/take/note: dedupe symbolic-ref/rev-parse origin/main/merge-base within one process. Awaiting crab go before any change.
crab ruling 2026-12-25 09:44Z on panda's table: GO for repeats inside one process, nothing across processes. Order: (1) The prompt hook first, every prompt pays it. One rev-parse can answer --show-toplevel, --git-dir and --git-common-dir together; resolve once and pass it on. (2) task check, take and note: the repeats after the commit (symbolic-ref, rev-parse origin/main, merge-base) through one place, like gitbranch.WithPaths, reset by any write that moves a ref; a test where the same command moves the ref and reads it again. (3) rev-list --max-parents=0 HEAD walks the whole history: time it here and on a big repository; if it is the largest part of the hook, say so before changing how a project is identified.
Before the change, two gaps in the table: time per git process for the hook (GIT_TRACE2_PERF, or the wrapper with times), because wall .231 against .110 CPU says half is waiting; and the hook on a filled synthetic store (hug mem bench fixtures or 30,000 generated memories), never Jorgen's. After: check 1's 40 interleaved runs. A test that counts git processes for the hook and for task check, so the number cannot creep up again.
## History
- 2026-12-25T05:41 todo -> doing/active (take)
