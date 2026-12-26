package harness

import (
	"os"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
	"github.com/veridit/hug/internal/homeguard"
)

// No test reaches this machine's real harness configs (ynh84t).
func TestMain(m *testing.M) {
	gitquiet.Setenv() // hnax43: a test's git leaves no detached maintenance process
	os.Exit(homeguard.Run(m))
}
