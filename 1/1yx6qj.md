---
id: 1yx6qj
title: "scripts/release picks the semver bump from the CHANGELOG"
state: todo
type: feature
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-19
updated: 2026-12-19
---

## Goal
Version numbers mean something: a breaking change bumps minor (pre-1.0), anything else patch, chosen by the tool

## Purpose
156 releases since v0.7.0 (2026-11-13), all patch bumps, with no rule; jhf asked whether we use semver

## Principle
Tool gate, not doctrine: the release script computes the number, a person does not pick it

## Details
CHANGELOG lines that break a command, flag, file format or MCP tool start with 'Breaking:'. scripts/release reads the Unreleased lines: any Breaking -> next minor, else next patch; a hand-given version that disagrees is refused with a fix: line.

## Depends on

## Acceptance
- [ ] scripts/release with no version prints the computed one; a Breaking line gives v0.8.0, none gives the next patch (tests)
- [ ] A given version that disagrees with the computed one is refused, fix: line names the right one
- [ ] AGENTS.md release line and the CHANGELOG header explain the rule in two sentences

## Notes
