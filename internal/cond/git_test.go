package cond

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// v7yz67: git's exit 1 is an answer (no); any other failure is not one.

func realRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, a := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}, {"tag", "v1"}, {"branch", "open-branch"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", a, out, err)
		}
	}
	// open-branch is at main's tip: merged. A second commit on main makes a
	// branch that is not.
	for _, a := range [][]string{{"checkout", "-q", "-b", "ahead"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "work"}, {"checkout", "-q", "main"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", a, out, err)
		}
	}
	return dir
}

// failingGit puts a git first on PATH that exits 128 for the named command
// and is the real git for the rest.
func failingGit(t *testing.T, sub string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("a shell script stands in for git")
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	script := "#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = '" + sub + "' ] && { echo 'fatal: the disk is on fire' >&2; exit 128; }; done\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func mainIs(string) func() string { return func() string { return "main" } }

// check 1: with a git that exits 128 a branch wait says 'git failed: ...' and
// is unknown; so does merge-base and a tag.
func TestAGitThatFailsIsNotAnAnswer(t *testing.T) {
	for _, c := range []struct {
		name, sub string
		ask       func(State) (known bool, why string)
	}{
		{"rev-parse of a branch", "rev-parse", func(s State) (bool, string) { _, why, known := s.Branch("ahead", ""); return known, why }},
		{"merge-base", "merge-base", func(s State) (bool, string) { _, why, known := s.Branch("ahead", ""); return known, why }},
		{"a tag", "rev-parse", func(s State) (bool, string) { _, why, known := s.Tag("v1"); return known, why }},
	} {
		dir := realRepo(t)
		failingGit(t, c.sub)
		known, why := c.ask(Local(dir, mainIs("")))
		if known || !strings.HasPrefix(why, "git failed: exit 128: fatal: the disk is on fire") {
			t.Errorf("%s: known %v, why %q; want unknown 'git failed: exit 128: fatal: the disk is on fire'", c.name, known, why)
		}
	}
}

// check 2: a failure is not remembered: the next question asks git again.
func TestAFailureIsNotRemembered(t *testing.T) {
	dir := realRepo(t)
	bin := t.TempDir()
	real, _ := exec.LookPath("git")
	flag := filepath.Join(bin, "fail")
	if err := os.WriteFile(flag, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\n[ -f '" + flag + "' ] && { echo 'fatal: busy' >&2; exit 128; }\nexec '" + real + "' \"$@\"\n"
	if runtime.GOOS == "windows" {
		t.Skip("a shell script stands in for git")
	}
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	st := Local(dir, mainIs(""))
	if _, _, known := st.Branch("ahead", ""); known {
		t.Fatal("a failing git was an answer")
	}
	os.Remove(flag)
	if merged, why, known := st.Branch("ahead", ""); !known || merged || !strings.Contains(why, "is not merged into main") {
		t.Errorf("after git works again: merged %v, known %v, %q; want read, not merged (the failure was kept)", merged, known, why)
	}
	if ok, _, known := st.Tag("v1"); !known || !ok {
		t.Errorf("tag v1: exists %v known %v", ok, known)
	}
}

// check 3: a branch, merge or tag that is truly missing reads as before.
func TestAMissingBranchMergeOrTagReadsAsBefore(t *testing.T) {
	dir := realRepo(t)
	st := Local(dir, mainIs(""))
	if m, why, known := st.Branch("nope", ""); known || m || why != "no branch nope in this clone" {
		t.Errorf("a missing branch: merged %v known %v %q", m, known, why)
	}
	if m, why, known := st.Branch("ahead", ""); !known || m || why != "branch ahead is not merged into main" {
		t.Errorf("an open branch: merged %v known %v %q", m, known, why)
	}
	if m, why, known := st.Branch("open-branch", ""); !known || !m || why != "branch open-branch is merged into main" {
		t.Errorf("a merged branch: merged %v known %v %q", m, known, why)
	}
	if ok, _, known := st.Tag("v1"); !known || !ok {
		t.Errorf("tag v1: exists %v known %v", ok, known)
	}
	if ok, _, known := st.Tag("v2"); !known || ok {
		t.Errorf("a missing tag v2: exists %v known %v; want known and absent", ok, known)
	}
}
