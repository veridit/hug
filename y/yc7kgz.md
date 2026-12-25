---
id: yc7kgz
title: "hug's pig extension shows usage against time passed"
state: "doing"
type: feature
priority: ""
assignee: ["panda"]
labels: ["team"]
rank: "zzzzzzzzzzzs"
created: 2026-12-25
updated: 2026-12-25
budget: "6.00"
doing_since: "2026-12-25T19:27"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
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
- [ ] Test with a fake server per provider: right rows from recorded answers without personal data, and a 401, 403, 429, broken JSON and no network each give the row the old code gives
- [ ] Test: no token in the cache file, an error or a rendered line, and a redirect to another host gets no token
- [ ] Test: ten sessions starting together make one read per account
- [ ] Test: turned off in hug's settings, there is no request, no footer part and no /usage
- [ ] Live: a pig with only hug's extension shows the same rows as kite's (both captures in a note, e-mail addresses removed)
- [ ] Crab: the old folder is out of the way after the release, and one usage line is shown, not two

## Sessions
- 2026-12-25T19:27 session pig:01a2af87-fa2a-7186-bf99-174e8bebe9eb by panda from pig:hug-base-engineer-975b6a9b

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
## History
- 2026-12-25T19:27 todo -> doing/active (take)
