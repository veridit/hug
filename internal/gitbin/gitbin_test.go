package gitbin

import "testing"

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
