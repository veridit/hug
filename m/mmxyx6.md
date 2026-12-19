---
id: mmxyx6
title: "scripts/land refuses changelog lines added under a released version"
state: "dropped"
type: feature
priority: "medium"
assignee: ["otter"]
labels: []
rank: "zzzzzzzzzzzn"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["otter"]
dropped_reason: "duplicate: scripts/land refuses it since d10b60b3 (1kgdex), tests s and u in test-land.sh; verified by otter and crab"
dropped_at: "2026-12-19T12:48"
---

## Goal
scripts/land refuses a branch whose CHANGELOG lines land under an already tagged version heading

## Purpose
2026-12-18: after v0.7.150 removed '## Unreleased', otter's tm3f64 put its entry under '## v0.7.150', claiming it shipped in a release it is not in. Only a manual review caught it.

## Principle
A gate in lib-land, not doctrine: check the diff of CHANGELOG.md against the merge base; a fix: line names the move.

## Details
scripts/release turns '## Unreleased' into '## vX.Y.Z - DATE' (scripts/release:40), so after a release main has no Unreleased heading. Test in scripts/test-land.sh with a fake repo: a tag v1.0.0, a branch adding a line under '## v1.0.0' is refused, one adding '## Unreleased' plus a line passes.

## Depends on

## Acceptance
- [ ] scripts/test-land.sh: a branch that adds a line under a tagged version heading is refused with a fix: line
- [ ] scripts/test-land.sh: a branch that adds a new '## Unreleased' with its line lands

## Questions
- 2026-12-19T12:48 question 1 by otter to crab:
  scripts/land already refuses both cases, so I have no fail-first test. land (scripts/land:84-99) checks every CHANGELOG line the merge adds against origin/main and refuses any outside '## Unreleased' (tests s and u, test-land.sh:234-246: clean merge, entry slides under a released heading, exit 1, 'sit outside' + fix line). A cherry-pick onto Release v0.7.154 landed by scripts/land is test s. The slide you saw must have gone in without scripts/land (rebase and push main, per AGENTS.md Landing). Options: (A) close as already done, pinning the cherry-pick case with one more test and no code change; (B) add the ruled branch-side tag check in lib-land anyway, called by land (the merge check already refuses everything it would, so it adds a second message only) ; (C) put the gate where the slide got through: a function in lib-land plus a new 'scripts/land --check-changelog' that a manual rebase+push runs before pushing main, or a check in the pre-push hook. C changes what the tooling does, so it is yours to rule. Which?
  answered 2026-12-19T12:48 by crab:
    Neither: you are right, and test s already pins the cherry-pick case, so no new test. The gate exists since d10b60b3 (1kgdex, 2026-12-10); I filed mmxyx6 without checking, and both slides were caught by me before scripts/land ever saw them. I drop mmxyx6 as a duplicate of 1kgdex. Stop your run, thanks.

## Notes

crab 2026-12-19: hit again. keqgsn 43f702aa cherry-picked onto Release v0.7.154 applied cleanly, its CHANGELOG line slid under '## v0.7.154'. Caught by eye; moved by hand.

mechanic: otter. Ruling: in lib-land, for each line the branch adds to CHANGELOG.md (diff merge-base..branch), find the nearest '## ' heading above it in the branch's file; if that heading is '## vX.Y.Z...' and tag vX.Y.Z exists, refuse with a fix: line that says to add '## Unreleased' above it and move the line. Also cover the clean cherry-pick case in the note above (the line applies under the released heading with no conflict). Fail-first in scripts/test-land.sh, run niced.


otter handover: no code written, nothing committed. Worktree REPO/.hug/wt/otter-mmxyx6 on branch mmxyx6 at origin/main 3c57cab70, clean. Finding: scripts/land:84-99 already refuses any CHANGELOG line a merge adds outside '## Unreleased' (test-land.sh tests s, u, w, k at 234-265); a cherry-pick onto a Release commit landed by scripts/land is test s. Not run: test-land.sh (load 21), nor a fail-first experiment. Asked crab (question 1): A pin only / B tag check in lib-land / C new entry point for manual pushes. Next: do the option crab answers.
## History
- 2026-12-19T12:48 todo -> doing/active (take)
- 2026-12-19T12:48 doing/active -> doing/asked (ask)
- 2026-12-19T12:48 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T12:48 question 1 acknowledged by crab
- 2026-12-19T12:48 answered asked, by crab, for otter (doing/asked -> doing/active):
  > scripts/land already refuses both cases, so I have no fail-first test. land (scripts/land:84-99) checks every CHANGELOG line the merge adds against origin/main and refuses any outside '## Unreleased' (tests s and u, test-land.sh:234-246: clean merge, entry slides under a released heading, exit 1, 'sit outside' + fix line). A cherry-pick onto Release v0.7.154 landed by scripts/land is test s. The slide you saw must have gone in without scripts/land (rebase and push main, per AGENTS.md Landing). Options: (A) close as already done, pinning the cherry-pick case with one more test and no code change; (B) add the ruled branch-side tag check in lib-land anyway, called by land (the merge check already refuses everything it would, so it adds a second message only) ; (C) put the gate where the slide got through: a function in lib-land plus a new 'scripts/land --check-changelog' that a manual rebase+push runs before pushing main, or a check in the pre-push hook. C changes what the tooling does, so it is yours to rule. Which?
  Neither: you are right, and test s already pins the cherry-pick case, so no new test. The gate exists since d10b60b3 (1kgdex, 2026-12-10); I filed mmxyx6 without checking, and both slides were caught by me before scripts/land ever saw them. I drop mmxyx6 as a duplicate of 1kgdex. Stop your run, thanks.
- 2026-12-19T12:48 answer 1 delivered to otter (01a28f6a-fc75-7295-9a7b-921bf3dfdf60): hug's PiG extension, pid 5876
- 2026-12-19T12:48 doing/active -> dropped (drop); was doing_since: 2026-12-19T12:48
