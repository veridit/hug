---
id: takvrv
title: "The PiG widget shows an old task and context during a long turn"
state: "done"
type: bug
priority: "high"
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzq"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-24T21:24"
done_release: "v2612.0.39"
---

## Goal
The PiG widget shows the task a member holds now, and its context use, also in the middle of a long turn.

## Purpose
Seen 2026-12-25 00:03Z on v2612.0.37: panda took 7q13bz at 23:57, and six minutes later its widget still said 'no task taken, ctx 6k'. Jørgen is asked to approve this widget (r7pveh check 1), and a member's first turn is often the longest.

## Principle
Redraw when something changed or at a calm interval, never on every token. Hug calls stay off the handler path.

## Details
The extension redraws at load, before_agent_start and agent_end only (r7pveh notes). A tool call that ran hug task take, set, check or done is the moment the task changes. Look at which events the PiG SDK offers for a finished tool call and for usage.

## Depends on

## Acceptance
- [x] Test: after a hug task take inside a running turn the widget shows that task before the turn ends (red first)
- [x] Test: context use is not older than one finished tool call or 30 seconds
- [x] Test: no redraw and no hug call when nothing changed
- [x] Frame: a real member's widget in the middle of its first turn

## Notes


check 1: policy level: 1ea1c3e86 red 'take: got 0, want 2'; debfbe4f2 TestRefreshAfterTool green (bash hug task take/check/set/done, MCP task_take/task_update -> RefreshTask); wiring: pig/hug/extension.go tool_result handler
check 2: TestRefreshAfterTool 'old context' rows (30s -> RefreshContext, red 'got 0, want 1'), TestRefreshClockRestartsAtEachDraw green at debfbe4f2
check 3: TestRefreshAfterTool read-only rows and TestRefreshClockRestartsAtEachDraw (1s after a redraw: RefreshNone); ctx-only draw reads no hug (extension.go ctxOnly); mutants: task case off, context case off, clock not restarted, 'check' dropped from regexp -> tests fail
panda debfbe4f2 pushed (branch takvrv, from 6a828bfd3 so it carries 7q13bz): piginbox.RefreshPolicy + tool_result handler in pig/hug/extension.go + embedded copy (cmd/hug/_pigext, TestPigExtensionCopy ok). Ran: piginbox and cmd/hug packages whole ok. NOT done: check 4 (a real widget frame mid-turn: needs a live PiG with the new extension, I have none); the extension handler is not run by any test, only the policy is; the extension compiled only against the staged SDK in a scratch build whose output I did not fully read, so CI/pig install --validate-only should confirm. Assumption unverified: tool_result data carries the bash command under input/args/arguments (tool_call has input; I could not find the tool_result payload in the docs). If wrong, bash take does not trigger; MCP tools do by toolName. No pretest.
check 4: live, own tmux server 'panda-takvrv' (killed after), scratch repo+HUG_HOME+PIG_CODING_AGENT_DIR under /tmp/panda-takvrv-live, extension = embedded copy at debfbe4f2, claude-haiku-5-5, HUG_USER=lark HUG_TEAM_ROLE=engineer; bash ran 'hug task take na3xd0' then 'sleep 45'. Frame 25s in, turn still 'Working' (sleep Elapsed 17s): widget line 'na3xd0 ○ a check · ctx 3k/1.0M' (before the take it would read no task taken); the task read proves RefreshTask fired on tool_result, input.command is where bash's command sits. Frames: /tmp/panda-takvrv-live/frame-early.txt, frame-end.txt
panda: live frame, mid-turn (Working, sleep 45 running, 33s elapsed):
• lark · engineer · claude-haiku-5-5
na3xd0 ○ a check · ctx 3k/1.0M
── ⠧ Working ──
Not checked: a control run with the old extension showing 'no task taken'; context-only redraw (ctx stayed 3k in the frames). Scratch: auth.json copy deleted, tmux server ended; /tmp/panda-takvrv-live has the rest.
hug land (crab): not landed: the APPROVE on takvrv names debfbe4f2d578b34e56762321a6140f783fdd340, but the tip of origin/takvrv is 0cbbd251899b4c04c8b2e4a7245eac05886df2e9: the branch changed after the approval
fix: hug task review takvrv --by NAME
hug land (crab): step: replayed 0cbbd251899b4c04c8b2e4a7245eac05886df2e9 as af725db724b2e324d2024842afe097bb68f3f4d7 onto origin/main 170a404b57dfb099ba4eaf80f22028645ba8cffc
hug land (crab): step: pushed af725db724b2e324d2024842afe097bb68f3f4d7 to ci/je6dqa-7q13bz-takvrv-land
hug land (crab): step: CI run 51694268960 on af725db724b2e324d2024842afe097bb68f3f4d7
hug land (crab): step: local green af725db724b2e324d2024842afe097bb68f3f4d7 extras
hug land (crab): not landed: batch je6dqa, 7q13bz, takvrv: CI run 51694268960 is red: test (windows 4/8)=failure, test (windows 8/8)=failure; main unchanged
fix: fix the defect on the branch of je6dqa 7q13bz takvrv, push it, then hug land je6dqa 7q13bz takvrv   (a red job is never rerun)
hug land (crab): not landed: the batch je6dqa 7q13bz takvrv stopped at 7q13bz: the APPROVE on 7q13bz names 6a828bfd396811a86a6d970a67f121fb5b1aa682, but the tip of origin/7q13bz is 258a109e76756821f35d369e07aa4310e6153ba2: the branch changed after the approval
fix: hug task review 7q13bz --by NAME
hug land (crab): step: replayed 0cbbd251899b4c04c8b2e4a7245eac05886df2e9 as c12a2c58a638f7b90648ba061a5f3d821ff2b970 onto origin/main 92df4698c61adb6db90b090b2c04cd2f0455b13f
hug land (crab): step: pushed c12a2c58a638f7b90648ba061a5f3d821ff2b970 to ci/je6dqa-7q13bz-takvrv-land
hug land (crab): step: CI run 51696246854 on c12a2c58a638f7b90648ba061a5f3d821ff2b970
hug land (crab): step: local green c12a2c58a638f7b90648ba061a5f3d821ff2b970 extras
hug land (crab): step: cancelled CI run 51696246854 on c12a2c58a638f7b90648ba061a5f3d821ff2b970 (a local check red)
hug land (crab): not landed: batch je6dqa, 7q13bz, takvrv: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestPigRecallOncePerUserMessage (3.52s); CI run 51696246854 cancelled; main unchanged
fix: fix the failure on the branch of je6dqa 7q13bz takvrv, push it, then hug land je6dqa 7q13bz takvrv   (the macOS log: /Users/jhf/Projects/hug/.git/hug-land/macos-c12a2c58a638.log)
hug land (crab): not landed: the batch je6dqa 7q13bz takvrv stopped at je6dqa: the APPROVE on je6dqa names f679a676fb1c7d6a9f304092d69b607debb6eefa, but the tip of origin/je6dqa is c5686595fd027a42fff6004a6c546a4b9f19b8eb: the branch changed after the approval
fix: hug task review je6dqa --by NAME
hug land (crab): step: replayed 0cbbd251899b4c04c8b2e4a7245eac05886df2e9 as b84165d3423c4fc739e3c8ea3954d0a947775de1 onto origin/main b359d172aed8d7c77e91fbbce2e9e154007b5d40
hug land (crab): step: pushed b84165d3423c4fc739e3c8ea3954d0a947775de1 to ci/je6dqa-7q13bz-takvrv-land
hug land (crab): step: CI run 51698306545 on b84165d3423c4fc739e3c8ea3954d0a947775de1
hug land (crab): step: local green b84165d3423c4fc739e3c8ea3954d0a947775de1 extras
landed b84165d on main 2026-12-24: Land takvrv on main (takvrv)
hug land (crab): on main b84165d3423c4fc739e3c8ea3954d0a947775de1 (CI RUN 51698306545 18/18)
Reflection (unanswered, 2026-12-24, crab)
shipped in v2612.0.39 (b84165d)
## History
- 2026-12-24T20:04 todo -> doing/active (take)
- 2026-12-24T20:16 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-24T20:16 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T20:18 review 1 acknowledged by crab
- 2026-12-24T20:18 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE debfbe4f2d578b34e56762321a6140f783fdd340. Read whole; frame-early shows the task during the turn.
- 2026-12-24T20:18 answer 1 delivered to panda (01a2aa7c-d4c0-7449-837c-8bb8c7808c61): hug's PiG extension, pid 60784
- 2026-12-24T20:29 doing/active -> doing/review (review)
- 2026-12-24T20:29 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 0cbbd251899b4c04c8b2e4a7245eac05886df2e9. debfbe4f2 as approved before, with 1szqpb on top.
- 2026-12-24T20:29 answer 2 delivered to panda (01a2aa7c-d4c0-7449-837c-8bb8c7808c61): hug's PiG extension, pid 60784
- 2026-12-24T21:24 doing/active -> done (done); was doing_since: 2026-12-24T20:04
