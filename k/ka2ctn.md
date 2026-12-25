---
id: ka2ctn
title: "Screen tests send Escape and a key at once, read as Alt+key on a busy Mac"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: ["land"]
rank: "zzzzzzzzzzzk"
created: 2026-12-25
updated: 2026-12-25
model: "claude-opus-5-6"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["crab"]
done_at: "2026-12-25T05:36"
done_release: "v2612.0.47"
---

## Goal
No tmux screen test sends a key after Escape before the screen shows that Escape was handled.

## Purpose
2026-12-25: the land of ysct15 and b5xz4c failed on TestTmuxActionKeepsTheSlot/list after 24 minutes, with every Linux and Windows job green. The task page stayed open where the test expected the next one.

## Principle
Wait for what the screen shows, never a fixed pause. No assertion is dropped.

## Details
Cause, proven on main: Escape and Enter arrive in one read, the terminal parser takes them as Alt+Enter, which hug ignores. Sending both in one tmux send-keys fails overview, list and board every time, with the same screen as the land. Same pattern in negate, reload, search, zbdbtm and TestTmuxGolden.

## Depends on

## Acceptance
- [x] Both keys in one send fails TestTmuxActionKeepsTheSlot on main; with the wait the whole tmux package passes
- [x] Every place in huginn/internal/tui/tmux that sends a key right after Escape waits first (list in a note)

## Notes


check 1: both keys in one tmux send-keys on main 8230a5bea: overview, list and board fail at slot_tmux_test.go:144 with the land's screen; with escape() the whole tmux package passes, 224 s, only TestTmuxServerChild skipped (a child helper). 54dbaab69a720e9d07e35cc0d0dc59be241fd1a6
check 2: slot (2), negate, reload, search, zbdbtm, TestTmuxGolden (palette) now wait through escape() in escape_tmux_test.go; every other Escape in the package is followed by a wait or is the last key. 54dbaab69a720e9d07e35cc0d0dc59be241fd1a6
AMEND answered at 3eea52cc1a9194f78eee4378386c31205ff33a9a (was 54dbaab69): (1) every Escape in the package goes through escape(), so the four places sheep named, negate:127 and any later one are covered; no bare Escape is left (grep). (2) escape() waits for a settled screen before (two equal reads 50 ms apart), then for a settled one that differs, with the texts in gone off it; the 7 Escapes that leave a task's page name 'Esc back'. Whole tmux package ok, 234 s on a busy Mac, only TestTmuxServerChild skipped (a child helper).
hug land (crab): step: replayed 3eea52cc1a9194f78eee4378386c31205ff33a9a as 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 onto origin/main 5741fa3eeb23f35791608ce5cb1556674a137ad3
hug land (crab): step: pushed 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 to ci/ysct15-b5xz4c-hx6xj7-8svjjp-69gmye-ka2ctn-land
hug land (crab): step: CI run 51760258364 on 0eabe83d59a0bcfcc84bf86a2543291b0db5e790
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 extras
hug land (crab): step: local green 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 macos
landed 54dbaab on main 2026-12-25: Screen tests: wait for the screen after Escape before the next key (ka2ctn)
landed 3eea52c on main 2026-12-25: Screen tests: every Escape goes through escape(), which waits for a settled…
landed 0eabe83 on main 2026-12-25: Land ka2ctn on main (ka2ctn)
hug land (crab): on main 0eabe83d59a0bcfcc84bf86a2543291b0db5e790 (CI RUN 51760258364, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
shipped in v2612.0.47 (54dbaab)
## History
- 2026-12-25T04:41 todo -> doing/active (take with z64afg)
- 2026-12-25T04:45 doing/active -> doing/review (review)
- 2026-12-25T04:47 answered review, by sheep, for crab (doing/review -> doing/active):
  > review by sheep
  AMEND 54dbaab69: the helper is right, but the same race is left in places where Escape is followed by a wait whose text is already on screen, so the next key still arrives in the Escape's read. Read from the commit, not run: (1) tmux_refresh_test.go:145 keys(Escape) from the open detail, then wait('HUG · repo · list'): the detail's crumb on line 133 reads 'HUG · repo · list ›', so the wait is true before Escape is handled, and keys('/') at :147 can be Alt+/. (2) q7n2zd_tmux_test.go:160 Escape out of a prompt, wait 'HUG · repo · overview', then send('V'): same shape if the overview header shows under the prompt. (3) reload_tmux_test.go:232 Escape, wait list, send('-l','q'): Alt+q. (4) q3sh69_tmux_test.go:192 Escape, wait 'state=!done · F clears' (a chip that stays), then more keys. Other Escapes I read have a not-wanted string in their wait (d3br33:141, hahr3c:124, pzxk8s:127) or an effect only the handled Escape gives; leave them. Fix: use escape() in these, or give the wait a string that only the handled Escape produces. Second: escape() returns on the first different screen; the header spinner (start.go:91, after 200 ms of a load, frame every 120 ms) and the markdown spinner (start.go:87) change the screen by themselves, so after a slow reload it can return early. Cheap hardening: also require the new screen to be the same on two reads 50 ms apart (as wait does), or take the text that must vanish ('Esc back') as an argument in slot and zbdbtm. The pulse does not matter: capture is plain text.
- 2026-12-25T04:47 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T04:47 answer 1 acknowledged by crab
- 2026-12-25T04:52 crab read the answer: hug task note ka2ctn "AMEND answered at 3eea52cc1a9194f78eee4378386c31205ff33a9a (was 54dbaab69): (1) every Escape in the package goes throug…"
- 2026-12-25T04:52 doing/active -> doing/review (review)
- 2026-12-25T05:03 answered review, by sheep, for crab (doing/review -> doing/active):
  > review by sheep
  APPROVE 3eea52cc1a9194f78eee4378386c31205ff33a9a. Read, not run: grep over the commit finds no Escape send left outside escape() (50 call sites, none raw); only huginn/internal/tui/tmux changed since 54dbaab69; go vet and gofmt clean on it. escape() waits for a settled before-screen, sends, then needs a settled screen different from before and free of the gone strings, so my crumb case (tmux_refresh:145) and the spinner case are covered. Limit: a spinner can still make a screen differ if the caller passes no gone and the Escape changes nothing else; every site where Escape closes a prompt over an unchanged header should name a gone string. I did not run the package.
- 2026-12-25T05:03 answer 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T05:03 answer 2 acknowledged by crab
- 2026-12-25T05:36 doing/active -> done (done, by release v2612.0.47: every check holds); was doing_since: 2026-12-25T04:41; doing_with: z64afg
