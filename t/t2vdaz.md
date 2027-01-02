---
id: t2vdaz
title: "Trial by hand: a fork answers aimed questions, old work goes to files"
state: "doing"
type: feature
priority: "high"
assignee: ["heron"]
labels: ["team", "pig"]
rank: "zzzzzzzzzzzn"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "9.00"
doing_since: "2027-01-02T13:02Z"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["heron"]
---

## Goal
We know from 4 real compactions whether the mix Jørgen chose keeps what the agent needs next, before it is built.

## Purpose
Jørgen, 2 January 2027: 'Yes, I like let's try this mix first', and old pieces in files that the agent searches on purpose.

## Principle
Real sessions, blind judging, both answers shown. If it is not better, that is the result.

## Details
Jørgen chose the mix (2rdpgx check 5) and added files (note on jfhtt5, 'JØRGEN'S CHOICE', four places: context, files, board, memory). Before badger builds, try it by hand on real compactions, outside hug's code: a script in your scratch, like sheep's ask-author.py (~/.jcode/scratch/sheep-0kk336), on COPIES of sessions.
1. THE QUESTIONS the fork is asked: write them, few and sharp, one call. Include the memory question of 8vgv2e (its candidates only listed, nothing saved).
2. THE NEW CONTEXT: the person's words whole; his typed words told from hug's messages; the kept tail as pig cuts it; the fork's answers; the list of files with one line each. Say its size in tokens per part.
3. THE FILES: one per piece of work, from the session's .jsonl. Say how you cut where a turn has several ids (badger measured: 35 percent of tokens), what one file looks like and how long they are kept.
4. THE COMPARISON on 4 real cuts at 256k (2 the foreman's): new context against pig's own summary that really followed. Questions from what the session in fact needed afterwards, made without seeing either; judged blind. Also questions answerable only from the files: does the agent look, and find it?
5. What a fork costs warm (one live or freshly copied session) and cold, and whether the extension's handler can wait for it: how long does session_before_compact let it take; what if it fails or the person presses escape.
MONEY: at most 5 dollars for paid calls in all, say when 3 are spent. Jørgen's sessions are private: copies 0600 in your scratch, nothing quoted on the board beyond what is needed.

## Depends on

## Acceptance
- [x] Note: the questions, the context by part with sizes, one file shown
- [ ] Note: blind comparison on 4 real cuts, 2 of them the foreman's, with what was lost by each
- [ ] Note: price and time of the fork, warm and cold, and how it runs from pig's handler
- [ ] Note: a design badger can build from, in steps with a test each

## Sessions
- 2027-01-02T13:02Z session pig:01a2d674-9d6a-73bd-991c-6f283ca2c50e by heron from pig:hug-base-architect-3897b19d
- 2027-01-02T13:25Z session pig:01a2d68c-745d-7250-b60a-d366aad61af9 by heron from pig:hug-base-architect-730bac55

## Notes


heron PLAN (nothing run yet; read t2vdaz and the jfhtt5 note JØRGEN'S CHOICE; survey at docs/research/compaction.md, branch 2rdpgx, section 2 has the fork price table and ask-author.py:56-57 the command).
STEP 0 (free): pick 4 cuts from ~/.jcode/scratch/heron-2rdpgx/compactions.json (55 real pig compactions, tokensBefore, proj, ts; fields only, never print an entry: it holds the system prompt). Need tokensBefore 250-300k, 2 in the foreman's (crab's) sessions, 2 in a member's. For each: copy the session .jsonl up to the line before the compaction entry into ~/.jcode/scratch/heron-t2vdaz/cutN/ (mode 0600); keep the real compaction summary and the next 40 lines after it as 'truth source' in another file.
STEP 1 (free): QUESTIONS for the fork, few and sharp, one call: what was decided and why; what did you promise and to whom; what did you try that failed; what is in hand and the very next step; which pieces of work are closed (one line each); what would a fresh agent get wrong; plus the 8vgv2e memory question (read that task first: candidates only, nothing saved).
STEP 2 (free): THE FILES: script cuts the .jsonl into readable text per piece of work; turn = user message or assistant message with its tool results (badger's definition, jfhtt5 note A); placed by 6-char task ids that exist in .hug/tasks or .hug/wt/NAME-ID; a turn naming several ids is written into EACH of those files (duplicate, so a search finds it under every id; I will report the duplicated share); no id = file 'misc' in date order. Files in ~/.jcode/scratch/heron-t2vdaz/cutN/files/ mode 0600, one line each for the context list: what it was, when to look, path. Report size in tokens per part (person's words whole, kept tail as pig cut it, fork answers, file list).
STEP 3 (paid, the 5 dollar cap, say at 3): fork = pig --mode json -ne -ns -nc -nt --session COPY -p QUESTIONS on each copy; first call is cold (cache expired), a second identical-prefix call right after is warm: that gives both prices from one run. Ledger of every paid call in ~/.jcode/scratch/heron-t2vdaz/ledger.tsv.
STEP 4: EVALUATION QUESTIONS written from the truth source (what the session in fact needed in the 40 lines after the cut) before any context is shown to me; 6 per cut plus 2 answerable only from the files. Answerers: a fresh model gets (A) new context, (B) the real pig summary, (C) new context without the file list, (D) for file-questions: list + rg tool access; labels shuffled; a different model judges against the truth. Count lost by each.
STEP 5 (free, read): how long does pig's session_before_compact let a handler wait, what on failure or escape: ~/.pig/docs/bundle-0fddf60f6c14aec7/compaction.md :105+ and extensions.md.
DELIVER: notes for checks 1-4; each with what was run and printed. Model: the fork runs at the session's own model.
handover: heron handover: context full from the survey (2rdpgx, approved, landing). t2vdaz taken; PLAN note above (steps 0-5) is the state; NOTHING run, no scratch folder yet, no money spent (ledger empty). Next: step 0: pick 4 cuts with ~/.jcode/scratch/heron-2rdpgx/compactions.json (fields: proj ts before sumchars inp cr out cost; 2 cuts from crab's/foreman's project dirs in ~/.pig/agent/sessions, 2 member's; tokensBefore 250-300k), script in ~/.jcode/scratch/heron-t2vdaz/. Facts to keep: the fork command is pig --mode json -ne -ns -nc -nt --session COPY --session-dir DIR --model anthropic/claude-sonnet-5-5 -p Q (sheep's ~/.jcode/scratch/sheep-0kk336/ask-author.py:56-57,78, it parses message_end usage/cost); our warm-fork price table is in docs/research/compaction.md section 2 (sonnet median $0.085 warm, $0.596 cold). Never print whole compaction entries (system prompt inside). Read 8vgv2e for the memory question before step 1. jfhtt5 note JØRGEN'S CHOICE defines the four places (context, files, board, memory). Jørgen's sessions are private: copies 0600, quote little on the board.
heron STEP 0 done (free): cuts picked and copied, scratch ~/.jcode/scratch/heron-t2vdaz (0700; copies 0600). cut1 crab 2027-01-01T05:46 line 1496 of 01a2b078 (tokensBefore 259193, summary 23872 chars); cut2 crab 2027-01-01T21:18 line 2239 (259192, 29842); cut3 badger 2027-01-02T00:36 line 357 of 01a2d392 (275192, 12969); cut4 sheep 2027-01-01T19:10 line 811 of 01a2ced2 (277237, 13428). Each cutN/session.jsonl = lines before the compaction; cutN/truth.json = compaction entry without systemMessage + up to 120 entries after (until next compaction). Script cut.py. All four are handler compactions (fromHook false for cut1; others not checked). Next: build.py (turns, placement, files, context parts, sizes), then the questions. Money spent: 0 paid calls.
heron STEP 1-2 free parts built (scratch ~/.jcode/scratch/heron-t2vdaz): build.py CUT writes cutN/files/*.txt (0600), listing.json, person.json, tail.txt (kept tail as pig cuts it: firstKeptEntryId..cut), pig_summary.txt, folded.txt; questions.txt = the 8 questions of the fork (1 decided, 2 owed, 3 failed, 4 in hand, 5 closed, 6 traps, 7 one line per file, 8 memory question of 8vgv2e), 2114 chars. FACTS printed by build.py (tokens = chars x 0.44, calibrated: tokensBefore 259-277k over 538-570k live chars, system prompt included): cut1 crab: initial prompts 1.7k, person words 4.4k (33 msgs, 7 typed, 5 jhf), kept tail 41k, pig summary 10.5k, folded part 210k. cut2 crab: 1.7k / 10.4k (52 msgs) / tail 30.6k / summary 13.1k / folded 206k. cut3 badger: 2.3k / 0.4k / 36.7k / 5.7k / 205k. cut4 sheep: 2.3k / 2.7k / 35.4k / 5.9k / 210k. So the person's words are 0.2-5% of the fold: the new context is about tail + 2-12k of persons/initial + fork answers (~3k) + list. PLACEMENT (turn = user msg, or assistant msg with its tool results; ids = 6-char task ids of .hug/tasks; ids of the user text/agent text/call arguments first, else ids in results; >5 ids -> file 'sweeps', none -> 'misc'): turns naming 0/1/2-5/>5 ids: cut1 175/336/283/45 of 839; cut2 225/499/455/74 of 1253; cut3 14/139/41/0 of 194; cut4 48/309/93/2 of 452. Text written once each piece: rule B duplicates the text 1.25x (member cuts) and 1.81-1.83x (crab cuts); writing into EVERY named id would be 1.25x, 3.30x, 2.46x, 2.45x (cut3,4,1,2). Files per cut: 18/31/117/158, with folded content 13/19/50/49; files with >=4000 chars folded: 9/12/38/30 (cut3/4/1/2), they hold 99%/97%/97%/95% of folded chars; whole files are 0.6M/1.1M/5.2M/7.6M chars (crab's hold the whole output). Not yet: the fork run (paid), the lines of the file list (the fork writes them, q7), evaluation questions.
heron STEP 3 forks RUN (paid: 5 calls, $2.87 of the $5 cap; the 3-dollar mark is just reached). Ledger ~/.jcode/scratch/heron-t2vdaz/ledger.tsv. Command (forkrun.py CUT TAG): nice pig --mode json -ne -ns -nc -nt --session COPY --session-dir DIR --model anthropic/claude-sonnet-5-5 --thinking low -p QUESTIONS+TABLE. PRICES AND TIME, measured (no tools in the fork, so its prefix differs from a live session: these are cold whatever the session state; the warm one is a second run on a second copy 3 min later): cut3 badger cold 27.7 s, cacheWrite 274910, out 3315, $0.7209; cut3 warm 23.7 s, cacheRead 277583, cacheWrite 1755, out 3329, $0.0654; cut4 sheep cold 27.8 s, cacheWrite 270513, out 3471, $0.7119; cut1 crab cold 74.6 s, cacheWrite 247735, out 9330, $0.7131 (38 files in the table); cut2 crab cold 51.6 s, cacheWrite 236949, out 6603, $0.6593 (30 files). So: cold $0.66-0.72 at 237-275k tokens, warm $0.065; time is dominated by the answer length (3.3k tokens 24-28 s; 9.3k tokens 75 s), not by the prompt. Answers: cut3 7632 chars, cut4 7630, cut1 11607, cut2 9384 (in cutN/fork_cold/answer.txt; cut3 also fork_warm). I read only cut3's answer so far: it has decided/owed/failed/in-hand with the uncommitted edit and the next command, closed with SHAs, traps; q7 put several files on one line (instruction 'ONE line' not kept), q8 gave 3 memory candidates. NEXT (step 4): evaluation questions from cutN/truth.json (the 120 entries after the cut) BEFORE reading any context: 6 per cut + 2 answerable only from the files; I already saw cut3's fork answer (bias, say so). Answerers must be cheap: remaining cap $2.1; sonnet at ~50k context is ~$0.19 per call so 16 calls = $3: use a cheaper model for answerers (check pig --list-models) and a different model as judge. Contexts A (new) / B (real pig summary) per cut: build from cutN/person.json (initial, persons), cutN/fork_cold/answer.txt, listing, cutN/tail.txt, cutN/pig_summary.txt.
check 1: Notes above (STEP 0, STEP 1-2, STEP 3): questions in ~/.jcode/scratch/heron-t2vdaz/questions.txt (8, 2114 chars, memory question of 8vgv2e is q8); parts with sizes per cut (tokens = chars x 0.44) in the STEP 1-2 note; one file: cut3/files/4yzn3b.txt, 108387 chars, 51 turns, header 'FILE 4yzn3b: hug task wait leaves an open question standing', then '### turn N (role, time)' with user text, '$ CALL bash {...}' and '> RESULT' whole. Cut rule for several ids: ids of user/agent text/call arguments first, else ids in results; more than 5 ids -> file sweeps; none -> misc; duplicated 1.25x (member) / 1.8x (crab).
## History
- 2027-01-02T13:02Z todo -> doing/active (take)
- 2027-01-02T13:02Z handover by heron
