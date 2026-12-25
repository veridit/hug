---
id: vgpbbf
title: "scripts/release and land fetch every ref and fail when hug/tasks moves meanwhile"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["land"]
rank: "zzzzzzzzzwi"
created: 2026-12-11
updated: 2026-12-11
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "2.00"
held_by: ["sheep"]
done_at: "2026-12-25T03:11"
done_release: "v2612.0.45"
---

## Goal
scripts/release and scripts/land fetch only the refs they use (main, the branch, tags), so a hug/tasks push mid-fetch cannot fail them.

## Purpose
2026-12-11 09:59Z: scripts/release v0.7.146 failed at 'git fetch origin': cannot lock ref refs/remotes/origin/hug/tasks (is at f520c98d but expected 8d91a8ab); same error at 00:35Z. Agents push hug/tasks every minute.

## Principle
A release never fails for a ref it does not use.

## Details
For: mechanic. Fetch with explicit refspecs: +refs/heads/main, the land branch, tags.

## Depends on

## Acceptance
- [x] A test: hug/tasks moves on the remote during the fetch; release and land still pass

## Notes

Cause context: crab's release worktree shares /Users/jhf/Projects/hug/.git with jhf's checkout, where hug itself fetches and pushes hug/tasks, so a full 'git fetch origin' races hug's own ref updates. Workaround used: git update-ref -d refs/remotes/origin/hug/tasks, fetch again.

Also: scripts/land exits 1 with no message when the merged CHANGELOG has no '## Unreleased' line (set -e on an empty grep near 'un='), and leaves the merge staged in the worktree. Seen 2026-12-11 11:08Z landing snn616 after v0.7.147.

Pattern seen 3 times on 2026-12-11 (cdna1t, snn616, b0d3n7): every approved branch made before a release needs main merged and its CHANGELOG line moved under a new ## Unreleased by hand. scripts/land could do this itself: take main's CHANGELOG, add the branch's own new entries under ## Unreleased.


sheep: 7514d561f (branch vgpbbf). FIRST: hug land (Go) already fetches only what it uses: huginn/internal/land/resilience.go:99 'fetch --quiet origin main BRANCHES...' and cleanup.go:138 ('fetch --quiet origin main'): holds, nothing to change there. What was left: scripts/lib-land.sh fetch() ran plain 'git fetch origin' for scripts/land (2 places) and scripts/release (3), which also locks refs/remotes/origin/hug/tasks. RED (run before the fix, not committed apart; test and fix are one commit): scripts/test-land.sh new block 'fetch races' (an unrelated ref and hug/tasks both moved on the remote while their .lock files exist locally) printed 'FAIL fetch races: release --next with a locked unrelated ref and a locked hug/tasks: exit 0', '...prints a version', '...land does not fail at the fetch'; after the fix all 4 PASS. FIX: fetch [BRANCH|FULLSHA...] fetches '+refs/heads/main', each branch and --tags only; a full SHA argument (a land merge to promote, a commit to release) is fetched by itself when not here (it may sit on ci/ only; the first narrow version broke 3 existing cases for this reason: promote not-a-land-merge, release --next SHA x2); hug/tasks, which the scripts only read (task ids, macOS record), is tried once and a failure is one stderr warning, the last fetched is used. scripts/land: fetch BRANCH / fetch SHA (promote); release: fetch SHA / fetch. Ran: scripts/test-land.sh no FAIL line (45 s; all PASS incl. 4 new), internal/repocheck ok. The note's second item (scripts/land exits 1 silently with no '## Unreleased', merge left staged) no longer applies: scripts/land has no Unreleased logic (rg 'Unreleased' scripts/land: no hit), entries are changelog.d fragments. Third item (land merging main's CHANGELOG) obsolete for the same reason. Changelog: changelog.d/vgpbbf.md.
check 1: scripts/test-land.sh 'fetch races' block, 4 PASS, was FAIL on the plain fetch; 7514d561f
sheep: AMEND done at 540865035. fetch() now fetches main+tags (dies on failure), then each name on its own, best effort (as a remote branch, else fetched by itself when git does not resolve it); a miss is no error, the caller's own 'no branch'/'no commit' refusal speaks. RED on the old lib (test-land.sh new 'fetch names' block, old lib-land.sh restored): FAIL release --next HEAD, --next SHORT-SHA, --next origin/main, --next nosuchname (refuses with 'no commit', not a fetch failure). GREEN with the fix: all 4 PASS, no FAIL line in scripts/test-land.sh; the earlier 4 fetch-races cases still PASS. pretest not run (hug land does).
hug land (crab): step: replayed 5408650359a176644183c79c77e5cc67bef3fa8c as 2c7d0bddb13fbe5d839ee958502ce29fee90b4c6 onto origin/main 57c7091cb4cfce7fa5c128c6ad40f4ce5058d4d4
hug land (crab): step: pushed 36f10cb8c994dd45912edbd52b9d07b83f58381a to ci/4gzfyc-vgpbbf-q5fc65-land
hug land (crab): step: CI run 51741123767 on 36f10cb8c994dd45912edbd52b9d07b83f58381a
hug land (crab): step: local green 36f10cb8c994dd45912edbd52b9d07b83f58381a extras
hug land (crab): step: local green 36f10cb8c994dd45912edbd52b9d07b83f58381a macos
landed 7514d56 on main 2026-12-25: scripts/land and scripts/release fetch only the refs they use (vgpbbf)
landed 5408650 on main 2026-12-25: fetch: a name git resolves here (HEAD, short SHA, origin/main) needs no fetch of…
landed 2c7d0bd on main 2026-12-25: Land vgpbbf on main (vgpbbf)
hug land (crab): on main 2c7d0bddb13fbe5d839ee958502ce29fee90b4c6 (CI RUN 51741123767, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.45 (7514d56)
## History
- 2026-12-25T01:37 todo -> doing/active (take)
- 2026-12-25T01:43 doing/active -> doing/review (review: sheep ticked the last own check)
- 2026-12-25T01:43 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:04 review 1 acknowledged by crab
- 2026-12-25T02:05 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND, a real one: 'scripts/release --next HEAD' now fails (git fetch origin failed), and so do a short SHA and origin/main; I run --next HEAD at every release. fetch treats everything that is not a full SHA as a branch on the remote. A name that git already resolves here (HEAD, short SHA, REMOTE/x) needs no fetch of its own; only a name that is a branch on the remote does. Red tests for --next HEAD, a short SHA and origin/main.
- 2026-12-25T02:05 answer 1 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T02:07 sheep read the answer: hug task note vgpbbf "sheep: AMEND done at 540865035. fetch() now fetches main+tags (dies on failure), then each name on its own, best effort…"
- 2026-12-25T02:07 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T02:07 doing/active -> doing/review (review)
- 2026-12-25T02:09 outcome 1 acknowledged by crab
- 2026-12-25T02:09 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 5408650359a176644183c79c77e5cc67bef3fa8c
- 2026-12-25T02:09 answer 2 delivered to sheep (01a2ab8c-059e-74cf-9b8a-57b98c86db62): hug's PiG extension, pid 927
- 2026-12-25T03:11 doing/active -> done (done, by release v2612.0.45: every check holds); was doing_since: 2026-12-25T01:37
