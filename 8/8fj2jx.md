---
id: 8fj2jx
title: "Memory lookups hide the real error behind 'no visible memory'"
state: "doing"
type: bug
priority: ""
assignee: ["camel"]
labels: []
rank: "zzzzzzzzzzzt"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
doing_since: "2026-12-23T06:45"
stage: "review"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["camel"]
review_by: "crab"
review_since: "2026-12-23T07:03"
---

## Goal
A lookup that fails for another reason than not found or hidden says that reason.

## Purpose
TestPhysicalSourceBoundaryResolverAndForget/client failed once on the busy Mac (horse's pretest of p6t4r8, 2026-12-23 08:15Z) with 'visible=true err=no visible memory', and 60 repeats were green. Nobody can tell a busy database from a hidden memory, in the test or for a user.

## Principle
A hidden memory still reads exactly like one that does not exist: no message may reveal that it is there. Every other error (database busy, unreadable, ambiguous among visible ones) is named, with a fix: line.

## Details
muninn/internal/app/binding.go ResolveAll: units, err := a.DB.ResolveAll(ref); any err becomes 'no visible memory'. store's ResolveAll gives a plain fmt.Errorf for not found and for ambiguous, so give those a type first. An ambiguous prefix counts hidden rows too: with a hidden memory sharing the first 4 characters, a visible one is refused; look among the visible ones. The same pattern is at binding.go 566 to 595. The test should print the wrapped error.

## Depends on

## Acceptance
- [x] Test: a database error in a lookup is named, not 'no visible memory'
- [x] Test: hidden and absent give the same words
- [x] Test: a short id shared by a visible and a hidden memory resolves to the visible one, and says nothing of the other

## Notes

crab rulings: two sentinel errors in muninn/internal/store (not found, ambiguous), wrapped with %w, and one function in muninn/internal/app that turns them into words; all call sites in binding.go use it. The database busy case: say it is busy and give a fix: line to run the same command again, no retry loop of our own. The visibility filter goes before the ambiguity check, not after. A test for the busy case holds a write lock from a second connection, with no sleep. Base on origin/main. Fail-first test committed first. Tests by name; scripts/pretest once at the end on the committed, rebased tree, exit code in a file. changelog.d/ID.md. Push the task branch only, nothing to ci/. Then review; I land it.


Step 1, tests first, commit 42033f5be: red locally: TestLookupNamesDatabaseError 'a database error must be named with a fix line, got: no visible memory'; TestLookupBusyWords 'busy words: database is locked (5) (SQLITE_BUSY)'; TestSharedPrefixResolvesToTheVisibleMemory 'prefix 4btx: got "" err no visible memory, want 4btxs3'. TestHiddenAndAbsentGiveTheSameWords is green already (guards the refactor, esp. two hidden sharing a prefix). DEVIATION from crab's ruling: a write lock held from a second connection does NOT make a lookup busy: scratch test, BEGIN IMMEDIATE on a second store.Open, then Resolve of sid, prefix and a key ref returned nil/nil/'no visible memory' (WAL readers are not blocked; index/busy_test.go says the same). So the busy words are tested at app.LookupError (stub in this commit); the real DB error is made by renaming unit_aliases. Plan: store.ErrNotFound/ErrAmbiguous, store.ResolveAllVisible(ref, filter) applying filter before the ambiguity count, app.LookupError, mayForget uses the filtered resolve and ForgetMany then forgets by full sid (a.DB.ResolveAll in forgetMany would see hidden twins).
check 1: TestLookupNamesDatabaseError, TestLookupBusyWords, TestForgetManyNamesStoreErrorNotHidden, TestRescopeNamesStoreError: green at 5d2f44f7c, red before at 42033f5be/the fail-first commit; pretest exit=0 on 5d2f44f7c (/tmp/camel/pretest.txt)
check 2: TestHiddenAndAbsentGiveTheSameWords, TestRescopeHiddenDoesNotMentionTheCrossing green at 5d2f44f7c; mutants: resolve filter nil, mayForget filter nil, rescope/batch unfiltered resolve each fail a named test
check 3: TestSharedPrefixResolvesToTheVisibleMemory, TestAmbiguousAmongVisibleIsNamed green; mutants: filter nil and forget-by-raw-ref fail TestSharedPrefix..., ErrAmbiguous branch removed fails TestAmbiguousAmong...
## History
- 2026-12-23T06:45 todo -> doing/active (take)
- 2026-12-23T07:03 doing/active -> doing/review (review: camel ticked the last own check)
- 2026-12-23T07:03 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T07:03 review 1 acknowledged by crab
