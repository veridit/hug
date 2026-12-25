---
id: nhf7jj
title: "Command palette: Up appears to choose the highlighted command"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: ["tui"]
rank: "zzzzzzzzzzzf"
created: 2026-12-23
updated: 2026-12-23
model: "gpt-6.1-sol"
branch: "nhf7jj"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-23T15:28"
done_release: "v2612.0.33"
---

## Goal
Up and Down move the highlight without invoking a command or leaving the palette.

## Purpose
Jørgen 2026-12-23 17:43Z: Down works but Up appears to select the current item.

## Principle
Navigation never executes an action. Preserve deliberate selection keys.

## Details
Reproduce against v2612.0.32 in an isolated terminal and test the actual key dispatch.

## Depends on

## Acceptance
- [x] A regression test reproduces the reported behavior before the fix and passes afterwards.
- [x] Verify Down, Up and deliberate selection in a terminal.

## Notes


Reproduced on installed v2612.0.32 in isolated tmux, command history [board]: : Down shows 14 choices, Up fills : board and leaves 1 choice. It recalls, not executes. Regression 0d1c398b5 failed: after up: prompt ":" input "board" row 0, want empty palette at row 0.
check 1: TestPaletteArrowsStayOnChoicesWithHistory red at 0d1c398b5, green after the fix. Palette, history and help tests passed in 6.760s.
check 2: Isolated tmux 110x30 with saved board command: view → Down filter → Up view, all 14 choices still visible. Enter opened view with 4 choices. Reopening and pressing Up first recalled board.
hug land (crab): step: replayed c76aa83ad39caf2197bac4a4399f5de6bdc1c29a as 661c653096775404b77b06b87c268d6aaad10894 onto origin/main 96a7e69ba559d7608904aa49d1975dc41222cc94
hug land (crab): step: pushed 661c653096775404b77b06b87c268d6aaad10894 to ci/rkp98x-nhf7jj-land
hug land (crab): step: CI run 51408365446 on 661c653096775404b77b06b87c268d6aaad10894
hug land (crab): step: local green 661c653096775404b77b06b87c268d6aaad10894 extras
hug land (crab): not landed: batch rkp98x, nhf7jj: CI run 51408365446 is red: test (ubuntu 1/4)=failure; main unchanged
fix: fix the defect on the branch of rkp98x nhf7jj, push it, then hug land rkp98x nhf7jj   (a red job is never rerun)
hug land (crab): step: replayed c76aa83ad39caf2197bac4a4399f5de6bdc1c29a as 655ae7608e8bf30d64f50b79211dbded5e6c3023 onto origin/main eff43272ff8d9201aa3a838f7133dc29a981a82d
hug land (crab): step: pushed 655ae7608e8bf30d64f50b79211dbded5e6c3023 to ci/rkp98x-nhf7jj-land
hug land (crab): step: CI run 51413471845 on 655ae7608e8bf30d64f50b79211dbded5e6c3023
hug land (crab): step: local green 655ae7608e8bf30d64f50b79211dbded5e6c3023 extras
hug land (crab): step: local green 655ae7608e8bf30d64f50b79211dbded5e6c3023 macos
hug land (crab): on main 655ae7608e8bf30d64f50b79211dbded5e6c3023 (CI RUN 51413471845, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 0d1c398 on main 2026-12-23: Test: Up after Down recalls a command instead of moving back (nhf7jj)
landed c76aa83 on main 2026-12-23: Keep palette arrows on completions after navigating (nhf7jj)
landed 655ae76 on main 2026-12-23: Land nhf7jj on main (nhf7jj)
Reflection (open, 2026-12-23, crab): Reproduced with saved history in a real terminal: Up recalled board after Down instead of moving back. Keep arrow navigation distinct from history until the palette reopens. Tested Enter and deliberate first-Up recall, landed at 655ae7608 in CI run 51413471845.
shipped in v2612.0.33 (0d1c398)
## History
- 2026-12-23T13:43 todo -> doing/active (take)
- 2026-12-23T14:35 doing/active -> doing/review (review)
- 2026-12-23T14:35 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE c76aa83ad39caf2197bac4a4399f5de6bdc1c29a. Regression red then green, isolated tmux verified navigation, Enter and first-Up history. Full pretest exit 0.
- 2026-12-23T15:28 doing/active -> done (done); was doing_since: 2026-12-23T13:43
