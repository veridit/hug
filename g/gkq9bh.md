---
id: gkq9bh
title: "hug mem import previews, --apply imports and archives jcode's files"
state: todo
type: feature
priority: ""
assignee: []
labels: ["memory"]
rank: "zzzzzzzzzvjh"
created: 2026-12-08
updated: 2026-12-08
---

## Goal
Import is a preview by default; --apply imports, records origins, and for jcode moves its memory files to an archive and stops reading them.

## Purpose
Jørgen 2026-12-08 chose 2D and import/export (hpqt99): one live copy of every memory, so forget and recall have one source of truth.

## Principle
Idempotent: a second run changes nothing. Never cross a client boundary. Never delete a source file; move it to an archive.

## Details
Design: docs/DESIGN.md 'Imported data' (hpqt99). Today hug mem import has --dry-run and keys by origin (MergeImport, muninn/internal/ingest/importer.go:91). jcode files: ~/.jcode/memory/global.json and projects/<hash>.json (6 files, 1.6 MB, frozen since 2026-11-05); jcode's own memory is off in all 6 instances. Archive: ~/.jcode/memory.imported-DATE/. Placement per 1B: engram keeps its stated personal scope, else folder (sessions.directory); gone folder (~/ssb/statbus_speed, 143 rows): engram project name when exactly one hug project has it, else engram:NAME.

## Depends on

## Acceptance
- [ ] hug mem import jcode with no flag prints new / already imported counts by scope and writes nothing (test)
- [ ] import jcode --apply imports, then moves jcode's memory files to memory.imported-DATE and live reading stops; recall finds the same memories before and after (test in a temp home)
- [ ] A second import --apply changes nothing and prints 0 new; a memory forgotten in hug is not brought back (test)
- [ ] An engram memory whose folder is gone lands in the one hug project with its engram project name, else in engram:NAME (test)
- [ ] Dry run on a copy of this machine's stores: counts per scope match the live read exactly before --apply is run for real (note with the numbers)

## Notes
