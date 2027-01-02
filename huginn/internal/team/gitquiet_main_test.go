package team

import (
	"os"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
)

// hnax43: no git a test starts leaves a detached maintenance process
// writing in a repository the test's cleanup removes.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == "team" {
		// zrym8c: the host tests start this binary as hug (hug team run ...).
		os.Exit(Main(os.Args[2:], "test", os.Stdout, os.Stderr))
	}
	hostDisabled = true
	gitquiet.Setenv()
	selfExec = nil // b5xz4c: no test replaces itself with the hug on the PATH
	os.Exit(m.Run())
}
