package team

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeHug writes a script at dir/hug that answers `version` like hug does.
func fakeHug(t *testing.T, path, version string) {
	t.Helper()
	script := "#!/bin/sh\n[ \"$1\" = version ] && { echo 'hug " + version + "'; exit 0; }\nexit 3\n"
	if err := os.WriteFile(path+".tmp", []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".tmp", path); err != nil { // brew replaces the file, it does not edit it
		t.Fatal(err)
	}
}

type reexecCall struct {
	path string
	args []string
	env  []string
}

// takeoverRig: a run of wren on v1.0.0 whose first session ends with its task
// done, while the file at the hug path is replaced by newHug (a function that
// changes it). Reexec records instead of replacing the process.
func takeoverRig(t *testing.T, change func(hugPath string)) (*rig, *[]reexecCall, string) {
	t.Helper()
	r := newRig(t)
	hugPath := filepath.Join(filepath.Dir(r.c.Cwd), "hug")
	fakeHug(t, hugPath, "v1.0.0")
	r.c.HugPath = hugPath
	r.c.Model, r.c.Thinking, r.c.Task = "anthropic/sonnet-x", "high", "abc123"
	var calls []reexecCall
	r.c.Reexec = func(path string, args, env []string) error {
		calls = append(calls, reexecCall{path, args, env})
		return nil
	}
	rec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		rec(p, a, d, env)
		if len(r.exec) == 1 {
			change(hugPath)
			endsTask(t, env, "abc123")
		}
		return nil
	}
	return r, &calls, hugPath
}

// b5xz4c check 1: the file at the hug path changes while a session runs; at
// the session boundary the run replaces itself with the new hug, with the
// member's name, role, model, thinking, folder and pig, and the state the next
// session needs, and does not fork the next session itself.
func TestRunTakesOverTheInstalledHugAtASessionBoundary(t *testing.T) {
	r, calls, hugPath := takeoverRig(t, func(p string) { fakeHug(t, p, "v2.0.0") })
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 {
		t.Fatalf("%d pig forks; want 1: the next session is the new hug's to start:\n%v", len(r.exec), r.exec)
	}
	if len(*calls) != 1 {
		t.Fatalf("%d takeovers, want 1; out:\n%s", len(*calls), r.out.String())
	}
	got := (*calls)[0]
	want := []string{"team", "run", "mechanic", "--name", "wren", "--cwd", r.c.Cwd, "--model", "anthropic/sonnet-x", "--thinking", "high", "--pig", r.c.Pig}
	if got.path != hugPath || strings.Join(got.args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("exec %s %q\nwant %s %q", got.path, got.args, hugPath, want)
	}
	cont := ""
	for _, e := range got.env {
		if v, ok := strings.CutPrefix(e, "HUG_TEAM_CONTINUE="); ok {
			cont = v
		}
	}
	if !strings.Contains(cont, `"next":true`) {
		t.Fatalf("HUG_TEAM_CONTINUE=%q: the new hug must know that the member takes the next task", cont)
	}
	if !strings.Contains(r.out.String(), "v2.0.0") || !strings.Contains(r.out.String(), "v1.0.0") {
		t.Fatalf("hug did not say which versions it moved between:\n%s", r.out.String())
	}
}

// The same version at the hug path is no takeover: the run goes on itself.
func TestRunKeepsGoingWhenTheInstalledHugIsTheSame(t *testing.T) {
	r, calls, _ := takeoverRig(t, func(p string) { fakeHug(t, p, "v1.0.0") })
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 0 || len(r.exec) != 2 {
		t.Fatalf("%d takeovers and %d forks; want 0 and 2 (the second pig quit)", len(*calls), len(r.exec))
	}
}

// b5xz4c check 2: a missing or broken new binary leaves the member on the old
// one, with one line that says so.
func TestRunStaysWhenTheInstalledHugIsMissingOrBroken(t *testing.T) {
	for name, change := range map[string]func(string){
		"missing": func(p string) { os.Remove(p) },
		"broken":  func(p string) { os.WriteFile(p+".tmp", []byte("not a binary\n"), 0o755); os.Rename(p+".tmp", p) },
	} {
		t.Run(name, func(t *testing.T) {
			r, calls, _ := takeoverRig(t, change)
			if err := r.c.Run("mechanic"); err != nil {
				t.Fatal(err)
			}
			if len(*calls) != 0 || len(r.exec) != 2 {
				t.Fatalf("%d takeovers and %d forks; want 0 and 2: the member goes on on v1.0.0", len(*calls), len(r.exec))
			}
			n := 0
			for _, l := range strings.Split(r.out.String(), "\n") {
				if strings.Contains(l, "stays on v1.0.0") {
					n++
				}
			}
			if n != 1 {
				t.Fatalf("%d lines say wren stays on v1.0.0; want 1:\n%s", n, r.out.String())
			}
		})
	}
}

// A failed exec (the new hug cannot be started) is the same: one line, and the
// old run goes on.
func TestRunStaysWhenTheExecFails(t *testing.T) {
	r, calls, _ := takeoverRig(t, func(p string) { fakeHug(t, p, "v2.0.0") })
	r.c.Reexec = func(path string, args, env []string) error {
		*calls = append(*calls, reexecCall{path, args, env})
		return os.ErrPermission
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 2 || !strings.Contains(r.out.String(), "stays on v1.0.0") {
		t.Fatalf("%d forks; out:\n%s", len(r.exec), r.out.String())
	}
}
