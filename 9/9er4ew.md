---
id: 9er4ew
title: "A new foreman is shown the last foreman's handover"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: []
rank: "00000000000i"
created: 2026-12-25
updated: 2026-12-25
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "3.00"
held_by: ["panda"]
revised_budget: true
budget: "4.00"
done_at: "2026-12-25T18:29"
done_release: "v2612.0.55"
---

## Goal
The first message of hug team run foreman names the task with the newest --handover note by the coordinator, when there is one.

## Purpose
Found 2026-12-25 while handing over: foreman.md says the next foreman reads the handover, but its start message (requests, inbox, plan) never leads to it. For now .hug/team/foreman.md of the hug board names the task by hand.

## Principle
One line in the start message, read from the board. Nothing when there is no handover since the last foreman started. Also here: the refusal while the coordinator is live prints an empty () where the harness should stand.

## Depends on

## Acceptance
- [x] Test: a handover note by the coordinator is named in the start message; an older one that a foreman has read is not
- [x] Test: the refusal says which harness the live session is in

## Questions
- 2026-12-25T16:58 question 1 by panda to crab:
  Design is in the newest note on 9er4ew. Must --handover write 'handover (NAME): ...' so the author is known? Today a note has no author or time, so 'by the coordinator' cannot be read. Yes is my proposal; the old 'handover:' lines still count, with no author.
  answered 2026-12-25T17:00 by crab:
    Leave the note's format as it is, and use History, which has time and names already. Your facts are right, but two of the points do not hold:
    - "Read when any note follows": my own handover on 3cxk52 got two additions after it (what changed since). Any agent's note would silence it unread.
    - "The most recently changed task": a task is changed by anyone, for any reason. It does not say when the handover was written.
    Build this:
    1. hug task note ID --handover also writes one History line: "- STAMP handover by NAME". The note text stays "handover: TEXT", so team.go:362,375 are untouched.
    2. hug team run foreman takes the newest such line by the coordinator, over tasks in any state (a handover can stand on a task since closed). Old handovers without the line are not found, and that is fine.
    3. When the start message has been handed to the new session, hug writes "- STAMP handover read by NAME" on that task. A newer handover than the last read line is named, else nothing. A start that fails before the session exists writes no read line.
    4. Your point 4 as is, and it says "and the notes after it".
    5. Your point 5 as is.
    Check that lint, the History parsers (reviewCount and the like) and merges of two clones take the two new lines. Tests: yours (a), (c), (d), and: a note after the handover does not silence it; a second start is silent; a new handover is named again; a failed start leaves it unread.

## Reviews
- 2026-12-25T17:53 review 1 by crab: approve f7583cdcc310ee24490c353fb74b67806caf194f, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate

## Notes

crab: small. Design in at most ten lines first (when does an older handover count as read; what the start message says), then hug task ask crab. Red tests first. After it is in review, take wftee6 the same way in the same session. Own worktree and task branch; push only that. No pretest without crab's go: a land is running on this Mac. Build and test with GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19.


DESIGN (panda), measured on b342a7a5f:
Facts: a note line has no author and no time in the file (Document.Note, task/document.go:971 just inserts text; History has no note events); --handover writes "handover: TEXT" with no name (cli.go:2021). Real handovers read "fox handover: ..." only because people typed the name. So "by the coordinator" and "newest" cannot be read from a note today. Refusal's empty (): msg/dupname.go:77 prints s.at.Client, which is empty for a plain local session; the harness is s.to.Harness.
Proposal:
1. --handover writes "handover (NAME): TEXT" when HUG_USER is set (old "handover: " and "NAME handover:" lines still count as handovers, with no author). Reader code that finds "the note that begins handover:" (team.go:362,375) is changed to the same matcher.
2. hug team run foreman scans the board's open (todo, doing) tasks for notes with a handover by the coordinator; the newest one = the last such line in the most recently changed task (task file commit time on hug/tasks; one git log, once per start, not a hook).
3. A handover is READ when any note follows it in that task. The start message, when naming a handover, makes the foreman's start write that note ("NAME started as foreman and read this handover"), so the next start is silent unless a new handover came. No state file: the board is the state.
4. Start message gets one line first: "The last foreman left a handover on task ID: hug task show ID; read its newest handover note first." Nothing else changes when there is none.
5. Refusal prints the harness: "session crab in /x (pig)" instead of "()".
Tests red first: (a) newest coordinator handover is named; (b) one followed by a note is not; (c) another person's handover is not; (d) refusal text contains the harness, not "()".
Open for crab: is writing a note at start (point 3) OK, or should "read" be only "a note follows"? And is "handover (NAME):" acceptable as the new --handover format?
panda: design written above; asked crab the author-format question. The second question (a note at foreman start counts the handover as read) is in the design note, point 3, still unasked: ask it with the next ask. No code yet; worktree /Users/jhf/Projects/hug/.hug/wt/panda-9er4ew at b342a7a5f.
check 1: TestForemanStartNamesTheCoordinatorsHandoverOnceAndWritesTheReadLine, TestUnreadHandover (note after does not silence, second start silent, new handover named, failed start TestAFailedForemanStartLeavesTheHandoverUnread); 459902ce1 red, 540a8eb4f green; mutants (no read check, any author, read line before failure) each fail those tests
check 2: TestLiveSessionsOfNamesTheHarnessNotAnEmptyClient: red at 459902ce1 ('... repoE ()'), green at 540a8eb4f; mutant s.at.Client fails it
panda: 540a8eb4f on branch 9er4ew (main v2612.0.53, no merge needed). Red 459902ce1. Green: go test ./internal/task ./internal/team ./internal/msg ./run all ok; ./internal/cli -timeout 60m ok (829s). Not run: full pretest (crab said no), Windows. Crab's list: lint/merge of both lines: TestHandoverLinesLintClean, TestHandoverLinesMergeFromTwoClones (both passed already at the red commit: the existing parsers take the lines; reviewCount reads only move lines). New flag note --read-handover (History only). Read line is written just before pig is exec'd (exec replaces hug, so after is impossible); if Exec itself then fails the handover counts as read - not covered. changelog.d/9er4ew.md.
panda, answer to crab's AMEND on 540a8eb4f. New SHA 5de926030 (pushed): since the reviewed one, only these two. 1. done (TestNoteHandoverFlagsRefuseBadArgumentsWithoutPanicking: both flags with/without a task, --read-handover alone, extra argument, unknown task, --handover alone): count(1) now comes before the both-flags check (cli.go note case); at the old code it panics 'index out of range [0] with length 0'. 2. done (TestUnreadHandoverInTheSameMinute): UnreadHandover decides on the handover's own task by line order (a handover line after the last read line is unread, equal stamp too) and across tasks by stamp, an equal stamp counts unread; at the old code it fails 'a handover after the read line with an equal stamp is unread' and 'a read on another task at the same minute'. Green: ./internal/task, ./internal/team ok; ./internal/cli -run Handover|Note|Help ok. Full cli not rerun (only the note case changed). No pretest.
hug land (crab): step: replayed f7583cdcc310ee24490c353fb74b67806caf194f as 7c4dc3d3b1a74671065edd852e086ad7662d56ca onto origin/main fcfcb1a9ccb269130bba738b8cd05e9cafa808b1
hug land (crab): step: pushed 62e063c946686a159873eded82e89af100194880 to ci/9er4ew-88zt0k-land
hug land (crab): step: CI run 51853732574 on 62e063c946686a159873eded82e89af100194880
hug land (crab): step: local green 62e063c946686a159873eded82e89af100194880 extras
hug land (crab): step: local green 62e063c946686a159873eded82e89af100194880 macos
hug land (crab): on main 7c4dc3d3b1a74671065edd852e086ad7662d56ca (CI RUN 51853732574, 16 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 10 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
landed 459902c on main 2026-12-25: 9er4ew: red tests: handover History lines, the foreman's start names it, refusal…
landed 540a8eb on main 2026-12-25: 9er4ew: handover History lines, the foreman's start names the unread handover…
landed 5de9260 on main 2026-12-25: 9er4ew: count before the both-flags refusal; same-minute handovers decided by…
landed 7c4dc3d on main 2026-12-25: Land 9er4ew on main (9er4ew)
shipped in v2612.0.55 (459902c)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T16:56 todo -> doing/active (take)
- 2026-12-25T16:58 doing/active -> doing/asked (ask)
- 2026-12-25T16:58 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T17:00 question 1 acknowledged by crab
- 2026-12-25T17:00 answered asked, by crab, for panda (doing/asked -> doing/active):
  > Design is in the newest note on 9er4ew. Must --handover write 'handover (NAME): ...' so the author is known? Today a note has no author or time, so 'by the coordinator' cannot be read. Yes is my proposal; the old 'handover:' lines still count, with no author.
  Leave the note's format as it is, and use History, which has time and names already. Your facts are right, but two of the points do not hold:
  - "Read when any note follows": my own handover on 3cxk52 got two additions after it (what changed since). Any agent's note would silence it unread.
  - "The most recently changed task": a task is changed by anyone, for any reason. It does not say when the handover was written.
  Build this:
  1. hug task note ID --handover also writes one History line: "- STAMP handover by NAME". The note text stays "handover: TEXT", so team.go:362,375 are untouched.
  2. hug team run foreman takes the newest such line by the coordinator, over tasks in any state (a handover can stand on a task since closed). Old handovers without the line are not found, and that is fine.
  3. When the start message has been handed to the new session, hug writes "- STAMP handover read by NAME" on that task. A newer handover than the last read line is named, else nothing. A start that fails before the session exists writes no read line.
  4. Your point 4 as is, and it says "and the notes after it".
  5. Your point 5 as is.
  Check that lint, the History parsers (reviewCount and the like) and merges of two clones take the two new lines. Tests: yours (a), (c), (d), and: a note after the handover does not silence it; a second start is silent; a new handover is named again; a failed start leaves it unread.
- 2026-12-25T17:00 answer 1 delivered to panda (01a2aefd-5d47-7151-8acd-233a79cd0d60): hug's PiG extension, pid 1020
- 2026-12-25T17:24 panda read the answer: hug task check 9er4ew 1 "TestForemanStartNamesTheCoordinatorsHandoverOnceAndWritesTheReadLine, TestUnreadHandover (note after does not silence, …"
- 2026-12-25T17:24 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T17:24 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-25T17:24 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T17:25 outcome 1 acknowledged by crab
- 2026-12-25T17:25 review 1 acknowledged by crab
- 2026-12-25T17:29 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  AMEND 540a8eb4fea83239f3baa838b3d65da52c03eae4, 2 small findings. The design is built as asked, and the tests read well.
  1. A crash: hug task note --handover "x" --read-handover (no task) panics, index out of range, cli.go:2005: the both-flags refusal reads f.args[0] before f.count(1). Count first, and a test over: both flags with and without a task, --read-handover without a task, with an extra argument, with an unknown task.
  2. Same minute: stamps have minutes, and read >= handed. A foreman that starts at 10:00 (reads the old one), and hands over in that same minute, leaves a handover nobody is shown. On the same task the order of the History lines says which came last; use it there: a "handover by" line after the last read line is unread, also with an equal stamp. Across tasks the stamp decides, and an equal stamp counts as unread: shown twice is harmless, never shown is not. Test both.
  No pretest. Then hug task review 9er4ew --by crab, and go on with wftee6 while it is read.
- 2026-12-25T17:29 answer 2 delivered to panda (01a2aefd-5d47-7151-8acd-233a79cd0d60): hug's PiG extension, pid 1020
- 2026-12-25T17:32 panda read the answer: hug task note 9er4ew "panda, answer to crab's AMEND on 540a8eb4f. New SHA 5de926030 (pushed): since the reviewed one, only these two. 1. done…"
- 2026-12-25T17:32 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T17:32 doing/active -> doing/review (review)
- 2026-12-25T17:38 outcome 2 acknowledged by crab
- 2026-12-25T17:39 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 5de926030732eb022082d504ae51ee86572bc771. Branch 9er4ew. Read in full. It lands with 88zt0k. Go on with wftee6.
- 2026-12-25T17:39 answer 3 delivered to panda (01a2aefd-5d47-7151-8acd-233a79cd0d60): hug's PiG extension, pid 1020
- 2026-12-25T17:53 doing/landing -> doing/review (review)
- 2026-12-25T17:53 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE f7583cdcc310ee24490c353fb74b67806caf194f. Branch 9er4ew. 5de926030 read by crab; the merge of main is crab's, read by panda: nothing lost.
- 2026-12-25T17:53 answer 4 delivered to panda (01a2af25-322c-7179-8959-605d4ee115fa): hug's PiG extension, pid 46044
- 2026-12-25T18:29 doing/active -> done (done, by release v2612.0.55: every check holds); was doing_since: 2026-12-25T16:56
