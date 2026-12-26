package repocheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// 3qqbwm: the land waits for a GitHub macOS job that has started a step, so
// the test job must end by itself: a timeout-minutes of at most 30.
func TestCITestJobHasATimeout(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Jobs map[string]struct {
			Name    string `yaml:"name"`
			Timeout int    `yaml:"timeout-minutes"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	found := 0
	for id, j := range c.Jobs {
		if !strings.HasPrefix(j.Name, "test (") {
			continue
		}
		found++
		if j.Timeout < 1 || j.Timeout > 30 {
			t.Errorf("ci.yml job %s (%s): timeout-minutes = %d, want 1..30: a hung macOS job would hold a land for GitHub's 360 minutes\nfix: set timeout-minutes: 30 on the job in .github/workflows/ci.yml", id, j.Name, j.Timeout)
		}
	}
	if found != 1 {
		t.Fatalf("found %d jobs named test (...) in ci.yml, want 1: the guard looks at the wrong job\nfix: update internal/repocheck/citimeout_3qqbwm_test.go", found)
	}
}
