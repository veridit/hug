---
id: f8gk0k
title: "A task's page and hug task show list the tasks that depend on it"
state: "doing"
type: "bug"
priority: ""
assignee: ["sheep"]
labels: []
rank: "zzzzzzzzzzy3"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
doing_since: "2026-12-20T19:42"
stage: "active"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["sheep"]
---

## Goal
hug task show and the TUI task page list the tasks waiting on this one (DEPENDENTS), as they list its dependencies

## Purpose
jhf 2026-12-20 on statbus: 404pxw blocks 3rpv14 (3rpv14 'depends on 404pxw'), but 404pxw's page and hug task show 404pxw never mention 3rpv14; the reverse edge is invisible from the blocker

## Principle
Every edge is visible from both ends; derived from the dependency lines, no new stored field

## Details
hug task show prints 'dependency: ID title [state]' lines; add 'dependent: ID title [state]'. TUI page: a DEPENDENTS block under DEPENDENCIES; 'no dependencies' stays only when both are empty, else each block names what it has.

## Depends on

## Acceptance
- [x] Test (fail-first): hug task show 404pxw on a fixture where 3rpv14 depends on it prints a dependent line for 3rpv14
- [ ] TUI golden: the page of a blocker shows DEPENDENTS with the waiting task; a task with neither shows 'no dependencies or dependents'
- [ ] MCP task_show returns the dependents too

## Notes

mechanic: next free slot (crab 19:13). Rulings: (1) task.Dependents(t, ts) []DependencyDetail in huginn/internal/task/dependencies.go: tasks whose Depends-on lines resolve (ResolveDependency) to t, sorted by id. (2) cli.go taskMap (line ~669) adds dependent_details; show prints 'dependent: ID  title  [state]  path' after the dependency lines; MCP task_show gets it from the same map (check it does, test it). (3) TUI page (detail.go ~1091): the Dependencies section lists 'needed by' rows after the dependency and condition rows, each with the id styled as a link so h/l and Enter reach it through the id stops (idstops.go); empty text becomes 'no dependencies or dependents'. Do not widen focusDeps' index math unless a test needs it. (4) Fail-first tests per check; goldens with HUG_UPDATE_GOLDEN=1; CHANGELOG. Hold test runs while the 1-minute load is over 30.


check 1: huginn/internal/cli/dependents_test.go TestShowListsDependents; fail-first: nil-interface panic before the change (dependent_details missing); mutant (Dependents never matches) fails it; passes at 3e2c0d775
## History
- 2026-12-20T19:42 todo -> doing/active (take)
