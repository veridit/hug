---
id: a4mcvd
title: "A release installs on this Mac from a local build, not a download"
state: "done"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["land"]
rank: "000000000005"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "6.00"
held_by: ["sheep"]
done_at: "2026-12-25T16:17"
done_release: "v2612.0.53"
---

## Goal
After a release the releasing Mac runs the new hug without downloading it, and brew still knows the version.

## Purpose
Jørgen 2026-12-25 17:09Z: 'It seems ` brew upgrade veridit/tap/hug` is bogging down our internet - bud don't we already have the build locally? I.e. why upload to download?' That day the 12 MB file took about 16 minutes, and brew update fetched its own 17 MB index too, once failed and once whole.

## Principle
The file installed is the published one, proven by its checksum, never merely a similar build. No match: say so and download as today.

## Details
Measured on v2612.0.51: GitHub builds the archives; this Mac pushes only source. A build here from a shallow clone of the tag (git clone --depth 1 --branch TAG file://REPO, CGO_ENABLED=0, -trimpath, the ldflags of build-release.sh, -buildvcs=true) is byte-identical to brew's binary: sha256 2ff34c6fdb90...; it took a few seconds with a warm cache. From a worktree or a full clone it differs, because Go stamps another version. The archive itself is not reproducible yet (tar times, gzip header, hard links). Steps: (1) build-release.sh writes archives that depend only on content: fixed times and owners, sorted, made by a small Go program so macOS and Linux agree. (2) scripts/release builds this Mac's archive the same way, compares with the sha256 in the formula, and puts it at the path brew --cache prints for the formula. (3) Instead of brew update: git pull in the tap only, then HOMEBREW_NO_AUTO_UPDATE=1 brew upgrade veridit/tap/hug. Do step 3 first: it alone saves the index.

## Depends on

## Acceptance
- [x] Test: two builds of the same tag, one on Linux and one on macOS in CI, give the same archive checksum for every platform
- [x] scripts/release updates only the tap and never runs brew update (test with a fake brew)
- [x] Live: a release upgrades this Mac with no download of the archive, noted with brew's output

## Notes


Facts for steps 1-2 (measured on this Mac, no download, no brew upgrade): brew --cache veridit/tap/hug prints /Users/jhf/Library/Caches/Homebrew/downloads/79791e0b132fe2f9e4cae0beaf165f66279e3562753287d3774a95ff99787097--hug_2612.0.51_darwin_arm64.tar.gz. The name is sha256(URL)--basename: shasum of the formula's url line https://github.com/veridit/hug/releases/download/v2612.0.51/hug_2612.0.51_darwin_arm64.tar.gz is 79791e0b...7097, the file prefix. The cached file is 12,359,015 bytes. The formula (Taps/veridit/homebrew-tap/Formula/hug.rb) has url + sha256 per platform (arm64 darwin sha256 295b6bd4...). So a local archive goes in the cache at that path, and brew checks its sha256 against the formula's. What makes two archives of the same files differ (bsdtar 3.5.3 here; tried twice with a touch between): the entry mtimes, uid/uname/gid/gname (jhf/wheel here), entry order, hard-link entries (hrw-r--r-- ... link to; build-release.sh uses ln for muninn/huginn), directory entries and modes, the gzip header (mtime bytes 4-7, OS byte) and compressor level/implementation; the two scratch archives got different sha256 (2e09040c... vs 59f747e4...). Step 3 done at e606d7d89045cb5c7dc3f12fc228397563006293 (branch a4mcvd): scripts/release: no brew update; tap=$(brew --repository veridit/tap), git -C tap pull -q --ff-only, HOMEBREW_NO_AUTO_UPDATE=1 brew upgrade; both fix lines changed (the watch one and the never-caught-up one). scripts/test-land.sh: fake brew answers --repository with a fake tap clone, logs HOMEBREW_NO_AUTO_UPDATE per upgrade; 4 new checks (no update, env 1 on all 3 tries, tap head equals origin after the release, new fix line); one old check replaced. Red: the old release fails exactly those 4; new: 215 PASS exit 0 (53 s). Not run: scripts/pretest, any real release or brew upgrade (the real tap was only read: brew --cache, brew --repo).
check 2: scripts/test-land.sh at e606d7d89045cb5c7dc3f12fc228397563006293: never runs brew update (fake brew log), env HOMEBREW_NO_AUTO_UPDATE=1 on every upgrade, tap pulled; old script fails the 4 new checks
STEPS 1-2 at f66658ea55ba5ab70c6eae08945a8d560365efa6 (branch a4mcvd-archive, from e606d7d89): internal/archive + cmd/mkarchive write tar.gz and zip from a folder: entry times 1980-01-01 UTC, uid/gid 0 and no names, sorted entries, modes 0755/0644, USTAR (no PAX), hard links as tar link entries (hug, huginn, muninn; copies in the zip), gzip BestCompression with an empty header and OS 255. build-release.sh uses it (optional os/arch list as extra args). Tests: same files with other times and folder give the same bytes (tar.gz and zip); a changed binary differs; tar holds hug 0755 regular + huginn/muninn as links to hug, sorted, zero owners/times, and the system tar unpacks it with hug executable and the links being hug (brew bins hug and links muninn/huginn itself: formula install); the uncompressed tar stream has a pinned sha256 (105192c7...) that holds on every system and Go version (CI Linux will check it); a symlink is refused. Mutant (tar ModTime = now) fails 2 tests. build-release.sh run twice 2 s apart for darwin/arm64, linux/amd64, windows/amd64: SHA256SUMS identical (3 archives). scripts/release: after the tap pull, install_local_archive: reads the formula's sha256 for this platform's url, asks brew --cache, builds from a shallow clone of the tag with GOTOOLCHAIN set to go.mod's toolchain line, and copies the archive to the cache path only when its sha256 equals the formula's; says so and leaves brew to download for: no formula/url yet, no cache path, failed build, other sha (never fatal). test-land.sh (217 PASS): match is placed (bytes equal), non-matching sha is not placed and says brew downloads. GO VERSIONS: CI installs the toolchain named in go.mod (go1.26.11) and so does the local build (GOTOOLCHAIN forced to that line), so compiler and compress/flate are the same; if they ever differ (setup-go changes, or this Mac cannot get that toolchain) the binary or the gzip bytes can differ: the sha256 then does not match and the release prints 'not the published archive, brew downloads': the cost is the download, never a wrong file. The tar stream is pinned, the gzip bytes are not (they are the Go version's). Caveat seen: release.yml checks out fetch-depth 50, my local clone is depth 1; the earlier measurement (v2612.0.51, depth 1 clone byte-identical to brew's binary) says it matches; check 1 of the task (CI Linux vs macOS same checksum) and check 3 (live, no download) are NOT shown yet: they need a real release. Not run: pretest, a real release or brew upgrade.
Review answered at 1f6bf5a87d304c1a2b80577f298ebe122d34b82a: (1) cp to <cache>.part.PID then mv -f into place (test: no .part left, bytes equal); (2) the local build runs GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 and prints 'building NAME here ... (a Go build: minutes with a cold cache; nice, 2 cores)'; test-land checks the build saw those settings (fake build records them; ps ni is 19, or 20 when already niced). Bytes: build-release.sh v9.9.9 darwin/arm64 linux/amd64 plain and with GOMAXPROCS=2 GOFLAGS=-p=2 nice -n 19 give identical SHA256SUMS (33bb91ac..., bac081b9...), the same as the two earlier runs. test-land.sh 220 PASS both niced and plain. Check 1 per your acceptance (first live match on darwin/arm64 plus a six-platform build against the published SHA256SUMS) is NOT done yet: it needs the first release carrying these archives, the published sums of v2612.0.51 were made by the old tar/zip so they cannot match. Not run: pretest.
hug land (crab): not landed: the APPROVE on a4mcvd names 1f6bf5a87d304c1a2b80577f298ebe122d34b82a, but the tip of origin/a4mcvd is e606d7d89045cb5c7dc3f12fc228397563006293: the branch changed after the approval
fix: hug task review a4mcvd --by NAME
hug land (crab): step: replayed 1f6bf5a87d304c1a2b80577f298ebe122d34b82a as 30b41942a39944d06ae43330b7aaa3f974986f28 onto origin/main d979a2f2325bf5896953a4cf20bcf2f1f722f32f
hug land (crab): step: pushed 0c78fb1c704cd270ba74d9378c9a46be7b60d342 to ci/m1t7je-k9xkvp-a4mcvd-49ckmt-6v5d64-land
hug land (crab): step: CI run 51835499225 on 0c78fb1c704cd270ba74d9378c9a46be7b60d342
hug land (crab): step: local green 0c78fb1c704cd270ba74d9378c9a46be7b60d342 extras
hug land (crab): not landed: batch m1t7je, k9xkvp, a4mcvd, 49ckmt, 6v5d64: CI run 51835499225 is red: test (windows 8/8)=failure; main unchanged
fix: fix the defect on the branch of m1t7je k9xkvp a4mcvd 49ckmt 6v5d64, push it, then hug land m1t7je k9xkvp a4mcvd 49ckmt 6v5d64   (a red job is never rerun)
The land of 19:19Z went red on Windows 8/8 (CI run 51835499225): two archive tests expect an executable bit, which Windows does not keep. Test fix by crab at 501992bca411fd8e04d7b77566f56b8430a4b4d9, branch a4mcvd; reviewed by sheep: APPROVE, message f0fe61.
hug land (crab): step: replayed 501992bca411fd8e04d7b77566f56b8430a4b4d9 as d3bc5e63a504a7b9ec996ddf66af720b142a94b6 onto origin/main 09aaf2648544de2ce83534a21ab79f123fb2aceb
hug land (crab): step: pushed dd03a6505a2ce73035dfc587248dcb3b3ced6e4d to ci/m1t7je-k9xkvp-a4mcvd-49ckmt-6v5d64-land
hug land (crab): step: CI run 51836956225 on dd03a6505a2ce73035dfc587248dcb3b3ced6e4d
hug land (crab): step: local green dd03a6505a2ce73035dfc587248dcb3b3ced6e4d extras
hug land (crab): step: local green dd03a6505a2ce73035dfc587248dcb3b3ced6e4d macos
landed e606d7d on main 2026-12-25: release: pull the tap, never brew update; upgrade with HOMEBREW_NO_AUTO_UPDATE=1…
landed f66658e on main 2026-12-25: release archives depend on content only (cmd/mkarchive); the release places a…
landed 1f6bf5a on main 2026-12-25: release: the local archive is copied beside the cache path and moved in; the…
landed 501992b on main 2026-12-25: test: the archive's executable bit is checked where the system keeps one…
landed d3bc5e6 on main 2026-12-25: Land a4mcvd on main (a4mcvd)
hug land (crab): on main d3bc5e63a504a7b9ec996ddf66af720b142a94b6 (CI RUN 51836956225, 14 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts); 10 screen tests skipped on this Mac (CPU busy); they ran on GitHub's Linux jobs, not on GitHub
check 3: v2612.0.53: 'hug_2612.0.53_darwin_arm64.tar.gz built here matches the formula (ed75a32b...): placed at .../1ce597f2...--hug_2612.0.53_darwin_arm64.tar.gz, brew will not download it', then 'Upgrading 2612.0.52 -> 2612.0.53'. No brew update. 375 s from tag to installed.
shipped in v2612.0.53 (e606d7d)
handed on after v2612.0.53: check 1 open, sheep's active work
check 1: v2612.0.53: all six archives built on this Mac from the tag have the published SHA256SUMS, which GitHub built on Linux (darwin, linux, windows, each amd64 and arm64)
Reflection (unanswered, 2026-12-25, crab)
## History
- 2026-12-25T14:04 todo -> doing/active (take)
- 2026-12-25T14:13 doing/active -> doing/review (review)
- 2026-12-25T14:13 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE e606d7d89045cb5c7dc3f12fc228397563006293. Branch a4mcvd. Step 3 read whole; the old script fails the four new checks. It lands with m1t7je. Go on with steps 1 and 2 on a branch of their own, a4mcvd-archive from this tip: first the Go program that writes the archive (fixed times, owners, order, one gzip level, OS byte fixed, hard links as today or a reason not to), used by build-release.sh, with a test that the same input gives the same bytes and that brew's needs hold (binary, muninn, huginn links). Then scripts/release puts the local archive in brew's cache only when its sha256 is the formula's, else says so and downloads. Mind: Go's own compressor must be the same version here and in CI: say in the note what happens when the Go versions differ.
- 2026-12-25T14:13 answer 1 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T14:21 sheep read the answer: hug task note a4mcvd "STEPS 1-2 at f66658ea55ba5ab70c6eae08945a8d560365efa6 (branch a4mcvd-archive, from e606d7d89): internal/archive + cmd/m…"
- 2026-12-25T14:21 outcome 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T14:21 doing/landing -> doing/review (review)
- 2026-12-25T14:22 outcome 1 acknowledged by crab
- 2026-12-25T14:23 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  AMEND f66658ea5 (branch a4mcvd-archive), two small points; the archive and the sha gate are right. (1) cp straight to brew's cache path: a release cut off in the middle leaves half a file there under the right name. Copy beside it and mv. (2) The local build is a whole Go build on a shared Mac in the middle of a release: nice -n 19 with GOMAXPROCS=2 and GOFLAGS=-p=2, and say in one line that it builds, since it can take minutes with a cold cache. Check that neither setting changes the bytes (build twice, once without). Then review. Check 1: I accept the first live match on darwin/arm64 (Linux built it, this Mac rebuilt it) plus one build of all six here against the published SHA256SUMS; no new CI job.
- 2026-12-25T14:23 answer 2 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T14:24 doing/active -> doing/waiting (wait)
- 2026-12-25T14:24 doing/waiting -> doing/active (resume); was waiting_asked_by: crab; waiting_on: a moment: crab approves k9xkvp; waiting_since: 2026-12-25T14:24
- 2026-12-25T14:28 sheep read the answer: hug task note a4mcvd "Review answered at 1f6bf5a87d304c1a2b80577f298ebe122d34b82a: (1) cp to <cache>.part.PID then mv -f into place (test: no…"
- 2026-12-25T14:28 outcome 2 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-25T14:28 doing/active -> doing/review (review)
- 2026-12-25T14:28 outcome 2 acknowledged by crab
- 2026-12-25T14:28 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 1f6bf5a87d304c1a2b80577f298ebe122d34b82a. Branch a4mcvd-archive, all three steps. Check 1 is ticked from the first release built with it.
- 2026-12-25T14:28 answer 3 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
- 2026-12-25T15:26 doing/landing -> doing/review (review)
- 2026-12-25T15:26 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE 501992bca411fd8e04d7b77566f56b8430a4b4d9. Branch a4mcvd. The code is sheep's, read by me; the last commit is mine, a test, read by sheep (f0fe61).
- 2026-12-25T15:26 answer 4 delivered to sheep (01a2aea5-6afe-7068-a719-dfe2fa05735d): hug's PiG extension, pid 84742
- 2026-12-25T16:17 doing/active -> done (done after crab ticked check 1 (release v2612.0.53)); was doing_since: 2026-12-25T14:04
