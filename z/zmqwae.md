---
id: zmqwae
title: "Release v0.7.123: notifications reach the session's own jcode daemon and PiG"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzr"
created: 2026-12-07
updated: 2026-12-07
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-07T15:38"
---

## Goal
Jørgen confirms on his machine that hug's notifications reach this jcode crab and a PiG session, and says how the PiG extension gets loaded.

## Purpose
1n8qd7 shipped in v0.7.123 (main 7cacd151, release.yml 47713903261); the PiG extension is loaded by hand today with pig -e <repo>/pig/hug.

## Principle
Automatic over configured, and never change Jørgen's PiG setup without his yes.

## Details
Worker kitten's question: should hug load the PiG extension for him (hug apps running pig install of hug's pig/hug), or will he load it himself with pig -e? brew ships the hug binary only, so the extension source is in the repo today.

## Depends on

## Acceptance
- [x] Jørgen answers: hug apps installs the PiG extension, or he loads it himself

## Questions
- 2026-12-07T00:11 question 1 by crab to jhf (check 1):
  Should hug apps install the PiG extension for you (pig install of hug's pig/hug), or will you load it yourself with pig -e?
  answered 2026-12-07T15:35 by jhf:
    Jørgen 2026-12-07 14:35Z: yes, hug apps should also install the PiG extension when applicable.

## Notes


check 1: Jørgen 14:35Z: yes, hug apps installs it when pig is present (filed 6stht9).
Reflection (open, 2026-12-07, crab): nothing: one yes/no question got a one-line answer.
## History
- 2026-12-07T00:11 todo -> todo/design (ask)
- 2026-12-07T15:35 answered design (check 1), by jhf, for crab (todo/design -> todo/ready):
  > Should hug apps install the PiG extension for you (pig install of hug's pig/hug), or will you load it yourself with pig -e?
  Jørgen 2026-12-07 14:35Z: yes, hug apps should also install the PiG extension when applicable.
- 2026-12-07T15:35 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-07T15:35 answer 1 acknowledged by crab
- 2026-12-07T15:36 crab read the answer: hug task check zmqwae 1 "Jørgen 14:35Z: yes, hug apps installs it when pig is present (filed 6stht9)."
- 2026-12-07T15:38 todo/ready -> doing/active (take with n7jbmx)
- 2026-12-07T15:38 doing/active -> done (done); was doing_since: 2026-12-07T15:38; doing_with: n7jbmx
