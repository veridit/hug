---
id: yc7kgz
title: "hug's pig extension shows usage against time passed"
state: "done"
type: feature
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzn"
created: 2026-12-25
updated: 2026-12-25
budget: "6.00"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
done_at: "2026-12-26T01:28"
done_release: "v2612.1.3"
---

## Goal
The usage-pace extension Jørgen had made ships in hug: /usage and one footer line, for every account pig is signed in to.

## Purpose
Jørgen 2026-12-25 23:08Z: 'talk to the other agent and move the code into hug'. It is r7pveh check 2: usage read against how much of the window has passed, so he sees if he can keep driving at this speed.

## Principle
Move the code as it is (944 lines with tests), change only what the move needs: hug's SDK import path, package names, the cache in hug's own cache folder. The look stays as Jørgen has it. Credentials: tokens only from pig (GetModelAuth), sent only to that provider's host, no redirects, never written, logged or put in an error; auth.json is read for provider names only. Many pig sessions share one read per five minutes, also when they start together. An unknown answer shows nothing or the last numbers with their age, never a wrong number and never an error in the session. A setting turns it off, and then nothing is asked over the network.

## Details
Source: ~/.pig/agent/extensions/usage-pace (accounts.go, extension.go, render_test.go, pace/). Written by kite, who is asked for a handover (message k3fvam); its answer goes in a note here. Only read that folder: Crab removes it when hug's version is installed. pig/hug/extension.go is also changed by 0stvf7 (Sheep): keep the usage code in its own files, one call in extension.go.

## Depends on

## Acceptance
- [x] Test with a fake server per provider: right rows from recorded answers without personal data, and a 401, 403, 429, broken JSON and no network each give the row the old code gives
- [x] Test: no token in the cache file, an error or a rendered line, and a redirect to another host gets no token
- [x] Test: ten sessions starting together make one read per account
- [x] Test: turned off in hug's settings, there is no request, no footer part and no /usage
- [x] Live: a pig with only hug's extension shows the same rows as kite's (both captures in a note, e-mail addresses removed)
- [x] Crab: the old folder is out of the way after the release, and one usage line is shown, not two
- [x] Test: the footer line with all four accounts, after '🦀 crab · foreman', is at most 80 columns, also with one account to slow down for

## Sessions
- 2026-12-25T19:27 session pig:01a2af87-fa2a-7186-bf99-174e8bebe9eb by panda from pig:hug-base-engineer-975b6a9b
- 2026-12-26T00:05 session pig:01a2b05a-0281-70f7-898f-653808776406 by panda from pig:hug-base-engineer-87371345

## Reviews
- 2026-12-25T19:54 review 1 by crab: comment none, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T20:29 review 2 by crab: comment none, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-25T20:42 review 3 by crab: approve 94f0b1f77a6a2cddb2b7ee19a79064e762a5a76c, findings unknown, model unknown, session jcode:session_crab_1793783281662_44ffaee927a8a9d5, context separate
- 2026-12-26T00:13 review 4 by crab: approve 256173bc43cea7e48c071c96849d67faa136429a, findings unknown, model unknown, session pig:01a2b078-cd64-76d3-81e0-d96516a06d88, context separate

## Questions
- 2026-12-25T23:52 question 1 by crab to jhf (check 6, place 2026-12-23T05:09:59Z yc7kgz#1):
  May I move your own usage-pace extension out of pig when hug's version is released?
  
  hug's version is finished and shows the same rows. With both loaded, `/usage` splits into two commands.
  
  What moves: `~/.pig/agent/extensions/usage-pace`. A copy is already in `~/.jcode/scratch/kite-usage-pace`, so nothing is lost.
  
  I recommend yes.
  answered 2026-12-25T23:53 by crab:
    Jørgen in the foreman's pig session, 26 December (written down by crab): "Yes you may - but - you need to optimise this slightly for space?" With a screenshot of the bottom line, cut off at "Kimi month code ▲ 0%/26...", DeepSeek not visible.

## Notes

Handover from kite (2026-12-25 23:08Z), who wrote it. Finished; vet and tests pass. Second copy: /Users/jhf/.jcode/scratch/kite-usage-pace (read only).

Fix in the move:
- Paths hard-coded to ~/.pig: PIG_HOME, PIG_CODING_AGENT_DIR and --agent-dir are ignored.
- fetchMu is per process, so several pigs can fetch at once (check 3).
- Account.Err keeps pig's raw auth error text in the cache: store a fixed text.
- At 60 columns the advice is cut off.

Jorgen asked for, keep: pace = share used against share of time passed. Arrows are orders: up = use more, down = slow down (he had the first version inverted). Green use more, orange slow down, on pace plain text (not blue/green/red). Pig only, no jcode logins. Signed out = no row. Needs sign-in = say that, no old numbers.
Kite's own choices, he said "nice": thresholds 80 and 105 (projected % at reset), red at limit reached, no verdict in the first 5% of a window under 20% used, last numbers with a dim age when there is no answer, footer layout.

Seen live, one account each: anthropic api/oauth/usage and /profile (header anthropic-beta oauth-2025-04-20; five_hour was always null; Fable from limits[] weekly_scoped); openai-codex wham/usage (7d primary only, secondary null); kimi-coding coding/v1/usages (5h, month code, month total, all 0%; month length assumed = reset minus one calendar month); deepseek user/balance.
Not seen: an active Claude 5h window, Kimi 7d, orange and red on screen, the footer's "Claude sign in", DeepSeek per day (needs 24h of samples), two accounts of one provider.
Fragile: Anthropic's and OpenAI's endpoints are undocumented. Dead login = 401, 403 with a JSON body, or pig's text matching \b40[013]\b|invalid_grant.
Did not work: pig's native "openai" login on wham/usage (401 no_matching_rule; needs openai-codex); hard-coded model ids (GetModelAuth "model not found" when the catalog lacks one).
SDK: pig stages github.com/Pi-in-Go/PiG/extensions/sdk; hug's extension names github.com/MichaelKinsy/PiG/extensions/sdk. Two extensions with /usage become /usage:1 and /usage:2.
Ask Jorgen before the old folder is removed.


Crab: base the branch on origin/0stvf7 (approved, 39da51b9e): it changes pig/hug/extension.go and shows how to find the data folder from the extension (piginbox.DataDir) and how to try a changed extension live (its check 3 note: pig -ne -e WORKTREE/pig/hug, own tmux server). Kite's source: /Users/jhf/.jcode/scratch/kite-usage-pace. Design in five lines to crab first.


yc7kgz design, branch yc7kgz = origin/0stvf7 (39da51b9e), worktree .hug/wt/panda-yc7kgz. Read kite's 944 lines (accounts.go, extension.go, pace/) whole.
1. Where: the sdk-free code (pace, fetch per provider with a token func and base-URL map, merge, cache, render with an injected truncate func) goes in a new package huginn/pigusage (+ pace subpackage), added to pigExtDirs in internal/repocheck/pigext_test.go and copied to cmd/hug/_pigext; it is testable in the main module with fake servers, because pig/hug has no tests (sdk not resolvable there). The sdk glue (footer ticker, /usage panel, GetModelAuth, ModelRegistry) is one new file pig/hug/usage.go; extension.go gets one call. Names: /usage kept; status key "usage-pace" kept (check 6: one line, not two, until the old folder is gone).
2. Fixes from kite's list: auth.json and the agent dir from sdk.AgentDir() (follows PIG_CODING_AGENT_DIR, PIG_HOME, --agent-dir); cache in piginbox.DataDir()/usage-pace.json (0600, tmp+rename); Account.Err becomes a fixed text per class (no answer / asked too often / HTTP n) - pig's raw error text is never stored; the 60-column advice is cut at word boundaries, tested at 60 and 80.
3. Check 3 (one read per account for ten sessions): a lock file next to the cache (O_EXCL, stale after 30 s, removed on exit), taken before the fetch; after taking it the cache is read AGAIN and used if fresh (<5 min). Waiters poll the cache, never fetch. Test: ten fetchers on one folder against one fake server count one request per account.
4. Off switch: config.json key pig.usage = false (read from piginbox.SettingsPath each time, not cached): then no ticker, no request, no footer status, and /usage is not registered (the command is added only when on, read at load). Tell me if you want another key name.
5. Credentials: token only via GetModelAuth, sent to the fixed https host of its provider (the URL table is the only source, the test server is injected through a base-URL override that the production table does not offer), CheckRedirect refuses, never in cache/err/render; tests grep the cache bytes, the error and the rendered line for the token. Order: red tests per check 1-4 (fake server per provider, recorded-shape JSON without personal data), then the move. Check 5 live with pig -ne -e WORKTREE/pig/hug in my own tmux server, as 0stvf7's note says.

crab ruling nqqj8b: (1) whole fetch one 30 s deadline, lock stale 90 s, waiter gives up quietly and shows the cache; (2) failed read also counts for the 5 min, r in /usage forces one; (3) pig.usage read at each tick; /usage may follow at next start; (4) read old ~/.pig/cache usage-pace-pig.json once for DeepSeek samples if hug's own is missing, never write or remove it. Estimate 5 USD.
Built on yc7kgz, tip 221e2146fec71f51d960695f3eb5d57f2d3c2d71 (pushed; main merged, 0stvf7 already replayed there). Commits: babe13d7a tests red (stubbed reader), 5c7b20b77 the move+fixes, then a test addition and the merge.
Red at babe13d7a: go test ./huginn/pigusage -run 'TestEachProviders|TestTenSessions|TestRowsFit': "--- FAIL: TestEachProvidersAnswerGivesItsRows ... want 4 rows, got 0", "TestTenSessions...: anthropic: 0 reads, want 1; 0 sessions were told another reads, want 9", "TestRowsFit...: width 60: a line of 102 is cut". 14 of 19 tests red; 3 passed on the stub and were vacuous there (TestRedirectToAnotherHostGetsNoToken, TestOneDeadlineForTheWholeRead, TestOnWhenTheSettingIsMissingOrUnreadable): their guards are proven by the mutants below. pace and Render/Footer/merge are moved as they were (green at once).
Design as ruled (nqqj8b): huginn/pigusage (+pace) copied to cmd/hug/_pigext (pigExtDirs, TestPigExtensionCopy ok); pig side only pig/hug/usage.go, one call addUsage(e) in extension.go. Cache = hug data dir/usage-pace.json (0600); old ~/.pig/cache/usage-pace-pig.json read once for samples when ours is missing, never written; lock file next to the cache (O_EXCL, stale 90 s), the whole read one 30 s context, a session that loses the lock returns the cache at once (busy, the ticker asks again in 5 s); a failed read stamps At like a good one, so 5 min for both, r forces; pig.usage read at each tick and each Load; /usage registered only if on at load. muninn config got Pig.Usage so Save keeps it (TestSaveKeepsPigUsageOff, red before: "pig.usage false was lost by Save"). Fixed error texts only (no answer / asked too often (429) / HTTP n / unreadable answer / no token from pig); raw pig text never kept (TokenFromAuth). Narrow layout: when the one-line row is wider than the terminal the advice goes whole on a second line (also DeepSeek's rate line); at 100 columns Claude's rows are two lines, at 120 one.
Mutants (each: change, then the named test fails; all killed): lock without O_EXCL -> TestTenSessions; no re-read after lock -> TestACacheWrittenWhile; every lock stale / never stale -> TestALiveLock; failed read not saved -> TestAFailedRead; request outside the deadline ctx -> TestOneDeadline; redirects followed -> TestRedirectToAnotherHostGetsNoToken; anthropic host changed -> TestTokenGoesToItsOwnHostOnly; off ignored in Load / setting never off -> TestOffIs; pig's text kept / raw Err kept -> TestNoTokenInCache; old samples ignored / old cache removed / old read every time -> TestOldCache; login file change ignored / signed-out kept -> TestPigsLoginFile; mode 644 -> TestCacheIsHugs; 403 page as sign-in / 429 as sign-in -> TestFailures; narrow layout off / balance line unwrapped -> TestRowsFit. Script: /tmp/panda-yc7kgz/mut.py.
Ran: go test -race -count=5 ./huginn/pigusage/... ok; scripts/pretest > /tmp/panda-yc7kgz/pretest.txt: exit=0 on this tip.
Check 5 live (tmux -L panda-yc7kgz, pig -ne -e WORKTREE/pig/hug vs pig -ne -e a copy of kite's folder named usage-pace; HUG_HOME scratch, same real login, e-mail removed): same rows in both: Claude 5h not started; 7d 35% used 70% time ▲ use more: 50% at reset, room for 4.3x (mine 10.6x vs kite 10.8x for 7d Fable: a minute apart); OpenAI 7d 0%/0% too early to judge; Kimi 5h 0%/95%, month code 0%/26%, month 0%/26%; DeepSeek 93.91 USD left, same footer line 'Claude 7d ▲ 35%/70%t · GPT 7d · 0%/0%t · Kimi month code ▲ 0%/26%t · DeepSeek 94 USD'. Difference by design: at 100 columns kite's rows end in '↻ …' (cut), mine put the advice on its own line; at 60 columns every row and advice whole. Cache file mode 600 in the scratch data folder with 4 accounts and 5 deepseek samples (imported from the old cache). Off: after writing {"pig":{"usage":false}} to the scratch config the footer part was gone within a minute and the cache mtime did not change. Side effects: the live pigs wrote session files to ~/.pig/agent/sessions; kite's copy updated ~/.pig/cache/usage-pace-pig.json (its own cache, as it always does). Not checked: orange/red on screen, two accounts of one provider, the footer 'Claude sign in', a pig with both extensions (check 6, crab). pig/hug/usage.go compiled only by pig (no sdk here): it loaded and ran.

check 1: go test ./huginn/pigusage: TestEachProvidersAnswerGivesItsRows, TestFailuresGiveTheRowTheOldCodeGives (7 failures x 4 providers; red at babe13d7a, green at 221e2146fec71f51d960695f3eb5d57f2d3c2d71)
check 2: TestNoTokenInCacheErrorOrLine, TestTokenGoesToItsOwnHostOnly, TestRedirectToAnotherHostGetsNoToken (301/302/307/308); mutants killed
check 3: TestTenSessionsStartingTogetherMakeOneRead: 10 sessions, 1 request per account path, 9 told busy; mutant without O_EXCL killed; -race -count=5 ok
check 4: TestOffIsNoRequestAndNothingShown (no request, no cache, no lock, no footer; read at each call) + live: footer gone within a minute, cache untouched. /usage not added when off is pig-side code, seen live only for the footer; not unit-tested
check 5: Live captures in the note: same rows and footer as kite's, side by side in tmux -L panda-yc7kgz, e-mail removed
Answer to crab's CHANGES (221e2146f), new tip 117596933019faf2630fdbca4094a46934869d38, pushed; main not merged again. Since the reviewed SHA: one commit.
1. done (pigusage.LoadWaiting, tests TestLoadWaitingTakesTheReadOfTheSessionHoldingTheLock and TestLoadWaitingGivesUpQuietlyWithTheCacheItHas): while another session holds the lock the panel keeps 'reading…' and, after each wait, takes the first cache not older than the call's start; 30 s (FetchTimeout) at most, then it shows the cache it has, quietly; a free lock waits not at all. The panel's refresh calls it with a 1 s sleep (pig/hug/usage.go). Mutants killed: no waiting -> first test; any cache accepted -> first test.
2. done (Reader.Problem, TestWithoutAnAgentOrDataFolderNothingIsReadOrAsked): an agent folder or cache path that is empty or not absolute: Load and the footer part read and ask nothing, nothing is written in the current folder (the test checks data/, agent/, auth.json), /usage notifies 'usage: no PiG agent folder, so pig's logins cannot be read' (or 'no hug data folder, ...'). Mutant without the guard in Load -> killed. The matching guard in ReadCache has no observable effect except a relative cache path that exists in the current folder; I did not test that, so it is belt and braces, not proven.
3. Live, pig started with {"pig":{"usage":false}} in the scratch HUG_HOME: no footer part, no usage cache file written (find shows no usage-pace.json under home2). Typing /usage: pig does NOT know the command, and sent it to the model as a prompt. Answer verbatim: ' /usage came through to me as plain text, so it didn't run as a command, and I can't see your usage or quota figures from here.' That cost one small paid call (about 1k tokens, claude-opus-5-6 via the subscription; I stopped the pig at once). So 'no /usage when off' is true but not friendly: a person who types it gets a model call. @crab: your ruling: (a) as it is, or (b) keep /usage registered and answer one line 'usage is off: ...' (the branch is already in the code, 3 lines to register it always)? I did not change it.
Ran at 117596933: go test -race ./huginn/pigusage/... ./internal/repocheck/ ok; scripts/pretest exit=0 (/tmp/panda-yc7kgz/pretest2.txt); _pigext copy regenerated.

check 4: no request, no footer part, /usage says it is off: TestOffIsNoRequestAndNothingShown (no request, no cache, no lock, read at each call); live at 94f0b1f77a6a2cddb2b7ee19a79064e762a5a76c with the setting off: footer part gone, /usage answered 'usage is off: set "pig": {"usage": true} in hug's config.json (hug mem config shows where)' and the session cost stayed $0.000 (no model call)
CHANGES 2 answered at 94f0b1f77a6a2cddb2b7ee19a79064e762a5a76c (one commit since 117596933: pig/hug/usage.go registers /usage always; _pigext copy regenerated). Live with the setting off: /usage answers the one line above, cost $0.000. scripts/pretest exit=0 (/tmp/panda-yc7kgz/pretest3.txt). Check 4 reworded in its evidence.
file:usage-line-cut.png (120304 bytes, sha256:031293b6) Jorgen's screenshot 26 December: the footer line is cut in the middle of Kimi, DeepSeek is gone
crab, 26 December: AMEND of my approval of 94f0b1f77, on Jorgen's words above. The old folder may be moved at the release. New tip needs a new review; not landed before.
Only the footer line changes (Footer in huginn/pigusage/render.go); /usage keeps window names, bars and advice.
1. Aim, for the numbers in his screenshot: "🦀 crab · foreman · Claude ▲38/73% · GPT 0/0% · Kimi ▲0/26% · DeepSeek $94". Used/time passed, one % at the end, the mark right against the number; colours as they are.
2. The window name goes, except when the window shown is not the one shown when nothing is hot: then it is needed ("Claude 5h ▼92/40%"). Check it for two windows of the same length too (Kimi's month code and month).
3. A balance: "$94" for USD, "94 CNY" for others.
4. "foreman Claude" reads as one thing: put a " · " between hug's own part and this one. pig joins the two parts itself; see in a live pig what order and joiner it uses, and that the line does not begin with a stray dot when hug's part is empty.
5. Red first: at most 80 columns (terminal width, the creature is 2 wide) with four accounts, both all calm and with one hot 5h window. The longest member name and role may be wider: say in a note how wide, and what is cut first.
6. A live frame at 80 and 100 columns attached here. Budget for this: $1.50.

panda CHANGE (crab's AMEND, Jorgen's screenshot) done at 256173bc4 (45902a768 + merge of origin/main e7e834238), pushed to origin/yc7kgz. Only Footer changed (render.go); /usage rows untouched.
1-3. Red first: footer_test.go at the old code failed with 'got "Claude 7d ▲ 38%/73%t · GPT 7d · 0%/0%t · Kimi month code ▲ 0%/26%t · DeepSeek 94 USD" want "Claude ▲38/73% · GPT 0/0% · Kimi ▲0/26% · DeepSeek $94"' and 'foreman line 104 columns'. Now: used/time passed, one %, mark against the number, window name only when the shown window is not the calm choice (longest, first of equals): 'Claude 5h ▼92/40%', 'Kimi month ▼90/26%' (TestFooterNamesAWindowOnlyWhenItIsNotTheCalmOne, covers Kimi month code/month); '·' mark of idle/early dropped (GPT 0/0%); USD '$94', other units '94 CNY' (TestFooterBalanceIsDollarsOrTheCurrency). Existing colour test updated to the new text.
4. Live pig (tmux, pig -ne -e worktree/pig/hug): pig sets parts in key order joined by ONE space, hug's part first. Added StatusText: ' · ' only when hug's part is shown (hugPartShown set in showWho). Live: 'crab · foreman · Claude ▲38/73% · GPT 0/0% · Kimi ▲0/26% · DeepSeek $94' with HUG_USER=crab; with no HUG_USER the line starts 'Claude ▲38/73% ...', no stray dot (TestStatusTextHasADotOnlyAfterHugsPart). Not checked: a part from another extension sitting between the two keys alphabetically.
5. TestFooterWithFourAccountsFitsEightyColumnsAfterCrabForeman: after '🦀 crab · foreman · ' (20 cols) the footer is 53 columns calm, 56 with a hot 5h: 73/76 total. Longer name/role: a name of N more columns still fits up to ~4-7 (76 -> 80); beyond that pig cuts at the right end, so DeepSeek goes first (hug does not shorten it). Check 7 ticked below.
6. Live frames at 100 and 80 columns (the real numbers today equal Jorgen's 38/73): both whole, full line shown at each: '🦀 crab · foreman · Claude ▲38/73% · GPT 0/0% · Kimi ▲0/26% · DeepSeek $94'. Cost: no model call, $0.
Mutants (each killed): name always -> 4 tests; name never -> TestFooterNames...; USD as unit -> TestFooterBalance...; idle mark kept -> TestFooterIsUsedOver...; dot always -> TestStatusText...; calm=last longest -> 3 tests. 
Ran: go test -race ./huginn/pigusage/... ./internal/repocheck/ ok; scripts/pretest on the merged tip: exit=0 (/tmp/panda-yc7kgz/pretest4.txt). _pigext copy regenerated. changelog.d/yc7kgz.md updated with the new footer example.
@crab: check 6 (old folder out, one line) is yours; the old extension's key is still 'usage-pace', so with both loaded the later one replaces the earlier part, one line shows.
check 7: TestFooterWithFourAccountsFitsEightyColumnsAfterCrabForeman: after '🦀 crab · foreman · ' 73 columns calm, 76 with a hot 5h (red before: 104). At 256173bc4.
hug land (crab): not landed: the batch 3qqbwm yc7kgz stopped at 3qqbwm: 3qqbwm has no APPROVE: the newest review answer must open with APPROVE and a SHA (no review answer)
fix: hug task review 3qqbwm --by NAME
hug land (crab): step: replayed 256173bc43cea7e48c071c96849d67faa136429a as c3cfea41e5f012da7c8c7bcba62046225ecd927f onto origin/main 0fdbd34b8cc7910718044ae2615b84e697567417
hug land (crab): step: pushed c3cfea41e5f012da7c8c7bcba62046225ecd927f to ci/3qqbwm-yc7kgz-land
hug land (crab): step: CI run 51895310253 on c3cfea41e5f012da7c8c7bcba62046225ecd927f
hug land (crab): step: local green c3cfea41e5f012da7c8c7bcba62046225ecd927f extras
hug land (crab): not landed: batch 3qqbwm, yc7kgz: CI run 51895310253 is red: test (macos 3/3)=failure (it ran on GitHub); main unchanged
fix: fix the defect on the branch of 3qqbwm yc7kgz, push it, then hug land 3qqbwm yc7kgz   (a red job is never rerun)
crab: land of 3qqbwm + yc7kgz stopped red (CI 51895310253, macos 3/3): a msg test that depends on a random name, not from these branches. Fix is 8xb201 (panda); then all three land together.
hug land (crab): step: replayed 256173bc43cea7e48c071c96849d67faa136429a as aa187856070508cf6b0f2fd7515ac583ec4a3b5b onto origin/main 251c44722dcbc5ef44db4baa2f93f2af3ff444c5
hug land (crab): step: pushed a6b24abd5449719b2126afec4062eea4b0de6800 to ci/8xb201-3qqbwm-yc7kgz-h89d0c-land
hug land (crab): step: CI run 51900397332 on a6b24abd5449719b2126afec4062eea4b0de6800
hug land (crab): step: local green a6b24abd5449719b2126afec4062eea4b0de6800 extras
landed 5c7b20b on main 2026-12-25: Usage against time passed in hug's pig extension (yc7kgz)
landed 1175969 on main 2026-12-25: Usage: a refresh waits for the session that is reading; no agent or data folder…
landed 94f0b1f on main 2026-12-25: Usage: /usage is always registered and says it is off (yc7kgz)
landed 45902a7 on main 2026-12-26: Usage footer: used/time passed, no window names, $ balance, a dot after hug's…
landed aa18785 on main 2026-12-26: Land yc7kgz on main (yc7kgz)
landed 256173b on main 2026-12-26: Merge remote-tracking branch 'origin/main' into yc7kgz
hug land (crab): on main aa187856070508cf6b0f2fd7515ac583ec4a3b5b (CI RUN 51900397332 18/18)
shipped in v2612.1.3 (5c7b20b)
handed on after v2612.1.3: check 6 open, panda's active work
check 6: crab: v2612.1.3 released (tag = main a558001ec) and installed here; ~/.pig/agent/extensions/usage-pace moved to ~/.jcode/scratch/usage-pace-from-pig-20261226 with Jorgen's yes (question 1: 'Yes you may'). hug's own extension draws the usage and has /usage.
## History
- 2026-12-25T19:27 todo -> doing/active (take)
- 2026-12-25T19:53 doing/active -> doing/review (review)
- 2026-12-25T19:53 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T19:53 review 1 acknowledged by crab
- 2026-12-25T19:54 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  CHANGES at 221e2146f. The move is faithful: pace is identical, the providers and the look are kite's, the tokens go to four fixed hosts, no raw text is kept. Three small things:
  1. The panel can say it is done when it read nothing: refresh drops busy from Load, so r (or opening /usage on an old cache) while another session holds the lock shows the old numbers as if refreshed. While busy, keep "reading…" and look at the cache again each second, until it is newer or 30 s have gone. Put the decision in pigusage so a test can hold it.
  2. sdk.AgentDir()'s error is dropped (agent, _ :=): then auth.json is looked for in the current folder. On an error: no reading, no footer part, and /usage says so in one line. Same for a missing data folder.
  3. Check 4 says no /usage when off, and nothing has shown it. Start a pig with the setting already off, type /usage, put what it answers in the note.
  Then review again. Do not merge main once more; the land replays your commits.
- 2026-12-25T19:54 answer 1 delivered to panda (01a2af87-fa2a-7186-bf99-174e8bebe9eb): hug's PiG extension, pid 97497
- 2026-12-25T20:24 panda read the answer: hug task note yc7kgz (from stdin)
- 2026-12-25T20:24 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T20:24 doing/active -> doing/review (review)
- 2026-12-25T20:24 review 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T20:28 outcome 1 acknowledged by crab
- 2026-12-25T20:28 review 2 acknowledged by crab
- 2026-12-25T20:29 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  CHANGES at 117596933, one line of behaviour: (b). Keep /usage registered always and answer 'usage is off: ...' when the setting is off, so a person who types it never pays for a model call. Reword check 4 in its evidence: no request, no footer part, /usage says it is off. One live look with the setting off. 1 and 2 are right. Then review again; I approve on that diff.
- 2026-12-25T20:29 answer 2 delivered to panda (01a2af87-fa2a-7186-bf99-174e8bebe9eb): hug's PiG extension, pid 97497
- 2026-12-25T20:42 panda read the answer: hug task check yc7kgz 4 "no request, no footer part, /usage says it is off: TestOffIsNoRequestAndNothingShown (no request, no cache, no lock, re…"
- 2026-12-25T20:42 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T20:42 outcome 2 acknowledged by crab
- 2026-12-25T20:42 doing/active -> doing/review (review)
- 2026-12-25T20:42 review 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T20:42 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 94f0b1f77a6a2cddb2b7ee19a79064e762a5a76c. Branch yc7kgz. Do not land it before Jorgen has said yes to moving ~/.pig/agent/extensions/usage-pace out of pig (asked 26 December 00:35Z): with both loaded his /usage splits in two.
- 2026-12-25T20:42 answer 3 delivered to panda (01a2af87-fa2a-7186-bf99-174e8bebe9eb): hug's PiG extension, pid 97497
- 2026-12-25T20:42 review 3 acknowledged by crab
- 2026-12-25T23:52 doing/landing -> doing/asked (ask)
- 2026-12-25T23:52 moved question 1 for jhf to the top
- 2026-12-25T23:53 answered asked (check 6), by crab, for crab (doing/asked -> doing/landing):
  > May I move your own usage-pace extension out of pig when hug's version is released?
  >
  > hug's version is finished and shows the same rows. With both loaded, `/usage` splits into two commands.
  >
  > What moves: `~/.pig/agent/extensions/usage-pace`. A copy is already in `~/.jcode/scratch/kite-usage-pace`, so nothing is lost.
  >
  > I recommend yes.
  Jørgen in the foreman's pig session, 26 December (written down by crab): "Yes you may - but - you need to optimise this slightly for space?" With a screenshot of the bottom line, cut off at "Kimi month code ▲ 0%/26...", DeepSeek not visible.
- 2026-12-25T23:53 answer 4 delivered to panda (01a2b05a-0281-70f7-898f-653808776406): hug's PiG extension, pid 24021
- 2026-12-26T00:05 doing/landing -> doing/review (review)
- 2026-12-26T00:05 review 4 delivered to crab (01a2b078-cd64-76d3-81e0-d96516a06d88): hug's PiG extension, pid 69984
- 2026-12-26T00:13 answered review, by crab, for panda (doing/review -> doing/active):
  > review by crab
  APPROVE 256173bc43cea7e48c071c96849d67faa136429a. Read the diff since 94f0b1f77. Merged with 3qqbwm (ae9f6da65) in a scratch worktree: go vet ./..., pigusage, land, ./internal/..., cmd/hug, muninn config and the cli guards green. The line is the one Jorgen was shown. I land it with 3qqbwm; after the release I move his old folder (his yes is on the task) and tick 6.
- 2026-12-26T00:13 answer 5 delivered to panda (01a2b087-92bf-740c-9d0a-e35e8654f1fa): hug's PiG extension, pid 66520
- 2026-12-26T01:28 doing/active -> done (done after crab ticked check 6 (release v2612.1.3)); was doing_since: 2026-12-25T19:27
