# Q2: what `hug task show` puts first

Real task, tet13b, as `hug task show tet13b` printed it at 15:04Z today
(lines cut at 100 characters).

## Today

```
windows-testonesignalperwrite  Windows: TestOneSignalPerWrite saw 2 change signals ...  tet13b  doing
stage: active
taken by: tet13b-engineer · claude-opus-5-5 · main
goal: hug tui's watcher gives one change signal per write on every OS, or the test names why ...
purpose: First seen CI 47832412601 (ci/gwgncy, 5e4d2fd4), windows: 'watch_test.go:376: one ...
principle: A test fails for a defect, not for a slow machine: find whether the watcher ...
details: huginn/internal/tui/watch_test.go:376. Rerun requested for 47832412601.
1. [x] the cause is named from a trace or the watcher's events on windows
2. [ ] a fix or test change with 20 windows CI runs passing
notes: crab 13:54Z: guppy also saw it only once in 4+ earlier windows logs. ...
nautilus 14:36Z interim, windows evidence: probe ci/tet13b-probe, runs 47838936441 ...
check 1: nautilus 14:50Z, windows probe run 47844751015 (ci/tet13b-probe, 5 shards ...
nautilus 15:00Z: fix pushed. tet13b = ci/tet13b = 3f5f043b (af034143 the fix ...
next: hug task check tet13b 2                     <- the step to take is the LAST line
```

On a task with 30 notes, the `next:` line is 30+ lines down; in hug tui's
detail pane it is below the fold.

## Proposed

```
windows-testonesignalperwrite  Windows: TestOneSignalPerWrite saw 2 change signals ...  tet13b  doing
who:   nautilus (tet13b-engineer) · claude-opus-5-5 · since 13:40Z
next:  hug task check tet13b 2  (a fix or test change with 20 windows CI runs passing)
waits: nothing                                    <- or: "question to jhf, check 2, since 14:02Z"
goal: hug tui's watcher gives one change signal per write on every OS, or the test names why ...
purpose: ...
principle: ...
details: ...
1. [x] the cause is named from a trace or the watcher's events on windows
2. [ ] a fix or test change with 20 windows CI runs passing
notes: ...  (unchanged, still in full)
```

What changes: three fixed lines under the title (who has it, the next step,
what it waits on), replacing `stage:` and `taken by:`; `next:` moves from the
bottom to the top. Nothing is removed. The TUI detail pane gets the same
three lines at the top.
