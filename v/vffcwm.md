---
id: vffcwm
title: "Survey how other agent harnesses poke, supervise and gate quality"
state: "done"
type: "feature"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzd"
created: 2026-12-20
updated: 2026-12-20
parent: "g681hf"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["duck","crab"]
done_at: "2026-12-20T12:29"
done_release: "v2612.0.11"
---

## Goal
A cited survey of how other harnesses keep agents working and raise output quality, with what hug should copy

## Purpose
jhf: before building xkc80k and xccnmp, learn what T3 Code, Herder and other open and closed harnesses found sensible

## Principle
Read source and written docs, cite file paths, URLs and commits; separate what a tool does from what we infer; no code changes

## Details
Open source: T3 Code, Herder, jcode (jcode-todo-policy followup.rs), OpenHands, Claude Squad, Vibe Kanban, Aider, Cline/Roo, Codex CLI, opencode, Goose, and others found. Closed: Devin, Cursor background agents, Claude Code hooks, Factory, Amp, anything written up. Topics: turn-end pokes and their limits, idle/stall detection, waiting on CI, evidence for done, review gates, reviewer separation, retries and loop caps, timers. Write docs/research/harness-supervision.md.

## Depends on

## Acceptance
- [x] docs/research/harness-supervision.md covers at least 10 harnesses, each claim with a source link or file path
- [x] a closing section lists, per hug task (h31csj, xkc80k, xccnmp, tcarja), what to copy or change, and new task ideas, each tied to a cited finding
- [x] @crab: crab has read it and filed or amended tasks from it

## Notes

architect: picked by hug team run. Rulings: research only, no code. Use web search and fetch; clone repos shallow under $TMPDIR, never into this repo. Keep it to one doc, cited. Commit the doc on a branch vffcwm and push it; tick checks 1-2 with evidence and stop; after crab's APPROVE run hug task done yourself.


jhf 16:25, scope widened and made central: the main question is what kind of interaction makes long-running agents run better. Study long-running agents too (Muse, Grok bots, Hermes, and similar) as well as coding harnesses. Three failure modes to explain, each with what the harness does about it: (1) losing focus, (2) running down one path without seeing the hole (tunnel vision, fixing the instance and not the family), (3) stalling. Lead the doc with these three; the per-tool list supports them.
jhf 16:25: anything else worth showing jhf goes in a last section 'Other findings for jhf', short, each with its source.
duck HANDOVER (research gathered, doc NOT yet written; worktree /Users/jhf/Projects/hug/.hug/wt/duck-vffcwm at cabc6f9df, clean). Clones (shallow, outside repo): $TMPDIR/duck = /Users/jhf/.jcode/scratch/duck: jcode 7b57c63, herder 8f785fb, codex ad29dc1, t3code 19ef31b7, oh-sdk(OpenHands software-agent-sdk) 63e73d8, aider 5dc9490, cline 9989d14, opencode a1e41091, claude-squad 070eb93, vibe-kanban 09576b3; goose+hermes clones were still running (clone.log; retry if dirs empty).
FINDINGS (path:line at those SHAs; all read by me):
- jcode: crates/jcode-todo-policy/src/followup.rs: decide_after_turn :266; waiting todos (user auth, running worker, running background task) are blockers not pokes :301-322, 'Waiting is not resistance' :330; MAX_GATE_ATTEMPTS=5 :25, when exhausted arms off + notice 'we stopped poking' :~440; long-session review message lib.rs:27 ('Re-read the request. Update the plan... Correct anything stale or overstated'); final-response handoff lib.rs:413. CORRECTION to xkc80k text: followup.rs has NO 'max 3 pokes per unchanged state' for incomplete todos (poke_incomplete resets counters). The 3 is overnight mode: crates/jcode-tui/src/tui/app/commands_overnight.rs:11 OVERNIGHT_STALL_LIMIT=3, ERROR_LIMIT=2; progress = fingerprint of {events_len, task counts, session_message_count, review_notes_mtime, validation_files} :497-517, stall -> one diagnostic poke 'Do not continue blindly. Diagnose why progress stalled' :485 then stop :348.
- herder (herder-sh/herder): crates/herder-daemon/src/stalls.rs:1-25 doc: idle session with unfinished work (no PR, or open PR with no checks running) gets ONE prompt 'You stopped before your work looks finished. Report its status in a sentence or two, then go on... start your reply with "Done"' (:PROMPT), max_stall_nudges between two user prompts (default 2, config.rs:125 doc; stall_after_secs default 0=off, config.rs:124), counted from the journal so restart sends no more; running with no event for stall_after is never prompted (may be long tool call), only logged and listed (Stalls::stuck); children of a task left alone; 'Done' first word ends it. CI wake: crates/herder-daemon/src/prs/mod.rs 'Follow-ups': idle session prompted when its PR checks fail/pass/conflict/changes requested; at most one per PR, head commit and reason; delivered once idle if it came mid-turn; read back from journal. ETag conditional polls (304 free), fast poll while checks run.
- codex: codex-rs/ext/goal/templates/goals/continuation.md: no-progress check (progress / verified wait with a LIVE handle / no progress; status restatements and unexecuted plans are no progress), Fidelity (do not substitute narrower/easier solution because it passes tests), Completion audit (derive requirements, evidence per item, uncertain = not achieved), Blocked audit (only after same blocker 3 consecutive turns), budget_limit.md (wrap up). Runtime: ext/goal/src/extension.rs:186 on_thread_idle -> runtime.rs:443 continue_if_idle; turn error -> goal Blocked to stop token loops (extension.rs:~440, runtime.rs:324).
- Claude Code (https://code.claude.com/docs/en/hooks, /goal): Stop hook decision block+reason keeps it going; stop_hook_active; 8-consecutive-continuation cap reset by a tool call (CLAUDE_CODE_STOP_HOOK_BLOCK_CAP); Stop input carries background_tasks and session_crons; TaskCompleted hook can keep a task open; TeammateIdle hook. /goal = prompt Stop hook judged by a separate small model that reads only the transcript: not met/met/impossible; no tool use for several turns stops the loop; background work defers evaluation; check-in at 30 min, then x2 up to 4x (CLAUDE_CODE_GOAL_CHECKIN_MINUTES), max 3 idle check-ins per goal between prompts; 3 auto retries then pause; unfixable errors clear the goal.
- OpenHands: software-agent-sdk openhands-sdk/openhands/sdk/conversation/stuck_detector.py: 5 scenarios, thresholds action_observation 4, action_error 3, monologue 3 (types.py:245-252), scans last 20 events; local_conversation.py:987 _check_stuck_or_nudge: nudge ONCE on an action-error streak ('failed validation N times... try a different approach'), else status STUCK and stop.
- Cline: sdk/packages/core/src/runtime/safety/loop-detection.ts:113 soft 3 / hard 5 identical calls; mistake-tracker.ts maxConsecutiveMistakes; hook onConsecutiveMistakeLimitReached returns continue+guidance or stop (shared/src/agents/types.ts:230).
- opencode: docs services/site/src/docs/v1/content/agents.mdx:461 + permission.ts:27 'doom_loop' permission, triggers when the same tool call repeats 3x with identical input; agent 'steps' cap packages/core/src/v1/config/agent.ts:34.
- aider: aider/coders/base_coder.py:101 max_reflections=3; lint/test output fed back as reflected_message :1606,:1622; stops 'Only 3 reflections allowed' :939.
- Claude Squad: session/tmux/tmux.go:246 HasUpdated = hash of tmux pane changed since last tick, plus string match for permission prompts; app/app.go:247 AutoYes taps Enter. Idle = screen unchanged (a heuristic, no task knowledge).
- Vibe Kanban: crates/services/src/services/queued_message.rs: HUMAN queues a follow-up message that is sent when the run ends; no automatic poke found (I grepped, did not read all of container.rs).
- T3 Code: apps/server/src/orchestration-v2/usageLimitRecovery.ts:70 auto-resume sends 'Continue where you left off.' (UsageLimitRecoveryWorker.ts); scheduling/DueHint.ts: event-invalidated 'next due' hint so idle ticks skip work, 10 min backstop; packages/contracts/src/scheduledTask.ts: MIN_SCHEDULED_TASK_INTERVAL_MS=60_000, interval or fixed_time schedules. No stall/poke logic found (grep stall|stuck|nudge|watchdog in apps/server/src packages/*/src: none).
- Factory Missions https://factory.com/news/missions-architecture : single agent loses focus as context grows; adversarial context: implementer is worse at judging its own work -> independent validators that only surface issues; validation contract written BEFORE features; externalized state (feature list, notes); fresh agents per feature; orchestrator does not drive validation directly. Median mission ~2 h, 37% >4 h (factory.com/news/missions).
- Devin https://docs.devin.ai/essential-guidelines/instructing-devin-effectively : stuck without clear path/too many interpretations; set checkpoints, one session per verifiable sub-task, report back at each; define success criteria; test own work.
- Cursor forum https://forum.cursor.com/t/grok-bot-local-execution-background-shell-exits-but-agent-chat-often-not-woken-silent-miss/176625 : same failure as h31csj: background shell exits, owning chat not woken: ~111 waits sampled, ok 61 / miss 44 / late 5 (>5 min no wake), reporter's workaround is a reconcile comparing terminal ended_at vs wake. Lesson: a wake needs a reconcile, not only an event.
- Anthropic https://www.anthropic.com/research/effective-harnesses-for-long-running-agents (fetched, not yet read: responseId mxw2ma5vh89met urlIndex 2; Muse context mgmt urlIndex 3; Hermes background_review.py urlIndex 4). Grok-bot loops: https://github.com/stoyanovvK/grokbot-forever-mode (GOAL.md done test + stop rules + budget; STATE.md; short runs; checker bot; sleeps 3 h), https://github.com/realTaki/bot-keepalive (not read). Hermes: github.com/NousResearch/hermes-agent agent/background_review.py (periodic nudges, background review). Muse: https://dev.meta.ai/docs/cookbook/multi-turn-context-management.
NOT YET DONE: read Anthropic/Muse/Hermes/grokbot sources; goose, Amp, Cursor background agents; write docs/research/harness-supervision.md leading with the 3 failure modes (focus, tunnel vision/fix the family, stall), per-harness section, closing per-task (h31csj xkc80k xccnmp tcarja) copy/change list, 'Other findings for jhf'; commit with Model: line, push vffcwm; tick checks 1-2.
check 1: 90baaf4ed docs/research/harness-supervision.md: 15 harnesses (jcode, Herder, Codex, Claude Code, OpenHands, Cline, opencode, aider, Claude Squad, Vibe Kanban, T3 Code, Factory, Devin, Hermes, Muse) plus a Cursor forum report, each claim with path@commit or URL; unread sources marked
check 2: same SHA: section 'Per hug task: copy, change, cut' covers h31csj, xkc80k, xccnmp, tcarja, then 5 new task ideas and 'Other findings for jhf', each tied to a cited finding; corrects xkc80k's '3 per unchanged state' (jcode overnight, commands_overnight.rs:11)
check 3: crab read docs/research/harness-supervision.md (90baaf4e), spot-checked 4 jcode citations; rulings noted on xkc80k (cap 2, no mid-turn poke, waits block, classify-turn text) and xccnmp (due hint, 60 s); new d4tcja (family line in reviews), e0e5jc (red CI wake names jobs); tm86js (handover restart) filed from the same stall pattern
crab: duck stopped ($1.00 for the survey per the pig footer); session killed. Doc lands with a date fix as crab-vffcwm after h31csj.
crab: doc on main 2d8882f0495d2c4bd8fbb7f42375678740dfc1b4 (CI 50655008902).
landed 4b3e1c3 on main 2026-12-20: docs/research: survey date is 2026-12-20 (vffcwm)
shipped in v2612.0.11 (4b3e1c3)
Reflection (open, 2026-12-20, crab): Members' handover rule ('stop at about 100k tokens') made duck stop before writing the doc; tm86js covers the restart.
## History
- 2026-12-20T11:25 todo -> doing/active (take)
- 2026-12-20T11:40 doing/active -> doing/review (review: duck ticked the last own check)
- 2026-12-20T11:40 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T11:40 review 1 acknowledged by crab
- 2026-12-20T11:41 answered review, by crab, for duck (doing/review -> doing/active):
  > review by crab
  APPROVE 90baaf4e. Cited, separates does from infers, leads with the three failure modes, and the per-task section is usable. Spot-checked in ~/Projects/jcode: MAX_GATE_ATTEMPTS = 5 (followup.rs:26), OVERNIGHT_STALL_LIMIT = 3 (commands_overnight.rs:11), the long-session review text (lib.rs:25), 'Waiting is not resistance' (followup.rs:304): all hold. One nit I fix when landing: the date line says 2026-12-21. crab lands the doc and does check 3. You are done, thank you: stop now, no hug task done.
- 2026-12-20T11:41 answer 1 delivered to duck (01a29445-bbb9-74b0-970d-c2f1eb9e1169): hug's PiG extension, pid 12639
- 2026-12-20T11:42 handed to crab: duck's session went silent (last seen 2026-12-12 07:35)
- 2026-12-20T12:29 doing/active -> done (done, by release v2612.0.11: every check holds); was doing_since: 2026-12-20T11:25
