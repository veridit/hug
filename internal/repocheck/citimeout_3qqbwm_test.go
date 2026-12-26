package repocheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// 3qqbwm: the land waits for a GitHub macOS job that has started a step, so
// the test job must end by itself: a timeout-minutes of at most 45 (kxyjeh: go test gets 30 minutes per package, so a slow runner is not a red test, and the job outlasts it to print the hung test).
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
		if j.Timeout < 1 || j.Timeout > 45 {
			t.Errorf("ci.yml job %s (%s): timeout-minutes = %d, want 1..45: a hung macOS job would hold a land for GitHub's 360 minutes\nfix: set timeout-minutes: 45 on the job in .github/workflows/ci.yml", id, j.Name, j.Timeout)
		}
	}
	if found != 1 {
		t.Fatalf("found %d jobs named test (...) in ci.yml, want 1: the guard looks at the wrong job\nfix: update internal/repocheck/citimeout_3qqbwm_test.go", found)
	}
}

// kxyjeh: both go test lines of the shard step carry an explicit -timeout
// of 30m, below the job's 45 minutes, so a hang still ends the job with
// go's own report of the hung test.
func TestCIShardGoTestHasATimeout(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Contains(l, "go test -v") && strings.Contains(l, "$race") {
			n++
			if !strings.Contains(l, "-timeout 30m") {
				t.Errorf("ci.yml: %q has no -timeout 30m\nfix: add -timeout 30m after go test in the shard step", strings.TrimSpace(l))
			}
		}
	}
	if n != 2 {
		t.Fatalf("found %d shard go test lines, want 2\nfix: update internal/repocheck/citimeout_3qqbwm_test.go", n)
	}
}
