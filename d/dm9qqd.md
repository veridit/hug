---
id: dm9qqd
title: "hug setup people: skip bot and model commit authors"
state: todo
type: bug
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzuc"
created: 2026-12-08
updated: 2026-12-08
parent: "z4azhr"
---

## Goal
hug setup never offers a bot or AI model commit author as a person for hug.toml [people]

## Purpose
In lodgebook, setup asks to add Claude <noreply@anthropic.com> (3 commits by Claude Code on the web, 2026-02-19); that author is a model, not a person, so the step can never honestly be ticked

## Principle
Recognise obvious non-person authors by email: noreply@anthropic.com, *[bot]@users.noreply.github.com, noreply@github.com, openai/codex noreply addresses; do not guess beyond a small explicit list

## Depends on

## Acceptance
- [ ] In a temp repo with a commit by Claude <noreply@anthropic.com> and one by dependabot[bot], hug setup's people step lists neither and is ticked when every person is in [people]
- [ ] A real person's author without an entry is still offered

## Notes
