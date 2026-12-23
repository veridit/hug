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

func gitIn(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
	c.Env = append(os.Environ(), env...)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// pushMaintenance pushes one commit to a new bare remote and returns how
// many `git maintenance run --auto` the push's trace names (the commit is
// made with maintenance off, so only receive-pack can start one).
func pushMaintenance(t *testing.T, env []string) int {
	t.Helper()
	base := t.TempDir()
	work, bare, trace := filepath.Join(base, "work"), filepath.Join(base, "remote.git"), filepath.Join(base, "trace")
	for _, d := range []string{work} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, base, env, "init", "-q", "--bare", "-b", "main", bare)
	gitIn(t, work, env, "init", "-q", "-b", "main")
	gitIn(t, work, append([]string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=maintenance.auto", "GIT_CONFIG_VALUE_0=false"}, env...), "commit", "-q", "--allow-empty", "-m", "c")
	gitIn(t, work, append([]string{"GIT_TRACE2_EVENT=" + trace}, env...), "push", "-q", bare, "main")
	b, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), `"maintenance","run","--auto"`)
}

// A push to a bare remote made after Setenv starts no maintenance there:
// receive-pack reads only the remote's own config, which the template gave.
func TestPushToBareRemoteStartsNoMaintenance(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_TEMPLATE_DIR", "")
	if n := pushMaintenance(t, nil); n == 0 {
		t.Fatal("control: a push to a default bare remote started no maintenance, this git has no cause to test")
	}
	t.Setenv("GIT_CONFIG_COUNT", "")
	gitquiet.Setenv()
	if n := pushMaintenance(t, nil); n != 0 {
		t.Fatalf("after Setenv the push started maintenance %d times in the remote", n)
	}
}

// Env hands a child with an explicit Env the same settings.
func TestEnvCarriesTheSettings(t *testing.T) {
	t.Setenv("GIT_CONFIG_COUNT", "")
	gitquiet.Setenv()
	got := strings.Join(gitquiet.Env(), "\n")
	for _, want := range []string{"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=maintenance.auto", "GIT_CONFIG_VALUE_1=0", "GIT_TEMPLATE_DIR="} {
		if !strings.Contains(got, want) {
			t.Errorf("Env lacks %s:\n%s", want, got)
		}
	}
	c := exec.Command("git", "config", "--get", "gc.auto")
	c.Env = append([]string{"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}, gitquiet.Env()...)
	if out, err := c.Output(); err != nil || strings.TrimSpace(string(out)) != "0" {
		t.Errorf("a child with only Env() reads gc.auto = %q, %v; want 0", out, err)
	}
}
