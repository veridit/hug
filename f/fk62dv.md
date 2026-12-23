---
id: fk62dv
title: "hug task ask: refuse a second open question on the same check"
state: "done"
type: feature
priority: "low"
assignee: ["crab"]
labels: ["board","paper-cut"]
rank: "000000003"
created: 2026-12-21
updated: 2026-12-21
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["monkey","crab"]
done_at: "2026-12-23T03:11"
done_release: "v2612.0.28"
---

## Goal
hug task ask refuses when the check already has an open question, naming it; an asker can withdraw a question it asked.

## Purpose
2026-12-21 10:07Z crab asked jhf hd74ct check 5 by hand after deduce had already asked it at 10:05: jhf now sees two questions (2 and 3) for one check, and nothing can withdraw one.

## Principle
The command prevents the duplicate; no doctrine for askers.

## Details
hd74ct show: 'question 2 to jhf (check 5)' (deduce afterrelease) and 'question 3 to jhf (check 5)' (crab). hug task ask --help names no withdraw.

## Depends on

## Acceptance
- [x] a test: hug task ask ID --check N while question K on check N is open exits non-zero with 'question K already asks check N' and a fix: line
- [x] a test: the asker withdraws its open question (hug task ask ID --withdraw K or similar); the person's ASKED no longer lists it

## Notes

crab 18:37Z: hit it: hd74ct could not close with the duplicate question 3 open; crab answered it as the asker to close. Withdraw would have been the right verb.

crab rulings: base on origin/main. (1) ask ID --check N while question K on check N is open to anyone: refused, 'question K already asks check N (to NAME, since WHEN)', fix: hug task ask ID --withdraw K   (then ask again), and if the wish was the order: hug task ask order. A question without --check is not judged. The rule lives where every asker passes (the store, not only the command), so deduce's after-release ask and MCP meet it too; deduce that meets it says nothing and goes on, no error. (2) hug task ask ID --withdraw K [--reason "..."]: only who asked it, or the board's coordinator, for an open question; the question stays in the record marked withdrawn with who, when and why, it leaves the person's list, counts and hug tui at once, and the stage goes back to what it was before the ask (another open question keeps it asked). An answered one: refused, saying so. A withdrawn question's number is never reused and the check may be asked again. MCP: the ask tool gets the same field. (3) If the parsed form of a task changes: SchemaVersion in huginn/internal/cache/cache.go is 47 when np32aj has landed, so take 48. Fail first, changelog.d/fk62dv.md, own mutants, scripts/pretest > FILE 2>&1; echo exit=$? once at the end, no ci/ branch, no waiting for GitHub, no stops between steps, then ask me for review.


check 1: 583f22082: TestAskRefusesSecondOpenQuestionOnCheck (task), TestAskSecondOpenQuestionOnCheckRefused (cli, exit 2, 'question 1 already asks check 1 (to jhf, since ...)', fix: hug task ask ID --withdraw 1), MCP TestAskDuplicateAndWithdrawOverMCP; red before the fix: 'a second open question on check 1 was accepted'; scripts/pretest exit=0
check 2: 583f22082: TestWithdrawQuestion (task), TestAskWithdrawLeavesPersonsList (cli: ls --asked --to jhf no longer lists it), MCP withdraw field; stranger refused with fix: hug msg send ASKER; pretest exit=0
monkey: 583f22082 on branch fk62dv, pretest exit=0 (/tmp/monkey/pretest.out). No SchemaVersion bump: the withdrawn line keeps its parsed shape (Resolution At+Text, text 'withdrawn by WHO: WHY'). Mutants, each killed: M1 new-ask guard removed -> TestAskRefusesSecondOpenQuestionOnCheck, TestAskSecondOpenQuestionOnCheckRefused; M2 correction guard removed -> TestAskCorrectionOntoAskedCheckRefused; M3 except ignored -> TestAskCorrectionOfOwnCheckAllowed; M4 no asker check -> TestWithdrawQuestion, TestAskWithdrawLeavesPersonsList; M5 no coordinator -> TestWithdrawQuestion; M6 answered allowed -> TestWithdrawQuestion; M7 withdrawn twice -> TestWithdrawQuestion. Withdraw while owner has another active task is refused as resume is (busy).
hug land (crab): step: replayed 17c2b22c5fcc3f3620da3cfe15613561958aae0b as b5745b4f549d8b0b0f2993660688b5f61535e227 onto origin/main 38bcacaf800dee24c74a18ce465c22e10e2041cf
hug land (crab): step: pushed b5745b4f549d8b0b0f2993660688b5f61535e227 to ci/nc3z5e-fk62dv-land
hug land (crab): step: CI run 51269337034 on b5745b4f549d8b0b0f2993660688b5f61535e227
hug land (crab): step: local green b5745b4f549d8b0b0f2993660688b5f61535e227 extras
hug land (crab): step: local green b5745b4f549d8b0b0f2993660688b5f61535e227 macos
landed 17c2b22 on main 2026-12-23: hug task ask: one open question per check, and ask --withdraw (fk62dv)
landed b5745b4 on main 2026-12-23: Land fk62dv on main (fk62dv)
hug land (crab): on main b5745b4f549d8b0b0f2993660688b5f61535e227 (CI RUN 51269337034 18/18)
Reflection (open, 2026-12-23, crab): Withdraw follows what an answer does with the stage, not what resume does. A rebase left merge markers that compiled out only because the tests were run: check git status after a conflict.
shipped in v2612.0.28 (17c2b22)
## History
- 2026-12-23T01:53 todo -> doing/active (take)
- 2026-12-23T02:19 doing/active -> doing/review (review: monkey ticked the last own check)
- 2026-12-23T02:19 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T02:19 review 1 acknowledged by crab
- 2026-12-23T02:19 answered review, by crab, for monkey (doing/review -> doing/active):
  > review by crab
  AMEND 583f22082: two things. (1) Withdrawing is refused when the task's owner has another active task (the busy check, as resume). That is the common case: who asked has gone on with other work while the question was open, and then the duplicate stays in the person's list, which is what this task is about. An answer to the same question is not refused then: do exactly what an answer does with the stage, whatever the owner is doing, and test it with an owner who is active on another task. (2) Your branch now conflicts with main in huginn/internal/cli/cli.go, the allowedFlags line (np32aj added tag to new); I said no rebase was needed, that was wrong. Rebase on origin/main, keep both, check git status before testing. Then scripts/pretest once, push the branch (it is not on origin yet), and ask again.
- 2026-12-23T02:19 answer 1 delivered to monkey (01a2a175-b04f-775d-ac8c-6a7089a130ed): hug's PiG extension, pid 45129
- 2026-12-23T02:47 doing/active -> doing/review (review)
- 2026-12-23T02:47 answered review, by crab, for monkey (doing/review -> doing/active):
  > review by crab
  APPROVE 17c2b22c5fcc3f3620da3cfe15613561958aae0b read whole; same tree as 26d2f31ae, whose pretest is green. Lands with nc3z5e.
- 2026-12-23T02:47 answer 2 delivered to monkey (01a2a175-b04f-775d-ac8c-6a7089a130ed): hug's PiG extension, pid 45129
- 2026-12-23T02:47 handed to crab: monkey's session went silent (last seen 2026-12-09 18:21)
- 2026-12-23T03:11 doing/active -> done (done); was doing_since: 2026-12-23T01:53
