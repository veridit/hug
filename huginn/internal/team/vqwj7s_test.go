package team

import (
	"strings"
	"testing"
)

// vqwj7s check 1: the engineer and mechanic texts name no CI result as a
// condition for review: hug land runs CI on the exact commit, so a member
// that waits for GitHub only holds a runner and its own session.
func TestRoleTextsNameNoCIResultForReview(t *testing.T) {
	for _, role := range []string{"engineer", "mechanic"} {
		text := defaultText(role)
		for _, bad := range []string{"red on CI", "CI 18 of 18", "18 of 18", "-failfirst", "run id"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s.md still names %q", role, bad)
			}
		}
	}
	// The local evidence stands in its place, with the exit code kept.
	if !strings.Contains(defaultText("engineer"), "scripts/pretest > FILE 2>&1; echo exit=$?") {
		t.Errorf("engineer.md does not say how to run pretest and keep its exit code")
	}
	if !strings.Contains(defaultText("mechanic"), "scripts/pretest > FILE 2>&1; echo exit=$?") {
		t.Errorf("mechanic.md does not say how to run pretest and keep its exit code")
	}
}

// vqwj7s check 2: common.md names hug task wait --ci as the way to wait for a
// run, pushes the task branch only, and no longer pushes ci/ by default.
func TestCommonTextWaitsForARunWithTaskWaitCI(t *testing.T) {
	for _, want := range []string{"hug task wait ID --ci RUN", "hug land"} {
		if !strings.Contains(defaultCommon, want) {
			t.Errorf("common.md lacks %q", want)
		}
	}
	for _, bad := range []string{"Push the task branch and ci/BRANCH", "green means that exact SHA", "gh run view"} {
		if strings.Contains(defaultCommon, bad) {
			t.Errorf("common.md still says %q", bad)
		}
	}
}
