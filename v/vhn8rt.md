---
id: vhn8rt
title: "Overview: ═══ marks every section heading"
state: todo
type: feature
priority: "high"
assignee: []
labels: []
rank: "zzzzzzzzzzzz"
created: 2026-12-21
updated: 2026-12-21
parent: "z4azhr"
---

## Goal
Each overview section heading starts with ═══ (bright when focused, dim otherwise), so the eye lands on headings.

## Purpose
jhf 2026-12-21 12:17 on v2612.0.20: '═══ left of the headings... allows the eyes to land on the headings, and skips lots of the lines'.

## Principle
Keep variant C's focused-section rules (top rule after the heading text, full-width rule below). Add no rows. Rows indent to align ids under the heading text.

## Details
Approved mock (crab 12:16): '═══ ASKED · for you  [9] · all asked ───' focused bright; '═══ IN PROGRESS · assigned to  [7]' dim; unfocused sections get no rules. Code: huginn/internal/tui/render.go section headings. Narrow widths: ═══ stays, heading text truncates. Update TUI goldens (HUGINN_UPDATE_GOLDEN=1) and review the diff.

## Depends on

## Acceptance
- [ ] Every overview section heading begins with ═══; the focused one in the heading colour, others dim (golden + style test)
- [ ] Focused section keeps its rule after the heading text and its full-width rule below; unfocused sections show no rule (golden)
- [ ] No extra rows versus v2612.0.20 at 80x24 (golden row count)
- [ ] Jørgen looks at the overview after release and finds the headings easy to land on

## Notes
