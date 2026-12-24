package run

import (
	"strings"
	"testing"
)

// q5fc65 check 3: the first thing a new session hears from hug names itself,
// the board's coordinator and how to reach it: "You are NAME. The coordinator
// of this board is crab: hug msg send crab". An agent named by HUG_USER hears
// it too; once only.
func TestFirstLineNamesTheSessionAndTheCoordinator(t *testing.T) {
	r := newAgyHookRig(t) // its board's coordinator is crab
	for _, user := range []string{"", "wolf"} {
		conv := map[string]string{"": hookConv, "wolf": hookConv2}[user]
		got := r.hook(user, "SessionStart", conv, "")
		if len(got) == 0 {
			t.Fatalf("HUG_USER=%q: the session heard nothing", user)
		}
		first := got[0]
		if !strings.HasPrefix(first, "hug: You are ") && !strings.Contains(first, "You are ") {
			t.Errorf("HUG_USER=%q: the first line does not say who it is: %q", user, first)
		}
		if user != "" && !strings.Contains(first, "You are wolf.") {
			t.Errorf("the first line does not name wolf: %q", first)
		}
		if !strings.Contains(first, "The coordinator of this board is crab: hug msg send crab") {
			t.Errorf("HUG_USER=%q: the first line does not name the coordinator and how to reach it: %q", user, first)
		}
		if again := r.hook(user, "SessionStart", conv, ""); len(again) != 0 {
			t.Errorf("HUG_USER=%q: told again: %q", user, again)
		}
	}
}
