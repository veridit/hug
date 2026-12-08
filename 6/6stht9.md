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
stage: "review"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
review_by: "crab"
review_since: "2026-12-08T02:10"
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
- [x] hug apps lists the PiG extension with status ok/missing/stale; hug apps install installs it via pig's own install, once, keeping other extensions (test with a temp HOME and a fake pig)
- [x] with pig not on PATH, hug apps install leaves PiG alone and says why
- [x] a real pig run after hug apps install in a temp HOME gets recall from the extension (excerpt noted)

## Notes


macaque design 00:36Z. Delivery: embed. brew ships only the binary and the extension must match that binary exactly, offline, so hug carries the source in itself (go:embed) rather than fetching a release asset (network, and dev builds have no asset). pig/hug is its own module and imports huginn/piginbox and muninn/pigrecall through replace ../.., and Go cannot embed another module's files (probe: 'cannot embed file pig/hug/extension.go: in different module'), so cmd/hug/_pigext/ holds a test-checked copy of the tree pig builds: go.mod (module github.com/veridit/hug, stdlib only), pig/hug/{extension.go,go.mod}, huginn/piginbox/*.go, muninn/pigrecall/pigrecall.go (go.mod files stored as go.mod.embed; a _ folder is ignored by go build/vet). TestPigExtensionCopy fails when the copy differs from the sources, with fix: HUG_UPDATE_GOLDEN=1 go test -run TestPigExtensionCopy ./cmd/hug/. Version = first 12 hex of sha256 over the sorted embedded paths and bytes; hug apps install writes the tree to <hug data dir>/pig-extension/<hash>/ (data dir = muninn config.DataDir: HUG_HOME/data, else ~/Library/Application Support/muninn etc.) and installs <that>/pig/hug. Probe: that written tree passes 'pig install --validate-only --json' (valid true, handlers before_agent_start, session_shutdown) in a temp PIG_HOME. Status (new hug apps row 'PiG extension', only when exec.LookPath(pig) succeeds): run 'pig list -na' (cwd home; -na ignores project files), take each resolved package path (4-space lines). ok = a listed path equals <data>/pig-extension/<current hash>/pig/hug and the files on disk match the embedded tree. stale = a listed path under <data>/pig-extension/<other hash>/ (an older hug's), or the current one with files that differ. missing = no listed path under <data>/pig-extension/. Packages elsewhere (npm:pi-web-access, a hand-installed checkout) are not ours: never removed, not counted. Install: write the tree only if absent or different, then 'pig remove -na <old path>' for each stale hug path (then delete that old folder), then 'pig install -na <data>/pig-extension/<hash>/pig/hug' (absolute; pig stores it absolute in settings packages, probe). ok runs no pig install and writes nothing; --dry-run says 'would run pig install -na PATH'. Errors: pig's last stderr line, then 'fix: pig install -na PATH' (or the pig list command). pig absent: one row, nothing written, no data dir touched: 'PiG extension    absent   (pig is not on PATH; hug leaves PiG alone)'. Tests: temp HOME/HUG_HOME and a fake pig (shell script on a temp PATH, skips on Windows) that keeps a package list seeded with npm:pi-web-access and logs each call; mutants a-d each meet a test. Check 3: a Go test (skips without pig, like TestPigRecallOncePerUserMessage) and a recorded live run: built hug, HOME, PIG_HOME, HUG_HOME all under a mktemp dir, real pig; 'hug apps install', then 'pig list -na', then 'pig -p --model fake/m' (no -e: the extension loads from settings) against a scripted local endpoint; the excerpt is the recall block in the first model request. Real ~/.pig is only read (pig list from my shell before/after, sha256 of ~/.pig/agent/settings.json unchanged). Not doing: hug setup's checklist row (setup.go) unless you want it.
macaque 00:50Z fail-first pushed: 60a5bb0d on 6stht9 and ci/6stht9, CI run 47957098976. Local, verbatim before the code: '--- FAIL: TestAppsPigExtensionInstallsOnceKeepsOthers (0.00s) apps_pigext_test.go:167: hug apps [] does not list PiG extension:' (StaleOtherVersion :243, StaleEditedFiles :290, LeftAloneWithoutPig :313, ErrorHasFix :336 the same); 'TestPigExtensionCopy apps_pigext_test.go:371: cmd/hug/_pigext/pig/hug/extension.go differs from pig/hug/extension.go' (6 files); 'TestPigExtensionInstalledByAppsRecalls pig_ext_e2e_test.go:66: hug apps before install:' (real pig, temp HOME/PIG_HOME/HUG_HOME; skips in CI).
macaque 01:00Z implementation pushed: 3f0faac1 (code) + 8fb9db21 (row trailing blanks) on 6stht9 and ci/6stht9; CI runs 47958221078 (3f0faac1), 47958532439 (8fb9db21). Mutants, each applied to 8fb9db21, run, reverted (patches and outputs in /Users/jhf/.jcode/scratch/6stht9-live/mutants/): (a) pig-on-PATH check skipped ('if err != nil && false'): KILLED 'apps_pigext_test.go:315: no pig: map[detail:pig list -na: exec: no command fix:pig list -na ... status:error], want absent with the reason and no action'. (b) stale reported ok: KILLED 'apps_pigext_test.go:246: an older hug's extension installed: map[... status:ok], want stale' and ':298: edited extension.go: map[detail:its files differ from this hug's ... status:ok], want stale'. (c) install also when ok: KILLED 'apps_pigext_test.go:206: second install: map[action:installed (pig install -na .../pig-extension/bbbe81671ea9/pig/hug); restart pig ... status:ok], want ok and no action' and e2e 'pig_ext_e2e_test.go:80: second hug apps install:'. (d) every other listed package counted as hug's (removed): KILLED 'apps_pigext_test.go:171: before install: map[detail:an older hug's extension: npm:pi-web-access ... status:stale], want missing', ':254: pig calls ["install -na ..." "remove -na npm:pi-web-access" ...]', ':306: pig packages [.../pig-extension/bbbe81671ea9/pig/hug]'.
check 1: macaque, 8fb9db21 (CI 47958532439 8/8). Fake pig on a temp PATH, temp HOME/HUG_HOME: TestAppsPigExtensionInstallsOnceKeepsOthers (missing, one 'install -na <data>/pig-extension/bbbe81671ea9/pig/hug', packages after = npm:pi-web-access, a hand-made checkout, hug's; then ok; second install: no pig call, no file rewritten), TestAppsPigExtensionStaleOtherVersion (older version folder listed: stale; install = 'install -na NEW' then 'remove -na OLD', old folder deleted, npm:pi-web-access kept; then ok), TestAppsPigExtensionStaleEditedFiles, TestAppsPigExtensionErrorHasFix ('fix: pig install -na PATH'). Real pig in a temp PIG_HOME (/Users/jhf/.jcode/scratch/6stht9-live/live.out): 'PiG extension    missing  .../mem/data/pig-extension/bbbe81671ea9/pig/hug' -> 'installed (pig install -na .../bbbe81671ea9/pig/hug); restart pig'; pig list -na lists the user's .../userext and hug's; second install 'PiG extension    ok'. Mutants a-d killed (note 01:00Z).
check 2: macaque, 8fb9db21: TestAppsPigExtensionLeftAloneWithoutPig (no pig on PATH: status absent, detail 'pig is not on PATH; hug leaves PiG alone', no action, no pig-extension folder written, exactly one 'PiG extension' line). Live (real hug, PATH without pig): 'PiG extension    absent     (pig is not on PATH; hug leaves PiG alone)'. Mutant (a) killed.
check 3: macaque, 8fb9db21: live run /Users/jhf/.jcode/scratch/6stht9-live/run.sh (built hug, HOME/PIG_HOME/HUG_HOME under mktemp, real pig /Users/jhf/.local/bin/pig 1.7.0) -> live.out. After hug apps install, settings.json packages: ['.../run.ff53/userext', '.../run.ff53/mem/data/pig-extension/bbbe81671ea9/pig/hug']. 'pig -p --model fake/m --no-session --no-mcp -nc -ns -np' (no -e) against a local scripted endpoint: 1 model request: '[user] When does the Tromsø office coffee machine need descaling?' then '[user] -- AI memory (muninn): not the user; newer wins; verify. Fix: memory_forget <id>, memory_remember' / ':.Memory .date@0:Day .id@1:Unique .note@2:Markdown' / '.0:2026-12-08 .1:084hsk .2:`Synthetic fact: the Tromsø office coffee machine needs descaling every Friday.`'. Same as Go test TestPigExtensionInstalledByAppsRecalls (passes locally, skips in CI without pig). Real ~/.pig/agent/settings.json sha256 81267713... and mtime 6 des 16:53 unchanged; real pig list -na still only npm:pi-web-access.
## History
- 2026-12-08T01:09 todo -> doing/active (take)
- 2026-12-08T02:10 doing/active -> doing/review (review: macaque ticked the last own check)
- 2026-12-08T02:10 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 95335 at /var/folders/x5/cqfmc09d7gdf_yjcx0lx4dx80000gn/T/jcode.sock
- 2026-12-08T02:10 review 1 acknowledged by crab
