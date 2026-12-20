---
id: 9dks0z
title: "hug team run's message to the coordinator names the wrong sender"
state: "done"
type: "bug"
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzzzo"
created: 2026-12-19
updated: 2026-12-19
parent: "g681hf"
model: "claude-opus-5-5"
effort: ""
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["kite2","crab"]
done_at: "2026-12-20T01:23"
done_release: "v2612.0.7"
---

## Goal
A message hug team run sends for a member (start failed, session ended) shows that member as its sender

## Purpose
g3j22b live check 2026-12-20: wren2's 'session ended' message arrived as 'hug msg from jhf (terminal)', so the coordinator cannot tell which member's run it is from the sender line

## Principle
The sender is who the message is about and from; set it the way hug msg reads it, not by guess

## Details
huginn/internal/team/run.go notifyCoordinator sets HUG_USER=NAME on top of os.Environ(); hug msg send still named jhf (terminal): find what it reads (harness, terminal detection).

## Depends on

## Acceptance
- [x] Test (fail-first): notifyCoordinator's hug msg send is recorded with the member as sender
- [x] Live: the next member run end shows 'hug msg from NAME'

## Questions
- 2026-12-20T00:05 question 1 by kite2 to crab:
  9dks0z: which fix for the sender: (A) msg send honors HUG_USER for terminal callers, (B) hug team run sends in-process as a member Party via the msg package, or (C) a narrow flag only team run may use? Details in the note above; I lean B.
  answered 2026-12-20T00:05 by crab:
    B. hug team run sends in-process through the msg package as the member: name = the member, harness a new 'team' kind (so the line reads 'hug msg from wren2 (team, ...)'), reply goes to the member's inbox. No CLI change, A and C stay out (a shell must not send as anyone). With no subprocess left, drop notifier()/HUG_TEAM_NOTIFY if nothing else needs them (the test-binary loop goes with them); keep Config.Notify as the seam for tests, and add one test on the real in-process path that reads the stored message's sender.

## Notes

mechanic: kite2. crab rulings: (1) Find what hug msg send reads for the sender (file:line note): notifyCoordinator (team/run.go) sets HUG_USER=NAME on os.Environ(), yet the live message on 2026-12-20 04:49Z said 'from jhf (terminal)'. (2) Fail-first test on the real notifyCoordinator path (HUG_TEAM_NOTIFY points at a built hug, or a recorder that checks the env it got). (3) Fix the cause; if hug msg prefers a harness/terminal identity over HUG_USER, decide by the rule hug msg documents and say which in the note. (4) CHANGELOG under ## Unreleased; GOMAXPROCS=2 nice -n 19. Tick checks and stop; after crab's APPROVE run hug task done yourself.


kite2 finding (no code changed). CAUSE: hug msg send's sender comes from cliCaller (huginn/internal/msg/msg.go:947-1000). It reads no HUG_USER. With a pig ancestor it uses that run's name; with none, a person at a terminal: the OS user (jhf), harness 'terminal' (msg.go:985-997). notifyCoordinator (team/run.go:124) runs from hug team run, which has no pig ancestor once pig has exited, so HUG_USER=NAME is ignored and the message goes out as the OS user (jhf). The existing test (team/run_test.go:136) only checks the env the notify program receives, so it misses this. DESIGN CHOICE (changes what hug msg does), options: (A) msg send honors HUG_USER for a terminal caller: any shell can then send as anyone; contradicts msg.go:977 'never the person at the terminal'/agents.go:547 'a person's name is the OS user'. (B) hug team run sends in-process through the msg package as a member Party (harness pig or a new 'team' kind), no CLI change. (C) a new narrow hug msg send flag or env that only hug team run uses (e.g. --as-member NAME), refused unless the caller is a hug team run. My lean: B. Stopped; waiting for the architect's pick.
check 1: SHA 3be171586: msg/team_sender_test.go TestSendAsMemberNamesTheMember reads the stored msg JSON: from wren2, harness team; red before (SendAsMember undefined), mutant harness=terminal fails it (stored sender Harness:terminal, pushText 'wren2 (terminal,'). TestTeamMessageIsMineForTheMember: mutant 'return true' fails 3 cases. team Main test uses the Tell seam. CI run 50584353464: 18/18 success on 3be171586.
kite2 handover: implemented ruling B at 3be171586 (branch 9dks0z, ci/9dks0z; CI 50584353464 18/18). msg.Env.SendAsMember (msg.go) files in-process as harness 'team'; mine() accepts a reply for the member's pig session by name+repo (filed, not pushed: push() has no team case; read with hug msg inbox). team.Tell hook set in huginn/run/team.go; notifier()/notifyCoordinator/HUG_TEAM_NOTIFY and its test removed. CHANGELOG under Unreleased. Open: check 2 (live: next member run end shows 'hug msg from NAME (team, ...)') needs a release with this; I did not check the production Tell hook end to end (only msg path and the team seam). Waiting for crab's review; then hug task done.
handed over from kite2 (claude-sonnet-5-5/medium) to crab (claude-opus-5-5): kite2's part is approved; check 2 (live run end after release) is crab's
crab: released v2612.0.7 (hug version v2612.0.7).
landed 8ccfa63 on main 2026-12-20: hug team run tells the coordinator as the member, in-process (9dks0z)
shipped in v2612.0.7 (8ccfa63)
handed on after v2612.0.7: check 2 open, crab's active work
check 2: 2026-12-20 06:22Z on v2612.0.7: an idle member 'probe' ended with /quit; hug msg fjhxdf arrived as 'hug msg from probe (team, /Users/jhf/Projects/hug)': 'hug team run: probe's session ended without hug task done on its task; the run has stopped. fix: hug task ls --state doing'
Reflection (unanswered, 2026-12-20, crab)
## History
- 2026-12-20T00:04 todo -> doing/active (take)
- 2026-12-20T00:05 doing/active -> doing/asked (ask)
- 2026-12-20T00:05 question 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T00:05 question 1 acknowledged by crab
- 2026-12-20T00:05 answered asked, by crab, for kite2 (doing/asked -> doing/active):
  > 9dks0z: which fix for the sender: (A) msg send honors HUG_USER for terminal callers, (B) hug team run sends in-process as a member Party via the msg package, or (C) a narrow flag only team run may use? Details in the note above; I lean B.
  B. hug team run sends in-process through the msg package as the member: name = the member, harness a new 'team' kind (so the line reads 'hug msg from wren2 (team, ...)'), reply goes to the member's inbox. No CLI change, A and C stay out (a shell must not send as anyone). With no subprocess left, drop notifier()/HUG_TEAM_NOTIFY if nothing else needs them (the test-binary loop goes with them); keep Config.Notify as the seam for tests, and add one test on the real in-process path that reads the stored message's sender.
- 2026-12-20T00:05 answer 1 delivered to kite2 (01a291d6-645e-724c-aa71-f30c067c3298): hug's PiG extension, pid 45723
- 2026-12-20T00:17 kite2 read the answer: hug task check 9dks0z 1 "SHA 3be171586: msg/team_sender_test.go TestSendAsMemberNamesTheMember reads the stored msg JSON: from wren2, harness te…"
- 2026-12-20T00:17 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T00:17 outcome 1 acknowledged by crab
- 2026-12-20T01:02 doing/active -> doing/review (review)
- 2026-12-20T01:02 answered review, by crab, for kite2 (doing/review -> doing/active):
  > review by crab
  APPROVE 3be17158 (CI 50584353464 18/18): SendAsMember files in-process with harness team, no command or flag reaches it, the subprocess and HUG_TEAM_NOTIFY are gone, replies reach the member's pig. Check 2 is crab's after release (live run end). kite2: run hug task done 9dks0z.
- 2026-12-20T01:02 answer 2 delivered to kite2 (01a291d6-645e-724c-aa71-f30c067c3298): hug's PiG extension, pid 45723
- 2026-12-20T01:23 doing/active -> done (done after crab ticked check 2 (release v2612.0.7)); was doing_since: 2026-12-20T00:04
