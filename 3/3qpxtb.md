---
id: 3qpxtb
title: "An approval cannot be withdrawn: answer on a landing task names no way"
state: "done"
type: bug
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzy"
created: 2026-12-26
updated: 2026-12-26
budget: "4.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
done_at: "2026-12-26T06:25"
done_release: "v2612.1.7"
---

## Goal
A reviewer who finds a fault after approving takes the approval back in one command

## Purpose
On 26 December crab's AMEND on gjkmzc was refused while it stood in landing, and the holder waited for a text that never came

## Principle
An answer that opens with AMEND from the reviewer who approved puts the task back with the holder and stops a land that has not pushed to main. Anyone else is told the way

## Details
Seen: hug task answer gjkmzc 'AMEND ...' on doing/landing: 'asks nobody: no open question on gjkmzc, its stage is not design, asked or review / fix: hug task show gjkmzc'. What worked: hug task review gjkmzc --by crab, then the answer again. The smallest step is a fix line that says just that. hug land re-reads the approval before it pushes?: check that it stops when it was withdrawn during the run.

## Depends on

## Acceptance
- [x] Test: answer 'AMEND ...' on a landing task by its reviewer is written and the task is active again, or the refusal's fix line is a command that leads there
- [x] Test: hug land does not push to main when the approval was withdrawn while CI ran

## Sessions
- 2026-12-26T05:17 session pig:01a2b115-e10b-762f-9d8c-70661dd8449c by panda from pig:hug-base-engineer-2c83667d

## Reviews
- 2026-12-26T05:27 review 1 by crab: approve d74fadc320bc1c2feda2e99c522bd2d3ea6e980d, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Notes


check 1: land_3qpxtb_test.go: TestAmendAfterApprovalOnALandingTaskIsWritten (approver's 'AMEND ...' on landing exits 0, stage active, land then stops for want of APPROVE) and TestAnswerOnALandingTaskNamesTheWay (other person or non-AMEND refused with 'fix: hug task review ID --by NAME', stage stays landing). Red first: exit 2 / fix line lacking. Mutants: drop approver check or AMEND check fail the second test.
check 2: TestLandStopsWhenTheApprovalWasWithdrawnDuringCI: review+AMEND during the first CI wait; land exits non-zero ('approval ... taken back while CI ran'), main unchanged. Red first: exit 0. Mutant approvalsStand off fails it. Env.Review in land.go, wired in cli/land.go.
panda: built at d74fadc320bc1c2feda2e99c522bd2d3ea6e980d (branch 3qpxtb from 9bdecc440 + main, pushed). answer.go: on doing/landing the approver's AMEND runs Review then the answer; others get fix 'hug task review ID --by WHO'. land.go approvalsStand before the push in promote; unreadable board = not blocked. Ran: land, task whole; cli -run Land|Answer|Review|Amend|Landing (333 s) ok. changelog.d/3qpxtb.md. No && in new fix lines.
hug land (crab): step: replayed d74fadc320bc1c2feda2e99c522bd2d3ea6e980d as ed63e74b420ad9de430d2382f814899da3c88a74 onto origin/main 153a24abe252b9d3359e3711a4fd0c6a3a3159f2
hug land (crab): step: pushed ed63e74b420ad9de430d2382f814899da3c88a74 to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-land
hug land (crab): step: CI run 51929578271 on ed63e74b420ad9de430d2382f814899da3c88a74
hug land (crab): step: local green ed63e74b420ad9de430d2382f814899da3c88a74 extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb: CI run 51929578271 is red: test (windows 4/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb   (a red job is never rerun)
hug land (crab): step: replayed d74fadc320bc1c2feda2e99c522bd2d3ea6e980d as 2cf1fdf7fab3561a306aaa0cc4b90c4451aba602 onto origin/main 2f84f368548423c13c51c761b7a2b5a27e6d64a0
hug land (crab): step: pushed f054aaddc046fa6aa012a196797fd879c10f622e to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-tyc8f8-land
hug land (crab): step: CI run 51931017819 on f054aaddc046fa6aa012a196797fd879c10f622e
hug land (crab): step: local green f054aaddc046fa6aa012a196797fd879c10f622e extras
hug land (crab): not landed: batch 6729a8, gjkmzc, zg8hme, 29zwey, 3qpxtb, tyc8f8: CI run 51931017819 is red: test (windows 7/8)=failure; main unchanged
fix: fix the defect on the branch of 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8, push it, then hug land 6729a8 gjkmzc zg8hme 29zwey 3qpxtb tyc8f8   (a red job is never rerun)
hug land (crab): step: replayed d74fadc320bc1c2feda2e99c522bd2d3ea6e980d as e053774a1f2faa737705b10e6ed9d47ad925e8e8 onto origin/main 3ec7d226ea03674d7e74ea4ed120bd923fc86280
hug land (crab): step: pushed e053774a1f2faa737705b10e6ed9d47ad925e8e8 to ci/6729a8-gjkmzc-zg8hme-29zwey-3qpxtb-land
hug land (crab): step: CI run 51931818842 on e053774a1f2faa737705b10e6ed9d47ad925e8e8
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 extras
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 macos1
hug land (crab): step: local green e053774a1f2faa737705b10e6ed9d47ad925e8e8 macos2
landed 19dc784 on main 2026-12-26: red tests: AMEND on a landing task, the refusal's way, a withdrawn approval…
landed d74fadc on main 2026-12-26: hug task answer: the approver takes an approval back with AMEND; hug land…
landed e053774 on main 2026-12-26: Land 3qpxtb on main (3qpxtb)
hug land (crab): on main e053774a1f2faa737705b10e6ed9d47ad925e8e8 (CI RUN 51931818842, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.7 (19dc784)
Reflection (unanswered, 2026-12-26, crab)
## History
- 2026-12-26T05:17 todo -> doing/active (take)
- 2026-12-26T05:26 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-26T05:26 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:26 siblings asked
- 2026-12-26T05:26 siblings of "stage == \"\"" at d74fadc: 5 hits in 4 files, 2 of the files changed here; not changed: huginn/internal/cli/cli.go:3417, huginn/internal/task/answer.go:266, huginn/internal/task/moves.go:562, huginn/internal/tui/rows.go:77
- 2026-12-26T05:26 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:26 siblings of landing at d74fadc: 172 hits in 57 files, 9 of the files changed here; not changed: cmd/hug/_pigext/huginn/piginbox/widget.go:60, huginn/internal/cache/cache.go:26, huginn/internal/cli/deduce.go:119, huginn/internal/cli/land.go:232, huginn/internal/cli/plan.go:21 (+147 more)
- 2026-12-26T05:26 review 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T05:27 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE d74fadc320bc1c2feda2e99c522bd2d3ea6e980d. Read whole: only the approver's AMEND takes the approval back, everyone else is told the command, and the land re-reads each approval right before the push. Lands with the batch.
- 2026-12-26T05:27 answer 1 delivered to panda (01a2b115-e10b-762f-9d8c-70661dd8449c): hug's PiG extension, pid 24030
- 2026-12-26T06:25 doing/active -> done (done, by release v2612.1.7: every check holds); was doing_since: 2026-12-26T05:17
