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
- [ ] scripts/release updates only the tap and never runs brew update (test with a fake brew)
- [ ] Live: a release upgrades this Mac with no download of the archive, noted with brew's output

## Notes


## History
- 2026-12-25T14:04 todo -> doing/active (take)
