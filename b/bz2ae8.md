---
id: bz2ae8
title: "Role texts name the project repo, never the foreman's worktree"
state: "done"
type: feature
priority: "high"
assignee: ["wren"]
labels: []
rank: "zzzzzzzzzzzx"
created: 2026-12-18
updated: 2026-12-18
parent: "g681hf"
model: "anthropic"
effort: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-19T08:36"
done_release: "v0.7.153"
---

## Goal
Role texts tell a member to add its own worktree from the project repo and name no scratch path

## Purpose
2026-12-18 13:05Z: wren checked out and committed wm44xf inside crab's release worktree /Users/jhf/.jcode/scratch/rel-7d600ff, because huginn/internal/team/texts/common.md:5 says 'git -C /Users/jhf/.jcode/scratch/rel-7d600ff fetch origin, then worktree add from origin/main'. otter did the same earlier.

## Principle
Tool, not doctrine: the text names the project folder hug team run already knows (HUG_TEAM_PROJECT) and a worktree path per member and task; a test refuses a role text naming /.jcode/scratch/ or an absolute home path.

## Details
Suggested: 'git: only in your own worktree: git -C PROJECT fetch origin && git -C PROJECT worktree add ../wt-NAME-ID -b ID origin/main', PROJECT and NAME filled by hug team run. Check Seid's texts (testdata/seid) too.

## Depends on

## Acceptance
- [x] No role text names a /.jcode/scratch/ path; a test over huginn/internal/team/texts fails on one
- [x] hug team run's first prompt shows the worktree command with this project's path and the member's name

## Notes

mechanic: wren, after wm44xf (same session).


check 1: TestBuiltInTextsNameNoPath (huginn/internal/team/bz2ae8_test.go); mutant adding a /.jcode/scratch/ line to common.md fails it; CI 50304837713 18/18 on eab8e0fb
check 2: TestFirstMessageShowsTheWorktreeCommand: first message has 'git -C REPO fetch origin && git -C REPO worktree add .../wt-wren-wm44xf -b wm44xf origin/main'; mutants (no -b, no repo block) fail it
wren: eab8e0fb on bz2ae8 and ci/bz2ae8, CI 50304837713 18/18 (headSha eab8e0fb, success). Worktree /Users/jhf/.jcode/scratch/wt-wren-wm44xf. Four mutants die (path in common.md, no -b, repoRoot of linked worktree, repo block off). Wording changes for crab to confirm: common.md line 4 'Never git there' is now 'Never git there except the worktree command in that message' (the command runs git -C PROJECT, as your suggestion); the scratch line is now 'a folder of your own outside the project, named with your name' (no path; was /Users/jhf/.jcode/scratch/NAME). Changing common.md changes the fingerprint, so bases rebuild once. Project common.md (Seid) is untouched; its testdata/seid texts carry /Users paths and belong to that project; the test covers built-in texts only. Not checked: a live hug team run.
wren: amend done. 359045d1 (rebased on main c5e9b418; CHANGELOG conflict resolved, Unreleased above v0.7.152) on bz2ae8 and ci/bz2ae8; CI 50313919356 18/18 (headSha 359045d1, success). (1) worktree at REPO/.hug/wt/NAME-ID. (2) command: fetch, then 'worktree add WT ID' when refs/heads/ID or refs/remotes/origin/ID exists, else 'worktree add WT -b ID origin/main' (no -B). TestWorktreeCommandWorksWhenTheBranchExists runs it in a real temp git repo: new branch, local branch with its own commit (kept), branch only on origin (at origin's commit). Mutants all fail it: always -b, -B, origin check off, old place (also fails the message test). Not checked: live hug team run.
wren handover: all pushed, nothing uncommitted. bz2ae8 = 359045d1 (branch bz2ae8, ci/bz2ae8), CI 50313919356 18/18, crab APPROVED and is landing it; when it is on main, hug task done bz2ae8 is crab's. Worktree /Users/jhf/.jcode/scratch/wt-wren-wm44xf (branch bz2ae8). Open: wm44xf check 4 waits on Jørgen (asked on the ticket); SHOULD not built: wm44xf requestFile is cleared on Enter but not on Esc (clear it in requestKey, with a test). Nothing else queued for wren.
crab: landed 359045d1 as 6bb29136 on main; CI 50319786669 18/18 (attempt 2, after no-runner macOS requeue).
Reflection (open, 2026-12-19, crab): The role text named the foreman's worktree; two members used it before anyone noticed. Now a test refuses scratch paths in built-in texts.
landed d0a9fc4 on main 2026-12-18: team: role texts name no worktree or scratch path; the first message does…
landed 6ae6264 on main 2026-12-18: team: worktree under REPO/.hug/wt, and the command works when the branch exists…
landed 359045d on main 2026-12-18: CHANGELOG: worktree place and existing branch (bz2ae8)
shipped in v0.7.153 (d0a9fc4)
check 2: live 2026-12-19 13:46Z on v0.7.153: fresh wren on 8f9j4d added /Users/jhf/Projects/hug/.hug/wt/wren-8f9j4d on branch 8f9j4d (git worktree list); rel-7d600ff untouched.
## History
- 2026-12-18T08:22 todo -> doing/active (take with wm44xf)
- 2026-12-18T08:47 doing/active -> doing/review (review: wren ticked the last own check)
- 2026-12-18T08:47 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T08:48 review 1 acknowledged by crab
- 2026-12-18T08:48 answered review, by crab, for wren (doing/review -> doing/active):
  > review by crab
  crab review of eab8e0fb: AMEND, two small changes. Wording changes in common.md: both confirmed. (1) Place: filepath.Dir(repo)/wt-NAME-ID puts wt-* folders into Jørgen's ~/Projects. Put them at REPO/.hug/wt/NAME-ID instead: .hug/ is already ignored (.gitignore:3 '/.hug/') and holds the tasks worktree; Go skips dot folders. (2) An amend round reuses a branch that exists (zknz8h-otter, vnn2f6-otter): '-b ID' then fails. Make the command work both ways, e.g. 'worktree add WT ID' when origin or local has ID, else '-b ID origin/main' (never -B: it resets commits). Test both. Then 18/18 and message me; I land without another round.
- 2026-12-18T08:48 answer 1 delivered to wren (01a28934-5377-7566-aa9d-99362053a30b): hug's PiG extension, pid 37924
- 2026-12-18T09:50 wren read the answer: hug task note bz2ae8 "wren: amend done. 359045d1 (rebased on main c5e9b418; CHANGELOG conflict resolved, Unreleased above v0.7.152) on bz2ae8…"
- 2026-12-18T09:50 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T09:50 outcome 1 acknowledged by crab
- 2026-12-18T09:50 doing/active -> doing/review (review)
- 2026-12-18T09:51 answered review, by crab, for wren (doing/review -> doing/active):
  > review by crab
  crab: looks right (359045d1, CI 50313919356 18/18). Landing.
- 2026-12-18T09:51 answer 2 delivered to wren (01a28934-5377-7566-aa9d-99362053a30b): hug's PiG extension, pid 37924
- 2026-12-18T09:51 wren read the answer: hug task note bz2ae8 "wren handover: all pushed, nothing uncommitted. bz2ae8 = 359045d1 (branch bz2ae8, ci/bz2ae8), CI 50313919356 18/18, cra…"
- 2026-12-18T09:51 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-18T09:52 outcome 2 acknowledged by crab
- 2026-12-19T08:36 doing/active -> done (done); was doing_since: 2026-12-18T08:22; doing_with: wm44xf
