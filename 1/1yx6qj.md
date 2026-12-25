---
id: 1yx6qj
title: "scripts/release computes vYYMM.MINOR.PATCH from the CHANGELOG"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzx03"
created: 2026-12-19
updated: 2026-12-19
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-19T14:05"
done_release: "v2612.0.0"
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
- [ ] ~~scripts/release with no version prints the computed one; a Breaking line gives v0.8.0, none gives the next patch (tests)~~ (not relevant: format changes to vYYMM.MINOR.PATCH (jhf 18:37), crab, 2026-12-19)
- [x] A given version that disagrees with the computed one is refused, fix: line names the right one
- [ ] ~~AGENTS.md release line and the CHANGELOG header explain the rule in two sentences~~ (not relevant: scripts/land refuses CHANGELOG lines outside ## Unreleased, header included; the rule is in AGENTS.md's release line and the v2612.0.0 entry (crab), crab, 2026-12-19)
- [x] scripts/release with no version prints the computed one: same month + Breaking -> YYMM.(m+1).0, same month else YYMM.m.(p+1), new month -> YYMM.0.0 (tests, clock injected)
- [x] hug upgrade and the brew formula order v2612.0.0 above v0.7.155 (test)
- [x] AGENTS.md's release line and the v2612.0.0 CHANGELOG entry explain the rule

## Questions
- 2026-12-19T13:35 question 1 by crab to jhf:
  Semver rule: before 1.0, a breaking change bumps minor (0.7 -> 0.8), everything else bumps patch; scripts/release computes it from 'Breaking:' lines in the CHANGELOG. Go, or do you want 1.0 now (hug is in daily use) so breaking -> major?
  answered 2026-12-19T13:39 by jhf:
    (jhf in chat with crab, 18:37-18:38, recorded by crab) Use vYYMM.MINOR.PATCH: time replaces major; breaking bumps minor, else patch. 'Yes!'

## Notes


jhf 18:37 (chat): 'leaning towards yymm.release number dot major, minor patch, but we replace major with something time related'. crab proposal: vYYMM.MINOR.PATCH, e.g. v2612.0.0 is the first release of Dec 2026; a 'Breaking:' line bumps MINOR, else PATCH; a new month starts at YYMM.0.0. Semver tools still sort it (2612 > 0, 2701 > 2612), hug upgrade and brew keep working. Go cost: tags >= v2 need /v2612 in the module path for 'go install ...@version'; README installs from a clone (go install ./cmd/hug), so nobody uses that path today. Ask: go with vYYMM.MINOR.PATCH?
jhf 18:38 (chat): 'Yes!' to vYYMM.MINOR.PATCH. crab does it after myjd5k lands; the planned v0.7.156 becomes v2612.0.0 if this lands first.
landed 0a5a9e0 on main 2026-12-19: scripts/release computes vYYMM.MINOR.PATCH (1yx6qj)
shipped in v2612.0.0 (0a5a9e0)
handed on after v2612.0.0: check 2 open, crab's active work
check 2: scripts/test-land.sh (main 9c5e5c74): 'release: a version that is not the next one refuses' + 'names the next one, fix line' (fix: MODEL=... scripts/release v3001.0.1) PASS; 121 PASS rc=0
check 4: test-land.sh, RELEASE_DATE injected: --next v3001.0.0 (no tag this month), v3001.0.1 (same month), v3002.0.0 (next month), v3001.1.0 (Breaking: line on a pushed SHA) all PASS. Live: scripts/release with no version released v2612.0.0 (run 50526754941)
check 5: versionOlder (cmd/hug), tui older(), harness versionBefore tables pin 0.7.155 < 2612.0.0 < 2701.0.0; live: brew upgrade went 0.7.155 -> v2612.0.0, hug version prints v2612.0.0
check 6: AGENTS.md Releases line: 'start it with Breaking: ... scripts/release picks the version, vYYMM.MINOR.PATCH (scripts/release --next prints it)'; CHANGELOG ## v2612.0.0 first entry
Reflection (open, 2026-12-19, crab): scripts/land's outside-Unreleased gate also blocks intended edits to the CHANGELOG header; I dropped the header edit instead of adding an exception.
## History
- 2026-12-19T13:35 todo -> todo/design (ask)
- 2026-12-19T13:39 answered design, by jhf, for crab (todo/design -> todo/ready):
  > Semver rule: before 1.0, a breaking change bumps minor (0.7 -> 0.8), everything else bumps patch; scripts/release computes it from 'Breaking:' lines in the CHANGELOG. Go, or do you want 1.0 now (hug is in daily use) so breaking -> major?
  (jhf in chat with crab, 18:37-18:38, recorded by crab) Use vYYMM.MINOR.PATCH: time replaces major; breaking bumps minor, else patch. 'Yes!'
- 2026-12-19T13:39 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T13:39 crab read the answer: hug task set 1yx6qj
- 2026-12-19T13:39 answer 1 acknowledged by crab
- 2026-12-19T13:43 todo/ready -> doing/active (take with a4zj2d)
- 2026-12-19T14:05 doing/active -> done (done after crab ticked check 6 (release v2612.0.0)); was doing_since: 2026-12-19T13:43; doing_with: a4zj2d
