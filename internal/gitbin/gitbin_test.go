package gitbin

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const stub = "/usr/bin/git"
const dev = "/var/db/xcode_select_link/usr/bin/git"

func TestPickPassesOverTheStubOnAMacWhenTheRealGitIsThere(t *testing.T) {
	if got := pick("darwin", stub, dev, func(p string) bool { return p == dev }); got != dev {
		t.Fatalf("Mac, stub on PATH, real git there: got %q, want %q", got, dev)
	}
}

func TestPickKeepsGitWhenTheRealGitIsMissing(t *testing.T) {
	if got := pick("darwin", stub, dev, func(string) bool { return false }); got != "git" {
		t.Fatalf("Mac, stub on PATH, no real git: got %q, want git", got)
	}
}

func TestPickKeepsGitWhenPathHoldsAnotherGit(t *testing.T) {
	for _, found := range []string{"/opt/homebrew/bin/git", "/tmp/fake/bin/git", ""} {
		if got := pick("darwin", found, dev, func(string) bool { return true }); got != "git" {
			t.Fatalf("PATH's git %q is not the stub: got %q, want git", found, got)
		}
	}
}

func TestPickKeepsGitOffAMac(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		if got := pick(goos, stub, dev, func(string) bool { return true }); got != "git" {
			t.Fatalf("%s: got %q, want git", goos, got)
		}
	}
}

func TestPathIsMemoizedAndRunnable(t *testing.T) {
	if Path() == "" || Path() != Path() {
		t.Fatalf("Path: %q", Path())
	}
}

// Every place that starts git names it through Path: a literal "git" in an
// exec call would pay for the stub again, on a Mac, on every call.
func TestNoProductionCodeStartsALiteralGit(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	lit := regexp.MustCompile(`exec\.Command(Context)?\((\w+, )?"git"`)
	skip := map[string]bool{"internal/gitbin": true, "muninn/cmd/board4": true, "cmd/hug/_pigext": true, "third_party": true, "huginn/piginbox": true, // the pig extension copies piginbox into pig's own module (cmd/hug/_pigext), which cannot import hug/internal
		".hug": true, ".git": true}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, _ error) error {
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() && skip[filepath.ToSlash(rel)] {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Error(err)
			return nil
		}
		for i, line := range strings.Split(string(b), "\n") {
			if lit.MatchString(line) {
				t.Errorf("%s:%d starts a literal git; use gitbin.Path()", rel, i+1)
			}
		}
		return nil
	})
}

func TestPathFollowsAChangedPATH(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "git")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if got := Path(); got != "git" {
		t.Fatalf("a fake git first on PATH: got %q, want git (PATH finds the fake)", got)
	}
}
