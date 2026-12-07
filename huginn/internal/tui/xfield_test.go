package tui

import (
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// / search matches inside one field, never across two: the title Launch
// and an id starting with m are no match for "launch m" (CI run
// 47737142462: TestEpicViewsGolden found Launch for "Launch m" when its
// random id began with m).
func TestSearchNeverMatchesAcrossFields(t *testing.T) {
	t.Parallel()
	launch := task.Task{ID: "m3xk9q", Title: "Launch", Slug: "launch", Assignee: []string{"bob"}}
	for _, q := range []string{"launch m", "m3xk9q bob", "launch launch"} {
		if searchMatches(launch, q) {
			t.Fatalf("%q matched across fields of %+v", q, launch)
		}
	}
	for _, q := range []string{"launch", "m3x", "bob", "aunc"} {
		if !searchMatches(launch, q) {
			t.Fatalf("%q did not match %+v", q, launch)
		}
	}
}
