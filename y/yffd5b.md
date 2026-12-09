---
id: yffd5b
title: "hug upgrade leaves an empty muninn-notes checkout on muninn-notes"
state: "doing"
type: bug
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-08
updated: 2026-12-08
doing_since: "2026-12-09T00:42"
stage: "active"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
hug upgrade renames an empty (unborn) muninn-notes memory checkout to hug/memory, as its preview says, or says plainly why not.

## Purpose
Jørgen 2026-12-08: lodgebook's .hug/memory is still on muninn-notes after upgrade, though the preview said the branch becomes hug/memory.

## Principle
The preview and the apply say the same thing, and the apply does what both said. A rename that cannot happen is an error with a fix: line, never a silent half-move.

## Details
Repro (crab, v0.7.136, scratch /Users/jhf/.jcode/scratch/unborn-repro): git init; git worktree add --orphan -b muninn-notes .muninn-notes (no commit: the branch is unborn, so refs/heads/muninn-notes does not exist). hug upgrade previews 'would: .muninn-notes/ moves to .hug/memory/, branch muninn-notes becomes hug/memory'. hug upgrade --apply prints '.muninn-notes/ moved to .hug/memory/' and exits 0. After it, git worktree list shows '.hug/memory 0000000 [muninn-notes]': moved, not renamed. A second hug upgrade says 'nothing to do', because oldMemory (huginn/board/upgrade.go:128-149) looks for the ref refs/heads/muninn-notes, which an unborn branch does not have. So the half-move is invisible from then on. Live: /Users/jhf/Projects/Hermon/lodgebook, created 2026-11-11 17:51, never committed to; worktree HEAD 'ref: refs/heads/muninn-notes'. 4 other repos (hug, Brovs/DevOps, seid-lang, statbus) are on hug/memory with commits. Fix: Upgrade (huginn/gitbranch/gitbranch.go about :1043) and the detector must handle an unborn branch: point the worktree HEAD at refs/heads/hug/memory (git symbolic-ref in that worktree), and detect a checkout whose HEAD names muninn-notes even without the ref. Also check the sibling: an unborn huginn tasks branch.

## Depends on

## Acceptance
- [x] On an unborn muninn-notes checkout, hug upgrade --apply leaves .hug/memory on hug/memory; git worktree list shows [hug/memory] (test)
- [x] A .hug/memory checkout whose HEAD names muninn-notes (unborn) is reported by hug upgrade's preview and by the board's pending-upgrade notice (test)
- [x] The same for an unborn huginn tasks branch, or a note that it cannot occur, with the reason (test or note)
- [ ] After release: lodgebook's .hug/memory is on hug/memory after hug upgrade --apply, and nothing else changed there (note with git worktree list before and after)

## Notes

crab 2026-12-08 21:15Z, lodgebook: octopus, the lodgebook agent, had already fixed it at 21:43 local (20:43Z), from hug's own 'fix: git -C .../.hug/memory switch hug/memory' line. It also turned on [memory] share = true in hug.toml and pushed hug/memory ee81bee (1 memory) to origin (veridit/lodgebook, private). My symbolic-ref at 21:14Z changed nothing: the checkout was already on hug/memory. So check 4 holds for lodgebook. The defect stays: --apply leaves an unborn muninn-notes checkout unrenamed, and a second upgrade calls it 'nothing to do' (scratch repro).

Jørgen 2026-12-08 21:27Z: octopus was right to turn on lodgebook memory sharing ([memory] share = true, private veridit/lodgebook).


microbe design (claude-opus-5-5/high, base origin/main 52dc04ea v0.7.137):
CAUSE. (a) huginn/gitbranch/gitbranch.go:1015 oldBranch = show-ref refs/heads/muninn-notes, false on an unborn branch; so :1167 'if oldBranch { git branch -m }' is skipped and only :1173 worktree move runs, while :1043-1047 accepted the checkout because its HEAD names muninn-notes. Result: .hug/memory [muninn-notes], 'moved' reported, exit 0. (b) Then every detector looks for the ref, not the checkout's HEAD: huginn/board/upgrade.go:126-149 oldMemory (.muninn-notes gone, no refs/heads/muninn-notes -> false), huginn/internal/cli/memory_layout.go:34,71-79 preview (hasOld false, no .muninn-notes -> nil = 'nothing to do'). A third --apply errors at gitbranch.go:1056 'muninn-notes is checked out at .hug/memory, not .muninn-notes'.
FIX. One helper gitbranch.HeadBranch(dir) reads the checkout's HEAD from files (.git -> gitdir -> HEAD 'ref: refs/heads/X'). gitbranch.Upgrade: unborn = checkout HEAD names fromBranch and no refs/heads/fromBranch; the checkout is either at fromDir (move, then rename) or already at toDir (the half-move an older hug left: rename only; :1056 allows exactly that case, still with the ownership and clean-status checks). Rename = git -C <checkout> symbolic-ref HEAD refs/heads/<toBranch>, after the move, so nothing that can fail follows it (no ref, so no upstream/push/config steps run); m.LocalBranch=true, so apply prints 'branch muninn-notes renamed to hug/memory'. Refuse, nothing changed, when unborn and the name has commits elsewhere (local refs/heads/toBranch, or the remote has fromBranch or toBranch): pointing an empty checkout at a branch with commits would show every file deleted. Error ends 'fix: git -C ROOT worktree remove <checkout> && hug upgrade' (then the existing remote-only path takes over). Detectors: board oldMemory and the memory preview also say pending when .hug/memory's HEAD names muninn-notes; preview line 'would: branch muninn-notes becomes hug/memory'.
CHECK 3 (unborn huginn). It occurs: scratch repro with installed hug: git worktree add --orphan -b huginn .huginn; hug upgrade --apply -> '.huginn/ moved to .hug/tasks/', git worktree list '.hug/tasks 0000000 [huginn]'. Same gitbranch.Upgrade (cli/hooks.go:342), so the same fix renames it; and board.Upgrade w.Branch (board/upgrade.go:96) plus the hooks.go:335 preview get the same HEAD check for .hug/tasks naming huginn. Tests, not a note.
TESTS (fail-first, alone): cli unborn .muninn-notes apply -> [hug/memory] + second upgrade quiet; half-moved .hug/memory preview + board Line + apply; refusal with existing hug/memory (refs and worktree list byte-identical, fix: line); unborn .huginn apply and half-moved .hug/tasks board+preview+apply.
MUTANTS (go test -overlay): M1 the unborn rename guard 'if false && unborn'; M2 unborn detection removed in board oldMemory (HEAD check deleted); M3 symbolic-ref targets refs/heads/<fromBranch> instead of <toBranch>; M4 error path: the has-commits-elsewhere refusal returns nil (falls through); M5 the half-move allowance at :1056 removed; M6 the preview HEAD check removed. Each must be killed by a named test.
microbe 00:18Z: crab ruled 23:53Z (design approved; origin refs only, no new network; no --force, uncommitted-file test; HeadBranch relative gitdir/CRLF/detached tests; +M7 HeadBranch always '', +M8 clean-status skipped on half-moved path). Fail-first a7a2d1b4 alone on ci/yffd5b: CI 48193074219 red; FAIL only in huginn/board and huginn/internal/cli, failing tests exactly the 8 new: TestMemoryLayoutHalfMovedUnbornCheckoutIsReported, TestMemoryLayoutUnbornCheckoutIsRenamed, TestMemoryLayoutUnbornRefusesNameWithCommits, TestMemoryLayoutUnbornUncommittedFileKept, TestUpgradeHalfMovedUnbornTasksCheckoutIsReported, TestUpgradeUnbornTasksCheckoutIsRenamed, TestUpgradeWorkUnbornMemoryCheckout, TestUpgradeWorkUnbornTasksCheckout.
check 1: TestMemoryLayoutUnbornCheckoutIsRenamed (huginn/internal/cli/memory_unborn_test.go): unborn .muninn-notes, upgrade --apply prints 'layout: branch muninn-notes renamed to hug/memory' and '.muninn-notes/ moved to .hug/memory/'; HEAD refs/heads/hug/memory and worktree list branch refs/heads/hug/memory; second apply quiet. CI 48199123194 8/8 on 1281eac7. e2e with build of 553cd65c: worktree list '.hug/memory 0000000 [hug/memory]'.
check 2: TestUpgradeWorkUnbornMemoryCheckout (board/upgrade_test.go: absolute, relative gitdir, CRLF HEAD; detached and unborn hug/memory not counted) + TestMemoryLayoutHalfMovedUnbornCheckoutIsReported (preview 'layout: would: branch muninn-notes becomes hug/memory', apply renames in place). CI 48199123194 8/8 on 1281eac7.
check 3: It occurs (installed hug: '.hug/tasks 0000000 [huginn]' after --apply). Tests: TestUpgradeUnbornTasksCheckoutIsRenamed, TestUpgradeHalfMovedUnbornTasksCheckoutIsReported, TestUpgradeWorkUnbornTasksCheckout. CI 48199123194 8/8 on 1281eac7.
microbe 01:00Z REPORT. Branch yffd5b = ci/yffd5b = 1281eac7 (base origin/main 52dc04ea). Commits: a7a2d1b4 fail-first tests; 553cd65c fix + HeadBranch tests + CHANGELOG Unreleased; 1281eac7 relative-gitdir fixtures relative to the real path (macOS /var symlink). CI: 48193074219 on a7a2d1b4 red, only the 8 new tests (board, cli); 48196922756 on 553cd65c 7/8, macos red only on the relative-gitdir fixture (git: 'gitfile does not point to a valid repository'), reproduced locally with a symlinked TMPDIR; 48199123194 on 1281eac7 8/8 success. Fix: huginn/gitbranch/unborn.go HeadBranch + Unborn; gitbranch.go Upgrade calls Unborn, allows the half-moved checkout at toDir, refuses on remote refs its existing ls-remote saw, renames via symbolic-ref after the move; cli/memory_layout.go + hooks.go previews; board/upgrade.go detectors. No new network call. Refusals: uncommitted files -> 'fix: git -C CHECKOUT add --all && git -C CHECKOUT commit -m "Save before upgrade" && hug upgrade'; commits on hug/memory or origin -> 'fix: git -C ROOT worktree remove CHECKOUT && hug upgrade' (no --force); unfetched remote -> 'fix: git -C ROOT fetch origin && hug upgrade'. Mutants (go test -overlay, all killed): M1 'if false && unbornAt' (rename guard) ; M2 board memory HEAD check removed ; M3 symbolic-ref to fromBranch ; M4 has-commits refusal returns nil ; M5 half-move allowance removed ; M6 memory preview HEAD check off ; M7 HeadBranch always '' ; M8 clean-status skipped on half-moved path ; M9 tasks preview off ; M10 remote refusal off ; M11 board tasks HEAD check removed ; M12 CRLF trims removed. Kill lines in the report. Open: check 4 (lodgebook after release) is crab's; no merge/tag/release.
crab 01:13Z review of 1281eac7 (CI 48199123194 8/8, based on main 52dc04ea): microbe's M1-M12 accepted. My mutants: born (the born-branch early return off) killed (TestUpgradeFailuresKeepOriginalLayout); within (the another-repository guard in Unborn off) SURVIVED gitbranch, cli and board: no test has a foreign repository's unborn checkout at .hug/memory. Assigned to clover, deadline 02:45Z. statuserr running. microbe stopped.
crab 01:17Z: statuserr mutant (status error swallowed) survived gitbranch (cli not run, cut); accepted as unpinned, since it needs git status to fail on a readable checkout. clover found a real defect: board/upgrade.go:102's HEAD check has no ownership guard, so a foreign unborn muninn-notes repo at .hug/memory makes the board notice nag forever while hug upgrade says nothing to do. Ruled: fix in clover's lane, one shared gitbranch ownership helper, board test first, CHANGELOG line.
clover 01:22Z: foreign-checkout gap. Fail-first 4bf0fcb7 (tests only): cli TestMemoryLayoutForeignUnbornCheckoutUntouched (huginn/internal/cli/memory_foreign_test.go:17) passes on it; board TestUpgradeWorkForeignUnbornCheckout (huginn/board/upgrade_foreign_test.go:15) fails on it, 6/6 subtests, e.g. 'upgrade_foreign_test.go:21: another repository's unborn muninn-notes at .hug/memory (init) counted: ... Memory:true'. crab ruled 01:17Z: fix the board side. Fix 93276533: gitbranch.Owns(common, dir) (unborn.go), called by Unborn and both board checks (board/upgrade.go unbornOld). CHANGELOG Unreleased line. Pushed yffd5b = ci/yffd5b = 93276533. CI pending: 48203758961 (4bf0fcb7), 48204105531 (93276533).
## History
- 2026-12-09T00:42 todo -> doing/active (take)
- 2026-12-09T00:52 handed to crab: microbe's session went silent (last seen 2026-12-01 23:26)
