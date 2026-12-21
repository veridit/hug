package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// 10485m: a newer push to a ci/ branch cancels that branch's older run, so a
// superseded run stops holding a macOS runner; main, tags and pull requests
// never cancel. The test reads the yml: the group is per ref, and
// cancel-in-progress is the expression startsWith(github.ref, PREFIX) with a
// prefix that matches ci/ branches and no main, tag or pull-request ref.

type concurrencyFile struct {
	Concurrency struct {
		Group            string `yaml:"group"`
		CancelInProgress any    `yaml:"cancel-in-progress"`
	} `yaml:"concurrency"`
	Jobs map[string]struct {
		Concurrency any `yaml:"concurrency"`
	} `yaml:"jobs"`
}

var startsWithRef = regexp.MustCompile(`^\$\{\{\s*startsWith\(\s*github\.ref\s*,\s*'([^']*)'\s*\)\s*\}\}$`)

func readConcurrency(t *testing.T, name string) concurrencyFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", name))
	if err != nil {
		t.Fatal(err)
	}
	var c concurrencyFile
	if err := yaml.Unmarshal(b, &c); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return c
}

func TestCIConcurrencyCancelsOnlyCIBranches(t *testing.T) {
	c := readConcurrency(t, "ci.yml")
	if want := "${{ github.workflow }}-${{ github.ref }}"; c.Concurrency.Group != want {
		t.Errorf("ci.yml concurrency group = %q, want %q (one group per ref)\nfix: set concurrency.group in .github/workflows/ci.yml", c.Concurrency.Group, want)
	}
	expr, ok := c.Concurrency.CancelInProgress.(string)
	if !ok {
		t.Fatalf("ci.yml concurrency.cancel-in-progress = %v (%T), want an expression startsWith(github.ref, 'refs/heads/ci/'): a plain true would cancel main\nfix: cancel-in-progress: ${{ startsWith(github.ref, 'refs/heads/ci/') }}", c.Concurrency.CancelInProgress, c.Concurrency.CancelInProgress)
	}
	m := startsWithRef.FindStringSubmatch(expr)
	if m == nil {
		t.Fatalf("ci.yml cancel-in-progress = %q, want ${{ startsWith(github.ref, 'refs/heads/ci/') }}\nfix: cancel-in-progress: ${{ startsWith(github.ref, 'refs/heads/ci/') }}", expr)
	}
	prefix := m[1]
	for ref, cancels := range map[string]bool{
		"refs/heads/ci/10485m":        true,
		"refs/heads/ci/10485m-land":   true,
		"refs/heads/main":             false,
		"refs/tags/v0.8.1":            false,
		"refs/pull/12/merge":          false,
		"refs/heads/10485m":           false,
		"refs/heads/release/ci/other": false,
	} {
		if got := strings.HasPrefix(ref, prefix); got != cancels {
			t.Errorf("ci.yml cancel-in-progress prefix %q: cancels %s = %v, want %v\nfix: use the prefix 'refs/heads/ci/'", prefix, ref, got, cancels)
		}
	}
	for job, j := range c.Jobs {
		if j.Concurrency != nil {
			t.Errorf("ci.yml job %s sets its own concurrency: the one group per ref is the workflow's\nfix: delete it from the job", job)
		}
	}
}

func TestReleaseNeverCancelsInProgress(t *testing.T) {
	c := readConcurrency(t, "release.yml")
	if v := c.Concurrency.CancelInProgress; v != nil && v != false {
		t.Errorf("release.yml cancel-in-progress = %v: a tag's release run is never cancelled\nfix: delete it from release.yml", v)
	}
}
