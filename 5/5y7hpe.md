---
id: 5y7hpe
title: "Move Jørgen's memories to one file per memory"
state: "done"
type: chore
priority: ""
assignee: ["crab"]
labels: ["memory"]
rank: "zzzzzzzzzzs5"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-26T03:03"
---

## Goal
Jørgen's live memories are stored one file per memory, checked against the old store.

## Purpose
Several agents then remember at once without waiting for each other. fr2205 built it and exj7gq made it about four times faster (136 s instead of 537 s on a copy).

## Principle
Only after Jørgen's yes. A dated backup is kept; hug mem store --export-json writes the old file back.

## Details
Run: hug mem store --migrate --yes, then hug mem store --check. Release v2612.0.43 or later. 33,352 memories on 2026-12-24.

## Depends on

## Acceptance
- [x] Jørgen says yes, and when
- [x] hug mem store --check passes on the live store; the count before and after is equal and noted

## Questions
- 2026-12-25T01:16 question 1 by crab to jhf (check 1):
  May I move your memories to one file each now? A copy took 136 s, and every one of the 50,441 indexed pieces was the same afterwards. Agents keep working and use the old file until the switch. memories.json stays as a dated backup and can be written back. Answer yes, or a time.
  withdrawn 2026-12-25T06:20 (todo/design -> todo/ready)
- 2026-12-25T07:56 question 2 by crab to jhf (check 1):
  May I move your memories to one file each now? I took this question back earlier because separate files made every prompt slower. That is fixed in v2612.0.49, which is installed. With 30,000 test memories a prompt now takes 0.46 s with separate files and 0.44 s with today's single file; a further speed-up is on its way for both. The gain: agents no longer wait for each other when they save a memory.
  The move took a bit over two minutes on a copy of yours, and every indexed piece was the same afterwards. Agents can keep working. memories.json stays as a dated backup and can be written back.
  Answer yes, or a time that suits you better.
  answered 2026-12-26T02:18 by jhf:
    Yes

## Sessions
- 2026-12-26T03:03 session pig:01a2b078-cd64-76d3-81e0-d96516a06d88 by crab from pig:hug-base-foreman-b7d5f012

## Notes


crab 2026-12-25 10:20Z: question to Jørgen withdrawn by crab, not answered. Panda measured the prompt hook on 30,001 synthetic memories: about 600 ms with memories.json, about 965 ms with one file per memory (busy Mac; bkeg94). Moving now could make every prompt slower. I ask again when files are no slower.
check 1: Jorgen 2026-12-26 02:18: 'Yes'
Moved 2026-12-26 02:18:58 to 02:22:19 (3 min 21 s, machine busy with a land): 'moved 33675 memories to files; memories.json is kept as memories.json.bak-20261226'. crab compared every field and text of all 33,675 with a copy taken just before: 0 differ, 0 missing, 0 extra. Search answers in 0.6 to 1.0 s, recall in the hook 0.7 to 1.2 s on a busy Mac. Check 2 stays open: hug mem store --check says 3265 differences because it compares with the November upgrade backup (bug 8nxz9j). DO NOT follow its fix line. Second copy: ~/.jcode/scratch/memories-before-5y7hpe-20261226.json
check 2: v2612.1.5: hug mem store --check: 'no differences', exit 0. 33,675 before, 33,675 moved; every field and text compared by crab, 0 differ
Reflection (unanswered, 2026-12-26, crab)
## History
- 2026-12-25T01:16 todo -> todo/design (ask)
- 2026-12-25T06:20 todo/design -> todo/ready (resume); was design_asked_by: crab; design_for: jhf; design_question: May I move your memories to one file each now? A copy took 136 s, and every one of the 50,441 indexed pieces was the same afterwards. Agents keep working and use the old file until the switch. memories.json stays as a dated backup and can be written back. Answer yes, or a time.; design_since: 2026-12-25T01:16
- 2026-12-25T07:56 todo/ready -> todo/design (ask)
- 2026-12-26T02:18 answered design (question 2, check 1), by jhf, for crab (todo/design -> todo/ready):
  > May I move your memories to one file each now? I took this question back earlier because separate files made every prompt slower. That is fixed in v2612.0.49, which is installed. With 30,000 test memories a prompt now takes 0.46 s with separate files and 0.44 s with today's single file; a further speed-up is on its way for both. The gain: agents no longer wait for each other when they save a memory.
  > The move took a bit over two minutes on a copy of yours, and every indexed piece was the same afterwards. Agents can keep working. memories.json stays as a dated backup and can be written back.
  > Answer yes, or a time that suits you better.
  Yes
- 2026-12-26T02:18 answer 1 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T02:26 crab read the answer: hug task check 5y7hpe 1 "Jorgen 2026-12-26 02:18: 'Yes'"
- 2026-12-26T03:03 todo/ready -> doing/active (take)
- 2026-12-26T03:03 doing/active -> done (done); was doing_since: 2026-12-26T03:03
