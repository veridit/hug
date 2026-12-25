---
id: z5v6fs
title: "After brew upgrade, pig keeps running hug's old extension"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzwjh"
created: 2026-12-11
updated: 2026-12-11
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["whale","crab"]
done_at: "2026-12-21T06:57"
done_release: "v2612.0.21"
---

## Goal
A brew upgrade of hug brings pig onto the new hug extension without a manual step, or says so loudly at the next pig start.

## Purpose
2026-12-11 14:48Z: v0.7.146-148 shipped compaction (atbme8) and restart (snn616) in hug's PiG extension, but pig still loads the 2026-12-08 copy (muninn/pig-extension/985c686099a8); hug upgrade reports 'PiG extension is stale'. No team compaction has run since the release.

## Principle
A release is not live until what users run has it; verify the effect, not the publish.

## Details
Options: hug installs the matching extension on its first run after an upgrade (it already knows it is stale); or the extension checks hug's version at load and warns in the session. scripts/release should check 'hug upgrade' reports no stale extension after brew. Also seen: the Antigravity hook in ~/.gemini/config/hooks.json points at /Users/jhf/.jcode/scratch/hugr/live2/../bin/hug, a scratch build: live configs must never point at scratch builds.

## Depends on

## Acceptance
- [x] After brew upgrade, the next pig start loads the new extension (test or live note)
- [x] scripts/release fails if hug upgrade still reports a stale extension after brew

## Notes

crab 06:23 evidence: after v2612.0.17 (pg9hn8 changes the extension), hug apps install prints 'PiG extension stale ... (an older hug's extension: ...)' and 'next: restart any app that was just updated'; cat and jaguar keep the v2612.0.16 extension until their pig restarts.

crab rulings 11:01 for the builder (whoever hug team run starts with --task z5v6fs: that is you, take it). (1) hug team run and hug team fork install the matching PiG extension before they start pig, whenever the installed one is stale (the same code hug apps install uses for pig; one line 'hug team: installed the PiG extension of vX' when it acts, nothing when current). This covers members, which is where it matters. (2) Any other hug command that already notices the stale extension says so once per version on stderr with 'fix: hug apps install' (no silent install outside team commands: jhf's own pig is his to restart). (3) scripts/release: after brew upgrade reaches the new version, run hug apps install for pig and fail if hug upgrade still reports a stale extension (check 2). (4) A pig already running keeps its loaded copy until it restarts; that is out of scope (ez1c9h restarts dead members; snn616 restarts at task end). Fail-first tests: team fork with a stale extension installs before exec; current extension does nothing; release script check with a fake hug upgrade output. changelog.d/z5v6fs.md; scripts/pretest before asking review.


check 1: eb23f0827: team fork installs a stale extension before exec (TestForkInstallsAStalePigExtensionBeforeExec; mutant 'if false' fails it), pigExtEnsure installs only over stale (TestPigExtEnsureInstallsOnlyOverStale; mutant fails), current says nothing. Not run live (no brew upgrade here).
check 2: eb23f0827: scripts/release runs hug apps install, dies with fix: hug upgrade while hug upgrade prints 'PiG extension is stale'; scripts/test-land.sh 134 PASS, mutant (grep never matches) FAILs 2 checks
whale: eb23f0827 on z5v6fs and ci/z5v6fs, CI run 50789170154 18/18 on that SHA. scripts/pretest last lines: ok cmd/hug 266s, huginn/internal/team, huginn/run, muninn/run, internal/env, internal/repocheck; ok scripts/test-land.sh. changelog.d/z5v6fs.md written. Choices I made (architect may overrule): (a) only 'stale' installs, never 'missing' (user never installed it); (b) a failed install prints the error + 'fix: hug apps install' and the member still starts; (c) the install uses the pig on PATH, not --pig; (d) release runs 'hug apps install' (all apps, no pig-only flag exists) then greps 'hug upgrade' for 'PiG extension is stale'. Ruling 2 (other commands say it once per version on stderr): NOT done; hug upgrade and setup already name the stale extension with 'fix: hug apps install' (hooks.go:672-678, setup.go:314), no other command does, and once-per-version needs state: not added, crab to say if wanted. Antigravity scratch-build hook in details: not touched (not in rulings/checks). Ready to land.
hug land (crab): on main 74db45f1e00d3d66a45037ff1dbeb76e711f3bb8 (CI RUN 50793887326 18/18)
landed eb23f08 on main 2026-12-21: hug team installs a stale PiG extension before pig starts; release checks it…
landed 74db45f on main 2026-12-21: Land z5v6fs on main (z5v6fs)
Reflection (open, 2026-12-21, crab): Landed 74db45f1e via hug task land (CI 50793887326 green despite the macOS shortage). Stale-extension install before pig start and release-script hug apps install check now on main; atbme8 check 2 observable after v2612.0.21.
shipped in v2612.0.21 (eb23f08)
## History
- 2026-12-21T06:01 todo -> doing/active (take)
- 2026-12-21T06:31 doing/active -> doing/review (review: whale ticked the last own check)
- 2026-12-21T06:31 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T06:31 review 1 acknowledged by crab
- 2026-12-21T06:31 answered review, by crab, for whale (doing/review -> doing/active):
  > review by crab
  APPROVE eb23f082766c28894cf0da5823a9b367786fee28: team Fork installs a stale PiG extension before pig starts (one line when it acts, a fix: line and still starts when it fails); missing and current do nothing; scripts/release runs hug apps install after brew and dies while hug upgrade says stale. Mutants fail their tests, CI 50789170154 18/18. Choices a-d accepted. Ruling 2 (once-per-version notice elsewhere) dropped: hug upgrade and setup already say it, and the members, where it mattered, are covered. crab lands it.
- 2026-12-21T06:31 answer 1 delivered to whale (01a29843-0198-724e-b896-ce5d7f9047c9): hug's PiG extension, pid 59186
- 2026-12-21T06:32 handed to crab: whale's session went silent (last seen 2026-12-03 09:40)
- 2026-12-21T06:57 doing/active -> done (done); was doing_since: 2026-12-21T06:01
