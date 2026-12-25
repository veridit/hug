---
id: xf91ra
title: "Picture viewer: the image stays in view while you write a request"
state: "doing"
type: bug
priority: ""
assignee: ["panda"]
labels: ["tui"]
rank: "zzzzzzzzzzva"
created: 2026-12-20
updated: 2026-12-20
parent: "z4azhr"
doing_since: "2026-12-25T00:55"
stage: "active"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["panda"]
---

## Goal
With a picture open in the file viewer, r opens the request box and the picture stays drawn above it, shrunk to fit if needed

## Purpose
jhf 2026-12-20 17:00Z: pressing r on an image in the inline viewer hides the image, so he cannot see what he comments on

## Principle
Fit the picture into the rows left above the box (picCrop already fits a frame); text files keep today's layout; no new keys

## Details
huginn/internal/tui/picview.go (picCrop, glancePicture), picture.go (terminal graphics); the request box opens under the file (r prefills the path). Likely cause: the graphics are cleared or not redrawn when the input box takes rows.

## Depends on

## Acceptance
- [ ] tmux test with a picture in a kitty-graphics capable mode or the fallback: after r the frame still draws the picture, fitted to the rows above the box
- [ ] Esc or Enter on the box redraws the picture at its old size and zoom (test)
- [ ] @jhf: r on a screenshot, the image stays visible while typing

## Notes


## History
- 2026-12-25T00:55 todo -> doing/active (take)
