package gitquiet_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
)

// Setenv keeps the caller's GIT_CONFIG_COUNT entries and git reads both
// settings from the environment.
func TestSetenvAppendsAndGitReadsIt(t *testing.T) {
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "user.name")
	t.Setenv("GIT_CONFIG_VALUE_0", "kept")
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	gitquiet.Setenv()
	for key, want := range map[string]string{"user.name": "kept", "maintenance.auto": "false", "gc.auto": "0"} {
		out, err := exec.Command("git", "config", "--get", key).Output()
		if err != nil {
			t.Fatalf("git config --get %s: %v", key, err)
		}
		if got := strings.TrimSpace(string(out)); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}
