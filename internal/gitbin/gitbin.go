// Package gitbin names the git executable hug starts (bzyt7r).
//
// On a Mac /usr/bin/git is Apple's stub: it asks xcode-select for the real git
// on every call, 13.5 ms against 7.3 ms for the git behind it, on every hug
// command. The selected developer folder is /var/db/xcode_select_link, a link
// the system keeps, so the real git is found by looking, without starting
// xcrun.
package gitbin

import (
	"os"
	"os/exec"
	"runtime"
	"sync"
)

const (
	appleStub = "/usr/bin/git"
	selected  = "/var/db/xcode_select_link/usr/bin/git"
)

var (
	mu       sync.Mutex
	lastPath string
	decided  bool
	path     string
)

// Path is the git to start: the real git under the selected developer folder
// when this is a Mac, the git PATH finds is Apple's stub and the real one is
// there; otherwise "git", looked up on PATH as before (a Homebrew git, a fake a
// test put first, Linux, Windows). It is decided once per PATH value, so a
// process that changes PATH (a test) gets the git that PATH now names.
func Path() string {
	env := os.Getenv("PATH")
	mu.Lock()
	defer mu.Unlock()
	if decided && env == lastPath {
		return path
	}
	found, _ := exec.LookPath("git")
	path = pick(runtime.GOOS, found, selected, func(p string) bool {
		fi, err := os.Stat(p)
		return err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0
	})
	lastPath, decided = env, true
	return path
}

// pick is Path's decision with its inputs named, for the tests.
func pick(goos, found, dev string, executable func(string) bool) string {
	if goos == "darwin" && found == appleStub && executable(dev) {
		return dev
	}
	return "git"
}
