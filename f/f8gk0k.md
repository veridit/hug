---
id: f8gk0k
title: "A task's page and hug task show list the tasks that depend on it"
state: todo
type: "bug"
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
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
- [ ] Test (fail-first): hug task show 404pxw on a fixture where 3rpv14 depends on it prints a dependent line for 3rpv14
- [ ] TUI golden: the page of a blocker shows DEPENDENTS with the waiting task; a task with neither shows 'no dependencies or dependents'
- [ ] MCP task_show returns the dependents too

## Notes
