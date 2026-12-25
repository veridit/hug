package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// 0sbvnq: a hug command costs its git processes (about 45 ms each on the
// Windows runner, more under Defender), so their number per command is
// held, counted rather than timed using Git Trace2.
// A change that adds a git call fails here. A saving updates the table.
// Serial: the counter sets process-wide trace variables.
func TestGitProcessesPerCommand(t *testing.T) {
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Counted", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	count := gitCounter(t)
	// Each command is counted on a cache that has caught up with the last
	// write (an ls first): the first command after a write also diffs the
	// new HEAD against the cache's, one more git process.
	want := []struct {
		args []string
		n    int
	}{
		{[]string{"show", id}, 2},
		{[]string{"ls"}, 2},
		{[]string{"board"}, 2},
		{[]string{"note", id, "counted"}, 4},
		{[]string{"check", id, "1"}, 4},
		{[]string{"take", id, "--model", "test-model"}, 7},
		// wait asks who (waiting_asked_by), never where: no place lookup.
		{[]string{"wait", id, "CI"}, 4},
		{[]string{"resume", id}, 4},
		// done looks once at origin for what the task left behind (qv0wy1): one more.
		{[]string{"done", id}, 5},
	}
	var got []string
	fail := false
	for _, w := range want {
		execute(t, a, "ls")
		calls := count(func() { execute(t, a, w.args...) })
		got = append(got, w.args[0]+"="+strconv.Itoa(len(calls)))
		if len(calls) != w.n {
			fail = true
			t.Errorf("hug task %s starts %d git processes, want %d:\n  %s", w.args[0], len(calls), w.n, strings.Join(calls, "\n  "))
		}
	}
	if fail {
		t.Logf("all: %s", strings.Join(got, " "))
	}
}

// gitCounter records direct invocations, excluding Git's own children
// whose Trace2 SID starts with a parent SID and a slash.
func gitCounter(t *testing.T) func(f func()) []string {
	t.Helper()
	return func(f func()) []string {
		t.Helper()
		logFile := filepath.Join(t.TempDir(), "calls")
		t.Setenv("GIT_TRACE2_PARENT_SID", "")
		t.Setenv("GIT_TRACE2_EVENT", logFile)
		if err := os.WriteFile(logFile, nil, 0600); err != nil {
			t.Fatal(err)
		}
		f()
		b, err := os.ReadFile(logFile)
		if err != nil {
			t.Fatal(err)
		}
		var calls []string
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if line == "" {
				continue
			}
			var e struct {
				Event, SID string
				Argv       []string
			}
			if err := json.Unmarshal([]byte(line), &e); err != nil {
				t.Fatal(err)
			}
			if e.Event != "start" || strings.Contains(e.SID, "/") {
				continue
			}
			if len(e.Argv) == 0 {
				t.Fatal("git trace start missing argv")
			}
			args := e.Argv[1:]
			if len(args) >= 2 && args[0] == "-C" {
				args = args[2:]
			}
			calls = append(calls, strings.Join(args, " "))
		}
		return calls
	}
}

// A PATH wrapper misses Git for Windows (git.exe) and absolute executable paths.
func TestGitCounterSeesNativeGit(t *testing.T) {
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	count := gitCounter(t)
	dir := filepath.Join(t.TempDir(), "with spaces")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	calls := count(func() {
		if err := exec.Command(real, "-C", dir, "version").Run(); err != nil {
			t.Fatal(err)
		}
	})
	if len(calls) != 1 || calls[0] != "version" {
		t.Fatalf("native git calls = %q, want [version]", calls)
	}
}
