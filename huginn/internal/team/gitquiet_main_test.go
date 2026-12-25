package team

import (
	"os"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
)

// hnax43: no git a test starts leaves a detached maintenance process
// writing in a repository the test's cleanup removes.
func TestMain(m *testing.M) {
	gitquiet.Setenv()
	selfExec = nil // b5xz4c: no test replaces itself with the hug on the PATH
	os.Exit(m.Run())
}
