---
id: 2xz3cp
title: "TUI: an epic line between rows reads as belonging to the row above"
state: todo
type: "bug"
priority: ""
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
---

## Goal
A section's epic line reads as the heading of the rows below it, never as a detail of the row above

## Purpose
jhf 2026-12-20 on statbus RECENTLY DONE: '93qhr5 Go telemetry ...' then '↳3rpv14 Run StatBus on Kubernetes · NEXT UP' read as 93qhr5 feeding 3rpv14; 93qhr5 has no epic, dependency or dependent; the line heads the next row (a 3rpv14 child)

## Principle
Layout says what belongs to what: a heading sits with what it heads, and ↳ means one thing across the TUI

## Details
huginn/internal/tui/group.go epicLine (s7yrr1). Options: a blank row above the epic line, or wording such as '3rpv14 Run StatBus on Kubernetes (epic · NEXT UP):' with the children's tree marks; the task page also uses ↳ for dependencies and children.

## Depends on

## Acceptance
- [ ] TUI golden (fail-first): a plain row followed by children of an epic shown elsewhere draws the epic line visibly apart from the row above
- [ ] @jhf: on the statbus board the RECENTLY DONE line no longer reads as 93qhr5 feeding 3rpv14

## Notes
