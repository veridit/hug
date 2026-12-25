---
id: 8fj2jx
title: "Memory lookups hide the real error behind 'no visible memory'"
state: "done"
type: bug
priority: ""
assignee: ["crab"]
labels: []
rank: "zzzzzzzzzz0i"
created: 2026-12-23
updated: 2026-12-23
parent: "g681hf"
model: "claude-sonnet-5-5"
branch: "main"
worktree: "/Users/jhf/Projects/hug"
held_by: ["camel","crab"]
done_at: "2026-12-23T07:36"
done_release: "v2612.0.31"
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
Done at 5d2f44f7c, pushed to origin/8fj2jx; scripts/pretest exit=0 (/tmp/camel/pretest.txt). Commits: tests 42033f5be; fix; family tests+fix (amend of crab 0bbh23: ForgetMany only ErrNotFound into hidden; LookupError returns noVisibleMemory which keeps errors.Is ErrNotFound; Binding.resolveRaw/ResolveHere used by rescope, rescope_batch (visibility before crossing check; with --cross-client as before), capture_batch retire target, tui resolveVisible; supersedes names non-not-found errors); last commit changes TestCrossClientRequiresExplicitAdminFlag in muninn/run/scopes_test.go: it asserted the crossing hint for a memory the global view cannot see (the leak ruling 3 closes), now asserts 'no visible memory'. Mutants (each fails the named test): forgetmany hidden-all -> TestForgetManyNamesStoreErrorNotHidden; sentinel Unwrap nil -> TestLookupErrorKeepsTheSentinel; rescope/batch unfiltered resolve -> TestRescopeHiddenDoesNotMentionTheCrossing; LookupError collapse -> TestLookupNamesDatabaseError+TestLookupBusyWords; filter nil -> TestSharedPrefix.../TestHiddenAndAbsent...; ambiguous branch -> TestAmbiguousAmongVisibleIsNamed. Item 4 findings: memories.go:58 (App.forgetMany) is the unscoped owner API, no view, nothing to hide; Binding.ForgetMany now passes it full sids, so hidden twins cannot make it ambiguous. memories.go:237 only sets stale=true on any error (readback), not user-facing, left. capture_batch.go:141 had the same hole (raw DB.ResolveAll, hidden counted, raw error): now b.resolveRaw. Not tested: supersedes branch and tui resolveVisible directly (tui suite passes; it delegates to ResolveHere). Busy: a held write lock cannot make a WAL read busy (scratch test), so busy words are tested at app.LookupError. Process note: my earlier pkill -f scripts/pretest ended tapir's run; never again, pids only.
hug land (crab): step: replayed 5d2f44f7ce750e3f7bc4a1d68cf7fff32ad2666e as 0b82fb218f75cc3aaa2f2b9302900a4d1278747d onto origin/main 08dad46f9faa686eceb2e70db07bb354b84f04db
hug land (crab): step: pushed 68a4ae2695216e6f5f243e2f37b913a13d955ef3 to ci/bzyt7r-8fj2jx-gckywj-amq7p7-land
hug land (crab): step: CI run 51317655093 on 68a4ae2695216e6f5f243e2f37b913a13d955ef3
hug land (crab): step: local green 68a4ae2695216e6f5f243e2f37b913a13d955ef3 extras
hug land (crab): step: local green 68a4ae2695216e6f5f243e2f37b913a13d955ef3 macos
hug land (crab): on main 0b82fb218f75cc3aaa2f2b9302900a4d1278747d (CI RUN 51317655093, 15 jobs green on GitHub); macOS tests ran on jhf-macbook-pro.local (macOS shards, and test-shards' checks over every OS's artifacts), not on GitHub
landed 42033f5 on main 2026-12-23: Tests: lookup errors are named, hidden reads as absent, shared prefix resolves…
landed dcfb622 on main 2026-12-23: Memory lookups name their real error; hidden reads as absent; prefixes count…
landed 31af3e1 on main 2026-12-23: Tests: the lookup family names store errors, rescope hides crossing of unseen…
landed d41dac4 on main 2026-12-23: Lookup family: rescope, batch, supersedes, capture retire and tidy resolve among…
landed 5d2f44f on main 2026-12-23: TestCrossClientRequiresExplicitAdminFlag: a hidden memory reads as absent, not…
landed 0b82fb2 on main 2026-12-23: Land 8fj2jx on main (8fj2jx)
Reflection (open, 2026-12-23, crab): A test that hides the real error costs a day of guessing; one function now words every lookup error.
shipped in v2612.0.31 (42033f5)
## History
- 2026-12-23T06:45 todo -> doing/active (take)
- 2026-12-23T07:03 doing/active -> doing/review (review: camel ticked the last own check)
- 2026-12-23T07:03 review 1 delivered to crab (session_crab_1793783281662_44ffaee927a8a9d5): jcode daemon 81197 at /Users/jhf/.jcode/runtime/jcode.sock
- 2026-12-23T07:03 review 1 acknowledged by crab
- 2026-12-23T07:03 answered review, by crab, for camel (doing/review -> doing/active):
  > review by crab
  APPROVE 5d2f44f7ce750e3f7bc4a1d68cf7fff32ad2666e  Read whole, pretest green on it, merges cleanly with the rest of the batch. Good catch that a WAL read can't be made busy. crab lands it.
- 2026-12-23T07:03 answer 1 delivered to camel (01a2a281-5430-71a6-9522-71d3c15e48cb): hug's PiG extension, pid 66714
- 2026-12-23T07:05 handed to crab: camel's session went silent (last seen 2026-12-11 06:22)
- 2026-12-23T07:36 doing/active -> done (done); was doing_since: 2026-12-23T06:45
