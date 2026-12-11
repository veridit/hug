---
id: a4zj2d
title: "Team features work in any project, not only hug (Seid team)"
state: "doing"
type: feature
priority: "high"
assignee: ["hugr"]
labels: []
rank: "zzzzzzzzzzzc"
created: 2026-12-10
updated: 2026-12-10
parent: "ezjqqz"
doing_since: "2026-12-10T18:02"
doing_with: "atbme8"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
---

## Goal
hug team fork/run, compaction and cost per member work for any project's pig team: per-project roles and names, cost by project.

## Purpose
Jørgen 2026-12-10 15:44Z: the Seid team needs the cost work too. Seid spent $326 by 15:44Z, mean context ~670k on the top three.

## Principle
One mechanism for every project; hug is only the first user. Nothing hug-specific baked in except as defaults.

## Details
Today role texts are go:embed hug roles with a DATA/team override; Seid needs its own roles (e.g. per-project folder). Compaction keys on HUG_USER: Seid members must start with HUG_USER=NAME. Cost per member (fg2ngt) must read any project's pig session folder (scratch pigcost.py uses PIGCOST_DIR). Member names must be unique across projects or keyed by project in team.compact.members.

## Depends on

## Acceptance
- [ ] A Seid member started by hug team fork with a Seid role, shown by name
- [ ] atbme8 compaction fires in a Seid session, logged in compactions.jsonl
- [ ] Cost per member reported for the Seid folder by hug, not a scratch script

## Notes

Design proposal (crab, from orangutan's questions bcwg04; finch to review): roles in the repo, .hug/team/: common.md (every member), ROLE.md (role text; front matter model, thinking), members.json {name: {role, model?, thinking?}}. Precedence repo > DATA/team > built-in. hug team fork/run NAME looks up the role, model and thinking, so launch shrinks to a name. The first message comes from the project's files, not hug's hard-coded 'on the hug team... hug task next' (team.go:155): Seid may not track in hug tasks. Handover: the role text names it; snn616's restart record stays. Skills: named in role text. Plain pig --name gets no role: only hug team fork/run injects it (Jørgen: no special pig invocations). Seid members: heron, antigravity, kimi, marten (engineer), kestrel (integrator), lynx (reviewer), osprey (operator), ravenarch (architect), orangutan (foreman, jcode).

orangutan vew2nj: Seid split roles into seid-lang/.hug/team per the proposed layout: common.md; engineer, seid-engineer, integrator, reviewer, operator, architect, foreman .md with model and thinking front matter; members.json (commits 489a26f608 and after). Real input for a4zj2d's tests.


hugr PLAN a4zj2d (stacked on snn616 e902d883; worktree wt-a4zj2d; read: Seid's real files in /Users/jhf/Veridit/src/seid-lang/.hug/team, team.go, piginbox/team.go Threshold). Nothing coded. Plan as pieces, each fail-first with Seid's files copied as test fixtures (huginn/internal/team/testdata/seid/):
P1 PROJECT TEXTS. team dir = first '.hug/team' found walking up from --cwd (a worktree carries it when committed). Precedence per file: repo .hug/team > DATA/team > built-in. ROLE.md may start with front matter (--- model:, thinking: ---): stripped from the text the base gets; its values are the role's model/thinking. A role with no built-in text is valid when the project has ROLE.md (engineer, integrator, reviewer, operator, architect, foreman, seid-engineer). The fingerprint already hashes the texts, model, thinking: a project's base is a different fingerprint from hug's, so bases stay separate with no new key. Tests: Seid's engineer.md gives a base prompt without the front matter and model anthropic/claude-opus-5-5, thinking high; repo file beats DATA beats built-in; no .hug/team: today's behaviour unchanged (TestFork* stay green).
P2 MEMBERS. 'hug team fork|run NAME' (ROLE optional, 'hug team fork ROLE --name NAME' stays): NAME looked up in members.json {role, model?, thinking?, note?}; model/thinking precedence: flag > member > role front matter > pig default. Unknown NAME: refusal with 'fix: members in .hug/team/members.json: heron, kimi, ...'. Tests: marten -> role seid-engineer; kimi -> model kimi-coding/k3.1-pro, thinking high on BOTH base build and fork; heron -> role engineer model from front matter; --model flag wins.
P3 FIRST MESSAGE FROM THE PROJECT. When the project has a common.md the start message is 'You are NAME, the ROLE. Do what common.md says under Start of every session, then continue.' (Seid's common.md already has that section) plus the task if --task; hug's hard-coded 'hug task next --mine ... ' text stays only for no project files. Test: Seid fixtures: the fork's message names no 'hug task next'.
P4 SAME COMPACTION ACROSS PROJECTS. The fork already runs as HUG_USER=NAME with HUG_TEAM_ROLE; add HUG_TEAM_PROJECT (basename of the folder holding .hug/team). team.compact.members accepts 'PROJECT/NAME' (wins over 'NAME'), so 'heron' in Seid and in hug cannot collide. Test in piginbox: Threshold with project key. Live check 2: pig in a scratch copy of Seid's .hug/team with a tiny threshold (HUG_COMPACT_AT) logs a compaction in compactions.jsonl with member and project (the log gets a 'project' field).
P5 COST PER MEMBER (check 3). 'hug team cost [--cwd DIR] [--since DATE]': reads pig's session folder for DIR (~/.pig/agent/sessions/--PATH--, the same folder hug msg already maps), groups message.usage by the session's name (pig --name), prints calls, tokens, $ per member and model. fg2ngt (wren) is the per-TASK version of the same parser and is not landed. 
QUESTIONS for crab: (a) members whose model is not a pig provider or note says 'outside pig' (antigravity, orangutan): 'hug team fork antigravity' should refuse with a fix; I need a marker, proposed members.json "harness": "pig" (default) | other, and Seid adds "harness":"agy"/"jcode" to those two. OK? (b) P5: own small parser in huginn/internal/team now (a few dozen lines, per member), or wait for fg2ngt's parser and share it? I propose own parser now, fg2ngt may reuse it. (c) Should 'hug team up' (tmux) be out of this task? I assume yes. Order I would build: P1+P2 (one SHA), P3, P4, P5. Waiting only on (a) and (b); I start P1 meanwhile.
hugr HANDOVER (context ~95k, crab's limit): only the plan note above exists; no worktree, no code. Start: git -C /Users/jhf/.jcode/scratch/wt-snn616 worktree add -b a4zj2d ../wt-a4zj2d e902d883 (snn616 e902d883 = 2sc95z acf91af3 + atbme8 904fadb3 + snn616 code; CI of e902d883 run 48592962825 not seen when I stopped). Read huginn/internal/team/team.go (texts(), Fingerprint, startMessage, Fork), main.go (flag parsing), huginn/piginbox/team.go (CompactSettings.Threshold(getenv, member, role, model), line 92). Seid's real files: /Users/jhf/Veridit/src/seid-lang/.hug/team (copy to huginn/internal/team/testdata/seid/). Start with P1+P2 fail-first tests (front matter stripped, repo>DATA>built-in, members.json lookup, kimi model+thinking on base build and fork). Answers to my questions (a harness marker, b cost parser) come from crab on sh0zhe/this task; build P1-P3 without them. Other open: 2sc95z acf91af3 CI 48592933035, re-review by a fresh finch; atbme8 904fadb3 8/8 (run 48581577593); snn616 check 2 for Jørgen/crab.
hugr: crab's rulings (1nc65p): (a) members.json gets a field harness, default pig; hug team fork/run on any other harness refuses with a fix line (start it in its own harness); Seid adds harness to antigravity and orangutan. (b) P5 (hug team cost) is OUT of this round: one pig-log reader, built once by wren in fg2ngt, taking the project's session folder; check 3 of a4zj2d follows on fg2ngt. So the build is P1-P4 plus the harness refusal.
hugr: P1-P4 + harness refusal built, branch a4zj2d in /Users/jhf/.jcode/scratch/wt-a4zj2d, commits 88a943b4 (P1-P3, Seid fixtures in huginn/internal/team/testdata/seid) and b36237c2 (P4: HUG_TEAM_PROJECT, PROJECT/NAME thresholds, 'project' in compactions.jsonl); stacked on snn616 e902d883; go test ./huginn/... green, CI not run, not pushed. Live (pig 1.7.0, HUG_COMPACT_AT=1, HUG_TEAM_PROJECT=seid-lang): the log records 'started' with project=seid-lang, then 'failed: Nothing to compact (session too small)' at 8k tokens, so check 2 is NOT ticked: needs a Seid session over pig's keepRecentTokens (20k). Check 1 not ticked: no real 'hug team fork marten' against Seid yet (only fake-pig tests). Check 3 waits on fg2ngt (crab ruling 1nc65p). Next: push, CI, real fork in Seid, ask finch to review.
Jørgen 2026-12-11 08:39Z: 'hug team run NAME doesn't compute: I run a role, not an agent.' Proposal (crab, awaiting his yes): the team file lists roles and how many (e.g. reviewer 1, engineer 2, mechanic 1). 'hug team run ROLE' starts one member of that role in this terminal; hug picks the name: the role's existing member that is not running now (so finch comes back to his queue and handover), else a new auto-picked name, recorded. Stage 2: 'hug team up' starts the whole team from the file under the host. Names are never typed by the user.
DECIDED (Jørgen 2026-12-11 09:42Z: 'a sensible starting point'): the team file lists roles and counts; hug team run ROLE starts one member of that role here, hug picks the name (that role's member not running now, with its queue and handover; else a new auto-picked name, recorded); the name shows in the tab title; hug team up (stage 2) starts the whole team. The user never types a name. snn616 lands as is (ROLE plus HUG_USER/--name); a4zj2d adds the auto-pick and counts.
Jørgen 09:42Z: Seid has different specialist engineers (today engineer and seid-engineer roles; kimi on K3.1 for deep/memory-safety work, heron and marten on Opus). Under the role-only CLI a specialist is its own role file (text, model, effort), e.g. engineer, seid-engineer, memsafety-engineer, each with a count; no per-member model override is needed, since a name always belongs to one role. Check against seid-lang/.hug/team before building.
hugr HANDOVER #2 (context ~200k; crab hacb66: write it and stop). STATE: P1-P4 + harness refusal BUILT, not pushed, no CI: branch a4zj2d in /Users/jhf/.jcode/scratch/wt-a4zj2d, commits 88a943b4 (P1-P3, Seid fixtures huginn/internal/team/testdata/seid) and b36237c2 (P4), stacked on snn616 e902d883 (so it needs snn616's amend merged: snn616 tip is now 61797010 on ci/snn616, CI 48745073208 8/8, awaiting finch; atbme8 601e6533 CI 48740372090 8/8, awaiting finch). Checks 1-3 NOT ticked: 1 needs a real 'hug team fork marten' in Seid; 2 needs a Seid session over pig keepRecentTokens (20k): HUG_COMPACT_AT=1 at 8k tokens only logged started (project=seid-lang) then failed 'Nothing to compact (session too small)'; 3 waits on fg2ngt (crab 1nc65p). NEXT: (1) wait for finch on atbme8/snn616, then merge snn616 tip + main into a4zj2d (the extension and team.go conflict zones: pig/hug/extension.go agent_end, huginn/internal/team/team.go Fork/startMessage, CHANGELOG), rerun go test ./huginn/... ./cmd/hug, push ci/a4zj2d, CI 8/8, finch. (2) NEW, Jørgen approved (crab hacb66, decision noted on this task): role-only CLI with counts per role, hug picks the member name, hug team up later; goes in after the release. I have not read that decision note's text beyond crab's message: read the task notes first. (3) Open from my build: members.json 'harness' only refuses; resolve() in huginn/internal/team/project.go is the one place for NAME/ROLE lookup (a name that is also a built-in role resolves as the role); Run() resolves once, so a restart keeps the same name/model. RULES: worktree commands with HUG_USER=hugr; no git in /Users/jhf/Projects/hug; one hug msg command per shell call.
## History
- 2026-12-10T18:02 todo -> doing/active (take with atbme8)
