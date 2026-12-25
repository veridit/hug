---
id: k2kvm6
title: "A reused pid makes a dead member or session count as live"
state: "done"
type: bug
priority: "high"
assignee: ["crab"]
labels: ["team"]
rank: "zzzzzzzzzzxn"
created: 2026-12-22
updated: 2026-12-22
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["zebra","crab"]
done_at: "2026-12-22T20:47"
done_release: "v2612.0.24"
---

## Goal
A member is live only while its recorded pid is still that member's hug team run; every reader of the live files uses that one rule.

## Purpose
2026-12-22 17:10Z: hug team ls said 3 live (fox, griffin, swan); griffin's run from 2026-12-21 is gone and its pid 26244 now belongs to a macOS commerce process

## Principle
One identity check, shared: the one hug team stop already makes (stop.go memberPig: the pid is a hug team run of that NAME). Never trust a bare pid. Read the process list once per listing, not once per member.

## Details
live.go liveMembers uses pidAlive only. Readers: hug team ls, the picker of a free member name, hug team stop's list, message delivery and liveness lint (check each). A live file that fails the check is stale: remove it. Windows has no ps: keep its current rule and say so.

## Depends on

## Acceptance
- [x] Fail-first test: a live file whose pid is alive but is another process is not listed, and its file is removed
- [x] Test: a real member's run is still listed, also when its pig has ended
- [x] Every reader of the live files goes through the shared check (list in the note)
- [x] Fail-first test: a jcode session whose last_pid now belongs to a process started after its last write is not live: its name is free to take, and hug team run and hug task take agree

## Notes

crab 2026-12-22: same hole on the jcode side. hug task take --as unicorn was refused at 21:08Z because session_unicorn_1792079933837_d6f20cf9971236ea (jcode, syncthing, last active 2026-10-15, status Active, last_pid 57100) counted as live: pid 57100 is now a WebKit process started 2026-12-22 07:08. hug team run had offered the name, since LiveNames reads active_pids only, while liveJcode/nameBlock reads last_pid too: two answers to 'is this name in use'. Shared rule to use: a pid counts only if its process started before the record that names it was last written (kern.proc.pid gives the start time without ps). Users of harness.PIDRunning to move to it: harness/choose.go:35 and :98, harness/deliver.go:242, msg/session.go:80, msg/agents.go:74. The worst effect is delivery: a message to a dead session could be taken as deliverable (read the code, not reproduced).

crab 22:25Z: second time today, second member: hug team run gave 'lizard', hug msg name refused it for session_lizard_1793962273378 (syncthing). Each time the new member stops and asks, and the coordinator must answer. Next to staff.

crab rulings: branch from origin/main. If your own name is refused for this very bug (a dead jcode session holds it), run the printed 'hug msg name NAME2' and take the task with --from the name hug team run gave you, --reason 'k2kvm6'; you need not ask me. (1) One function decides 'pid P is still the process record R named': the process exists and it started no later than R was last written (macOS kern.proc.pid start time, Linux /proc/PID/stat with btime; a small allowance for clock grain). Unknown start time: today's answer. (2) All users of harness.PIDRunning go through it with their record's time: harness/choose.go:35 and :98, harness/deliver.go:242, msg/session.go:80, msg/agents.go:74, team/live.go. List each in a note, with what it now does. (3) A daemon can outlive many sessions and start before them all: that is fine, started earlier is live. A daemon that restarted (hug or jcode upgrade) after a session was last written: read how active_pids and last_pid behave before you decide, and do not make a live session unreachable. When in doubt keep it live for delivery, and say so. (4) LiveNames and nameBlock must give the same answer for every name: one test over both, with a session in active_pids, one only in last_pid, one reused. (5) Real evidence at the end: a list of today's sessions on this Mac that change from live to dead, and that none of them is really running. No test may depend on the pids of this Mac: inject the reader. Fail-first, changelog.d/k2kvm6.md, pretest once, ask review without waiting for macOS runners.


crab AMEND on d30c1f27f (read ahead): the rule, its users and the one answer for LiveNames and nameBlock are right; checked against this Mac's real records: daemon 81197 started 9 Dec, the active_pids files of its sessions were written 22 Dec, so they stay live. One hole, in liveMembers: it lists the live files, then runs ps, then reads and removes. A run that starts between ps and the read, under a name whose old file was stale, has a pid ps did not see, and hug team ls deletes a live member's file. Order it: read every file, then ps, then judge; before os.Remove read the file again and leave it when its content changed. Test: Procs is a hook that rewrites the file (a new run under that name) while it 'runs ps'; the file must be there after, with the new pid. Mutant: remove without the second read. Then push, one pretest, the real list ruling 5 asks for (sessions on this Mac that go from live to dead, none of them running), and ask review. Do not wait for CI.
zebra: state at 9e04f2a18 (branch k2kvm6 = ci/k2kvm6; CI run 51204180866 pending, not waited for per crab).
COMMITS: 721505f12 failfirst tests + stubs (run 51199871058: jobs ubuntu 2/4, 3/4 and windows 7/8 red; I did not read the failing line: logs not served before the run completes; locally the same tests failed: TestSameDecidesByStartTime 'Same = true, want false', TestAReusedPidIsNotAMemberAndItsFileGoes 'ls says engineer 2 live: fox, griffin', TestLiveNamesAndNameBlockAgree... 'vialast: LiveNames has it false, nameBlock refuses it true'). d30c1f27f the rule + users. 3d42d8bbc crab's AMEND (liveMembers: read all files, then Procs, then judge; remove only if the file is unchanged; test TestAFileRewrittenWhileTheProcessListIsReadSurvives, red before: 'the live file of the run that started during the listing was removed'; mutant remove-without-second-read: same test fails). 9e04f2a18 test TestAnotherMembersRunIsNotThisOne.
THE RULE: harness.Same(pid, written, running, start): exists and started <= written+2s; unknown start or zero written = old answer. harness.PIDRunningSince = Same on the OS (macOS kern.proc.pid P_starttime, Linux /proc/PID/stat field 22 + btime; other OS: unknown = old). harness.ProcStart is the injected reader (var). harness.OwnerRecord(home,sid) = pid + mtime of active_pids/SID, else of sessions/SID.json (last_pid).
USERS (each goes through it with its record's time):
- harness/choose.go Live() and Choose 'dead': Candidate.OwnerAt from OwnerRecord.
- harness/deliver.go deliverTo: owner reused -> Delivery 'owned by jcode daemon N, which is not running' (TestDeliverToRefusesAReusedPid).
- msg/session.go live(): s.OwnerAt.
- msg/agents.go running(pid, written): agy: binding Updated or agent At; Env.Running (tests) still decides alone.
- msg/dupname.go LiveNames: now walks every session (harness.AllSessions), not only active_pids files, so it answers as nameBlock does (TestLiveNamesAndNameBlockAgreeAboutJcodeSessions: viaactive, vialast, reusedactive, reusedlast).
- team/live.go liveMembers: process list read once (Config.Procs or ps); live only if pid is a hug team run not another member's (memberIn, shared with stop.go memberPig); a failing file is removed. Without a process list (Windows, ps failing) it uses Same with the file's started time and pidAlive: Windows keeps its rule, no start time there. Readers of liveMembers: Ls, register (name picker), Stop's list.
- NOT changed: stop.go:40 Stop(NAME) pidAlive then memberPig (already the identity check); land.go:55 Running: lock owner pid, not a session record.
DECISION (ruling 3): a daemon restarted after a session's record was written: the record names the old pid, the new daemon rewrites active_pids/last_pid when it takes the session (new mtime), so a live session is never judged by the older record. Not read in jcode source, only reasoned: if a daemon keeps a pid but a file is touched later, it stays live (started earlier). Keeps live when start time unknown.
PRETEST (scripts/pretest on d30c1f27f+3d42d8bbc replay): all ok except muninn/run TestCLIFixTrailAndStats: 'fixes_test.go:54: summary {... Days:[{Day:2026-12-22 ...} {Day:2026-12-23 ...' : the run crossed UTC midnight; it passes alone now (go test ./muninn/run -run TestCLIFixTrailAndStats: ok). No muninn file is in my diff. Not rerun whole (crab: one pretest).
REAL LIST (ruling 5), this Mac, 6 jcode homes, 10540 sessions with an owner pid: old rule 203 live, new rule 71 live; 132 flip live->dead, 31 distinct pids, full list /tmp/zebra-real.txt (id, pid, record time, process start, command). 99 of 132 are pid 57100 (WebKit XPC, started 22 Dec 07:08; records 4-21 Oct): includes session_unicorn_1792079933837_d6f20cf9971236ea. Others: 25837 docker stats, 79426 iCloudDriveCore, 72427 'justrust status --json --watch', 96910 Google Chrome Framework, etc. ps command of all 31 pids: 0 contain 'jcode'. The 71 that stay live belong to 3 pids, all 'jcode serve': 81197 (13), 87753 (57), 69434 (1, shared-server).
MUTANTS (guard removed -> test that fails): Same start compare -> '!st.After(written)' / 'st.Year()>0': TestSameDecidesByStartTime. team identity !run||other -> '!run&&other' or off: TestAReusedPidIsNotAMemberAndItsFileGoes + TestAnotherMembersRunIsNotThisOne. remove without second read: TestAFileRewrittenWhileTheProcessListIsReadSurvives. LiveNames all-sessions walk removed: TestLiveNamesAndNameBlockAgreeAboutJcodeSessions. agents.running time removed: TestRunningAsksForTheRecordsTime. deliver PIDRunning: TestDeliverToRefusesAReusedPid. choose Live PIDRunning: TestCandidateWithAReusedPidIsNotLive. changelog.d/k2kvm6.md present.
OPEN: CI 18 of 18 on 9e04f2a18 not yet seen. gofmt flags team_test.go (not mine, was unformatted on main).
check 1: TestAReusedPidIsNotAMemberAndItsFileGoes (ls, liveMembers, stop-list), red at 721505f12, green at 9e04f2a18 locally; mutant listed in note
check 2: TestARealMembersRunIsListedAlsoWhenItsPigEnded: real fake hug/pig processes, pig ended, via real ps; green locally at 9e04f2a18
check 3: readers listed in the note: choose.go, deliver.go, msg/session.go, msg/agents.go, dupname.go LiveNames, team/live.go (Ls, picker, Stop's list)
check 4: TestCandidateWithAReusedPidIsNotLive + TestLiveNamesAndNameBlockAgreeAboutJcodeSessions (LiveNames and nameBlock agree: hug team run and hug task take/msg name share nameBlock); real list in note
zebra HANDOVER: crab APPROVED 9e04f2a185ddb03014e5a9835eb4b46f76b2fcfa. Nothing left for me: I do not merge or land. State: CI run 51204180866 on 9e04f2a18 was still queued at last look (18 of 18 not seen by me); pretest ran on d30c1f27f+3d42d8bbc, the last commit 9e04f2a18 only adds TestAnotherMembersRunIsNotThisOne (team package passed locally); changelog.d/k2kvm6.md is in. Worktree /Users/jhf/Projects/hug/.hug/wt/zebra-k2kvm6; scratch /tmp/zebra-real.txt, /tmp/zebra-pretest.log. Next: crab lands (scripts/land); the land tests the commit in full.
hug land (crab): step: replayed 9e04f2a185ddb03014e5a9835eb4b46f76b2fcfa as 658cbd787cf4bea15b92a5b25a35c50ac375d4b5 onto origin/main 324d54215df2bcd156793cd26387ab14e3aa0c78 (pretest ok)
hug land (crab): step: pushed 658cbd787cf4bea15b92a5b25a35c50ac375d4b5 to ci/awqd2c-hthb2n-k2kvm6-land
hug land (crab): step: CI run 51207220095 on 658cbd787cf4bea15b92a5b25a35c50ac375d4b5
hug land (crab): not landed: batch awqd2c, hthb2n, k2kvm6: the macOS tests failed on this Mac (jhf-macbook-pro.local): scripts/ci-local-macos: exit status 127: sh: scripts/ci-local-macos: No such file or directory; main unchanged
fix: fix the failure on the branch of awqd2c hthb2n k2kvm6, push it, then hug land awqd2c hthb2n k2kvm6   (the macOS log: /Users/jhf/Projects/hug/.git/hug-land/macos-658cbd787cf4.log)
hug land (crab): on main 658cbd787cf4bea15b92a5b25a35c50ac375d4b5 (CI RUN 51207220095, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 721505f on main 2026-12-22: k2kvm6: fail-first tests: a reused pid makes a dead member or session live
landed d30c1f2 on main 2026-12-22: k2kvm6: a pid counts only while it is still the process its record named
landed 3d42d8b on main 2026-12-22: k2kvm6: liveMembers reads every file, then the process list, and removes a file…
landed 9e04f2a on main 2026-12-22: k2kvm6: test that another member's run is not this member's
landed 658cbd7 on main 2026-12-22: Land k2kvm6 on main (k2kvm6)
shipped in v2612.0.24 (721505f)
landed dc64fd3 on main 2026-12-24: team test: a miss in TestARealMembersRunIsListedAlsoWhenItsPigEnded names the…
shipped in v2612.0.42 (dc64fd3)
## History
- 2026-12-22T19:36 todo -> doing/active (take)
- 2026-12-22T20:05 doing/active -> doing/review (review: zebra ticked the last own check)
- 2026-12-22T20:05 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T20:05 review 1 acknowledged by crab
- 2026-12-22T20:05 answered review, by crab, for zebra (doing/review -> doing/active):
  > review by crab
  APPROVE 9e04f2a185ddb03014e5a9835eb4b46f76b2fcfa: one rule for 'this pid is still that process', every reader moved to it, LiveNames and nameBlock agree, and a live file is removed only when it is still the one judged. On this Mac 132 dead sessions stop counting as live, none of their 31 pids is a jcode; the 71 left belong to jcode serve. The pretest's one red test, TestCLIFixTrailAndStats, is not yours: it stamps a recall one minute back and expects a single UTC day, so it fails in the minute after midnight; the land tests the commit in full.
- 2026-12-22T20:05 answer 1 delivered to zebra (01a2a01c-a78a-7487-9b3c-812e099e2126): hug's PiG extension, pid 32677
- 2026-12-22T20:05 zebra read the answer: hug task note k2kvm6 "zebra HANDOVER: crab APPROVED 9e04f2a185ddb03014e5a9835eb4b46f76b2fcfa. Nothing left for me: I do not merge or land. St…"
- 2026-12-22T20:05 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-22T20:05 outcome 1 acknowledged by crab
- 2026-12-22T20:05 handed to crab: zebra's session went silent (last seen 2026-12-09 18:26)
- 2026-12-22T20:47 doing/active -> done (done); was doing_since: 2026-12-22T19:36
