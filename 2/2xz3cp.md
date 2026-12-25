---
id: 2xz3cp
title: "TUI: an epic line between rows reads as belonging to the row above"
state: "done"
type: "bug"
priority: "high"
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzxbh"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
model: "claude-sonnet-5-5"
effort: "medium"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["cat","crab"]
done_at: "2026-12-21T13:33"
---

## Goal
A section's epic line reads as the heading of the rows below it, never as a detail of the row above

## Purpose
jhf 2026-12-20 on statbus RECENTLY DONE: '93qhr5 Go telemetry ...' then '↳3rpv14 Run StatBus on Kubernetes · NEXT UP' read as 93qhr5 feeding 3rpv14; 93qhr5 has no epic, dependency or dependent; the line heads the next row (a 3rpv14 child)

## Principle
Layout says what belongs to what: a heading sits with what it heads, and ↳ means one thing across the TUI

## Details
huginn/internal/tui/group.go epicLine (s7yrr1). Options: a blank row above the epic line, or wording such as '3rpv14 Run StatBus on Kubernetes (epic · NEXT UP):' with the children's tree marks; the task page also uses ↳ for dependencies and children.

## Depends on

## Acceptance
- [ ] ~~TUI golden (fail-first): a plain row followed by children of an epic shown elsewhere draws the epic line visibly apart from the row above~~ (not relevant: superseded by check 5 (crab 05:02): the ghost epic line is now its own row in the id and title columns, no ·, dim, with '· SECTION'; it no longer reads as a child of the row above (s7yrr1/epics.txt: 'OPS000 Ops' then 'LAUNCH Launch · NEXT UP'). A blank row would waste a row., crab, 2026-12-21)
- [x] @jhf: on the statbus board the RECENTLY DONE line no longer reads as 93qhr5 feeding 3rpv14
- [ ] ~~TUI golden (fail-first): the epic line has no ↳, and each child's tree mark starts in the epic's id column, so the tree runs from the epic down to its children~~ (not relevant: jhf 2026-12-21 01:10 reversed it: marks stay between id and title, replaced by check 5, crab, 2026-12-20)
- [x] No ↳ is left in TUI output (grep over goldens and render code): lists and trees use └, ├ and │
- [x] TUI golden (fail-first): the epic line has its id in the id column and its title in the title column, no ↳; the children's ├/└ sit between id and title, under the epic title's first letter

## Questions
- 2026-12-21T00:20 question 1 by crab to jhf (check 2):
  @jhf: on the statbus board the RECENTLY DONE line no longer reads as 93qhr5 feeding 3rpv14
  answered 2026-12-21T13:33 by jhf:
    So while this ticket is okay, you can see from pasted image that the recently done is lacking the epic above the first one.

## Notes

jhf 2026-12-20 14:04 (screenshot, hug board NEXT UP): '↳g681hf Each agent ...' then '> h31csj  └ A member ...'. Two misreads: (1) the ↳ before g681hf reads as g681hf being a child of something above, though g681hf has no parent (an epic heads its line; hug keeps two levels); (2) the child's └ sits in the title column, so it seems to hang from the word 'agent' in the epic's title, not from the epic. jhf: 'Maybe just show that then, so it follows visually'. Ruling: the epic line drops the ↳ (it is the parent, not a child) and the children's tree marks start in the epic's id column, so the line visibly runs from the epic id down to each child, the same shape as an epic drawn with its row. Golden for both, fail-first.

jhf 2026-12-20 14:27: 'both ↳ and └ work, but the latter seems more connected, the former more like a newline (old style return).' Ruling: └ (with ├ and │ where several follow) is the one mark for 'hangs under', across the TUI: section trees, the task page's DEPENDENCIES and CHILDREN lists, and the place cell (placeCell '↳gem59b'). ↳ goes. Goldens updated in one commit, reviewed by diff.

jhf 2026-12-21 01:09 (statbus IN PROGRESS, v2612.0.12): '↳3rpv14 Run StatBus on Kubernetes via Helm chart and Argo CD · ASKED' over cdmzy6/5amxt1/qm20wj ├ and 93hw46 └, the marks in the title column: same misread, asked 'so the header reads right?'. crab: next after vm3vm8, crab does it.

jhf 2026-12-21 01:10 ruling ('go with this'): ids stay in one column; the tree is a tree of titles: 3rpv14 + title in the columns, then 'cdmzy6  ├ k8s: ...' ... '93hw46  └ ...', marks under the epic title's first letter. Check 3 struck, check 5 added.

crab 01:14: mechanic, next free slot (not crab: jhf asked to delegate). Rulings: check 5 layout (id column, title column, ├/└ under the epic title's first letter), ↳ gone everywhere (check 4), one golden commit reviewed by diff; hd74ct follows in the same run.


check 5: fail-first: TestEpicLineIsInTheColumnsAndMarksHangFromItsTitle failed on old code, passes on 3f399ec8a (mutant idCell-1 fails it). CI run 50722946958: 18/18 on 3f399ec8a
check 4: TestNoReturnArrowInRenderCode (mutant: '// ↳' in group.go fails it); render code has no ↳; goldens regenerated. Left: p87ngv/qcq3tm/zbdbtm attachments, colours-overview.ans, reload/torn-*.txt (recorded fixtures, not output). Dependency/children/links/needed-by rows use ├ └ (treeMark, detail.go); footer legend '↳ epic' dropped; placeCell is └gem59b. CI 50722946958 18/18 on 3f399ec8a
cat: 3f399ec8a on 2xz3cp and ci/2xz3cp, CI 50722946958 18/18. Entry in changelog.d/2xz3cp.md (not CHANGELOG.md). Check 1 (blank row above) NOT done separately: the epic line is now a row in the columns with marks under its title; ask architect/crab if a blank row is still wanted. Check 2 is jhf's. Choices I made inside the rulings: footer '↳ epic' legend removed (no ↳ left to explain); continuation lines of wrapped ├ items have no │. hd74ct next.
crab APPROVE 3f399ec8a (CI 50722946958 18/18): read s7yrr1/epics.txt and the other goldens: ids in one column, epic line id+title in the columns, ├/└ under the epic title's first letter, no ↳ (footer legend dropped too). cat's two choices (no ↳ legend; no │ on wrapped ├ continuation lines) are fine. crab lands; check 2 is jhf's after release.
cat handover: work finished at 3f399ec8a (CI 18/18, run 50722946958). Waiting for crab to land it; hd74ct is blocked by this task's open check 2 (jhf's). Worktree /Users/jhf/Projects/hug/.hug/wt/cat-2xz3cp, branch 2xz3cp clean. Next: when crab says hd74ct is free, rebase onto origin/main, take hd74ct, build in huginn/internal/tui/sectionframe.go, entry in changelog.d/hd74ct.md. Mind the new TestNoReturnArrowInRenderCode: no ↳ in non-test .go files.
crab: on main ce607a514ca55b75e4249f1e09f1e918534103ac (CI 50732191434 18/18).
landed 3f399ec on main 2026-12-20: tui: the epic line is a row in the id and title columns; ↳ gone, trees use ├ └…
landed ce607a5 on main 2026-12-21: Land 2xz3cp on main (2xz3cp)
shipped in v2612.0.16 (3f399ec)
file:paste-1332.png (149274 bytes, sha256:84fe6a1e) pasted from the clipboard in hug tui
check 2: jhf 2026-12-21 13:33 local: 'this ticket is okay' (answer 1); the missing first-group epic line is 2qbtmw
Reflection (open, 2026-12-21, crab): Epic lines between rows no longer read as belonging to the row above; jhf okayed. The first group's missing epic line is 2qbtmw.
## History
- 2026-12-20T20:31 todo -> doing/active (take)
- 2026-12-21T00:02 doing/active -> doing/waiting (wait)
- 2026-12-21T00:20 doing/waiting -> doing/asked (ask); was waiting_asked_by: cat; waiting_on: 3f399ec8a landing on main by the foreman; check 2 is on the statbus board; waiting_since: 2026-12-21T00:02
- 2026-12-21T04:44 handed to crab: cat's session went silent (last seen 2026-12-09 12:11)
- 2026-12-21T13:33 answered asked (check 2), by jhf, for crab (doing/asked -> doing/active):
  > @jhf: on the statbus board the RECENTLY DONE line no longer reads as 93qhr5 feeding 3rpv14
  So while this ticket is okay, you can see from pasted image that the recently done is lacking the epic above the first one.
- 2026-12-21T13:33 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-21T13:33 answer 1 acknowledged by crab
- 2026-12-21T13:33 crab read the answer: hug task check 2xz3cp 2 "jhf 2026-12-21 13:33 local: 'this ticket is okay' (answer 1); the missing first-group epic line is 2qbtmw"
- 2026-12-21T13:33 doing/active -> done (done); was doing_since: 2026-12-20T20:31
