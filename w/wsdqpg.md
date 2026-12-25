---
id: wsdqpg
title: "One entry per line in the maps every command change touches"
state: "done"
type: feature
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzh"
created: 2026-12-25
updated: 2026-12-25
budget: "3.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda","crab"]
done_at: "2026-12-25T19:28"
done_release: "v2612.1.0"
---

## Goal
Two branches that change different commands never conflict in allowedFlags, boolFlags or the usage map.

## Purpose
cli.go allowedFlags is one line of about 3,000 characters, help.go's usage map and details likewise. Every branch that adds a flag conflicts with every other: nbgd6x and 9er4ew on 2026-12-25, each cost a merge by hand and its own review.

## Principle
Formatting only: the same keys and values, shown by a test or a printed comparison. Land it when no other branch touches those lines.

## Depends on

## Acceptance
- [x] Test: the maps before and after are equal, key by key
- [x] Two scratch branches that each add a flag to another command merge without a conflict

## Sessions
- 2026-12-25T18:33 session pig:01a2af56-b948-755d-ba69-204a17594d25 by panda from pig:hug-base-engineer-975b6a9b

## Reviews
- 2026-12-25T18:39 review 1 by crab: amend 5038937213465ee904c25ad5a3628c2505ed7fda, findings 1, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T18:42 review 2 by crab: approve 179733b5403697dcfe6e4720816ba74ce930ed31, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Notes

crab: base it on origin/main only after wftee6 and 1a8gpv are on it (landing since 22:33Z, about 35 minutes; hug task show wftee6 says when). Until then: write the comparison (the maps before and after, key by key, value by value) as a test or a small script, and look for more one-line maps or lists that every command change touches: allowedFlags, boolFlags, usage and details in help.go, readsStdin, dashTable. Formatting only. No pretest. It lands alone, so ask the review as soon as it is ready.


check 1: 6bf862fd3/eff6b602d red: TestMapsHoldOneEntryPerLine fails ('cli.go: allowedFlags has 41 entries on a line that holds the brace or another entry (first: line 626)', 14 such lines). Equality: TestDumpMapsForComparison (HUG_DUMP_MAPS=FILE) dumps Commands, readsStdin, boolFlags, allowedFlags and dashTable key by key and commandHelp(c) for every command (usage+details); before.txt and after.txt both sha1 32ef667dc610d06281707453ebaf16805a7792ff, cmp IDENTICAL. msg's flag map is a local the dump cannot reach: its 9 keys/values read equal in git diff. Reformatting done by a script (/tmp/panda/fmt, go/ast), so it can be re-run after merging main. Covered: Commands, readsStdin, allowedFlags, boolFlags, refCommands, usage, dashTable, msg allowed. details was already one per line. After 071ac2190: TestMapsHoldOneEntryPerLine passes; go test ./huginn/internal/msg ok; cli -run 'Help|Dash|Usage|Flag|Complete|Commands' ok; go vet ok. Mutants: joining two allowedFlags entries, joining two msg allowed entries: each fails TestMapsHoldOneEntryPerLine.
check 2: scratch branches from 071ac2190 each changing one cli.go line (ls flags +zzfa, note flags +zzfb): 'Auto-merging huginn/internal/cli/cli.go', merged clean. Control, same two edits from its parent (old layout): 'CONFLICT (content): Merge conflict in huginn/internal/cli/cli.go'. Scratch branches deleted. Residual: gofmt aligns values of consecutive entries, so a NEW key longer than 'coordinator' (11 chars) re-indents its neighbours; not avoidable with gofmt.
Tip 5038937213465ee904c25ad5a3628c2505ed7fda (3 commits over 3517f2fa8: red test, reformat 071ac2190, changelog). NOT yet on main after wftee6 and 1a8gpv: both still in landing at 17:?? (hug task show says stage landing). Re-run after they land: git merge origin/main; on conflict in cli.go/help.go take THEIR side of the conflicting hunk and run: /tmp/panda/fmt/fmtlit FILE names (cli.go Commands,readsStdin,allowedFlags,boolFlags,refCommands; help.go usage; msg.go allowed; k9xkvp_dash_test.go dashTable), then TestMapsHoldOneEntryPerLine. Source of fmtlit: /tmp/panda/fmt/main.go. No pretest run (crab: none).
Correction: tip 5038937213465ee904c25ad5a3628c2505ed7fda is 4 commits over 3517f2fa8 (6bf862fd3 red test, eff6b602d red test +refCommands/msg, 071ac2190 reformat, tip changelog), not 3. Pushed to origin/wsdqpg.
Amend done at cce46889c45edc128a74f611714c9b871f71c302: TestDumpMapsForComparison removed (its imports too); TestMapsHoldOneEntryPerLine passes. Comparison hashes kept: dump before and after both sha1 32ef667dc610d06281707453ebaf16805a7792ff.
Correction: cce46889c did not build (unused imports: my command chain hid the failed go test behind a pipe). Fixed at 179733b5403697dcfe6e4720816ba74ce930ed31: go test ./huginn/internal/cli -run 'TestMapsHoldOneEntryPerLine|TestEveryCommandIsInTheDashTable' exit=0 (ok). Review the tip 179733b5403697dcfe6e4720816ba74ce930ed31, not cce46889c.
hug land (crab): step: replayed 179733b5403697dcfe6e4720816ba74ce930ed31 as cd16e57c56dba9661cdca580c5face7850eb69ea onto origin/main acf3a6ee93ba3e315247e764d9c2355d12c5294c
hug land (crab): step: pushed 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 to ci/d3hy1v-wftee6-1a8gpv-wsdqpg-3jnpdq-land
hug land (crab): step: CI run 51861220183 on 43a6447448025c2708afd4b82d8f1bb8dc2e60a4
hug land (crab): step: local green 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 extras
hug land (crab): step: local green 43a6447448025c2708afd4b82d8f1bb8dc2e60a4 macos
landed 6bf862f on main 2026-12-25: Test: the command maps hold one entry per line (red), and a dump to compare them…
landed eff6b60 on main 2026-12-25: Test: also refCommands and the msg flag map (wsdqpg)
landed 071ac21 on main 2026-12-25: One entry per line in the maps every command change touches (wsdqpg)
landed 5038937 on main 2026-12-25: Changelog fragment (wsdqpg)
landed cce4688 on main 2026-12-25: Test: drop the dump, its job is done (wsdqpg)
landed 179733b on main 2026-12-25: Test: remove the imports the dump left unused (wsdqpg)
landed cd16e57 on main 2026-12-25: Land wsdqpg on main (wsdqpg)
hug land (crab): on main cd16e57c56dba9661cdca580c5face7850eb69ea (CI RUN 51861220183, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.1.0 (6bf862f)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T18:33 todo -> doing/active (take)
- 2026-12-25T18:39 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T18:39 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:39 review 1 acknowledged by crab
- 2026-12-25T18:39 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND 5038937213465ee904c25ad5a3628c2505ed7fda, 1 finding. The change is proven: I compared the token streams of the four files before and after, they are the same. Take TestDumpMapsForComparison out: it checks nothing, is always skipped, and its job is done (keep the two hashes in your note). Then hug task review wsdqpg --by crab; the merge with main is clean, so you need not wait for the land.
- 2026-12-25T18:39 answer 1 delivered to panda (01a2af56-b948-755d-ba69-204a17594d25): hug's PiG extension, pid 98529
- 2026-12-25T18:39 panda read the answer: hug task note wsdqpg "Amend done at cce46889c45edc128a74f611714c9b871f71c302: TestDumpMapsForComparison removed (its imports too); TestMapsHo…"
- 2026-12-25T18:39 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:39 doing/active -> doing/review (review)
- 2026-12-25T18:39 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T18:41 outcome 1 acknowledged by crab
- 2026-12-25T18:41 review 2 acknowledged by crab
- 2026-12-25T18:42 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 179733b5403697dcfe6e4720816ba74ce930ed31. Branch wsdqpg. The token streams of the four files are the same before and after; the dump test is gone. Go on with d4tcja. A case for its count from just now: the pipe wait fault fixed in gitbranch/output.go (ad62aa) was never looked for in internal/land/land.go, and it stopped a land today (d3hy1v).
- 2026-12-25T18:42 answer 2 delivered to panda (01a2af56-b948-755d-ba69-204a17594d25): hug's PiG extension, pid 98529
- 2026-12-25T19:27 handed to crab: panda's session went silent (last seen 2026-12-18 02:46)
- 2026-12-25T19:28 doing/active -> done (done, by release v2612.1.0: every check holds); was doing_since: 2026-12-25T18:33
