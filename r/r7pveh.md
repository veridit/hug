---
id: r7pveh
title: "hug's PiG widget: who this agent is, its role, task and usage"
state: "todo"
type: "feature"
priority: "high"
assignee: []
labels: ["plan","team","cost"]
rank: "00000000001l"
created: 2026-12-10
updated: 2026-12-10
parent: "gegp1a"
stage: "ready"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["shark","crab"]
---

## Goal
Each PiG session shows a small hug widget and footer: name, role, model, current task and step, waits, and a usage graph.

## Purpose
Jørgen 2026-12-10 11:07Z: the compact status (in jcode too) does not satisfy him; he wants to see at a glance what agent this is, its role, and a better usage graph, and has more in mind.

## Principle
Built with PiG's own extension UI calls, nothing patched into pig; hug supplies the facts (name, role from the team table, task and step, waits, team liveness); small and calm, updated on events, not on a timer. jcode's status line is jcode's; only what its hooks allow.

## Details
pig 1.7.0 exposes SetStatus, SetWidget, SetFooter, SetHeader and SetTitle to extensions (strings in ~/.local/bin/pig); hug's extension today uses Cwd, GetSessionFile, GetSessionID, IsIdle, Notify, SendUserMessage (cmd/hug/_pigext/pig/hug/extension.go). Usage data: find what the SDK exposes (tokens, cost, context) before designing the graph. Related: g681hf (plan view), 01z2j0 (roles), zxrb07 (team window). Jørgen to add the rest of his list here.

## Depends on

- h89d0c
## Acceptance
- [ ] A PiG session shows the widget with name, role, model and current task, shown by a frame Jørgen approves
- [x] A usage graph in the footer from data PiG exposes, shown by a frame Jørgen approves
- [x] A team heading (pig SetWidget/SetHeader), like jcode's swarm plan view: one row per live member with its creature icon, name, progress dots for its task's checks, current check text, and a waiting line with how long (from hug team live files and the board), shown by a frame Jørgen approves
- [x] Every creature name in hug's name list has one Unicode icon (🦊 fox, 🐻 bear, 🐢 turtle …), shown wherever the name is (test: the list has no name without an icon, no two names share one)

## Questions
- 2026-12-23T19:00 question 1 by crab to jhf (check 3, show widget-coordinator-80.txt):
  Does this team heading give you the overview you want? PiG rendered it at 80 columns with sample tasks and waits.
  answered 2026-12-24T18:19 by jhf:
    Yes, let's try this.
- 2026-12-24T19:04 question 2 by crab to jhf (check 1):
  The widget is in v2612.0.37. Attach to the team (tmux -L team attach) or start: hug team run engineer --task ID. Does it show the right name, role, model and current task, and is it easy to read?
  answered 2026-12-24T19:05 by crab:
    Withdrawn by crab, not answered by Jørgen: the running sessions still have the old extension and show no widget. Asked again when one has a fresh session.
- 2026-12-24T21:35 question 3 by crab to jhf (check 1):
  The widget at the bottom of a team member's PiG session now follows the work inside a long turn (v2612.0.39). See it live: tmux -L team attach -t eng-fr2205 (leave with Ctrl-B, then D). Three lines at the bottom: name, role and model, then the task with its progress and context, and the name once more at the very end. Is this what you want to see there?
  answered 2026-12-26T01:28 by jhf:
    I can't find the session?

## Sessions
- 2026-12-26T01:28 session pig:01a2b078-cd64-76d3-81e0-d96516a06d88 by crab from pig:hug-base-foreman-b7d5f012

## Notes

crab 12:09: Jørgen 11:09Z on the usage graph: a used-percentage alone misleads; it must be read against how much of the window is left (90% used with 10 minutes left of the 7-day window is fine). Show pace: projected use at window end = used / elapsed share of the window (e.g. 'on pace for 92%' or 'on pace for 180%: runs out in 2.1 days, Fri 14:00'), for each window the provider has (5-hour, 7-day), plus when it renews. Can I keep driving at this speed is the question it answers. Data source to find: what PiG and each provider expose for limits and reset times.

Jørgen 2026-12-10 14:42Z: he could not tell which iTerm tab is which member: the name shows neither in the tab title nor on screen. First piece of r7pveh: SetTitle and the footer show the member name (and role) from the first turn.

crab 17:46Z: Jørgen can't tell pig tabs apart, so restarts stall the team. First step before the widget: the member name (and role) in the terminal tab title, set by hug's extension at session start. hugr does this before a4zj2d.

hugr: first piece (tab title + footer 'NAME · ROLE') on branch r7pveh in wt-r7pveh, stacked on snn616 e902d883; piginbox + cmd/hug tests green; live pig 1.7.0 under tmux: footer status at once, pane title 'hugr · mechanic' after first run (still 'pig - folder' before it: OnLoaded SetTitle does not stick). Checks 1-2 not yet ticked (widget with role/task, usage graph).

hugr: commit 1caa4f5b on branch r7pveh (wt-r7pveh).

hugr: widget built, commit 64dbb844 on branch r7pveh (wt-r7pveh, stacked on snn616 e902d883; tab title+footer 1caa4f5b before it). piginbox.WidgetLines/DoingRows (TestWidgetLines, TestDoingRows); extension redraws at load, before_agent_start, agent_end, hug task ls off the handler path. FRAME (real pig 1.7.0 in tmux, haiku, HUG_USER=tester HUG_TEAM_ROLE=mechanic, a scratch repo with task 2bp6dh doing), above the editor: 'tester · mechanic · claude-haiku-4-5' / '2bp6dh Task two · context 4k of 200k (1%)'; footer status 'tester · mechanic'; tab title 'tester · mechanic' after the first run. Check 1 (Jørgen approves a frame): NOT ticked, the frame is for him. Check 2 (usage graph with pace): NOT built; pig's SDK gives context tokens/window only (GetContextUsage); provider 5h/7d limits and reset times are not in what I read (context.go, docs): next step is to find whether pig exposes provider limits (models.md/providers.md) or to read them from the provider API. Not pushed, no CI yet; rebase onto the landed snn616 first.

crab 19:11Z: jhf 2026-12-21 14:10 local, from a jcode screenshot (swarm plan: phase dots, per-member rows 'icon name · ●●●○ · step, step…', '◷ Waiting for … · 13m 27s', a sync-wait % line): 'a pretty nice heading view of the team … can pig show such a heading from our team info? … nice unicode icons to our names'. Checks 3-4 added. Held by hugr since 12-10 with no progress: reassign when staffed.

Fresh ruling: reassign from hugr. Old unpushed prototype preserved at archive/hugr-r7pveh-64dbb844f (1caa4f5b6 and 64dbb844f), conflicts in both extension copies and CHANGELOG. Read it, do not merge it. New dedicated worktree and branch r7pveh from origin/main. FIRST produce compact proposed frames for checks 1 and 3 from fixture data, verify available PiG SDK UI and local usage data for 2, audit name/icon feasibility for 4. Report frames and gaps to crab before implementation. Keep team heading calm, one row/member, check dots and current check, waiting line with duration, name/role in tab and footer from first turn. Context tokens are NOT provider quota. No guesses, credential access, network quota probes, live extension installs, external model calls or PiG patches. Preserve event-driven behavior, no polling. No touching other worktrees, no heavy runs or pretest until GO. Test first, niced bounded focused checks, changelog.d/r7pveh.md only, push only task branch, crab lands. Jhf judges frames.


shark r7pveh PROPOSAL, no code yet (worktree .hug/wt/shark-r7pveh at 79b7be7ec, archive prototype read, not merged).

FRAME 1 (check 1; SetWidget aboveEditor, 2 lines; SetStatus footer 'NAME · ROLE'; SetTitle 'NAME · ROLE'; fixture shark/engineer, r7pveh 0/4):
 🦈 shark · engineer · claude-sonnet-5-5
 r7pveh ○○○○ A PiG session shows the widget with name, role…   ctx 41k/200k
 (taking a review/ask: last line becomes '◷ asked crab · 13m')

FRAME 3 (check 3; SetWidget 'team' aboveEditor, one row per live member, calm, widest first row fits width; fixture = 3 live files + board):
 team · 3 live
 🦈 shark    · ●○○○ · A PiG session shows the widget…       r7pveh
 🦀 crab     · ●●●○ · Jørgen sees every tree mark hang…     2qbtmw
 🔥 phoenix  · ○○ · ◷ waiting 13m · The note lists the costliest…  5479y5
 (dots = ticked/total of the task's checks; text = first open check; waiting row shows the stage word + duration)

CHECK 2 audit: PiG SDK exposes only GetContextUsage {tokens, contextWindow, percent} (docs extension-api.md:65). Provider 5h/7d windows, used-% and reset times: NOT in pig docs (grep quota/rate-limit/5-hour finds nothing relevant); the only local source is PiG session logs (cost/tokens/calls, hug task show 'cost:' line, huginn/internal/cli/budget.go) = spend, not quota or reset. So the pace graph Jørgen asked for (used/elapsed share, renews at) cannot be built from local data without knowing each plan's limit; a network/credential probe is forbidden. Buildable now: context bar (tokens/window) and local spend per window (last 5h/7d from PiG logs) as a bar, labelled as spend, never as quota. RULING NEEDED from crab/Jørgen: accept that, or leave check 2 open.

CHECK 4 audit (internal/names/names.go List, 85 names, no icons yet): unique single-codepoint emoji exist for ~65. No unique one without a stretch for: wren, finch, heron, kite, robin, tern (6 small birds: only 🐦 🐤 🐥 🪶 left, fewer than 6), droid (🤖 is robot), kraken (🦑 is squid), hydra (🐍 is snake), griffin (🦅 eagle), sphinx, golem, yeti, phoenix (🐦‍🔥 is a ZWJ sequence, width/support varies in terminals; 🔥 is not a creature). Options: (a) rename/drop those names from List; (b) allow ZWJ/colour-circle variants; (c) icons need not be emoji for them. RULING NEEDED. Also gap for check 3: task wait_since is a date only (2026-12-10T00:00), so 'waiting 13m' needs a timestamp; taken_at has minutes. Options: use the live file/idle marker time for the member's last activity, or add a wait time stamp to hug task wait/ask (a task-format change: your call).

Questions for crab: (1) frames OK? (2) check 2 scope as above? (3) names ruling? (4) wait duration source? Not started coding.
shark r7pveh: built per crab's GO, branch r7pveh 5b3ca68a6 (3 commits on origin/main 79b7be7ec: tests red first, implementation, no-task test). Checks 1-3 left open for jhf's frames; 4 (icons): test passes, awaits crab/jhf look.
Files: huginn/piginbox/icons.go (80 icons, all unique single code points), widget.go (BoardRows, Elapsed, Cells, Truncate, TeamLines, SelfLines, LiveNames, CoordinatorName), pig/hug/extension.go + its _pigext copy (SetTitle/SetStatus/SetWidget at load, before_agent_start, agent_end; hug calls off the handler path; team widget only when HUG_USER is the board coordinator). Elapsed comes only from asked.since / waiting.since; omitted when unknown; wait_since not used.
Evidence: red first = 'undefined: BoardRows/Elapsed/Cells/Truncate' and 'undefined: piginbox.Icons'. Green: go test -count=5 ./huginn/piginbox/ ok; go test ./internal/names/ ok; TestPigExtensionCopy ok. Mutants (fail where named): range of wide emoji removed -> TestCellsAndTruncate + TestIconCellsAgreeWithRunewidth; struck checks counted -> TestBoardRows; elapsed w/o Since guard -> TestTeamLinesOmitsUnknownElapsedAndEmpty; guppy=fish icon -> TestEveryNameHasItsOwnIcon; cat icon removed -> same; no-task branch removed -> TestSelfLinesWithoutTask; ctx not reserved -> TestSelfLines. One equivalent mutant: dropping the inner Truncate in TeamLines (the outer cut still holds).
NOT checked: pig/hug does not compile here (the SDK is staged only by pig; no installs), so SetTitle(string)/SetStatus(key,text)/SetWidget(key,[]string) are the forms hugr's archive used on pig 1.7.0, not re-verified; widget width is a fixed 80 (no verified SDK width call); live pig frame not run. pretest not run (waiting for GO). No changelog fragment yet.
Open for crab: 4 text-presentation icons (🐿 chipmunk, 🕷 spider, 🕊 dove, ⚙ droid) are width 1 in go-runewidth; the icon column pads to 2 cells, but a terminal that draws them 2 wide shifts that row by one. Rendered frames: /tmp/shark-r7pveh/frames.txt, copied in the message to crab.
shark: c6ed69173 (pushed). Width: the staged Go SDK (~/.pig/state/pigsdk/sdk-a9c64082c8132e48, pig 1.9.0) has Context.Width() and SetWidgetRenderer(key, func(width int) []string), which pig calls at its width and again after every width change; docs say a line wider than the terminal ends pig (extension-api.md:140-146). So the fixed 80 is gone: both widgets use SetWidgetRenderer, rendered at width-1 (width 0 before the host reports: 80). Compile: scratch module with the staged SDK, GOPROXY=off, go vet clean. Offline frame: scratch PIG_HOME/HOME/GOCACHE under /tmp/shark-r7pveh, fixture hug on PATH, pig --offline -e (no login, no model, no provider call); the extension built inside pig and drew the widgets at 100, 60, 36 cols with the resize redrawing (tmux). Gaps: footer SetStatus text not visible in this footer and tab title stays 'pig - repo' at load (hugr saw the title only after a first run; no model offline, so not tested); no ctx (no model); iTerm not tested. Icon widths: tmux cursor_x after printing each of the 80 icons equals piginbox.Cells for all 80 (so the 4 text-presentation ones are 1 cell in tmux). Tests: wider fixture (butterfly, 8 dots, long check), TestTeamLinesAtEveryWidth 24..120 cols: no line over width, columns identical from 32 cols. changelog.d/r7pveh.md added. pretest not run (hold).
shark: amend f0635f8a3 (pushed; tests first = 4c? commit 'tests ... (red)': undefined Clean/WhoLine/NewCoalescer). Done: Clean() on every shown field incl. title/status (WhoLine); TeamLines wait line and SelfLines cut to width, TestNoLineOverflowsAtAnyWidth widths 0..120 with go-runewidth as oracle and hostile rows (newline, tab, ESC, bidi, CJK, emoji); SelfLines budgets the reason after prefix and ctx (TestSelfLinesLongWaitKeepsElapsedAndContext); BoardRows picks active over review over waiting over asked, newest doing_since among equals, reads review.by/since (stage review), zero checks show 'no checks' (TestBoardRowsPicksActiveAndReadsReview); Coalescer keeps the latest request while a draw runs (TestCoalescerRunsLatestAfterSlowRun: slow start, end arrives, runs once after); agent_end reads doingRows once for MarkIdle and the draw, compaction code untouched. Mutants failing as named: Clean off, no final wait truncate, no rank, no review case, no zero-check case, pending dropped (hangs to the test timeout, -timeout 30s), reason budget. Offline frame (real pig 1.9.0 --offline, scratch PIG_HOME, fixture hug): /tmp/shark-r7pveh/frames-amend.txt (100, 60, 20, 12 cols; pig stayed alive at 12; ESC/newline/tab in the ask became spaces). vet clean against the staged SDK; cmd/hug go test passes (271s, run once, not pretest). Remaining gaps: (1) 'landing': the JSON field landed is true on 19 of 22 doing rows incl. asked ones, so I did not show it; tell me what it must show; (2) tab title/footer status not visible offline, needs a model turn; (3) no ctx offline; (4) iTerm not tested; (5) the frames file was taken before a last tidy of the wait line at tiny widths ('◷  · 14m' -> '◷ 14m'), covered by the unit test only; (6) agent_end now draws also when busy.
shark: 5444d4a83 (pushed). Verified the field: landing is a string SHA in kwfnsj's Task.Landing (origin/kwfnsj huginn/internal/task/document.go:344), not in my base or the installed hug, so BoardRows reads it from the JSON when present. Done: a wait (asked/waiting/review) counts only when the exact stage says so (TestBoardRowsStageGatesTheWait: active with stale asked+waiting+review objects = no wait; asked beside waiting/review = asked; waiting beside asked = waiting; review beside asked = review); stage active with a nonempty landing shows 'landing SHA9' in place of the current check, dots stay, and ranks below an ordinary active task and above review/waiting/asked; a landing on any other stage shows nothing (TestBoardRowsLandingShowsInPlaceOfTheCheckBelowOrdinaryActive). Tests first (red: 3+3 failures), mutants: gate off, landing rank off, landing text off, landing on every stage: each fails as named. Frames: /tmp/shark-r7pveh/frames-landing.txt, real pig 1.9.0 --offline, scratch PIG_HOME, fixture hug, 100/40/24/16/8 cols, pig alive at 8; at 100: '🐺 wolf       lnd555 ●○       landing 012345678', '🦦 otter      stl666 ○        real check' (active with a stale ask). 80 icons unchanged, no model turn. Rebase and pretest held. Gaps as before: title/status need a model turn, no ctx offline, iTerm untested.
shark: ff21b9080 (pushed). Landing no longer lost to 'no checks': in TeamLines and SelfLines the fallbacks 'no checks' / 'all checks ticked' apply only when the text is empty. TestLandingSurvivesWithNoCountedChecks starts from JSON (landing SHA, acceptance [] and all struck) and checks BoardRows, TeamLines and SelfLines: red first ('land77  no checks' x4), green now, go test -count=3 ./huginn/piginbox/ ok, TestPigExtensionCopy ok. Mutants: swapping the cases back in TeamLines fails only the TeamLines assertions, in SelfLines only the SelfLines ones. Holding: no rebase, no pretest, no full runs.
check 4: names.List has 80 names, piginbox.Icons 80 entries, 80 distinct single-code-point symbols (python count of both files); TestEveryNameHasItsOwnIcon and TestIconCellsAgreeWithRunewidth pass (go test -v ./internal/names/); tmux cursor_x after printing each icon equals the width piginbox uses, all 80 (probe in note); icons shown in the member widget, tab title/footer status text and team heading (frames /tmp/shark-r7pveh/widget-*-80.txt); commit ff21b9080
shark correction to check 4: the tick's evidence says icons appear in 'tab title/footer status'; that is only in code (WhoLine) — I did not see the title or status on screen (needs a model turn). Seen on screen: member widget and team heading. The tests (80 names, 80 distinct single-code-point icons, widths) are the evidence for the list part. Untick if you want the 'wherever shown' part proven first.
file:widget-coordinator-80.txt (434 bytes, sha256:ef042e61) Real PiG 1.9.0 offline render at 80 columns, ff21b9080. Simulated board and team. No model or context data in this offline run.
file:widget-member-80.txt (113 bytes, sha256:17f2a9b4) Real PiG 1.9.0 offline render at 80 columns, ff21b9080. Simulated board and team. No model or context data in this offline run.
shark: rebased r7pveh onto origin/main 0760de0cb, now 23d22e5e4 (13 commits, pushed with lease over ff21b9080; only the task branch). range-diff 79b7be7ec..ff21b9080 vs origin/main..HEAD: all 13 '=' (no conflict, no content change). Three 'wip' commits had no Model trailer: reworded with a message and Model: claude-sonnet-5-5/medium, tree identical to the rebased one (git diff --stat empty); every one of the 13 commits has the trailer. Embedded copy: diff -r pig/hug vs cmd/hug/_pigext/pig/hug differs only go.mod/go.mod.embed; piginbox, guard, pigrecall equal; TestPigExtensionCopy ok. Real landing JSON: origin/main has Task.Landing (document.go:344); the board has one row with landing now, z64afg (stage waiting, landing '57a20757'); BoardRows on that real line gives Wait 'waiting on check 3: ...' from waiting.since (2026-12-17 23:20) and no landing text, as the stage gate requires. Focused: go test -race ./huginn/piginbox ./internal/names ok; TestPigExtensionCopy ok; go vet clean. scripts/pretest on the committed tree (GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19), log /tmp/shark-r7pveh/pretest.log, exit=0 (/tmp/shark-r7pveh/pretest.exit), 0 FAIL lines. Checks 1-3 open, no model call, no install. Ready for you to land.
Technical review 23d22e5e451f39f4798f01200f579ec29f0a4750: all widget files byte-identical to reviewed ff21b9080, full pretest exit=0 with zero FAIL lines. Holding off main for visual acceptance. Check 3 has the actual offline team frame. No model/context in the offline member frame, no provider-window quota data for check 2.
check 3: Jørgen 2026-12-24 18:19: "Yes, let's try this." Frame: widget-coordinator-80.txt, real PiG 1.9.0 offline render, sample tasks.
hug land (crab): step: replayed 23d22e5e451f39f4798f01200f579ec29f0a4750 as 9a6c6607fc29c2631a6e2fdc38de58c19c851bc9 onto origin/main 077d59a4bd35c5acdfa6c5592fa64edde8cef674
hug land (crab): step: pushed 9a6c6607fc29c2631a6e2fdc38de58c19c851bc9 to ci/r7pveh-land
hug land (crab): step: CI run 51677219433 on 9a6c6607fc29c2631a6e2fdc38de58c19c851bc9
hug land (crab): step: local green 9a6c6607fc29c2631a6e2fdc38de58c19c851bc9 extras
hug land (crab): step: local green 9a6c6607fc29c2631a6e2fdc38de58c19c851bc9 macos
hug land (crab): not landed: test-shards' checks failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-shards: exit status 1: FAIL 13i a rebase stopped in a linked worktree is refused too; main unchanged
fix: fix it on the branch of r7pveh, push it, then hug land r7pveh   (the log: /Users/jhf/Projects/hug/.git/hug-land/shards-9a6c6607fc29.log)
hug land (crab): on main 9a6c6607fc29c2631a6e2fdc38de58c19c851bc9 (CI RUN 51677219433, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 2d7b2b4 on main 2026-12-23: r7pveh: tests for the team heading, the member widget and the icons (red: no…
landed 5310375 on main 2026-12-23: r7pveh: icons for every name, the team heading and the member widget (pure…
landed 7c89ec4 on main 2026-12-23: r7pveh: test the widget of a member with no task
landed 119656e on main 2026-12-23: r7pveh: widgets laid out by pig at its terminal width (SetWidgetRenderer), wider…
landed 0869d12 on main 2026-12-23: r7pveh: tests for sanitizing, widths 0..120 with an independent oracle, stages…
landed c933f6a on main 2026-12-23: r7pveh: formatting and the code the tests before it ask for
landed d1f16fb on main 2026-12-23: r7pveh: sanitized, width-safe widgets, stage-aware rows, coalesced redraw…
landed d222682 on main 2026-12-23: r7pveh: tests for landing and for stage-gated waits (red)
landed 7d3dd95 on main 2026-12-23: r7pveh: formatting and the code the tests before it ask for
landed cc366e3 on main 2026-12-23: r7pveh: landing in place of the check, waits gated by the exact stage
landed 3015b9f on main 2026-12-23: r7pveh: test landing with no counted checks (red)
landed 7924433 on main 2026-12-23: r7pveh: formatting and the code the tests before it ask for
landed 23d22e5 on main 2026-12-23: r7pveh: no checks and all checks ticked are fallbacks for an empty text, a…
landed 9a6c660 on main 2026-12-24: Land r7pveh on main (r7pveh)
shipped in v2612.0.37 (2d7b2b4)
handed on after v2612.0.37: check 1 open, crab's active work
crab 2026-12-24 23:06Z: withdrew the question on check 1. sheep and panda started before v2612.0.37 and still run the old extension, so Jørgen would have seen no widget. Ask again when one of them has a fresh session, with its real frame attached.
Check 2 (usage graph): Jorgen has had another agent write a pig extension, ~/.pig/agent/extensions/usage-pace (2026-12-25): /usage shows used against time passed per account and window, and one footer line. It does what his 11:09Z note asks. hug draws no usage of its own; strike check 2 when he says so. The missing widget in his own session is 0stvf7.
Jorgen 23:08Z: yes, and move the code into hug. Check 2 is built as yc7kgz; tick it here when that is released.
crab: Jorgen's answer 'I can't find the session?': eng-fr2205 ended days ago, and the question described the old three lines. Overtaken by his words today (y63jfs: the name once, at the top; the model once, on pig's line). Check 1 is asked again when y63jfs is released, with the picture in the question itself and no session to attach to.
check 2: yc7kgz, released in v2612.1.3: used against time passed per account on the bottom line, /usage for the graph; Jorgen saw the picture and asked only for less space (yc7kgz question 1), done.
Check 1 (a frame Jorgen approves) waits for his answer on h89d0c check 5: the same display, so he is asked once.
## History
- 2026-12-23T18:19 todo -> doing/active (take)
- 2026-12-23T19:00 doing/active -> doing/asked (ask)
- 2026-12-23T19:32 handed to crab: shark's session went silent (last seen 2026-12-15 17:36)
- 2026-12-24T18:19 answered asked (check 3), by jhf, for crab (doing/asked -> doing/active):
  > Does this team heading give you the overview you want? PiG rendered it at 80 columns with sample tasks and waits.
  Yes, let's try this.
- 2026-12-24T18:19 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T18:19 answer 1 acknowledged by crab
- 2026-12-24T18:19 crab read the answer: hug task check r7pveh 3 "Jørgen 2026-12-24 18:19: \"Yes, let's try this.\" Frame: widget-coordinator-80.txt, real PiG 1.9.0 offline render, sample…"
- 2026-12-24T18:19 doing/active -> doing/review (review)
- 2026-12-24T18:19 answered review, by crab, for crab (doing/review -> doing/active):
  > review by crab
  APPROVE 23d22e5e451f39f4798f01200f579ec29f0a4750. Jørgen approved the team heading (check 3): "Yes, let's try this." Reviewed before, widget files byte-identical since ff21b9080, pretest exit=0, merges cleanly on 077d59a4b. Checks 1 (model in a live session) and 2 (usage graph) stay open.
- 2026-12-24T19:04 doing/active -> doing/asked (ask)
- 2026-12-24T19:05 answered asked (question 2, check 1), by crab, for crab (doing/asked -> doing/active):
  > The widget is in v2612.0.37. Attach to the team (tmux -L team attach) or start: hug team run engineer --task ID. Does it show the right name, role, model and current task, and is it easy to read?
  Withdrawn by crab, not answered by Jørgen: the running sessions still have the old extension and show no widget. Asked again when one has a fresh session.
- 2026-12-24T21:35 doing/active -> doing/asked (ask)
- 2026-12-26T01:28 answered asked (question 3, check 1), by jhf, for crab (doing/asked -> doing/active):
  > The widget at the bottom of a team member's PiG session now follows the work inside a long turn (v2612.0.39). See it live: tmux -L team attach -t eng-fr2205 (leave with Ctrl-B, then D). Three lines at the bottom: name, role and model, then the task with its progress and context, and the name once more at the very end. Is this what you want to see there?
  I can't find the session?
- 2026-12-26T01:28 answer 4 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T01:28 crab read the answer: hug task note r7pveh "crab: Jorgen's answer 'I can't find the session?': eng-fr2205 ended days ago, and the question described the old three …"
- 2026-12-26T03:01 doing/active -> todo/ready (give back; was assignee: crab); was doing_since: 2026-12-23T18:19
