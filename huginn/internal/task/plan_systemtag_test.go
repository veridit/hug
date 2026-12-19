package task

import "testing"

// crab 2026-12-19: hug owns the tag plan; the list of system tags is one
// function, and lint's unlisted-tag check asks it.
func TestIsSystemTag(t *testing.T) {
	t.Parallel()
	if !IsSystemTag(PlanTag) || IsSystemTag("docs") || IsSystemTag("") {
		t.Fatal("IsSystemTag: plan is a system tag, docs and empty are not")
	}
}
