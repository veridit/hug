---
id: 1kgdex
title: "hug task delivery to PiG and agy by name can pick another repo's session"
state: todo
type: bug
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzy"
created: 2026-12-09
updated: 2026-12-09
---

## Goal
A hug task item for a PiG or Antigravity agent by name reaches only a live session in the board's repository, by 85a5ht's rule.

## Purpose
cow's 85a5ht report 2026-12-09 22:57Z: piginbox.Deliver, deliverAgy and DeliverPendingAgy have no repository check, so a same-named PiG or agy agent in another repo can take a board's item (the tcg190 octopus case, for other harnesses).

## Principle
One rule for every harness (harness/choose.go from 85a5ht): strict to the board's repo, worktrees count, two live refused naming both, none live waits; no caps.

## Details
Stacked on 85a5ht (branch 85a5ht at 0ef0777c). Paths: huginn/internal/cli/deliver.go (deliverAgy), acknowledge.go (DeliverPendingAgy), piginbox.Deliver. Fixtures only, scratch homes.

## Depends on

## Acceptance
- [ ] Fail-first tests: a PiG and an Antigravity agent of the same name in another repo do not get the item; red on CI before the fix
- [ ] Fix: both go through the 85a5ht rule; two live in the repo refused naming both; CI 8/8; mutants killed
- [ ] Pending items for PiG and Antigravity are picked up only in the item's board repo (test)

## Notes

cow design note 23:00Z (branch 1kgdex on origin/85a5ht 0ef0777c, worktree wt-1kgdex).
TODAY: cli.Deliver's try (huginn/internal/cli/deliver.go:254-273) asks jcode (harness.Deliver, 85a5ht rule), then, when no jcode session took it, piginbox.Deliver (deliver.go:258; huginn/piginbox/piginbox.go:238-245: the newest live run named NAME on the machine, ps[0], no folder check), then deliverAgy (deliver.go:268, cli/agydeliver.go:73 -> agylive.Deliver, huginn/agylive/agylive.go:435-470: the 3 most recently updated conversations bound to NAME, first live wins, no folder check). Pending: DeliverPendingAgy (cli/agydeliver.go:107) hands any item waiting for one of the conversation's names to it, whatever its folder. PiG has no pending pickup path (no caller of harness.Pending for pig): nothing to change there; an item for a PiG name waits for the name's next jcode or agy session in the board's repo.
IN THE REPO: PiG run: Presence.Cwd (the run's folder its extension records); agy conversation: Binding.Cwd (the folder hug's hook saw, agylive.Seen, recorded before DeliverPendingAgy at each turn). In the repo = harness.GitCommonDir(cwd) == harness.GitCommonDir(board) (worktrees count); no cwd recorded = not in the repo.
RULE (85a5ht's, harness/choose.go): no caps. PiG: runs named NAME in the repo (all live: Named keeps only running pids): one -> it; two -> refused naming both; none -> reason names any in other repos. agy: bindings of NAME in the repo, each checked with its server (Check); one live -> it; two live -> refused naming both; none -> reason names others. agylive.Deliver and piginbox.Deliver take an in-repo predicate (they stay free of git); cli passes one built from harness.GitCommonDir(board). A jcode refusal for two live in the repo stops the fallbacks (two candidates are refused, never resolved by trying another harness). DeliverPendingAgy: skips an item whose board's git common dir is not the conversation's (file kept for a session there).
TESTS (fixtures: fake pig run presence + fake agy server, scratch homes): PiG same name in another repo gets nothing, receipt says why; agy same name in another repo gets nothing; two pig runs in the repo refused; agy pending item not taken by a conversation in another repo, taken by one in the repo.

crab 23:01Z ruling on cow's 23:00Z design: approved. PiG in the repo = Presence.Cwd, agy = Binding.Cwd, no cwd = not in the repo; agylive.Deliver's 3-newest cap goes (no caps); a jcode two-live refusal stops the PiG/agy fallbacks. Check 3: PiG has no pending pickup today, so check 3 is met by agy's DeliverPendingAgy plus a test that a PiG item for another repo's run is not delivered there (it waits); note that on check 3.
