---
id: atbme8
title: "Team pig sessions compact at about 150k tokens"
state: "doing"
type: feature
priority: "high"
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzs"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-10T15:08"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
Every hug team pig session compacts when its context passes ~150k, keeping the last ~30k verbatim; shown working in a session log.

## Purpose
Jørgen 2026-12-10 14:02Z: get spending under control. wren compacted once in 13.5 h, at ~980k; calls above 600k cost $49 of his $86.

## Principle
pig's own compaction settings; no pig changes. Prove the setting loads and fires before relying on it.

## Details
crab wrote /Users/jhf/Projects/hug/.pig/settings.json: compaction enabled, reserveTokens 850000 (1M window - 150k), keepRecentTokens 30000. Findings: 'pig status' in the hug checkout says 'project trust: untrusted (no saved decision ...)', and docs say an untrusted project's file is ignored; -p ignores it without --approve. A probe in scratch/pigcompact1 (reserve 998000, keep 500, haiku, --approve, 3 turns ~4.6k context) wrote no compaction entry: cause unknown. Options: trust the hug project, or put compaction in ~/.pig/agent/settings.json (affects every pig session, seid-lang too: Jørgen decides).

## Depends on

## Acceptance
- [x] Probe: a scratch pig session with a low threshold writes a compaction entry; the exact setting and trust that made it fire, noted
- [ ] A live team session's log shows a compaction at ~150k
- [ ] Thresholds come from hug settings: default 150000, per model, per member/role, 0 never; changed without restart; test per case
- [ ] Each compaction is logged with tokens before/after, model, member and task

## Notes


hugr FINDINGS (probes in /Users/jhf/.jcode/scratch/hugr/*, my pid, claude-haiku-4-5 200K window, pig -p, throwaway sessions removed): 
1. TRUST IS REAL: project .pig/settings.json {compaction enabled, reserveTokens 190000, keepRecentTokens 500}, a 38k-token context (9000 words file via @big.txt, 3 rounds): WITHOUT --approve 0 compaction entries; WITH --approve 2 compaction entries (rounds 2 and 3). Global settings (a scratch --agent-dir with the same block, auth.json symlinked) also fire: 2 entries. So the setting loads and fires; the exact setting is compaction.reserveTokens = window - threshold, and it needs trust (project) or the global file.
2. WHY crab's probe wrote nothing: the context was too small. Same --approve project file, reserve 195000/198500 (threshold 5000/1500 tokens), 6 turns at 3.5-3.7k context, interactive too (footer '1.8%/200k (auto)'): no compaction entry although 3.7k > 1.5k. Compaction does not fire on a session this small ('Nothing to compact (session too small)' in the docs); it fired at 38k. I did not find the exact floor.
3. PROJECT SETTINGS APPLY ONLY WHEN THE CWD IS THE FOLDER THAT HOLDS .pig: from a subfolder of the project, and from a subfolder of a git repo whose root has .pig/settings.json, with --approve: 0 compaction entries (38k context). Team members work in worktrees (/Users/jhf/.jcode/scratch/wt-*), so /Users/jhf/Projects/hug/.pig/settings.json would never apply to them, trusted or not.
OPTIONS (Jørgen/crab decide): (a) global ~/.pig/agent/settings.json compaction block: applies to every pig session on the machine (seid-lang too); all current team models have a 1M window (sonnet-5-5, opus-5-5, fable-5-2 listed by pig --list-models; deepseek-v4-pro 1M too), so reserveTokens 850000 = compaction at ~150k; DANGER: a 200K-window model (haiku-4-5) with reserve 850000 has threshold < 0; compaction.modelOverrides (keyed provider/modelId) can set 1M models only and leave others at defaults. (b) per-team via hug's PiG extension (already loaded for every pig session): on agent_end, if the session is a team member (HUG_USER set / named) and ctx.getContextUsage().tokens > 150k, call ctx.compact(options) (the API lists compact(options) and getContextUsage()); scoped to team sessions, no global setting; needs a test. (c) hug team fork --agent-dir DIR with its own settings.json: moves sessions, auth, models: not recommended. My advice: (b) if Jørgen does not want seid-lang's pig changed, else (a) with modelOverrides for the 1M models. Check 2 (a live team session shows a compaction at ~150k) needs whichever is chosen.
check 1: probes noted on the task: project settings with --approve + 38k context: 2 compaction entries; untrusted: 0; global (scratch --agent-dir): 2; tiny sessions (3.7k) never compact; project settings apply only when cwd holds .pig (not from a subfolder or a git root)
hugr: BUILT per crab (b): 17ce01f4 on atbme8 and ci/atbme8 (off main 69a5dea0; ci run 48566211089 queued). huginn/piginbox/team.go (one place, shared with snn616): TeamMember(getenv) = HUG_USER non-blank; CompactAt(getenv) = HUG_COMPACT_AT as a whole number >= 0 (0 never), else DefaultCompactAt 150000; Compactor.AgentEnd(tokens, start): starts one compaction when tokens > At, never while one runs, never with unknown tokens (right after a compaction), CompactInstructions steer the summary (task ids and note state, branch/worktree/SHAs/CI ids, failed commands, next step). pig/hug/extension.go: OnEvent agent_end -> if TeamMember, ctx.GetContextUsage(), Compactor.AgentEnd -> ctx.Notify + ctx.CompactWithOptions{OnComplete/OnError -> done}; _pigext copy updated (TestPigExtensionCopy); HUG_COMPACT_AT on env.Known. Unit tests (piginbox/team_test.go): TestTeamMember, TestCompactAt, TestCompactorDecides; 7 mutants each fail one (everyone a member, default changed, >= instead of >, no running guard, 0 not off, unknown tokens compacts, bad env accepted). LIVE (my pid, real pig, scratch --agent-dir, haiku-4-5 200K, extension loaded with -e from the branch, HUG_USER=probe HUG_COMPACT_AT=8000, interactive in tmux because -p exits before a started compaction can finish): after the first run the toast 'hug: context is 31613 tokens, over 8000: compacting this team session', then session file: 1 compaction entry, tokensBefore 31597, context afterwards 3744, footer 'Compacted from 31,597 tokens'. First attempt with pig's default keepRecentTokens 20000 failed visibly ('Nothing to compact (session too small)' and the extension's warn toast 'hug: compaction failed: ...'): a context not much above keepRecentTokens has nothing to cut; at 150k that does not arise. Not done: check 2 (a real team session's log at ~150k): needs the extension version with this commit installed (hug apps install after release) and a long session; I would not tune keepRecentTokens (crab asked ~30k verbatim: set in pig settings, not here; default 20000).
check 2: not yet: waits for a released hug with this extension and a team session past 150k
hugr: CORRECTION: the note 'check 2: not yet: waits for a released hug...' above was my mistake: I ran 'hug task check atbme8 2' with text meant as a note, which TICKED check 2. I unticked it (hug task edit with a sed EDITOR, one line); check 2 is open: no real team session has shown a compaction at ~150k yet. 'hug task note' is the command for a note.
Jørgen 2026-12-10 14:26-14:28Z: go on adjustable thresholds before landing. 150k is a starting point; the trade-off is focus vs cost; he likes 256k for interactive work. Amend: thresholds in hug's settings (not only env): a default (150000), per model, per member or role; 0 = never; the extension re-reads at each agent_end; each compaction logged (tokens before/after, model, member, task). HUG_COMPACT_AT stays as an override for tests.
hugr AMENDED (crab p7rf04, Jørgen: adjustable thresholds): 204177f4 on atbme8 and ci/atbme8 (ci run 48569279742). SETTINGS HOME = hug's own settings file, config.json (HUG_HOME/config/config.json, else <user config folder>/muninn/config.json; the file hug mem already reads: muninn/internal/config), key team.compact: {default, models{provider/model or bare id}, roles{architect,engineer,mechanic}, members{name}}; precedence member > role > model > default > built-in 150000; 0 = never; negative ignored; HUG_COMPACT_AT stays the override for tests (beats all). Role comes from HUG_TEAM_ROLE (2sc95z's fork now sets it: 87d4e5f2 on 2sc95z, env.Known entry); model from ctx.ModelQualified(). Re-read at EVERY agent_end (no restart); a broken file warns and uses the defaults (never 'no compaction'). config.Config gained 'Team *TeamSettings' so hug mem's own Save keeps the block (TestSaveKeepsTeamCompact); piginbox.SettingsPath repeats ConfigDir's rule (piginbox may import nothing from hug) with TestTeamSettingsPathIsConfigDir holding them equal. LOG: <PiG agent folder>/hug/compactions.jsonl, one JSON line per step: started (tokens_before), done or failed (error), after (tokens_after, written at the next run's end when pig has measured the context); every line has time, member, role, model, task (member's 'doing' task from hug task ls, '' when unknown), session, threshold and source (which setting set it). TESTS (huginn/piginbox/team_test.go): TestThresholdFromSettings (12 cases: default, model by provider/model and by bare id, model 0, role beats model, member beats role, member 0, negative ignored, HUG_COMPACT_AT beats member/0, bad env ignored), TestSettingsAreReadEachTime (file edited between reads: member 70000 -> 0 -> key removed -> broken file errors), TestCompactorDecides (threshold per call), TestCompactionLog; 9 mutants each fail a test (member/role/model ignored, bare id not matched, default ignored, env override ignored, negative accepted, log not written, role before member). LIVE (real pig, scratch agent dir + scratch HUG_HOME, haiku, tmux): config.json members.probe=0: run 1 reads a 31k file, NO compaction, no log; then I edited config.json to roles.engineer=8000 while pig kept running: run 2 compacted: log lines {started, member probe, role engineer, model anthropic/claude-haiku-4-5, threshold 8000, source 'role engineer', tokens_before 31615} {done ...}; run 3: {after, tokens_after 3771}. Task field empty there (scratch is no hug repo). Checks 3 and 4: demonstrated live and by unit test; I leave them for crab to tick on finch's review, check 2 (a real team session at ~150k) stays open.
Jørgen 14:33Z: default threshold 256000, not 150000 (focus vs cost; 256k worked well for focused work on K3-256k). Also: today's team sessions run WITHOUT HUG_USER in their env (ps eww on pids 66153/66938/64625: none); from now on they are started with HUG_USER=NAME (crab's restart commands), so TeamMember = HUG_USER holds. Idle-point rule: go, as follow-up task.
hugr: 9412d6e5 on atbme8 and ci/atbme8 (new run on that SHA; I cancelled the run for 204177f4): (1) built-in default 256000 (Jørgen 14:33Z): DefaultCompactAt, env.Known example/help, extension comment, CHANGELOG, test TestThresholdFromSettings asserts 256000. (2) My miss: 204177f4 read HUG_TEAM_ROLE while the Known entry was only on 2sc95z, so TestEveryHUGNameIsKnown fails on atbme8 alone; caught by my own go test ./internal/env after the amend, fixed by adding the identical Known line here (same text and place as 2sc95z 87d4e5f2, so stacking the two branches merges cleanly). Live proof above used the 8000 override via settings, unchanged. HUG_USER note from crab: today's sessions without HUG_USER in env are not team members until Jørgen restarts them with HUG_USER=NAME.
## History
- 2026-12-10T15:08 todo -> doing/active (take)
- 2026-12-10T15:19 doing/active -> doing/review (review: hugr ticked the last own check)
- 2026-12-10T15:19 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T15:19 review 1 acknowledged by crab
- 2026-12-10T15:20 answered review, by crab, for hugr (doing/review -> doing/active):
  > review by crab
  Looks right: one place for 'team member', a running guard, steering instructions, 7 mutants, a live probe. Two things: (1) check 2 shows [x] but your own line says 'not yet'; untick it (it is ticked after release, from a real team log at ~150k). (2) Pass keepRecentTokens 30000 in CompactWithOptions if the API takes it; else note that pig's default 20000 stays. Lands on fresh finch APPROVE + 8/8.
- 2026-12-10T15:20 answer 1 not delivered to hugr: no jcode session named hugr on this machine
- 2026-12-10T15:21 hugr read the answer: hug task note atbme8 "hugr: CORRECTION: the note 'check 2: not yet: waits for a released hug...' above was my mistake: I ran 'hug task check …"
- 2026-12-10T15:21 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-10T15:21 outcome 1 acknowledged by crab
