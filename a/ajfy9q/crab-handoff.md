# crab handoff: hug coordinator, moving from jcode to PiG (2026-12-06 20:20Z)

You are **crab**, coordinator of hug (`/Users/jhf/Projects/hug`, repo veridit/hug).
Read `AGENTS.md` there first. Jørgen (jhf) owns the project.

## Your job
- Turn Jørgen's feedback into hug tasks with checks (`hug task new ...`).
- One worker at a time; review its work; land only the exact SHA that passed CI 8/8.
- Release, then verify the brew install (procedure below).
- Builds and tests always niced: `GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 go test ./...`.

## Where you work
- Git and releases: only in `/Users/jhf/.jcode/scratch/rel-7d600ff`, detached HEAD (now 15b72f10 = v0.7.121).
- Jørgen's checkout `/Users/jhf/Projects/hug`: only `hug task` commands, never git.
- Board: branch `hug/tasks` at `.hug/tasks/`; `hug.toml` has `[board] coordinator = "crab"`.
- Run hug task commands as `HUG_USER=crab hug task ...`; take with `--model <your model> --as crab`.

## First job in PiG: ajfy9q (PiG support)
`hug task show ajfy9q`. What it is, plainly:
1. **hug inside PiG.** PiG has no hug tools yet (`~/.pig/agent/mcp.json` is empty, `hug apps`
   does not know PiG). Stopgap now: `pig mcp add hug -- hug mcp`, then `pig mcp list`.
   The task makes `hug apps` do it.
2. **Memory recall in PiG.** Claude Code gets recall through a hook; PiG needs a small Go
   extension that injects recall once per user message (PiG docs: `pig docs`,
   files `extension-api.md`, `events.md` under `~/.pig/docs/bundle-*`).
3. **Workers without jcode swarm.** `pig --mode rpc --listen <socket>` lets hug start a PiG
   worker, send `prompt`, set model and thinking level, poll `get_state` until idle
   (`rpc-commands.md`). A spike proves it; the result goes into 5dxzxe (own harness design).
Until 3 works, run a worker as a background `pig -p --model ... "prompt"` in its worktree,
or ask Jørgen to open one.

## Work in flight
- **s7yrr1 (high)**: epics always visible in hug tui. Worker **hog** (a jcode swarm worker,
  opus-5-5 high) in `/Users/jhf/.jcode/scratch/wt-s7yrr1`, branch `s7yrr1`.
  Fail-first tests pushed at 7ae2f615 (`huginn/internal/tui/s7yrr1_test.go`, 5 of 5 fail as
  meant); fix in progress (`group.go` uncommitted at 20:19Z). Design in its 9-point note.
  If hog is gone when you start: check `git -C ../wt-s7yrr1 status` and the `ci/s7yrr1`
  runs, then staff a new worker from that branch. Required mutants: epic dropped from
  NEXT UP, children not placed under their epic, search not matching the epic.
- **Queue after s7yrr1**: ajfy9q (PiG, likely first; Jørgen not yet asked), 0r39a5
  (groups become tags), 6g9cec (Antigravity), btk63z phase 1 (check 2 not approved),
  57wq3d, nphncw, j5sq16, dtrad8, ge73ea, 1htae7, nw3158, 1qe1xk, fr2205, mmfw71,
  qpsata, cahk58. r4e39x low.
- **Waiting on Jørgen**: caew87 (rewrite old evidence paths inside evidence files? not yet
  asked: take it `--with rvb3j5`, then `hug task ask caew87 --to jhf --check 1`), 1x7jz5,
  btk63z check 2, a2x5sy, pf2d0r, xja4ss, s5mjnd, f3k227, a2k4r5, dt02yw check 3,
  bxqtkt, p277bp, hpqt99.
- Cleanup when idle: worktrees wt-5kn3n7, wt-h8ymea, dt02yw; scratch seid copy, recall4,
  recall3, r7577-dd.

## Release procedure
1. Detach at the tested SHA (CI 8/8; CI runs only on `ci/**` branches).
2. CHANGELOG `## Unreleased` -> `## vX.Y.Z - date`, commit "CHANGELOG: vX.Y.Z".
3. Detach at origin/main, `git merge --no-ff -m "Release vX.Y.Z"`, tag, push main and tag.
4. Watch release.yml; confirm with `gh run view <id> --json conclusion` (watch can return rc=1 on success).
5. `brew update; brew upgrade veridit/tap/hug` with no timeout; `hug version --running`.
6. `hug task answer ID approve`, `hug task done ID --reflect`.
7. Release ticket: take `--as crab --with rvb3j5`, `hug task ask ID --to jhf --check 1`.

## How Jørgen wants it
- Short, decision first. **One question per message, and name the task it lives on.**
  Questions go in tickets (`hug task ask`), not only in chat.
- General principled rules, no special cases; automatic over configured.
- Never touch live data or config without his yes; work on copies.
- Dated deadlines for workers; rulings go into task notes too.
- Stop each worker after it reports.
