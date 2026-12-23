package gitquiet_test

import (
	"os"
	"os/exec"
	"path/filepath"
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

// pushTrace pushes one commit to the bare remote and returns the push's
// trace2 event file. The commit is made with maintenance off, so only
// receive-pack could start one.
func pushTrace(t *testing.T, work, bare string) string {
	t.Helper()
	trace := filepath.Join(t.TempDir(), "trace")
	gitIn(t, work, nil, "init", "-q", "-b", "main")
	gitIn(t, work, []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=maintenance.auto", "GIT_CONFIG_VALUE_0=false"}, "commit", "-q", "--allow-empty", "-m", "c")
	gitIn(t, work, []string{"GIT_TRACE2_EVENT=" + trace}, "push", "-q", bare, "main")
	b, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func gitIn(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
	c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	c.Env = append(c.Env, env...)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// Remote puts both settings in the remote's own local config (what
// receive-pack reads), leaves hooks alone, and a push to it starts no
// `git maintenance run --auto`.
func TestRemoteSetsLocalConfigAndPushStartsNoMaintenance(t *testing.T) {
	base := t.TempDir()
	work, bare := filepath.Join(base, "work"), filepath.Join(base, "remote.git")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, base, nil, "init", "-q", "--bare", "-b", "main", bare)
	gitquiet.Remote(t, bare)
	for key, want := range map[string]string{"maintenance.auto": "false", "gc.auto": "0"} {
		out, err := exec.Command("git", "-C", bare, "config", "--local", "--get", key).Output()
		if err != nil || strings.TrimSpace(string(out)) != want {
			t.Errorf("remote %s = %q, %v; want %q", key, out, err, want)
		}
	}
	if out, _ := exec.Command("git", "-C", bare, "config", "--local", "--get", "core.hooksPath").Output(); len(out) != 0 {
		t.Errorf("Remote set core.hooksPath = %q", out)
	}
	if tr := pushTrace(t, work, bare); strings.Contains(tr, `"maintenance","run","--auto"`) {
		t.Errorf("a push to the remote started maintenance:\n%s", tr)
	}
}

// Env is exactly our two entries, numbered from zero: an unrelated entry in
// the caller's environment (a credential-like value here) is not copied.
func TestEnvIsOnlyOurTwoEntries(t *testing.T) {
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "http.extraHeader")
	t.Setenv("GIT_CONFIG_VALUE_0", "Authorization: secret-token")
	gitquiet.Setenv()
	got := gitquiet.Env()
	want := []string{"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=maintenance.auto", "GIT_CONFIG_VALUE_0=false", "GIT_CONFIG_KEY_1=gc.auto", "GIT_CONFIG_VALUE_1=0"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("Env() = %q, want %q", got, want)
	}
	c := exec.Command("git", "config", "--get", "gc.auto")
	c.Env = append([]string{"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}, got...)
	if out, err := c.Output(); err != nil || strings.TrimSpace(string(out)) != "0" {
		t.Errorf("a child with only Env() reads gc.auto = %q, %v; want 0", out, err)
	}
}
