package board_test

import (
	"os"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
)

// hnax43: no git a test starts leaves a detached maintenance process
// writing in a repository the test's cleanup removes.
func TestMain(m *testing.M) {
	gitquiet.Setenv()
	os.Exit(m.Run())
}
