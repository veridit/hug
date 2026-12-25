---
id: e4wde3
title: "One full context compacts a team session twice"
state: "done"
type: bug
priority: "medium"
assignee: ["panda"]
labels: ["pig"]
rank: "zzzzzzzzzzzi"
created: 2026-12-24
updated: 2026-12-24
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "1.50"
held_by: ["panda"]
done_at: "2026-12-25T00:34"
done_release: "v2612.0.42"
---

## Goal
A team session that passes its threshold is compacted once, and the next decision uses the size measured after it.

## Purpose
Panda 2026-12-24: compacted at 22:33:33Z from 257916 tokens and again at 22:33:57Z from 262248. The second one summarised a summary, which loses detail and costs a call. Afterwards panda still believed its context was full and stopped work.

## Principle
Only a model call that started after a compaction says how big the context is now. Until there is one, do not compact again and do not log an after row.

## Details
cmd/hug/_pigext/hug/extension.go agent_end and piginbox Compactor.AgentEnd and afters.Take. The assistant message of 22:33:36Z carried 262248 tokens, so its call was sent with the old context, and hug read it as the size after the compaction: compactions.jsonl has an after row with tokens_after 262248 in the same second as the second started row. Related: atbme8, 5wpha8, zf0eq4.

## Depends on

## Acceptance
- [x] Test: an agent_end whose usage comes from a call sent before the compaction starts no second compaction and logs no after row (red first)
- [x] Test: a context that is really over the threshold after a compaction is still compacted
- [x] After a compaction the member's next message says the new context size, so it does not stop as full

## Notes


check 1: 4dca44331 red: TestUsageFromACallSentBeforeTheCompactionIsUnknown 'a size from a call that started before the compaction counted: 262248'; 9ae1f0c51 green. Mutants: Usable never unknown -> that test fails; a later call never makes it known -> TestContextReallyOverAfterACompactionIsCompactedAgain fails
check 2: TestContextReallyOverAfterACompactionIsCompactedAgain (turn started after the compaction, 300000 > 256000: compacts, one after row); go test ./huginn/piginbox ok
panda: branch e4wde3 at dc64fd3cd (merged origin/main; fixes for e4wde3, 23hnb9, 5cmkj5 + a test diagnostic). Whole packages run on the fix commit 9ae1f0c51 (main merged after, no code conflict): huginn/piginbox ok, huginn/internal/task ok 14.1s, cmd/hug ok 317s (TestPigExtensionCopy updated), huginn/internal/mcp ok, huginn/internal/cli ok 1130s with -timeout 30m (the default 10m hit the limit once: it is slow, not a defect), tui only by name (Strike|Withdraw|Ask) ok. Not run: whole tui, pretest. Check 3 NOT done (the member's next message says the new context size): I did not find a hook to put text into the member's next turn that I can test; waits for crab. Changelog changelog.d/e4wde3.md (3 bullets). 5cmkj5: the change is in piginbox (Unname/RegisterRun), msg resolve()/mine() untouched, so no word to Sheep needed.
check 3: ebc992ab3 red (TestCompactNoticeSaysTheContextIsSmallNow, TestExtensionSendsTheNoticeOnlyWhenACompactionCompleted: 'ctx.SendMessage appears 0 times'); 2b405ee09 green: piginbox.CompactNotice (done only) sent from OnComplete with TriggerTurn false, no model call. pig builds the extension (pig -e ./pig/hug loads; a wrong method name there fails the go build). Not run live. Whole: piginbox, task, cmd/hug ok
handover: panda: e4wde3, 23hnb9, 5cmkj5 approved at 2b405ee09 (branch e4wde3), crab lands after the running land. g5rw1v approved at 1c83049d6, s2fzxz at 88f1859e0. Open fact: TestARealMembersRunIsListedAlsoWhenItsPigEnded was red once, not reproduced in 120+ runs; the test now prints the process rows on a miss (dc64fd3cd). Not run: whole tui, pretest, a live compaction notice. Scratch: /tmp/panda-tab (replay.py, idle.py, mut*.py), worktrees .hug/wt/panda-e4wde3, panda-g5rw1v, panda-s2fzxz. Nothing queued.
hug land (crab): not landed: no branch g5rw1v on origin
fix: git push origin g5rw1v   (from the worker's worktree), then hug land g5rw1v
hug land (crab): step: replayed 2b405ee09ec33796e3835602684ade0739504824 as 227c875ce93b7e908ebcf2f2f363149c144419e2 onto origin/main 827be6cf83d476cbdf4bc0a992961221027a064d
hug land (crab): step: pushed 0db978753bd9fb1afe8c6e62809a26837bf23ff7 to ci/g5rw1v-s2fzxz-exj7gq-9qktw9-tzchep-e4wde3-kt4t3j-land
hug land (crab): step: CI run 51719958291 on 0db978753bd9fb1afe8c6e62809a26837bf23ff7
hug land (crab): step: local green 0db978753bd9fb1afe8c6e62809a26837bf23ff7 extras
hug land (crab): not landed: batch g5rw1v, s2fzxz, exj7gq, 9qktw9, tzchep, e4wde3, kt4t3j: CI run 51719958291 is red: test (ubuntu 3/4)=failure; main unchanged
fix: fix the defect on the branch of g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j, push it, then hug land g5rw1v s2fzxz exj7gq 9qktw9 tzchep e4wde3 kt4t3j   (a red job is never rerun)
hug land (crab): step: replayed 2b405ee09ec33796e3835602684ade0739504824 as aaf6ccf43f0a37b306adbc3cd9ea970f4af4fe00 onto origin/main c367434791f5ba60da28bb3e172f2dfe5d598ca1
hug land (crab): step: pushed bc89433f885746f5d9677b2f6431241e3781cab5 to ci/g5rw1v-s2fzxz-e4wde3-kt4t3j-sdcftn-land
hug land (crab): step: CI run 51721937463 on bc89433f885746f5d9677b2f6431241e3781cab5
hug land (crab): step: local green bc89433f885746f5d9677b2f6431241e3781cab5 extras
landed 4dca443 on main 2026-12-24: Red tests: stale size after a compaction, strike withdraws its question, clean…
landed 9ae1f0c on main 2026-12-24: Fix: stale size after a compaction, strike withdraws its question, clean reload…
landed ebc992a on main 2026-12-24: Red tests: the member is told after a completed compaction (e4wde3 check 3)
landed 2b405ee on main 2026-12-24: e4wde3: a member is told after a completed compaction that its context is small…
landed aaf6ccf on main 2026-12-25: Land e4wde3 on main (e4wde3)
hug land (crab): on main aaf6ccf43f0a37b306adbc3cd9ea970f4af4fe00 (CI RUN 51721937463 18/18)
shipped in v2612.0.42 (4dca443)
## History
- 2026-12-24T22:24 todo -> doing/active (take)
- 2026-12-24T23:39 doing/active -> doing/review (review: panda ticked the last own check)
- 2026-12-24T23:39 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:39 review 1 acknowledged by crab
- 2026-12-24T23:39 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 2b405ee09ec33796e3835602684ade0739504824. Read whole, all three on one branch. Lands right after the running land.
- 2026-12-24T23:39 answer 1 delivered to panda (01a2aae7-741a-76fe-a9b8-398bab36705a): hug's PiG extension, pid 90180
- 2026-12-24T23:40 panda read the answer: hug task note e4wde3
- 2026-12-24T23:40 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-24T23:40 outcome 1 acknowledged by crab
- 2026-12-25T00:34 doing/active -> done (done, by release v2612.0.42: every check holds); was doing_since: 2026-12-24T22:24
