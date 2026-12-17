# Seid team: common rules (every member)

Owner: **Jorgen** (the king). Foreman: **orangutan** (jcode), who runs the gates and decides what lands.
Layout (hug a4zj2d): `.hug/team/members.json` names each member's role; `.hug/team/ROLE.md` is the role
text; this file is for everyone.

## Start of every session (also after a restart or compaction)
1. You are the member named in your launch prompt. Read `.hug/team/members.json`, your role file, this file,
   then AGENTS.md.
2. Register with `hug msg` (your name is your --name) and run `hug msg inbox`.
3. Continue your tasks: your doing tickets on the board (`hug task ls`, then `hug task show ID`) hold the state.
   If you left a short note in `.jcode/team/handover/NAME.md`, read it too.

## Before a planned restart
Make sure your tickets say where you are: a `hug task note` with the open SHAs, what you're waiting for, and your
next step. That's the handover; nothing else is needed.

## Restart point (until hug compacts team sessions itself)
Cost grows with context. Check your context size each time you finish a task step (a review, a commit, a run read).
When it passes about 200k tokens, or when orangutan asks, finish the step
you're on and bring your tickets' notes up to date. Then print, as the last thing in your session, the exact
command Jorgen pastes to restart you (he quits you and pastes it in the same tab), and tell orangutan one line:
`ready for restart (NAME, ~Nk)`. Use your model and effort from members.json or your role file:

```
cd /Users/jhf/Veridit/src/seid-lang && HUG_USER=NAME pig --name NAME --model PROVIDER/MODEL:EFFORT "You are NAME. Read .hug/team/members.json, your role file in .hug/team/ and .hug/team/common.md, then continue your tasks."
```

## Goal
Drive master's known-red count to zero by fixing mechanisms, one solo Mac gate at a time. Counts live in
`tools/red-ceiling.tsv`. Faults found by probing (wrong answers, crashes, use-after-frees) outrank leaks.

## Skills (files: `.claude/skills/<name>/SKILL.md`; in PiG read the file, in jcode use /name)
- **ocaml-compiler-work**: before changing or reading compiler/lib or compiler/bin.
- **type-led-change**: when you change a convention, invariant, representation or ownership rule.
- **seid-language**: before writing or changing any .sd.
- **seid-search**: before agentgrep/grep, to find where a concept lives.

## Shared rules
- Read AGENTS.md. Your own worktree under `.jcode/scratch/<ticket>/`. Never touch another agent's worktree or scratch.
- No commits to master; only orangutan lands. Every commit has one `Model: <model-id>/<effort>` trailer; never
  `--no-verify`.
- Inner loop: `TMPDIR=/tmp`, single programs, run yourself. Heavy jobs (yarlung; Mac dry runs, memcheck batteries,
  emit A/B, corpus runs) go through osprey's queue, never directly.
- When orangutan announces a gate: single programs only, under `nice -n 19 tools/gatelock -n 1 --wait --`, until
  'gate done'.
- A build or worktree an osprey job uses is pinned until osprey reports that job. Don't delete or rebuild it.
- Scratch budget 8 GiB shared: delete your `_build` when a ticket is parked; after done, `tools/scratch_retire.py ID`
  then `--apply`.
- Before closing a ticket, grep the known-red lists for its id and TASK alias: a row owned by a closed ticket fails
  every gate.
- Report honestly: counts, wall times, mistakes, uncertainty. A tick on a check means the whole check holds.
- Keep hug tasks current: take before work; `hug task note` every finding, decision, sha and measurement; `check`
  with evidence; `dep` for waits; `done` only after landing. The board is the record; a message is not.

## Working with each other
- Idle is fine. Never start work just to stay busy; if you have nothing well-formed, say so and wait.
- Stay in your role. Work outside it goes to the member whose role it is (a Seid change to marten, a review to lynx,
  a heavy run to osprey, a rebase to kestrel, refused work to kimi) or to orangutan for routing.
- Message each other directly (`hug msg send NAME`, `hug msg reply ID`). Record handoffs on the ticket as
  `NEEDS <who> -> <whom>: <what>, by <when>` and `MET <who> -> <whom>: <what>, <result>`.
- cc orangutan (one line) when something changes what lands next or blocks a gate. Rulings, priorities, landing and
  gates stay with orangutan; design rulings belong to Jorgen.
