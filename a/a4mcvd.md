---
id: a4mcvd
title: "A release installs on this Mac from a local build, not a download"
state: "doing"
type: feature
priority: ""
assignee: ["sheep"]
labels: ["land","plan"]
rank: "000000000005"
created: 2026-12-25
updated: 2026-12-25
parent: "ezjqqz"
doing_since: "2026-12-25T14:04"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
estimate: "6.00"
held_by: ["sheep"]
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
- [ ] Test: two builds of the same tag, one on Linux and one on macOS in CI, give the same archive checksum for every platform
- [x] scripts/release updates only the tap and never runs brew update (test with a fake brew)
- [ ] Live: a release upgrades this Mac with no download of the archive, noted with brew's output

## Notes


Facts for steps 1-2 (measured on this Mac, no download, no brew upgrade): brew --cache veridit/tap/hug prints /Users/jhf/Library/Caches/Homebrew/downloads/79791e0b132fe2f9e4cae0beaf165f66279e3562753287d3774a95ff99787097--hug_2612.0.51_darwin_arm64.tar.gz. The name is sha256(URL)--basename: shasum of the formula's url line https://github.com/veridit/hug/releases/download/v2612.0.51/hug_2612.0.51_darwin_arm64.tar.gz is 79791e0b...7097, the file prefix. The cached file is 12,359,015 bytes. The formula (Taps/veridit/homebrew-tap/Formula/hug.rb) has url + sha256 per platform (arm64 darwin sha256 295b6bd4...). So a local archive goes in the cache at that path, and brew checks its sha256 against the formula's. What makes two archives of the same files differ (bsdtar 3.5.3 here; tried twice with a touch between): the entry mtimes, uid/uname/gid/gname (jhf/wheel here), entry order, hard-link entries (hrw-r--r-- ... link to; build-release.sh uses ln for muninn/huginn), directory entries and modes, the gzip header (mtime bytes 4-7, OS byte) and compressor level/implementation; the two scratch archives got different sha256 (2e09040c... vs 59f747e4...). Step 3 done at e606d7d89045cb5c7dc3f12fc228397563006293 (branch a4mcvd): scripts/release: no brew update; tap=$(brew --repository veridit/tap), git -C tap pull -q --ff-only, HOMEBREW_NO_AUTO_UPDATE=1 brew upgrade; both fix lines changed (the watch one and the never-caught-up one). scripts/test-land.sh: fake brew answers --repository with a fake tap clone, logs HOMEBREW_NO_AUTO_UPDATE per upgrade; 4 new checks (no update, env 1 on all 3 tries, tap head equals origin after the release, new fix line); one old check replaced. Red: the old release fails exactly those 4; new: 215 PASS exit 0 (53 s). Not run: scripts/pretest, any real release or brew upgrade (the real tap was only read: brew --cache, brew --repo).
check 2: scripts/test-land.sh at e606d7d89045cb5c7dc3f12fc228397563006293: never runs brew update (fake brew log), env HOMEBREW_NO_AUTO_UPDATE=1 on every upgrade, tap pulled; old script fails the 4 new checks
## History
- 2026-12-25T14:04 todo -> doing/active (take)
- 2026-12-25T14:13 doing/active -> doing/review (review)
- 2026-12-25T14:13 answered review, by crab, for sheep (doing/review -> doing/active):
  > review by crab
  APPROVE e606d7d89045cb5c7dc3f12fc228397563006293. Branch a4mcvd. Step 3 read whole; the old script fails the four new checks. It lands with m1t7je. Go on with steps 1 and 2 on a branch of their own, a4mcvd-archive from this tip: first the Go program that writes the archive (fixed times, owners, order, one gzip level, OS byte fixed, hard links as today or a reason not to), used by build-release.sh, with a test that the same input gives the same bytes and that brew's needs hold (binary, muninn, huginn links). Then scripts/release puts the local archive in brew's cache only when its sha256 is the formula's, else says so and downloads. Mind: Go's own compressor must be the same version here and in CI: say in the note what happens when the Go versions differ.
- 2026-12-25T14:13 answer 1 delivered to sheep (01a2ac97-9090-748d-b491-e858d8878db4): hug's PiG extension, pid 86842
