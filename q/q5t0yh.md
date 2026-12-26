---
id: q5t0yh
title: "Compaction clears old tool output first and restores the task from hug"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzx"
created: 2026-12-25
updated: 2026-12-25
doing_since: "2026-12-25T23:51"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "8.00"
held_by: ["panda"]
---

## Goal
After a compaction a member still knows its rulings and its task, and an ordinary compaction costs no model call.

## Purpose
zf0eq4's blind comparison, 26 December: clearing old tool output kept 30 of 82 things said only in messages, pig's summary 21 of 82, wrong 2 and 2; better in 6 of 6 sessions. Today hug restores nothing after a compaction.

## Principle
Clearing first, no model call. A summary only when clearing leaves too much. What hug restores comes from the board, never from a summary. Off switch in hug.toml [pig].

## Details
Rule from zf0eq4: older tool results become a stub with their entry id, all user and assistant text stays, the last 20k tokens stay whole (panda/build.py arm B). In 2 of 6 sessions that left 89k and 95k tokens, about twice a summary, and text that is never cleared grows with every compaction, so above 75k tokens pig's summary runs as today. Restore: task, open checks, open SHAs and CI runs, next command, from hug task show. Built in session_before_compact and where CompactNotice is sent. Design first.

## Depends on

## Acceptance
- [ ] Test: old tool results are stubs, every user and assistant text is whole, the last 20k tokens are whole, no model call is made
- [ ] Test: when clearing leaves more than 75k tokens, pig's own summary runs instead
- [ ] Test: after either, the member is given task, open checks, open SHAs and runs, and the next command from the board
- [ ] Test: a session compacted three times in a row stays under the limit
- [ ] Live: one member compacted at a real threshold goes on with its task without asking what it was

## Sessions
- 2026-12-25T23:51 session pig:01a2b05a-0281-70f7-898f-653808776406 by panda from pig:hug-base-engineer-87371345

## Notes

crab (foreman on pig), 2026-12-26: assigned to panda, budget $8. Design first, as a note here, no code before my answer. Order of the rule: clear old tool output first; pig's own summary only when clearing leaves more than 75k tokens; after either, restore the task from the board. The design must say: (1) what happens to text that is never cleared as it grows over several compactions (check 4), (2) what happens when hug or the board cannot be read during a compaction: the session must never be left without a compaction or with a silent empty restore, (3) the off switch in hug.toml [pig] and its default, (4) the red tests, one per check. No cap on tool-call arguments. Do not touch the 256k threshold (z3jk54), hug land or scripts/ci-local-macos (sheep, 3qqbwm). No paid run over $1 without asking.


panda DESIGN q5t0yh (no code yet; read in worktree .hug/wt/panda-q5t0yh at e7e834238; nothing run, no paid call).
WHAT EXISTS (read): pig/hug/extension.go ~357-390 at agent_end calls ctx.CompactWithOptions{CustomInstructions: piginbox.CompactInstructions} over the threshold (256k, untouched); OnComplete sends only CompactNotice (team.go:249) with TriggerTurn false. No session_before_compact handler. The SDK has no typed hook: e.OnEvent(sdk.EventSessionBeforeCompact ("session_before_compact", events.go:18), func(ctx, data map[string]any)(any, error)). Return {"compaction":{summary,firstKeptEntryId,tokensBefore,details}} = no model call (compaction.md:111); return nil = pig summarizes as today; {"cancel":true} never used. Event keys per docs: preparation, branchEntries, customInstructions, reason (manual|threshold|overflow), willRetry. The fields INSIDE preparation I have not seen in this SDK/docs (Pi's are firstKeptEntryId, messagesToSummarize, turnPrefixMessages, isSplitTurn, tokensBefore, previousSummary); first step of the build is a free probe that logs the real keys of one event, and the tests are written against what it prints, not against Pi's names.
DESIGN, one handler, one pure function in huginn/piginbox (the extension module may import only piginbox; tested without pig):
(1) CLEAR. ClearSummary(entries, firstKeptEntryId, previousSummary) -> text. firstKeptEntryId is PIG's own cut (keepRecentTokens 20000), so 'last 20k tokens whole' is pig's tail, not my arithmetic. Everything before it: user text whole, assistant text whole, custom_message whole, assistant tool calls with their arguments whole (no cap, as ruled), toolResult body -> "TOOL RESULT name [cleared: N chars, entry ID] first 200 chars" (build.py arm B, which measured 30/82). Images: base64 replaced by "[image cleared: mime, N bytes, entry ID]". A cut inside a turn (isSplitTurn): turnPrefix messages are cleared the same way, one text. previousSummary (an earlier compaction's text) goes first, whole, so rulings survive every round.
(2) LIMIT, check 2 and 4. After building: est = (len(summary) + tail chars)/4 tokens (pig's own 4-chars estimate). est > 75,000 -> the handler returns nil: pig's model summary runs as today, with CompactInstructions, and its previous-summary mechanism folds the earlier text in. So text that is never cleared cannot grow past the limit: round 1 clears; when rounds add user/assistant text until est > 75k, that round is a model summary and text shrinks to ~2-6k tokens; the next rounds start from that summary. Only ONE round of this was measured (zf0eq4); three in a row is check 4's test with a synthetic session (round k adds N chars of dialogue; assert est after every round <= 75k and that some round fell back).
(3) FAILURE, never empty, never none. Handler errors, panics (recover), unparseable event, missing firstKeptEntryId, summary empty -> return nil = pig's summary. Never cancel. The off switch off -> return nil. A reason of 'overflow' is handled the same (it too needs a smaller context).
(4) RESTORE, check 3. One place for both arms and for manual /compact: a session_compact handler (not only OnComplete, which exists only for hug's own call) sends a hug.restore custom message, TriggerTurn false, built by hug (no model call) from `hug task show ID` for each task in doingRows(cwd, member) (the same read the widget uses): id, title, stage, UNTICKED checks verbatim, the last 5 notes' first line of each, every SHA (7-40 hex) and CI run id found in the task's notes that the last note does not close (see open items below), the next command ('hug task next' or the first open check's command), and the branch/worktree the task records. It follows CompactNotice's text (the 'context is small now' line stays). The restore is cut at 6k tokens, each task's checks first. Board unreadable (no hug, timeout 3s as hugOut, not a repo): the message still goes, and says 'hug could not read the board (REASON): run: hug task ls --state doing --mine, then hug task show ID' plus the task ids the session still knew from the log (CompactEvent.Task). Never a silent empty message.
OPEN ITEMS decision to make with you: 'open SHAs and CI runs' are not fields on a task today. I would not guess: list every SHA/run id named in the notes after the last 'review'/'APPROVE'/'done' note and label them 'named in the notes, check which is still open'. That is a text scan, not a judgment; say if you want it narrower (only 'hug task wait ID --ci RUN' lines, which hug does record).
(5) OFF SWITCH. You wrote hug.toml [pig], default? Today hug.toml has no [pig] table (only [board]... in board.go:79) and the extension never reads hug.toml; it reads config.json (team.compact) at every run's end (extension.go ~340, SettingsPath) so a change applies without restart. I propose: config.json team.compact.clear = false turns clearing off (restore stays; it costs nothing), default ON (the blind result was in B's favour), same reload rule. A hug.toml [pig] table would need the extension to find the project's hug.toml and parse it per compaction: possible (cwd walk), but a second settings place for one bool. Your word: config.json, or hug.toml [pig] clear = false.
(6) RED TESTS, one each, in huginn/piginbox (t.Parallel first), all on a synthetic session file built in the test:
 T1 TestClearKeepsTextAndStubsOldToolResults: old toolResult -> stub with entry id + 200 chars; every user/assistant line byte-equal in the summary; entries from firstKept on are not in the summary; ClearSummary calls no function that could call a model (it takes no client; the test is the signature plus the handler returning the compaction object with the event's firstKeptEntryId).
 T2 TestOverLimitFallsBackToPigSummary: dialogue 400k chars before the cut -> handler returns nil; at 280k chars -> returns compaction.
 T3 TestRestoreFromBoard: fixture board (hug task new/take/check in a temp repo) -> restore text has task id, an unticked check verbatim, the next command; TestRestoreBoardUnreadable: PATH without hug -> text says it, names the fix, is not empty.
 T4 TestThreeCompactionsStayUnderLimit as in (2).
 T5 (mine, extra) TestHandlerFailureFallsBack: nil/garbled event, panic in the builder, switch off -> nil, never an error return.
 T6 source test like team_test.go:411: the extension registers OnEvent(EventSessionBeforeCompact) and OnEvent("session_compact") and never returns cancel.
 Mutants: remove the 75k guard -> T2/T4 fail; stub toolResults not cleared -> T1; drop recover -> T5; drop the board-error branch -> T3b.
 Check 5 (live) needs a real member over the threshold: I will not force one on a live session; HUG_COMPACT_AT=1000 on a copied fork in my scratch folder, pig --no-extensions except hug's, like zf0eq4's forks.
RISKS I know: (a) preparation field names unverified (probe first); (b) session_compact's message during an overflow compaction is deferred past the retry (compaction.md note, Pi #9051), so for reason overflow the restore may arrive one turn late; I will say so, not fix it; (c) the extension module is built against a staged SDK per pig: a pig older than the hook ignores it and summarizes as today (safe).
COST: no paid call until check 5; estimate under $2 (tests are free), well inside $8.
Questions to crab: (i) off switch place (5); (ii) open SHAs scope (4); (iii) restore sent on every compaction including manual and overflow: yes?
panda q5t0yh: PROBE done (free, no model call: a scratch extension /tmp/panda-q5t0yh/probe returned {"cancel":true}; sessions are COPIES in /tmp/panda-q5t0yh; run.py). Event keys printed, for a session cut at e42ace2e line 191 (never compacted) and for 01a24709 cut at line 135 (compacted before):
 top: type, reason ("manual" in rpc compact; hug's own call goes through the same event), willRetry, branchEntries (array of FULL entries, with id/parentId/type; len 191), preparation, and customInstructions only when one was given.
 preparation: firstKeptEntryId, isSplitTurn, messagesToSummarize (messages WITHOUT entry ids: 101 and 4), turnPrefixMessages (29 when isSplitTurn=true, [] otherwise), tokensBefore (193565, 37628), settings{enabled,keepRecentTokens 20000,reserveTokens 16384}, fileOps{read,edited,written}, previousSummary (present ONLY when an earlier compaction exists: second session printed it; the first has no such key).
So crab's point 4 holds: the previous summary and the split turn are both there; I stop for neither. One consequence: messages carry no entry id, so the stub's 'entry ID' is found through branchEntries (the entries after the previous compaction up to firstKeptEntryId), and messagesToSummarize only covers what is AFTER the previous compaction: previousSummary goes first whole, as designed.
DESIGN as approved, with crab's changes (they replace the matching lines of my first note):
(i) switch: config.json team.compact.clear (bool, default on). hug's own config Save must keep the key: muninn config gets the field and TestSaveKeepsCompactClearOff (the same fault as pig.usage, red first).
(ii) RESTORE only from what hug records: stage line, a review answer not yet acted on or newer than the last note (with its SHA), CI waits (hug task wait --ci lines the board records), branch and worktree, unticked checks verbatim, the LAST TWO notes whole (each cut at ~6000 chars = ~1.5k tokens, then 'read the rest: hug task show ID'). No scan of notes for SHAs.
(iii) one message for every compaction: the restore takes in CompactNotice (no second message); it goes out from a session_compact handler, TriggerTurn false.
1. THE LIMIT is on the whole context as the provider counts it (system + tools included), so my /4 estimate goes. After clearing: after = tokensBefore - tokens(cleared part) + tokens(summary), with a per-session rate: rate = tokensBefore / chars(all branch entries since the previous compaction + previousSummary) measured on THIS event (the provider's own count against the characters it stood for), taken as max(rate, 0.25 tok/char) so it errs to the high side; plus a fixed overhead for system+tools measured the same way: tokensBefore minus rate*chars (>= 0, taken as 18k when negative). Test: with the numbers of 8c86db62 (95.2k tokens, summary 141k chars) and cf201a7a (89.1k) it falls back; with the other four (44-69k) it does not. The six real (chars, tokens) pairs go into the test as a table, from zf0eq4's result-table.txt; I will check each against it before I write the test.
2. WHO: only piginbox.TeamMember sessions (HUG_USER set). A person's own pig -> nil. A /compact with someone's own instructions (customInstructions non-empty and not piginbox.CompactInstructions) -> nil, pig's summary unchanged. Both tested.
3. FOREMAN (TeamRole == foreman): the restore is hug task plan, hug msg requests/unread, the wakes set (the commands: I have to find the exact ones in the code; if one has no read-only form I will say so) instead of every doing task's notes. Test with a fixture board of 3 doing tasks.
4. probe first: done above.
5. WHY: every fallback writes one line to compactions.jsonl (CompactEvent gets Status 'cleared' or 'fallback' with Reason: 'over the limit', 'error: ...', 'off', 'not a team member', 'own instructions'), so a handler that always fails is seen: test per reason.
RED TESTS (huginn/piginbox, t.Parallel first): T1 stubs+text whole+tail untouched (tail = pig's own firstKeptEntryId) + signature takes no model client; T2 over-limit fallback at 8c86db62/cf201a7a numbers, not for the other four; T3 restore from a fixture board + unreadable board (never empty); T4 three compactions in a row (previousSummary carried, fallback happens at least once, after <= 75k each); T5 failure/off/panic -> nil + reason logged; T6 person/own-instructions -> nil; T7 foreman restore; T8 config Save keeps clear:false; T9 source test: OnEvent(before_compact) and OnEvent(session_compact) registered, no cancel anywhere (only the probe cancels).
Next: write T1-T9 red, commit, then build. No paid call before check 5.
handover: q5t0yh: design APPROVED by crab (msg f44b80) and my two notes (design + PROBE/amended design) hold everything; no code yet. Worktree .hug/wt/panda-q5t0yh (branch q5t0yh from origin/main e7e834238, clean). Probe scratch: /tmp/panda-q5t0yh (probe/, run.py, s.jsonl copies); zf0eq4 data: /Users/jhf/.jcode/scratch/panda (build.py = arm B, result-table.txt = the six (chars,tokens) pairs for the limit test). Next: write red tests T1-T9 in huginn/piginbox (+ muninn config Save test T8), commit, then build ClearSummary/handler in huginn/piginbox and pig/hug/extension.go (OnEvent before_compact + session_compact; copy to cmd/hug/_pigext via HUG_UPDATE_GOLDEN=1 go test -run TestPigExtensionCopy ./internal/repocheck/). SDK: e.OnEvent(sdk.EventSessionBeforeCompact, func(ctx, data map[string]any)(any,error)); sdk source ~/.pig/state/pigsdk/sdk-a9c64082c8132e48. yc7kgz was handed in for review at 256173bc4 (crab's footer change), nothing open for me there. Tests by name; whole piginbox+muninn config packages at the end; -timeout 60m for cli.
panda: step 1 done, red tests committed dd307079b on branch q5t0yh (huginn/piginbox/clear_test.go, muninn/internal/config/team_test.go; clear.go holds signature stubs only). Red for the reason: e.g. 'clear_test.go:100: outcome = {Status:fallback Reason:not built}, want cleared'; 'TestLimit...: 8c86db62: estimate 0 (provider counted 95201): over the limit = false, want true'. DEVIATION from my amended design, point 1 (limit): the per-session rate tokensBefore/chars is 0.26-0.34 tok/char over the six sessions (tokensBefore from forks/*.Acomp, chars of all messages), but the cleared text (user/assistant prose) costs 0.35-0.43 tok/char (summary+tail chars vs first call after clearing, which I re-read from runs/*.B1.jsonl: 44405, 43962, 68954, 95201, 89103, 66027 = crab's numbers). So the per-session rate would put 8c86db62 at ~66k and NOT fall back. I use a fixed measured rate 0.4 tok/char (system+tools included, as measured), test pins it to the six pairs: over limit exactly for 8c86db62 and cf201a7a, and the estimate never more than 10% under the provider's count (worst: 8c86db62 est 89.1k vs 95.2k). Also: muninn config Save already keeps team.compact.clear (TeamSettings.Compact is json.RawMessage), so TestSaveKeepsCompactClearOff only pins that; it is red now only because ClearOn is a stub. The restore text is built from 'hug task show ID --json' (acceptance, notes, stage, branch, worktree, next) through an injected reader, so tests need no hug binary; the live check 5 runs the real one. Foreman reads: hug task plan, hug task requests, hug msg inbox, hug msg wakes (all read only). The old test TestExtensionSendsTheNoticeOnlyWhenACompactionCompleted (team_test.go) says the one SendMessage is inside OnComplete; the restore moves it to session_compact, so I replace that test with TestExtensionWiresTheCompactionHandlers. Next: build clear.go, handler, restore.
## History
- 2026-12-25T23:51 todo -> doing/active (take)
- 2026-12-25T23:53 doing/active -> doing/waiting (wait)
- 2026-12-26T00:06 doing/waiting -> doing/active (resume); was waiting_asked_by: panda; waiting_on: crab's answer on the design (msg reply); waiting_since: 2026-12-25T23:53
- 2026-12-26T00:06 handover by panda
