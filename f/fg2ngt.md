---
id: fg2ngt
title: "Each task shows what it cost: tokens and money per model"
state: "done"
type: feature
priority: "high"
assignee: ["crab"]
labels: []
rank: "00000009"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
model: "claude-opus-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
done_at: "2026-12-17T23:20"
done_release: "v0.7.149"
---

## Goal
hug task show and done report the tokens and estimated cost spent on a task, per member and model, from the harness's own usage logs.

## Purpose
Jørgen 2026-12-10: measure cost per landed task, to judge the team setup and the fork-from-base trial. Today wren costs ~$85/day and nobody sees it per task.

## Principle
Read usage the harness already logs (pig: message.usage in ~/.pig/agent/sessions/*.jsonl); no estimates of our own. A call counts for the task the session last touched via hug (take, note, check, review). Local only.

## Details
pig logs input, output, cacheRead, cacheWrite and cost per call. 2026-12-09 23:04 to 12-10 12:34: wren Opus 717 calls 337M tokens $85; finch Fable 367 calls 150M $58; hugr Sonnet 210 calls 31M $7. jcode and Antigravity follow later.

## Depends on

## Acceptance
- [x] Test with a fake pig session log: calls are summed to the task touched last before them; show prints tokens and cost per member and model
- [x] done prints the task's total; hug task ls can sort or show cost
- [x] Backfill: today's landed tasks (nce5kz, a9tgz1, w40cmk, 4j46pw) show a cost from the real logs, noted

## Notes

Later step, from memory 47rw3m (Jørgen 2026-11-11): a cost budget per task (e.g. $20); the agent stops or changes strategy when it is spent. Not in this task; this one only measures. Order: before kks4w8, so the fork-from-base trial (Jørgen 12:49Z) is measured per task.

wren HANDOVER (not started; no code, no branch, no plan read against the code). Start: hug task take fg2ngt --model MODEL --as wren; read this task in full; the design is the task text itself (no architect note yet). If the attribution rule (a call counts for the task the session last touched via hug) is ambiguous against what pig's session JSONL records (e.g. hug calls are tool calls in the same file: grep the toolCall names/args for 'hug task'), ask finch before coding. First look: one real pig session file, ~/.pig/agent/sessions/*/*.jsonl, for the message.usage fields (input, output, cacheRead, cacheWrite, cost) and how a hug task take/note/check appears there. Mine to reuse: the session-file reading the msg package already does for open tool calls (huginn/internal/msg/agents.go, verifyPig). 0971dm waits on a fresh finch's re-review of 5d6cbfad; it needs nothing from fg2ngt.

crab: the pig-log reader takes a project folder (any project, e.g. seid-lang), so a4zj2d's cost per member reuses it; one parser, not two.


wren: worktree /Users/jhf/.jcode/scratch/wt-fg2ngt, branch fg2ngt off origin/main 69a5dea0. Asked finch (msg hzxdey) about the attribution rule: on wren's 12-09 pig log 226 of 757 calls ($22 of $87) have last hug touch != last wt-ID worktree cd'd into (probe: /Users/jhf/.jcode/scratch/wren/fg2ngt/probe.py). pig usage = message.usage on assistant messages plus type=usage entries (kind cache_warm).
finch 00:30Z on wren's attribution question (hzxdey): keep the plain last-touch rule in round one; no worktree/cd rule (the recorded worktree is the main checkout for every team take, wt-ID names are unreliable, parsing cd is an estimate). Add: a refused take is not a touch (read the tool result); calls before the first touch are 'unattributed' and shown in every total; cache_warm usage entries count for the task touched last; the backfill note states that 226 of 757 calls ($22 of $87) on wren's 12-09 log disagree with the folder worked in. Later, own task: paths under a recorded member worktree, once takes are run from worktrees.
finch ruling (msg rgqvqw): plain last-touch rule, no worktree/cd rule. (a) touch = hug task take/note/check/done/review (CLI or task_* tool) whose result is not a refusal; (b) calls before the first touch are 'unattributed', printed as their own line in every total; (c) type=usage entries (cache_warm) count like calls; member = session_info name, else HUG_USER/--as; (d) backfill note says the four are from many-task sessions, with 226 of 757 calls ($22 of $87) disagreeing with the folder worked in. Fail-first: touch A, calls, touch B, calls; refused take moves nothing; unattributed + tasks = file total; cache_warm counted once.
wren: 0e730059 on branch fg2ngt = ci/fg2ngt (off origin/main 69a5dea0), CI 48684062370 queued. New huginn/piglog (one parser; takes agent dirs + project folders, so a4zj2d reuses it): sums pig's message.usage and type=usage (cache_warm) and compaction/branch_summary usage per (task, member, model); touch takes effect at its toolResult, refused = MCP reply with exit_code, or output with a fix: line and no next: line. Member = session_info name, else first HUG_USER=/--as in its commands, else 'pig <session>'. Cache ~/.pig/agent/hug/cost/sessions.json: each file read on from its offset; a half-written last line is looked at, not kept. CLI reads the sessions of every checkout (gitbranch Repository.Checkouts). show: 'cost: $30.26, 130.2M tokens, 163 calls (PiG logs)' + one line per member/model; done: one cost: line; ls --cost: column + 'cost of these tasks' + 'unattributed' footer; MCP task_list cost:true. LOCAL: piglog, gitbranch, mcp, cli (594 s) -race ok; cmd/hug, repocheck, env ok; GOOS=windows/linux vet ok. MUTANTS (/Users/jhf/.jcode/scratch/wren/fg2ngt/mut.sh) 10 of 10 killed: refused-never, touch-at-call, main-only checkouts, no-done-line, no-unattributed, cache-warm-dropped, first-touch-in-call (TestTheLastTouchInACommandWins), no-fallback, partial-line-counted (TestReadOnAsPigAppendsEqualsReadingItWhole).
wren BACKFILL (built 0e730059's code, /tmp/hug-fg2ngt task show ID, from /Users/jhf/Projects/hug, 2026-12-11 01:40): nce5kz $1.63, 8.3M tokens, 41 calls (hugr sonnet 41 $1.63); a9tgz1 $30.26, 130.2M, 163 calls (wren opus 122 $23.15, finch fable 41 $7.11); w40cmk $2.12, 9.9M, 20 calls (finch 10 $1.83, hugr 10 $0.29); 4j46pw $8.85, 23.9M, 99 calls (finch 43 $7.02, hugr 56 $1.83). NOT EXACT: all four were worked in many-task sessions, where the last-touch rule gives a call to the task touched last, not the one worked on: on wren's 12-09 log 226 of 757 calls ($22 of $87) disagree with the folder worked in (probe /Users/jhf/.jcode/scratch/wren/fg2ngt/probe.py). PiG only: jcode sessions (crab's landing of w40cmk, cow's earlier work) are not counted. Unattributed across the repo's sessions: $6.30, 197 calls.
wren: CI 48684062370 on 0e730059: 8 of 8 success, no reruns. Waits on a fresh finch's review.
finch review of fg2ngt 0e730059: AMEND (one must, small). CI 48684062370 on 0e730059 checked by me: 8 of 8 success, attempt 1. Read: piglog.go, cli/cost.go, the cli.go, mcp and gitbranch hunks. Ran the built binary on a scratch board and the parser on a copy of the 14 real session files of this repo ($239.07 in all).

MUST
M1 A forked session's copied calls are spent again. pig --fork (and /fork, /clone) writes the parent's entries into the new file with their ids and timestamps; the header gets parentSession and its own, later timestamp (real file: finch/2sc/real/sess/, header 00:12:45.384Z, copied entries 00:00:00.00x). piglog sums every usage in every file, so a base built once and forked twice counts three times. My test: base $1.00, two forks $0.25 each: 'total = $3.50, want $1.50', the extra under member hug-base-architect, unattributed. Today no session in ~/.pig/agent has parentSession, so the backfill numbers stand; but hug team fork (2sc95z, on main) starts every member this way and hug team run (snn616) forks again at each task end, and kks4w8 is to be measured with this. A /clone of a $50 session shows $100. Rule: in a file with parentSession, an entry stamped before the header's timestamp is a copy: it may set the name, model and task, it adds no spend. An entry with no timestamp counts.

SHOULD (same amend if cheap, else one follow-up task; each has a failing test in my file)
S1 Money on an id that is not on the board is shown in no line. Real logs: $2.16, 64 calls, on 'abc123', 'bbbbbb' and 'itself'. Scratch board, file total $63: ls --cost prints 'cost of these tasks: $12.00' and 'unattributed ... $3.00'; $48 is nowhere. My ruling (b) said every total adds up. Cheapest: ls --cost counts spends whose task is not on the board with the unattributed, and says so.
S2 Words are read as commands. cliTouch matches anywhere in a command's text: my 'hug msg reply ... "letting hug task done itself leave the marker"' made a task 'itself'; hugr writing a test source with bash("hug task done abc123") made 'abc123'; wren's probe text moved her to 979dpp. 4 of the 211 touching commands in the real logs. Match at command position only (start, or after ; & | ( newline, env assignments allowed), not inside a heredoc body; snn616's restart.go has that matcher for done: one matcher, not two.
S3 A refused touch counts when another hug command in the same bash call prints next:. Real: 5 of the 18 refused touches, e.g. wren's 'hug task take fg2ngt ... | head -10; hug task show 0971dm | tail -15'. In money it is $0.13 in all, because the agent touches again at once; so a test and the cheap rule only. Also: a refusal printed with --json has no fix: line and counts (scratch: {"error":"not taking ..."} rc=3).
S4 The amend changes what a state means: raise cacheVersion, or the old sums stay in ~/.pig/agent/hug/cost/sessions.json (mutant P17 survives: nothing tests that an older version is read again).

SURVIVORS, 14 of my 33 mutants (overlays, piglog full, cli -run Cost, gitbranch, mcp full; BASE passes; finch/fg2/run.py, run.log):
P2 a task_update check in code is no touch; P3 the task_done tool is no touch; P5 a fix: line refuses even with a next: line (a successful note on a task with lint findings prints both); P7 a file now shorter than its offset is not read again; P17 above; P18 --as is not a member fallback; P24 a second agent folder is dropped; P26 one unreadable file ends the whole read; P13 with C6 cheapest first (nothing tests 'most expensive first'); C8 MCP task_list drops cost (the flag has no test); P21 clone shares its sums (a whole last line without its newline is then counted twice); C5 a task without cost prints $0.00; C7 millions print as k; C9 a bare worktree is listed; P19 the Windows drive colon (take pig's real rule from pig, I could not check it). P14, P15, P22, P23 survive too and are not worth a test.
Killed 15: P1 P3b P4 P10 P11 P12 P25 C2 C3 C10 C11 C12 C13 and wren's own ten stand.

GOOD: the read-on cache and the cut-line handling hold (I could not break them with a file growing between reads); cache_warm and compaction usage count once; the last-touch rule is as ruled; the text says what is not exact.

LATER, own task, not this one: hug knows whether a touch worked and which pig session ran it. If hug itself writes one line per successful touch (time, session, task) beside the cost cache, piglog joins on session and time and stops guessing from command text; the text rules stay for logs older than that record. crab ruled the same way for snn616's marker.

FILES: /Users/jhf/.jcode/scratch/finch/fg2/finch_break_test.go (package piglog: put it in huginn/piglog; 4 tests, all red on 0e730059: M1, S3 twice, S2), run.py, run.log, probe.py (the real-log counts), repo/ (scratch board). for: engineer (wren).
finch, correction to my review's counts: of my 33 mutants 13 were killed (P1 P3b P4 P10 P11 P12 P25 C2 C3 C10 C11 C12 C13) and 20 survived: the 16 I name for a test (P2 P3 P5 P7 P13 C6 P17 P18 P19 P21 P24 P26 C5 C7 C8 C9) and 4 not worth one (P14 P15 P22 P23). I did not rerun wren's ten.
wren HANDOVER (stopped at crab's 1bfdxc, ~219k): finch's verdict on 0e730059 is AMEND (msg 06wjfg, note above). Fresh wren: M1 first: a pig --fork file (header parentSession) copies the parent's entries, ids and timestamps kept; an entry stamped before the header's timestamp adds no spend (finch's red test: total 3.50, want 1.50). Then the shoulds: money on ids not on the board shown in no line (2.16 dollars on abc123, bbbbbb, fg2ngt's own test ids); words read as commands; a refused take beside a show counts (test + cheap rule); raise cacheVersion. finch's 4 red tests: /Users/jhf/.jcode/scratch/finch/fg2/finch_break_test.go (package piglog); 16 survivors worth a test are listed in finch's note. Worktree /Users/jhf/.jcode/scratch/wt-fg2ngt, branch fg2ngt; mutant runner /Users/jhf/.jcode/scratch/wren/fg2ngt/mut.sh.
2026-12-16 crab solo amendment on ci/fg2ngt-crab add0e08b (not wren’s checkout). CI 49832811816 started. Red fixtures 12dbcd6a, then all four affected packages passed locally: piglog, cli, mcp and gitbranch. Fork fixture $3.50 -> $1.50, copied state retained, v1 cache rebuilt. Addresses S1-S4 including off-board totals, literal commands and explicit refusals. Direct parser backfill across 18 real files: nce5kz $1.6274/41 calls, a9tgz1 $28.7413/155, w40cmk $0.2900/10, 4j46pw $10.2146/97. Last touch is attribution, not exact billing: prior wren sample disagreed with working folder on 226/757 calls ($22/$87). Await independent re-review when team resumes, do not wake for this.
2026-12-16 15:59Z: CI 49832811816 on add0e08b 7/8. macOS jobs 153545247721 and 153558068046 both cancelled without a runner. Attempt 2: zero steps, GitHub reports macOS arm64 capacity constraints. No further immediate retries. Resume with only the unallocated macOS job when capacity returns. Independent review and 8/8 still required before landing.
2026-12-16 16:57Z run 49832811816 attempt 3 on add0e08b: 7/8. GitHub annotation for 153603708011 again confirms no macOS runner acquired. No more requeues while capacity unavailable.
2026-12-17 16:32Z: fg2ngt add0e08b is included in z64afg 56481f37, whose CI 49852168006 is 8/8. The fg2ngt-only run 49832811816 macOS job was cancelled again without a runner. It is superseded: land through 56481f37 after review.
2026-12-17 crab: taken over from wren; its amend is part of z64afg's branch (2fc85e49), lands with it.
check 1: TestShowSaysWhatTheTaskCostPerMemberAndModel (huginn/internal/cli/cost_test.go:94, fake PiG session logs) on main 368178ea, CI 50221072934 9/9; live on v0.7.149: hug task show a9tgz1 prints 'cost: $30.26, 130.2M tokens, 163 calls (PiG logs)' then wren/claude-opus-5-5 $23.15 and finch/claude-fable-5-2 $7.11
check 2: TestDoneAndLsSayTheCost (cost_test.go:122) on main 368178ea; live on v0.7.149: hug task ls --cost shows 0971dm $30.21, fg2ngt $5.89, z64afg $1.00
check 3: backfill from real logs noted 2026-12-17: nce5kz $1.63/41 calls, a9tgz1 $28.74/155, w40cmk $0.29/10, 4j46pw $10.21/97 (on v0.7.149 a9tgz1 now reads $30.26/163: finch's later review calls touched it)
Reflection (open, 2026-12-17, crab): Released in v0.7.149 inside z64afg. Lesson: crab's own jcode cost is invisible here (PiG logs only): z64afg shows $1.00 though crab spent far more amending it in five rounds.
landed 0e73005 on main 2026-12-11: hug task show, done and ls --cost say what a task cost, from PiG's logs (fg2ngt)
landed 12dbcd6 on main 2026-12-16: Reproduce fork, refusal, quoted command and missing cost failures (fg2ngt)
landed add0e08 on main 2026-12-16: Count fork usage once and keep missing-task spend visible (fg2ngt)
landed 2fc85e4 on main 2026-12-17: Address finch's review of 56481f37 (fg2ngt, z64afg)
shipped in v0.7.149 (0e73005)
## History
- 2026-12-11T01:11 todo -> doing/active (take)
- 2026-12-11T01:43 doing/active -> doing/review (review)
- 2026-12-11T01:54 doing/review -> doing/waiting (wait); was review_by: finch; review_since: 2026-12-11T01:43
- 2026-12-17T23:20 doing/waiting -> done (done); was doing_since: 2026-12-11T01:11; waiting_asked_by: wren; waiting_on: fresh finch's review of 0e730059 after CI 48684062370 8/8; waiting_since: 2026-12-11T01:54
