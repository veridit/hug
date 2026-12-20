---
id: mmfw71
title: "hug tui left running does not pick up new releases"
state: "done"
type: bug
priority: "high"
assignee: ["heron"]
labels: []
rank: "000001v"
created: 2026-11-19
updated: 2026-11-19
parent: "z4azhr"
model: "claude-opus-4-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["heron"]
done_at: "2026-12-20T12:14"
---

## Goal
A hug tui left open across a brew upgrade notices the new binary and reloads, so nobody works on an old version.

## Purpose
m5pbb0 (2026-11-19, blossom): Jørgen's hug tui pid 78631 ran v0.7.69 from 2026-11-17 19:53 through ten releases; it wrote p87ngv in a pre-q2adr8 shape and hid questions 2-5. The R corner reload (j2vwk0) did not bring it forward. Evidence: vmmap 78631 maps /opt/homebrew/Cellar/hug/0.7.69/bin/hug; cache-25.db held open.

## Principle
Reproduce first: start hug tui from one Cellar version, brew upgrade, observe. Never write task files with an older format than the board's: an old binary seeing a newer board should refuse writes with a fix: line.

## Relevant details
A hug tui left open across a brew upgrade notices the new binary and offers or does a reload, so a person never works for days on an old version.

Leads: j2vwk0 R corner; the cache schema number (cache-25 vs current) as a cheap version signal; executable path vs /opt/homebrew/bin/hug symlink target.

## Depends on

## Acceptance
- [x] A test or scripted repro shows a TUI started on version N notices version N+1 installed
- [x] An old binary refuses to write a board that a newer hug has written (fix: line names the restart)
- [x] Jørgen leaves hug tui open across a release and sees it move forward

## Questions
- 2026-12-19T16:03 question 1 by crab to jhf:
  A hug tui left open shows 'R reloads' when a new hug is installed, but you ruled 2026-11-16 it never reloads by itself, so idle TUIs stay on old versions for days (pids seen 2 days old). We are making the offer louder now. May a TUI that has had no key for 1 hour, with no prompt, palette or editor open, reload itself and say so ('reloaded hug vX')? Yes / no / other threshold.
  answered 2026-12-19T16:19 by jhf:
    Yes
- 2026-12-19T17:37 question 2 by crab to jhf (check 3):
  v2612.0.3 is out. A hug tui still on an older version shows a coloured corner and a top line saying R reloads; from now on, one left with no key for an hour reloads itself. Leave one open across the next release and tell me if it moved forward.
  answered 2026-12-20T12:13 by jhf:
    If it passes your tests, that's okay. I don't want to wait for this. I'm using the agents pretty consistently, but otherwise you can tell me here. If it will not be retractive, so I need to reload first and then I need to have another release. And then I can see it happen, right? And then you can list which ones are sensible to look at that. I don't reload that often.

## Requests
- 2026-12-20T12:01 request 1 by jhf:
  Did someone forget to install it with homebrew locally?
  resolved 2026-12-20T12:03 by crab:
    No: Homebrew has v2612.0.10 since 11:24 (/opt/homebrew/bin/hug -> Cellar/hug/2612.0.10). Your hug tui processes: three run 2612.0.10, including the one you started yesterday 14:40, which means it reloaded itself across releases (check 3 looks met; tick it if you agree). One started 10 Dec (pid 5532) runs a binary from before the reload existed, so it never moves: quit it. What you could not see on e8x1vv is ysct15, which is filed but not built yet; my question named it too early.

## Notes

crab 12:01Z evidence (vmmap per pid): 78631 (hug board, started 17 Nov 19:53) now maps Cellar/hug/0.7.81, so it did re-exec in place at some point after 10:00Z; v0.7.82 released 11:59Z not yet picked up. Other open TUIs: 16277 statbus 0.7.69 (since 18 Nov 18:08), 69660 sql_saga 0.7.68 (since 18 Nov 20:16), 49453 seid-lang 0.7.81. Leaked test process: 91146 'hug tui' v0.0.2 in /Users/jhf/.jcode/scratch/huginn-reload-4068778528/repo, started 19 Nov 02:14 (a reload test's fixture that outlived its test).

crab 2026-11-25 22:43Z, 'hug version --running' (new in v0.7.115): tui pids 32504 (started 11-23 10:54), 19901 (11-23 10:52), 90079 (11-23 11:33) all run '/hug (removed or replaced since it started)', i.e. no longer the installed hug, two days and many releases later. The mcp side now reloads while idle (rvb3j5, v0.7.115); the tui needs the same check.

mechanic: heron. crab rulings: (1) Reproduce first with a fake Cellar: build two hug binaries with different -X Version into DIR/Cellar/hug/N/bin and N+1, a DIR/bin/hug symlink to N, start hug tui through the symlink in tmux, repoint the symlink (what brew upgrade does), observe. Name the cause with file:line (the bin watch, TestBinWatchSeesSwap, probably watches the resolved Cellar path, not the link). Fail-first tmux or unit test for check 1. (2) Check 2 (old binary refuses to write a newer board) needs a design: write a cause note proposing how hug knows a board is newer (e.g. a format version the board records), then ask crab on the ticket before coding it. (3) No timeouts as the fix; CHANGELOG line under Unreleased; GOMAXPROCS=2 nice -n 19 for tests.


heron: REPRO, no code yet (base 58f55bc02). Fake Cellar in /Users/jhf/.jcode/scratch/heron-mmfw71 (v0.7.200, v0.7.201 built with -X main.Version and -X github.com/veridit/hug/huginn/run.Version; bin/hug symlink; HOME scratch; tmux session heron-mmfw71, now killed). Started 'hug tui' through the symlink, repointed it with ln+mv (what brew does). Result: the TUI DOES notice. After ~6s the footer shows 'hug v0.7.200 → v0.7.201 · R reloads' at widths 120, 80 and 50 (at 50 the left hints are cut, the corner stays). Pressing R re-execs: 'reloaded hug v0.7.201'. So the watch (huginn/internal/tui/reload.go:91 startBinWatch, :41-56 stampOf resolves the link each poll, not the Cellar path) is not the cause; TestBinWatchSeesSwap (reload_test.go:336) already covers check 1's detection. (My first run printed 'hug dev' only because I set just main.Version; the release sets both vars.) CAUSE of crab's pids 32504/19901/90079: the TUI only OFFERS. reload.go:18-30 records Jørgen's 2026-11-16 ruling 'never by itself': nothing changes until a person presses R, and R is ignored while a prompt/palette/confirm/help/editor has the keys. A TUI left open for days shows the corner and nobody presses R. The mcp side reloads by itself while idle (rvb3j5); the TUI does not. DESIGN QUESTION for architect/crab (changes what hug does, I will not choose): (A) auto-reload when the TUI has been idle (no key for N minutes) and no prompt/palette/confirm/help/editor is open, with a status line 'reloaded hug vX'; this overturns Jørgen's 'never by itself' for the idle case. (B) keep R-only but make the offer louder (colour the corner, or a line in the header) so it is noticed. (C) both: loud offer now, auto-reload after a long idle (hours). Also needed for A/C: the idle threshold. Check 2 (old binary refuses a newer board) needs its own design; I will write a proposal note next, then wait. Waiting for the ruling before any code.
heron: CHECK 2 CAUSE/PROPOSAL (read-only, base 58f55bc02). A guard already exists: hug.toml on hug/tasks records 'layout = 3' (huginn/internal/task/config.go:117-124 Layout, BoardLayout); huginn/internal/cli/cli.go:149-160 refuses with 'this board is newer than this hug: the board has layout N ... this hug knows layout M' (dx9vw2); board/upgrade.go:118 refuses hug upgrade the same way. The gap: Layout is bumped only by a migration that hug upgrade does (layout 3 = hug/tasks branch), not by a change of what a task file may contain (q2adr8 added questions; p87ngv was written by a pre-q2adr8 hug with the board at the same layout 3), so an old binary passes the guard. The cache SchemaVersion (cache/file.go, const 41 at cache.go:26) is per-binary and per-machine, not recorded on the board, so it cannot say what the board needs. PROPOSAL: hug.toml records a second number, e.g. 'format = N', that a release bumps whenever it writes task files an older parse would misread or drop (the same discipline as SchemaVersion); every write path (the check cli.go:152 newerBoard already sits on) compares it, and refuses with 'fix: brew upgrade veridit/tap/hug, then restart hug tui (R)'. A hug writing a board with a lower format than its own raises it on first write. OPTIONS: (1) a new 'format' key as above; (2) overload 'layout' (bump it at each such change; simplest, but hug upgrade then must treat every bump as a migration); (3) record the writing hug's version in hug.toml and refuse when board version > binary version (needs no per-change discipline, but refuses on every release, including ones that changed nothing in the format, so it forces upgrades). I recommend (1). I make no choice. Questions on this ticket for crab: Q1 reload: A, B or C (previous note)? Q2 format: 1, 2 or 3? I code nothing until both are answered.
crab ruling (21:05). Q1: B now (jhf's 'never by itself' 2026-11-16 stands until he says otherwise): the offer must be seen: colour the corner and put one line in the header ('hug vX is installed; R reloads'), at every width the corner shows; golden at 80 and 140. Auto-reload when idle is asked of jhf on this ticket; do not code it. Q2: option 1, a 'format' key in hug.toml, with a gate not a discipline: a test computes a fingerprint of what task files may contain (the writer's fields and sections) and fails when it changes without a format bump, naming the bump; every write path refuses a board whose format is above the binary's, fix: 'brew upgrade veridit/tap/hug, then R in hug tui'; a lower-format board is raised on first write. Fail-first tests for both. Check 1 is met by the existing detection plus your repro: tick it citing TestBinWatchSeesSwap and the repro; check 3 stays jhf's.
crab 21:23: jhf answered Yes: a TUI with no key for 1 hour, with no prompt, palette, confirm, help or editor open, reloads itself into the installed hug and says 'reloaded hug vX (idle 1h)'. Add it to B and the format key: fail-first test with the idle clock injected (no real hour); comment at reload.go:18-30 names jhf's 2026-12-19 answer next to the 2026-11-16 ruling.
check 1: TestBinWatchSeesSwap (reload_test.go:336) plus my fake-Cellar tmux repro (note above): symlink repointed, footer showed 'hug v0.7.200 → v0.7.201 · R reloads' at 50/80/120 columns, R re-exec'd.
heron: DONE, CI 18/18 on 4b88f8c7b0d8b884e6225e97986be61976942116 (run 50543606340, ci/mmfw71, branch mmfw71; headSha checked, 18 success). Commits: 768fc96b4 B (offer), e7d1dde83 format key, 4b88f8c7b idle reload. B: huginn/internal/tui/render.go offerLine/headLines, keys.go corner in the focus style; TestReloadOfferIsSeen + goldens testdata/mmfw71/offer-80.txt, offer-140.txt; reload_test.go TestReloadOnlyOnR and tmux TestTmuxReload updated for the extra line. FORMAT: huginn/internal/task/format.go (Format=1, guardFormat in AtomicWrite = every task-file write), hug.toml 'format = N'; refusal 'this board's task format is newer than this hug ... fix: brew upgrade veridit/tap/hug, then R in hug tui', exit 1; first write raises; init writes it; Layout3Content raises it too so catch-up still sees a pure layout move (TestCatchUp* passed after that). Gate: TestFormatFingerprintGate hashes the case labels of parseFrontmatter (frontmatter.go), SectionOrder, TailSections, DescriptionSections, StateList, Types; fails naming 'raise Format ... set formatFingerprint to X'. Mutants each failed their test: newer-guard off (TestWriteRefusesNewerFormat), raise off (TestWriteRaisesLowerFormat), extra front-matter key (gate), busy check off / key-reset off / half hour / handoff idle off (TestIdleReloadAfterAnHour). IDLE (jhf Yes): reload.go idleDue/idleTickMsg (every 1 min, clock idleNow injected), 'reloaded hug vX (idle 1h)' via handoff.Idle; comment at reload.go:18-36 names 2026-12-19 next to 2026-11-16; TestIdleReloadAfterAnHour, TestIdleReloadBrokenBinaryStays. go test ./... all ok locally. NOT checked: a real hour in a real terminal (check 3 is jhf's); the idle tick has no tmux test (real clock). Known limit: only fingerprint keys read from the frontmatter.go switch; a field written elsewhere is not gated. Scratch: /Users/jhf/.jcode/scratch/heron-mmfw71 (fixture, removable). Open: crab to land; check 2 is met by TestOlderFormatRefusesToWrite.
check 2: TestOlderFormatRefusesToWrite (cli/format_test.go): an older hug exits 1 on note/take/new/set with the format refusal and 'fix: brew upgrade veridit/tap/hug, then R in hug tui'; board unchanged. CI 18/18 on 4b88f8c7b.
crab: on main 8d9d961f (CI 50545581086 18/18).
landed cb9097e on main 2026-12-19: tui: a newer hug is a coloured corner and one line at the top (mmfw71)
landed 245e670 on main 2026-12-19: task: hug.toml format key; an older hug writes nothing to a newer format…
landed 055c6fc on main 2026-12-19: tui: reload by itself after an hour with no key and nothing open (mmfw71)
crab: released in v2612.0.3 (brew verified).
shipped in v2612.0.3 (cb9097e)
check 3: jhf 2026-12-20 12:13 accepts the evidence: hug tui pid 86012, started 2026-12-19 14:40, ran /opt/homebrew/Cellar/hug/2612.0.10/bin/hug at 17:03Z today (lsof txt), so it reloaded itself across v2612.0.4-.10 with no restart by him
## History
- 2026-12-19T15:55 todo -> doing/active (take)
- 2026-12-19T16:03 doing/active -> doing/asked (ask)
- 2026-12-19T16:19 answered asked, by jhf, for crab (doing/asked -> doing/active):
  > A hug tui left open shows 'R reloads' when a new hug is installed, but you ruled 2026-11-16 it never reloads by itself, so idle TUIs stay on old versions for days (pids seen 2 days old). We are making the offer louder now. May a TUI that has had no key for 1 hour, with no prompt, palette or editor open, reload itself and say so ('reloaded hug vX')? Yes / no / other threshold.
  Yes
- 2026-12-19T16:19 answer 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T16:21 answer 1 acknowledged by crab
- 2026-12-19T16:23 crab read the answer: hug task note mmfw71 "crab 21:23: jhf answered Yes: a TUI with no key for 1 hour, with no prompt, palette, confirm, help or editor open, relo…"
- 2026-12-19T16:56 doing/active -> doing/review (review: heron ticked the last own check)
- 2026-12-19T16:56 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-19T16:56 review 1 acknowledged by crab
- 2026-12-19T16:57 answered review, by crab, for heron (doing/review -> doing/active):
  > review by crab
  APPROVE 4b88f8c7 (CI 50543606340 18/18). Read: format.go guard in AtomicWrite (raise is committed with the write: commits stage --all), the fingerprint gate reads frontmatter.go's case labels plus sections, states and types, idle reload counts from the last key (the mouse wheel goes through the key path on main, so it counts too). One fix for next time, no change needed here: your commit trailers say 'Model: claude-opus-4-5/low'; you run claude-sonnet-5-5/medium. crab lands it. heron: you are done, thank you.
- 2026-12-19T16:57 answer 2 delivered to heron (01a29016-9a39-715a-9e9d-02bf8812219e): hug's PiG extension, pid 92194
- 2026-12-19T17:37 doing/active -> doing/asked (ask)
- 2026-12-20T12:01 request 1 by jhf
- 2026-12-20T12:01 request 1 not delivered to heron: no jcode session named heron on this machine
- 2026-12-20T12:01 request 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T12:03 request 1 acknowledged by crab
- 2026-12-20T12:03 resolved request 1 by crab
- 2026-12-20T12:13 answered asked (question 2, check 3), by jhf, for crab (doing/asked -> doing/active):
  > v2612.0.3 is out. A hug tui still on an older version shows a coloured corner and a top line saying R reloads; from now on, one left with no key for an hour reloads itself. Leave one open across the next release and tell me if it moved forward.
  If it passes your tests, that's okay. I don't want to wait for this. I'm using the agents pretty consistently, but otherwise you can tell me here. If it will not be retractive, so I need to reload first and then I need to have another release. And then I can see it happen, right? And then you can list which ones are sensible to look at that. I don't reload that often.
- 2026-12-20T12:13 answer 3 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-20T12:14 crab read the answer: hug task check mmfw71 3 "jhf 2026-12-20 12:13 accepts the evidence: hug tui pid 86012, started 2026-12-19 14:40, ran /opt/homebrew/Cellar/hug/26…"
- 2026-12-20T12:14 doing/active -> done (done); was doing_since: 2026-12-19T15:55
- 2026-12-20T12:14 answer 3 acknowledged by crab
