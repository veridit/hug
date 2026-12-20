# How harnesses keep long-running agents focused, thorough and moving

Task vffcwm, by duck, 2026-12-20. Research only; no hug code changed.

How to read it. **Tool does** = read in source or written docs, with a path at a commit (clones are
shallow, in `$TMPDIR`, not in this repo) or a URL. **We infer** = my reading, not something the
tool says. Anything marked *not read* I found only in a search summary.

Commits read: jcode `7b57c63`, herder `8f785fb`, codex `ad29dc1`, T3 Code `19ef31b7`, OpenHands
software-agent-sdk `63e73d8`, aider `5dc9490`, Cline `9989d14`, opencode `a1e41091`, Claude Squad
`070eb93`, Vibe Kanban `09576b3`.

## The question

What interaction makes an agent that runs for hours run better? Three ways it goes wrong, and what
each harness does about each.

### 1. Losing focus

The context fills with things that no longer pull toward the next step.

- **Tool does (Factory Missions):** names it. "The more it sees, the less focused and reliable it
  becomes"; irrelevant context accumulates, and so does *adversarial* context: an implementer is a
  worse judge of its own work than a fresh reviewer. Remedy: fresh agents with narrow goals, state
  held in shared artifacts (validation contract, feature list, notes), the orchestrator never
  drives validation itself. <https://factory.com/news/missions-architecture>
- **Tool does (Anthropic's harness post):** a new session "declares the job done" after looking
  around and seeing progress. Remedy: a first session writes a feature list of 200+ items, all
  `failing`, as JSON (the model overwrites JSON less than Markdown); later sessions flip only the
  `passes` field and do one feature at a time. <https://www.anthropic.com/research/effective-harnesses-for-long-running-agents>
- **Tool does (Muse / Meta cookbook):** the agent keeps its own `STATE.md`, re-reads only what a
  change touched and delegates heavy refactors to subagents; 301 calls, context peaked near 54%,
  no compaction. <https://dev.meta.ai/docs/cookbook/multi-turn-context-management>
- **Tool does (jcode):** after long work, one message: "Re-read the request. Update the todo plan
  and goal assessments from the evidence gathered so far. Correct anything stale or overstated, then
  continue." `crates/jcode-todo-policy/src/lib.rs:27`, sent once, `followup.rs` (long-session review).
- **Tool does (Codex goal):** each continuation turn restates the objective and a Fidelity rule:
  "Do not substitute a narrower, safer, smaller, merely compatible, or easier-to-test solution because
  it is more likely to pass current tests." `codex-rs/ext/goal/templates/goals/continuation.md`.
- **Tool does (Devin):** the user supplies the focus: success criteria, checkpoints, one session per
  verifiable sub-task. <https://docs.devin.ai/essential-guidelines/instructing-devin-effectively>
- **We infer:** the common lever is the same everywhere: the objective and the evidence live in a
  file the agent re-reads, not in the transcript. hug's task (goal, checks, notes) is that file.

### 2. Tunnel vision: fixing the instance, not the family

Running down one path and missing the hole; fixing the failing case and leaving its siblings.

- **Tool does (Hermes):** after every turn a forked copy of the agent reviews the conversation and
  writes to memory and skills. The prompt asks for **class-level** skills, not session-specific ones:
  "'analyze this PR' is not a class of work that warrants a skill"; "A pass that does nothing is a
  missed learning opportunity". `agent/background_review.py` at `5e01a5db`
  (<https://github.com/NousResearch/hermes-agent/blob/5e01a5db/agent/background_review.py>; read
  through the GitHub API, repo not cloned). This is the one found tool that pushes instance to family,
  and it does it after the turn, with a separate reviewer context.
- **Tool does (Factory):** the validation contract is written *before* the features, "if it had created
  the features first, the contract would be influenced by the implementation it had already planned";
  validators exercise the system as a black box and only report, never fix.
- **Tool does (Codex):** Completion audit: derive requirements from the objective, find authoritative
  evidence per item, "Match the verification scope to the requirement's scope; do not use a narrow
  check to support a broad claim", "uncertain or indirect evidence as not achieved".
  `continuation.md`, same file.
- **Tool does (OpenHands, Cline, opencode):** only the *repeating* form of tunnel vision is detected,
  by counting identical calls (table in section 3). None looks for the sibling case.
- **We infer:** nobody mechanises "search for the family". The proven levers are (a) an independent
  reviewer who did not write the fix, (b) the acceptance written before the work, (c) a prompt that
  names the class. hug already has (a) and (b) as architect/reviewer and `--accept`; what it lacks is
  (c): see "New task ideas".

### 3. Stalling

The agent stops, waits for something nobody tells it about, or loops without progress.

| Harness | What it does | Source |
|---|---|---|
| Herder | Idle session whose work looks unfinished gets one prompt; at most `max_stall_nudges` (documented default 2) between two user prompts, counted from the journal so a restart sends no more; a session that is *running* with no event is never prompted, only logged and listed; `stall_after_secs` documented default 0 (off) | `crates/herder-daemon/src/stalls.rs:1-25`, `config.rs:124-125` |
| Herder, CI | Idle session is prompted when its PR checks fail or pass, conflict, or changes are requested; at most one per PR, head commit and reason; a mid-turn change is delivered once it is idle; ETag polls (a 304 is free) | `crates/herder-daemon/src/prs/mod.rs` ("Follow-ups", "Polling") |
| jcode, todos | After each turn: open actionable todo, poke; todo waiting on a running task, a running worker or a person is a *blocker*, not a poke ("Waiting is not resistance or completion"); gates capped at `MAX_GATE_ATTEMPTS = 5`, then poking is switched off with a notice | `followup.rs:25`, `:266-440` |
| jcode, overnight | Progress = a fingerprint of event count, task counts, message count, review-notes mtime, validation files; `OVERNIGHT_STALL_LIMIT = 3` unchanged turns; one diagnostic poke ("Do not continue blindly. Diagnose why progress stalled"), then stop | `crates/jcode-tui/src/tui/app/commands_overnight.rs:11,348,485,497-517` |
| Claude Code, Stop hook | Hook may return `decision: block` with a reason; capped at 8 consecutive continuations, reset by a tool call; the hook input lists running `background_tasks` and `session_crons` | <https://code.claude.com/docs/en/hooks> (Stop) |
| Claude Code, /goal | A separate small model judges the condition from the transcript after every turn (met / not met / impossible); no tool use for several turns stops the loop; background work defers evaluation; check-in at 30 min, then doubling to 4x; at most 3 idle check-ins per goal between user prompts; 3 automatic retries then pause | <https://code.claude.com/docs/en/goal> |
| Codex goal | On thread idle it starts a continuation turn; the prompt makes the model classify its last turn as progress, *verified wait* (a handle confirmed live now) or no progress; status restatements and unexecuted plans are no progress; `blocked` only after the same blocker three turns in a row; a turn error blocks the goal so it cannot loop on tokens | `continuation.md`; `ext/goal/src/extension.rs:186,~440`, `runtime.rs:324,443` |
| OpenHands | `StuckDetector` over the last 20 events: same action and observation 4x, same action and error 3x, monologue 3x, alternating patterns; the error case gets one nudge ("try a different approach"), otherwise status STUCK and stop | `openhands-sdk/openhands/sdk/conversation/stuck_detector.py`, `types.py:245-252`, `impl/local_conversation.py:987` |
| Cline SDK | identical tool call: soft warning at 3, hard escalation at 5; `maxConsecutiveMistakes` calls a host hook that answers continue-with-guidance or stop | `sdk/packages/core/src/runtime/safety/loop-detection.ts:113`, `mistake-tracker.ts`, `shared/src/agents/types.ts:230` |
| opencode | `doom_loop` permission: asks when the same tool call repeats 3 times with identical input; agent `steps` cap | `services/site/src/docs/v1/content/agents.mdx:461`, `packages/core/src/v1/config/agent.ts:34` |
| aider | lint and test output is fed back as the next message, at most `max_reflections = 3` | `aider/coders/base_coder.py:101,939,1606,1622` |
| Claude Squad | "Idle" is a changed-or-not hash of the tmux pane each tick, plus string matches for permission prompts; `AutoYes` presses Enter | `session/tmux/tmux.go:246-266`, `app/app.go:247` |
| Vibe Kanban | A *person* queues a follow-up that is sent when the run ends; I found no automatic poke (grepped; did not read all of `container.rs`) | `crates/services/src/services/queued_message.rs` |
| T3 Code | Usage-limit auto-resume sends "Continue where you left off."; scheduled tasks (interval or fixed time, minimum 60 s); the scheduler keeps an event-invalidated "next due" hint so idle ticks do no work, with a 10 min backstop. No stall or poke logic (grep for stall/stuck/nudge/watchdog in `apps/server/src`, `packages/*/src` found none) | `orchestration-v2/usageLimitRecovery.ts:70`, `scheduling/DueHint.ts`, `packages/contracts/src/scheduledTask.ts` |

**The wake that never comes.** A Cursor user running Grok Bot reports the failure hug's h31csj fixes:
a background shell exits, the owning chat is not woken. Of about 111 waits sampled in a day, 61 ok,
44 missed, 5 late (over 5 minutes with no wake); their remedy is a reconcile comparing the terminal's
`ended_at` with the wake. <https://forum.cursor.com/t/grok-bot-local-execution-background-shell-exits-but-agent-chat-often-not-woken-silent-miss/176625>
(one reporter, one day: a symptom, not a rate.)

**Long-running loops (Grok bot style).** *Not read, search summary only:* a "forever mode" repo
describes `GOAL.md` (done test, stop rules, budget), `STATE.md`, short runs, a checker bot and a 3 h
sleep between runs. <https://github.com/stoyanovvK/grokbot-forever-mode>. It matches the pattern
Anthropic and Muse describe: short sessions, state in files, a done test written first.

## What the tools agree on (we infer)

1. **A stop is judged, not trusted.** Claude Code `/goal`, Codex's audit, Factory's validators,
   jcode's gates: someone other than the agent, or a prompt forcing it to audit, decides "done".
2. **Waiting must be a handle that is live.** Codex counts a wait only if the handle is confirmed
   live now; jcode treats a running task as a blocker; Claude Code hands the Stop hook the list of
   background tasks. A wait nobody checks is a stall (Cursor report).
3. **Every poke has a budget and a reset.** 2 (Herder), 3 (Codex blocked, overnight, OpenHands,
   opencode, aider), 5 (jcode gates, Cline hard), 8 (Claude Code). It resets on progress (a tool
   call; a changed fingerprint). No tool found uses minutes as the cap except the check-ins in
   Claude Code (30 min, doubling).
4. **Past the budget a person is told.** jcode prints "we stopped poking"; Claude Code returns the
   turn with the goal still set; OpenHands sets STUCK. hug's h31csj notice is the same move.
5. **Progress is measured from state, not from words.** jcode's fingerprint, Codex's "changes
   authoritative state". hug has this state: notes, ticked checks, commits, CI runs, messages.

## Per hug task: copy, change, cut

**h31csj (idle notice, CI wake)**
- Copy Herder's idempotence: one prompt per (PR, head commit, reason), recomputed from the record so a
  restart repeats nothing. h31csj's marker file plus one message per episode is the same idea; key the
  CI wake on (run id, conclusion) as Herder keys on head commit. (`prs/mod.rs` Follow-ups.)
- Change: add a *reconcile*. The Cursor report says events alone lose wakes. The 30 s watcher already
  polls; make it also compare "run ended" with "wake delivered" and say so when they differ.
- Copy Claude Code's check-in backoff only if idle notices must repeat; h31csj tells once, which is
  simpler and matches Herder's "left to a user".
- Already known gap: MCP `task_update wait` has no `ci` field (crab's AMEND).

**xkc80k (turn-end poke from checks)**
- Copy jcode's structure: waits suppress the poke, open checks cause it, a gate budget then a
  notice (`followup.rs:266-440`).
- **Change the cap: the "3 per unchanged state" in the task text is not in jcode's todo policy**
  (`followup.rs` resets its counters on every poke); it is overnight mode's `OVERNIGHT_STALL_LIMIT`
  (`commands_overnight.rs:11`). Pick the number from this survey's range; suggest 2 to 3 unchanged
  turn ends, reset by any new note, tick or commit. That is my inference; it is a setting.
- Copy Herder's poke wording: "Report its status in a sentence or two, then go on. If it is done,
  start your reply with Done"; and Codex's classification (progress / verified wait / none) as the
  poke text, so a restated status counts as no progress.
- Copy Herder's carve-out: never poke a session that is mid-turn; only list it.
- Cut: jcode's confidence-spike and long-session gates (`lib.rs:27`); they need a confidence field
  hug does not have.

**xccnmp (per-task timer)**
- Copy T3's DueHint idea: remember the next due time, invalidate on write, so an idle watcher does
  no work (`scheduling/DueHint.ts`); and its 60 s minimum interval (`scheduledTask.ts`) to bound cost.
- Copy Claude Code: the turn-end policy must *see* timers. Its Stop input carries `session_crons`;
  hug's xkc80k should treat a pending timer as a recorded wait.
- Cut `--every` as the task already says.

**tcarja (hug land)**
- Copy Herder's CI follow-up: a failing run names the checks (`FollowUpReason::CiFailed`); the land
  note should name the failing job, which tcarja already specifies.
- Copy aider's bound: test output goes back to the author, at most 3 rounds, then a person
  (`base_coder.py:101`).
- Copy Factory: the one who lands is not the one who wrote it; hug's reviewer APPROVE gate is that.

## New task ideas, each tied to a finding

1. **Family check before review.** `hug task done`/review asks for a note line "siblings searched:
   COMMAND, N hits, M fixed". Finding: only Hermes' class-level prompt and Factory's black-box
   validators push beyond the instance; hug can add the check cheaply to the architect's review
   template. (Our inference.)
2. **Acceptance before code, by someone else.** Factory writes the validation contract before the
   features. hug's design note ("tests that must fail first") is this; make `--accept` checks that
   the engineer may not reword, only tick (Anthropic: only the `passes` field is editable).
3. **Poke and wake log with outcome** (g681hf check 3): Herder journals every follow-up and reads it
   back; hug needs the same record to tune the numbers.
4. **Reconcile pass in `hug team run`**: "task active, no turn for N min, no wait recorded, no
   notice sent": the Cursor failure, caught by state instead of by event.
5. **Turn-end wake for a failed CI run that names the job** (Herder `CiFailed`), so a member sees red
   without polling.

## Other findings for jhf

- Herder's stall prompting is **off by default** (`stall_after_secs = 0`, `config.rs:124`): the
  authors treat unprompted nudging as opt-in. A sample config sets 900 s (`config.rs:3395`).
- Claude Code's `/goal` judge runs on a separate small model that sees only the transcript and
  cannot run commands (`/goal` doc, "Write an effective condition"): a done test must be something
  the agent's own output can show. hug's evidence-in-notes rule is the same constraint.
- Factory reports its mission sessions: median about 2 h, 37% over 4 h (<https://factory.com/news/missions>,
  search summary, page not read in full).
- Claude Code check-ins stop after 3 idle ones per goal "until you send another prompt"
  (<https://code.claude.com/docs/en/goal>): even the vendor caps unattended nagging.
- Hermes spends a model call after every turn on its review fork (`background_review.py`); hug's
  rule is no model calls at read time, so this would be a write-time cost decision for you.

## Not checked

goose, Amp, Cursor background agents, Muse's harness itself (only its cookbook page), the Hermes
repo beyond the one file, `bot-keepalive`, Devin's internal supervision (only its user guide),
Factory beyond the architecture page. Herder's `max_stall_nudges` default is from its config doc
comment, not from the `Default` impl. No harness was run; every claim is from source or docs.
