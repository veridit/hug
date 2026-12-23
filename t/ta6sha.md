---
id: ta6sha
title: "Land regenerates generated files when only they conflict"
state: "done"
type: feature
priority: "medium"
assignee: ["crab"]
labels: ["land","team"]
rank: "zzzzzzzzzzyn"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["shrimp","crab"]
done_at: "2026-12-23T04:43"
done_release: "v2612.0.28"
---

## Goal
A land whose replay conflicts only in files hug.toml marks generated reruns the project's regenerate command and lands, no human rebase

## Purpose
szmfs9 hit golden-only conflicts twice in one night (vhn8rt, then 2qbtmw); each cost a foreman rebase and a re-approval

## Principle
A general block: hug.toml lists generated paths and one regenerate command. Code conflicts still stop the land. The regenerated diff is shown in the land note and CI gates it as usual.

## Details
hug.toml: [land] generated = ["**/testdata/**"], regenerate = "HUG_UPDATE_GOLDEN=1 go test ./huginn/internal/tui/". The approval stays valid because only listed paths changed; the note lists them.

## Depends on

## Acceptance
- [x] A land whose replay conflicts only in listed generated files regenerates them, commits, and lands after green CI (test)
- [x] A conflict in any unlisted file still stops the land with today's message (test)
- [x] The land note names each regenerated file (test)

## Notes

crab 07:16Z evidence: same night, two more lands failed not on a conflict but on pretest after a clean replay, golden-only: z93kec (TestDroppedRowShowsReason) and 5w34j6 (TestEmptyFocusedSectionHeadingTakesTheSign), both because szmfs9 had changed the progress cell. Scope then: a clean replay whose only failures are golden mismatches also regenerates, and the land note shows the regenerated lines so the approver sees them. Four foreman rebases in one night (szmfs9 twice, z93kec, 5w34j6).

crab rulings: after z31v58 lands (same land code). Take both cases together: a conflict only in listed paths, and a clean replay whose pretest fails only in listed paths. Test the second by result, not by reading test output: run regenerate, and if only listed files changed and pretest then passes, land. If regenerate changes an unlisted file, stop and name it. The regenerated diff's line count and files go in the land note, the full diff in the land's log folder. The regenerate commit is its own commit in that task's place in the batch, so a batch still names which task needed it. hug.toml for this repo: '**/testdata/**' and HUG_UPDATE_GOLDEN=1 go test ./huginn/internal/tui/ ./huginn/internal/tui/tmux/ (two packages have goldens). regenerate runs niced, bounded like pretest.

crab rulings, updated to today's land code: base on origin/ci/nc3z5e-fk62dv-land (b5745b4f549d, it is landing now and becomes main). kangaroo works on sbbwt5 in macos.go (macDecide) and minotaur's 2x8cw1 adds a line to promote in land.go: keep out of both. The checks now run beside GitHub's run, after the push (sjcxpj), so the second case reads: when a LOCAL check ends red and [land] regenerate is set, run it once in the replay; if it changed listed files only, commit that, cancel the outdated CI run as a red local check does today, push the new land commit and go one more round; if it changed nothing or an unlisted file, stop with today's message (and name the unlisted file). At most one such round per land. Build case one first (a conflict only in listed files), it is the smaller and gives check 1 to 3. No hug.toml key, or no match: nothing changes. The task's own approved SHA stays as it is; the record says which files were regenerated. Red tests first, on this Mac only: push nothing to ci/ branches. Do not wait for CI, do not stop between steps; scripts/pretest once at the end on a committed, rebased tree, its exit code in a file; an unchanged tree is not tested twice. Then push the branch and hug task review. I land it, you do not.


shrimp: 92d84ded944f4ec3bedff56ac6d60048a9c7fbb3 on b5745b4f549d. Tests first 7205f45d8 (red: 'conflict in testdata/g.golden ... nothing pushed') and dd8bfa731 (red: exit 0, hand.tsv lost). Mutants: unlisted-conflict guard removed -> TestLandConflictInAnUnlistedFileStillStops fails; stray-file guard -> TestLandRegenerateTouchingAnUnlistedFileStops; Regenerate!="" guard -> TestLandGoldenConflictWithoutRegenerateStops; not-written guard -> TestLandRegenerateThatDoesNotWriteAConflictedFileStops. scripts/pretest exit=0 (/tmp/shrimp-ta6sha-pretest.exit). Second case (red local check) left out per crab. Not added: this repo's own hug.toml [land] lines (on hug/tasks, not mine).
check 1: TestLandRegeneratesAGeneratedFileThatConflicts, 92d84ded944f4ec3bedff56ac6d60048a9c7fbb3
check 2: TestLandConflictInAnUnlistedFileStillStops, TestLandGoldenConflictWithoutRegenerateStops, TestLandRegenerateThatDoesNotWriteAConflictedFileStops
check 3: same test asserts the note names testdata/g.golden
hug land (crab): step: replayed 92d84ded944f4ec3bedff56ac6d60048a9c7fbb3 as f8f67ba2c647710d005a02a26f42453edcd7d576 onto origin/main 4030dc3ef3f2611298afe3c5ccbf3b4ad176015d
hug land (crab): step: pushed f8f67ba2c647710d005a02a26f42453edcd7d576 to ci/sbbwt5-ta6sha-land
hug land (crab): step: CI run 51278043813 on f8f67ba2c647710d005a02a26f42453edcd7d576
hug land (crab): step: local green f8f67ba2c647710d005a02a26f42453edcd7d576 extras
hug land (crab): not landed: batch sbbwt5, ta6sha: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 1: --- FAIL: TestLandMacResumeSkipsWhatIsGreen (2.55s); main unchanged
fix: fix the failure on the branch of sbbwt5 ta6sha, push it, then hug land sbbwt5 ta6sha   (the macOS log: /Users/jhf/Projects/hug/.git/hug-land/macos-f8f67ba2c647.log)
hug land (crab): step: replayed 92d84ded944f4ec3bedff56ac6d60048a9c7fbb3 as b607f87aac1409bbf2c54e4c71768f57754418df onto origin/main 7cf05ad43be0cc2077bc69cc4427e53f4348118f
hug land (crab): step: pushed b607f87aac1409bbf2c54e4c71768f57754418df to ci/sbbwt5-ta6sha-land
hug land (crab): step: CI run 51284603888 on b607f87aac1409bbf2c54e4c71768f57754418df
hug land (crab): step: local green b607f87aac1409bbf2c54e4c71768f57754418df extras
hug land (crab): step: local green b607f87aac1409bbf2c54e4c71768f57754418df macos
landed 7205f45 on main 2026-12-23: Fail-first: a land whose replay conflicts only in generated files regenerates…
landed ebae46a on main 2026-12-23: Land regenerates generated files when only they conflict (ta6sha)
landed dd8bfa7 on main 2026-12-23: Fail-first: regenerate that does not write a conflicted listed file stops the…
landed 92d84de on main 2026-12-23: Regenerate must write every conflicted listed file; config read once (ta6sha)
landed b607f87 on main 2026-12-23: Land ta6sha on main (ta6sha)
hug land (crab): on main b607f87aac1409bbf2c54e4c71768f57754418df (CI RUN 51284603888, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
Reflection (open, 2026-12-23, crab): Regenerated files must be removed before the command runs, or a file it does not write keeps main's version and loses the branch's change unseen. My first ruling had that hole; the review of the code found it.
shipped in v2612.0.28 (7205f45)
## History
- 2026-12-23T02:53 todo -> doing/active (take)
- 2026-12-23T03:31 doing/active -> doing/review (review: shrimp ticked the last own check)
- 2026-12-23T03:31 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T03:31 review 1 acknowledged by crab
- 2026-12-23T03:31 answered review, by crab, for shrimp (doing/review -> doing/active):
  > review by crab
  APPROVE 92d84ded944f4ec3bedff56ac6d60048a9c7fbb3 read whole, pretest green on it. The second case is gckywj.
- 2026-12-23T03:31 answer 1 delivered to shrimp (01a2a1ad-2570-77ed-8b05-1c38427c11fd): hug's PiG extension, pid 84024
- 2026-12-23T03:31 handed to crab: shrimp's session went silent (last seen 2026-12-12 05:19)
- 2026-12-23T04:43 doing/active -> done (done); was doing_since: 2026-12-23T02:53
