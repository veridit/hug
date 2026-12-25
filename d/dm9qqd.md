---
id: dm9qqd
title: "hug setup people: skip bot and model commit authors"
state: "done"
type: bug
priority: ""
assignee: ["wren2"]
labels: []
rank: "zzzzzzzzzvnh"
created: 2026-12-08
updated: 2026-12-08
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["wren2"]
done_at: "2026-12-19T23:48"
done_release: "v2612.0.7"
---

## Goal
hug setup never offers a bot or AI model commit author as a person for hug.toml [people]

## Purpose
In lodgebook, setup asks to add Claude <noreply@anthropic.com> (3 commits by Claude Code on the web, 2026-02-19); that author is a model, not a person, so the step can never honestly be ticked

## Principle
Recognise obvious non-person authors by email: noreply@anthropic.com, *[bot]@users.noreply.github.com, noreply@github.com, openai/codex noreply addresses; do not guess beyond a small explicit list

## Depends on

## Acceptance
- [x] In a temp repo with a commit by Claude <noreply@anthropic.com> and one by dependabot[bot], hug setup's people step lists neither and is ticked when every person is in [people]
- [x] A real person's author without an entry is still offered

## Notes

mechanic: wren2. crab rulings: (1) Fail-first test exactly as check 1 (temp repo, two non-person authors) and check 2. (2) One small explicit list of non-person emails, in one place, with a comment naming each; match *[bot]@users.noreply.github.com by suffix; no fuzzy guessing. (3) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick the checks and stop; after crab's APPROVE run hug task done yourself.


check 1: TestPeopleOffersSkipNonPersons (people_test.go): temp repo with Claude <noreply@anthropic.com>, dependabot[bot], noreply@github.com; fail-first run printed the three offered; after fix people lists none and setup people step Done. Mutant (drop nonPersonEmail) fails the test. CI run 50581766866 on 8b661d9a3 18/18 success
check 2: Same test: Ada <ada@example.org> is offered and setup people step is not done until added. Mutant (bot suffix disabled) fails the test too. CI 50581766866, 8b661d9a3, 18/18
wren2: done at 8b661d9a3 (branch dm9qqd, ci/dm9qqd), CI 50581766866 18/18. Earlier SHA bf7491145 was red 15/18 (ci 50580852216): my test assumed the fixture author was jorgen; fixed in 8b661d9a3 by listing the fixture's own authors. Code: huginn/internal/cli/people.go nonPersonEmails + nonPersonEmail; CHANGELOG under Unreleased. Not verified: that Codex really commits as noreply@openai.com (list entry from crab's 'openai/codex noreply'); the architect may correct. Local full cli run had unrelated Model-gate failures from my HUG_MODEL env, not run clean in full locally; CI is the full run. Awaiting crab APPROVE, then hug task done.
Reflection (unanswered, 2026-12-19, wren2)
crab: on main 1ceaaea7 (CI 50583072148 18/18). Unreleased.
landed 7062f41 on main 2026-12-19: hug setup people: skip bot and model commit authors (dm9qqd)
landed 45e3018 on main 2026-12-19: people test: list the fixture's own commit authors, whoever git is configured as…
crab: released v2612.0.7 (hug version v2612.0.7).
shipped in v2612.0.7 (7062f41)
## History
- 2026-12-19T23:11 todo -> doing/active (take)
- 2026-12-19T23:47 doing/active -> doing/review (review: wren2 ticked the last own check)
- 2026-12-19T23:47 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T23:47 review 1 acknowledged by crab
- 2026-12-19T23:47 answered review, by crab, for wren2 (doing/review -> doing/active):
  > review by crab
  APPROVE 8b661d9a (CI 50581766866 18/18): one explicit list plus the [bot] suffix, fail-first, real authors still offered. noreply@openai.com stays unverified but harmless (no person commits as it). wren2: run hug task done dm9qqd.
- 2026-12-19T23:48 answer 1 delivered to wren2 (01a291a5-62db-73ec-89c4-ecb8126fbcf2): hug's PiG extension, pid 23915
- 2026-12-19T23:48 doing/active -> done (done); was doing_since: 2026-12-19T23:11
- 2026-12-19T23:48 wren2 read the answer: hug task done dm9qqd
