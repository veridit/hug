package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// harnessVars are what hug team run exports to a member (33320s); TestMain
// clears them from the test process.
var harnessVars = []string{"HUG_TEAM_ROLE", "HUG_MODEL", "HUG_EFFORT"}

// 3vdxk7: the test process never carries the caller's harness variables, so
// no test runs the commit-msg gate or take under a member's model. The test
// starts this binary with them set, whoever runs it, and the child (which goes
// through TestMain) reports what it sees.
func TestHarnessEnvClearedWhateverTheCaller(t *testing.T) {
	t.Parallel()
	c := exec.Command(os.Args[0], "-test.run=^TestHarnessEnvChild$")
	c.Env = append(os.Environ(), "HUG_TEAM_ROLE=mechanic", "HUG_MODEL=claude-sonnet-5-5", "HUG_EFFORT=medium", "CLI_TEST_HARNESS_CHILD=1")
	out, e := c.CombinedOutput()
	if e != nil {
		t.Fatalf("a cli test process kept the caller's harness variables: %v\n%s\nfix: clear them in TestMain (editor_test.go), or set them on the App or command that wants them", e, out)
	}
}

func TestHarnessEnvChild(t *testing.T) {
	t.Parallel()
	if os.Getenv("CLI_TEST_HARNESS_CHILD") == "" {
		t.Skip("run by TestHarnessEnvClearedWhateverTheCaller")
	}
	for _, k := range harnessVars {
		if v := os.Getenv(k); v != "" {
			t.Errorf("%s=%s reached the test process", k, strings.TrimSpace(v))
		}
	}
}
