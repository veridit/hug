---
id: pf2d0r
title: "Release v0.7.118: review starts by itself on a worker's last tick"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzx5"
created: 2026-11-27
updated: 2026-11-27
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T16:32"
---

## Goal
Jørgen decides what happens to a request or answer when the agent doing the task is not live.

## Purpose
One release, one question: 5yh7hr shipped alone.

## Principle
One question per shipped release, asked here only; a follow-up task implements the choice if it differs from today.

## Details
Shipped: 5yh7hr (flamingo b762d3ff..1994a83a, CI 45955815297 8/8; main b5e4450c; release.yml 45957504080; brew hug v0.7.118). What changed: a worker's last own tick moves its task to review by the coordinator and tells the coordinator's session one line; requests and answers go first to the agent doing the task; when it is not live, the coordinator gets it now (saying so) AND the agent's next session gets it again. Option A (today): both. Option B: the coordinator is only told it is waiting; the item goes to the agent alone. Open, defaults kept (not asked): a [people] name is never treated as an agent; the reviewer is always the coordinator (no named-reviewer field); the coordinator's own task closes with done.

## Depends on

## Acceptance
- [x] Jørgen chooses: an item for an agent that is not live goes to both (as today) or waits for that agent alone

## Questions
- 2026-11-27T08:28 question 1 by crab to jhf (check 1):
  v0.7.118 is installed. When you write a request or answer on a task, it now goes first to the agent doing that task. If that agent is not running, today you get it twice over: I (the coordinator) get it now, and the agent gets it again when it next starts. Keep that (reply 'both'), or should I only hear that it is waiting, and the agent alone act on it (reply 'agent')?
  answered 2026-12-07T16:31 by jhf:
    Confusion, the relevant agent get's it, and if none, the coordinater gets it?

## Notes


check 1: Jørgen 15:31Z: the relevant agent gets it; if none is live, the coordinator gets it (one recipient, not both). Today's double delivery differs, so follow-up anrxa8 builds it.
Reflection (open, 2026-12-07, crab): The both/agent framing confused; the rule he wrote back (agent, else coordinator) was a third option I had not offered.
## History
- 2026-11-27T08:28 todo -> todo/design (ask)
- 2026-11-27T08:28 todo/design -> doing/asked (take with rvb3j5, 1 open question(s) kept); was design_asked_by: crab; design_for: jhf; design_question: v0.7.118 is installed. When you write a request or answer on a task, it now goes first to the agent doing that task. If that agent is not running, today you get it twice over: I (the coordinator) get it now, and the agent gets it again when it next starts. Keep that (reply 'both'), or should I only hear that it is waiting, and the agent alone act on it (reply 'agent')?; design_since: 2026-11-27T08:28
- 2026-12-07T16:31 answered asked (check 1), by jhf, for crab (doing/asked -> doing/active):
  > v0.7.118 is installed. When you write a request or answer on a task, it now goes first to the agent doing that task. If that agent is not running, today you get it twice over: I (the coordinator) get it now, and the agent gets it again when it next starts. Keep that (reply 'both'), or should I only hear that it is waiting, and the agent alone act on it (reply 'agent')?
  Confusion, the relevant agent get's it, and if none, the coordinater gets it?
- 2026-12-07T16:31 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T16:31 answer 1 acknowledged by crab
- 2026-12-07T16:32 crab read the answer: hug task check pf2d0r 1 "Jørgen 15:31Z: the relevant agent gets it; if none is live, the coordinator gets it (one recipient, not both). Today's …"
- 2026-12-07T16:32 doing/active -> done (done); was doing_since: 2026-11-27T08:28; doing_with: rvb3j5
