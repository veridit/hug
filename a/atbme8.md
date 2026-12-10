---
id: atbme8
title: "Team pig sessions compact at about 150k tokens"
state: "doing"
type: feature
priority: "high"
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzy"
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

## Notes


hugr FINDINGS (probes in /Users/jhf/.jcode/scratch/hugr/*, my pid, claude-haiku-4-5 200K window, pig -p, throwaway sessions removed): 
1. TRUST IS REAL: project .pig/settings.json {compaction enabled, reserveTokens 190000, keepRecentTokens 500}, a 38k-token context (9000 words file via @big.txt, 3 rounds): WITHOUT --approve 0 compaction entries; WITH --approve 2 compaction entries (rounds 2 and 3). Global settings (a scratch --agent-dir with the same block, auth.json symlinked) also fire: 2 entries. So the setting loads and fires; the exact setting is compaction.reserveTokens = window - threshold, and it needs trust (project) or the global file.
2. WHY crab's probe wrote nothing: the context was too small. Same --approve project file, reserve 195000/198500 (threshold 5000/1500 tokens), 6 turns at 3.5-3.7k context, interactive too (footer '1.8%/200k (auto)'): no compaction entry although 3.7k > 1.5k. Compaction does not fire on a session this small ('Nothing to compact (session too small)' in the docs); it fired at 38k. I did not find the exact floor.
3. PROJECT SETTINGS APPLY ONLY WHEN THE CWD IS THE FOLDER THAT HOLDS .pig: from a subfolder of the project, and from a subfolder of a git repo whose root has .pig/settings.json, with --approve: 0 compaction entries (38k context). Team members work in worktrees (/Users/jhf/.jcode/scratch/wt-*), so /Users/jhf/Projects/hug/.pig/settings.json would never apply to them, trusted or not.
OPTIONS (Jørgen/crab decide): (a) global ~/.pig/agent/settings.json compaction block: applies to every pig session on the machine (seid-lang too); all current team models have a 1M window (sonnet-5-5, opus-5-5, fable-5-2 listed by pig --list-models; deepseek-v4-pro 1M too), so reserveTokens 850000 = compaction at ~150k; DANGER: a 200K-window model (haiku-4-5) with reserve 850000 has threshold < 0; compaction.modelOverrides (keyed provider/modelId) can set 1M models only and leave others at defaults. (b) per-team via hug's PiG extension (already loaded for every pig session): on agent_end, if the session is a team member (HUG_USER set / named) and ctx.getContextUsage().tokens > 150k, call ctx.compact(options) (the API lists compact(options) and getContextUsage()); scoped to team sessions, no global setting; needs a test. (c) hug team fork --agent-dir DIR with its own settings.json: moves sessions, auth, models: not recommended. My advice: (b) if Jørgen does not want seid-lang's pig changed, else (a) with modelOverrides for the 1M models. Check 2 (a live team session shows a compaction at ~150k) needs whichever is chosen.
check 1: probes noted on the task: project settings with --approve + 38k context: 2 compaction entries; untrusted: 0; global (scratch --agent-dir): 2; tiny sessions (3.7k) never compact; project settings apply only when cwd holds .pig (not from a subfolder or a git root)
## History
- 2026-12-10T15:08 todo -> doing/active (take)
