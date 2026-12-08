---
id: 6stht9
title: "hug apps installs hug's PiG extension when PiG is present"
state: "doing"
type: feature
priority: ""
assignee: ["macaque"]
labels: []
rank: "zzzzzzzzzzzr"
created: 2026-12-07
updated: 2026-12-07
doing_since: "2026-12-08T01:09"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
hug apps install puts hug's PiG extension in place where pig is installed, and hug apps shows its status.

## Purpose
Jørgen 2026-12-07 14:35Z on zmqwae: yes, hug apps should also install the PiG extension when applicable.

## Principle
Automatic over configured: only when pig is on PATH; idempotent; keeps other extensions; never touches config when pig is absent.

## Details
The extension source is pig/hug in the repo (1n8qd7, ajfy9q); brew ships only the hug binary, so the worker must decide how the extension reaches the user's machine (embed the source in the binary and write it out, or a release asset) and how pig loads it (pig install <path>). Status ok/missing/stale like other apps targets.

## Depends on

## Acceptance
- [ ] hug apps lists the PiG extension with status ok/missing/stale; hug apps install installs it via pig's own install, once, keeping other extensions (test with a temp HOME and a fake pig)
- [ ] with pig not on PATH, hug apps install leaves PiG alone and says why
- [ ] a real pig run after hug apps install in a temp HOME gets recall from the extension (excerpt noted)

## Notes


macaque design 00:36Z. Delivery: embed. brew ships only the binary and the extension must match that binary exactly, offline, so hug carries the source in itself (go:embed) rather than fetching a release asset (network, and dev builds have no asset). pig/hug is its own module and imports huginn/piginbox and muninn/pigrecall through replace ../.., and Go cannot embed another module's files (probe: 'cannot embed file pig/hug/extension.go: in different module'), so cmd/hug/_pigext/ holds a test-checked copy of the tree pig builds: go.mod (module github.com/veridit/hug, stdlib only), pig/hug/{extension.go,go.mod}, huginn/piginbox/*.go, muninn/pigrecall/pigrecall.go (go.mod files stored as go.mod.embed; a _ folder is ignored by go build/vet). TestPigExtensionCopy fails when the copy differs from the sources, with fix: HUG_UPDATE_GOLDEN=1 go test -run TestPigExtensionCopy ./cmd/hug/. Version = first 12 hex of sha256 over the sorted embedded paths and bytes; hug apps install writes the tree to <hug data dir>/pig-extension/<hash>/ (data dir = muninn config.DataDir: HUG_HOME/data, else ~/Library/Application Support/muninn etc.) and installs <that>/pig/hug. Probe: that written tree passes 'pig install --validate-only --json' (valid true, handlers before_agent_start, session_shutdown) in a temp PIG_HOME. Status (new hug apps row 'PiG extension', only when exec.LookPath(pig) succeeds): run 'pig list -na' (cwd home; -na ignores project files), take each resolved package path (4-space lines). ok = a listed path equals <data>/pig-extension/<current hash>/pig/hug and the files on disk match the embedded tree. stale = a listed path under <data>/pig-extension/<other hash>/ (an older hug's), or the current one with files that differ. missing = no listed path under <data>/pig-extension/. Packages elsewhere (npm:pi-web-access, a hand-installed checkout) are not ours: never removed, not counted. Install: write the tree only if absent or different, then 'pig remove -na <old path>' for each stale hug path (then delete that old folder), then 'pig install -na <data>/pig-extension/<hash>/pig/hug' (absolute; pig stores it absolute in settings packages, probe). ok runs no pig install and writes nothing; --dry-run says 'would run pig install -na PATH'. Errors: pig's last stderr line, then 'fix: pig install -na PATH' (or the pig list command). pig absent: one row, nothing written, no data dir touched: 'PiG extension    absent   (pig is not on PATH; hug leaves PiG alone)'. Tests: temp HOME/HUG_HOME and a fake pig (shell script on a temp PATH, skips on Windows) that keeps a package list seeded with npm:pi-web-access and logs each call; mutants a-d each meet a test. Check 3: a Go test (skips without pig, like TestPigRecallOncePerUserMessage) and a recorded live run: built hug, HOME, PIG_HOME, HUG_HOME all under a mktemp dir, real pig; 'hug apps install', then 'pig list -na', then 'pig -p --model fake/m' (no -e: the extension loads from settings) against a scripted local endpoint; the excerpt is the recall block in the first model request. Real ~/.pig is only read (pig list from my shell before/after, sha256 of ~/.pig/agent/settings.json unchanged). Not doing: hug setup's checklist row (setup.go) unless you want it.
macaque 00:50Z fail-first pushed: 60a5bb0d on 6stht9 and ci/6stht9, CI run 47957098976. Local, verbatim before the code: '--- FAIL: TestAppsPigExtensionInstallsOnceKeepsOthers (0.00s) apps_pigext_test.go:167: hug apps [] does not list PiG extension:' (StaleOtherVersion :243, StaleEditedFiles :290, LeftAloneWithoutPig :313, ErrorHasFix :336 the same); 'TestPigExtensionCopy apps_pigext_test.go:371: cmd/hug/_pigext/pig/hug/extension.go differs from pig/hug/extension.go' (6 files); 'TestPigExtensionInstalledByAppsRecalls pig_ext_e2e_test.go:66: hug apps before install:' (real pig, temp HOME/PIG_HOME/HUG_HOME; skips in CI).
## History
- 2026-12-08T01:09 todo -> doing/active (take)
