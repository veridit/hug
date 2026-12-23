// Package gitquiet turns off git's automatic maintenance for a test binary.
//
// After a commit, merge or fetch git starts `git maintenance run --auto
// --detach` (git 2.54): a process that outlives the command and can still
// write under .git (repack, pack-objects, multi-pack-index, worktree prune)
// when the test that made the repository ends. t.TempDir's cleanup then
// fails with "unlinkat .../.git: directory not empty" (hnax43), or the prune
// removes .git/worktrees/NAME while a `git worktree add` fills it (ybbfsa).
//
// Test fixtures only: hug never sets this for a user's repository.
package gitquiet

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// template is the config every repository made by git init or git clone
// starts with when GIT_TEMPLATE_DIR names it. A fixture remote needs it:
// receive-pack runs in the remote with the environment cleared of
// GIT_CONFIG_COUNT and reads only the remote's own config, and `git push`
// to a bare repository starts `maintenance run --auto` there (0n4rnx).
const template = "[maintenance]\n\tauto = false\n[gc]\n\tauto = 0\n"

// Setenv turns off auto maintenance for this process and every process it
// starts, two ways: maintenance.auto=false and gc.auto=0 through
// GIT_CONFIG_COUNT (after any entries already there; reaches existing
// repositories), and GIT_TEMPLATE_DIR (reaches the config of each repository
// git init or git clone makes, bare remotes included). Call it from
// TestMain before m.Run; internal/gitquiet's audit test fails for a test
// package that runs git without it. A child started with an explicit Env
// takes Env() into it.
func Setenv() {
	n := 0
	if s, ok := os.LookupEnv("GIT_CONFIG_COUNT"); ok {
		fmt.Sscan(s, &n)
	}
	for _, kv := range [][2]string{{"maintenance.auto", "false"}, {"gc.auto", "0"}} {
		os.Setenv(fmt.Sprintf("GIT_CONFIG_KEY_%d", n), kv[0])
		os.Setenv(fmt.Sprintf("GIT_CONFIG_VALUE_%d", n), kv[1])
		n++
	}
	os.Setenv("GIT_CONFIG_COUNT", fmt.Sprint(n))
	os.Setenv("GIT_TEMPLATE_DIR", templateDir())
}

// Env is the settings Setenv made, as KEY=VALUE for a child started with an
// explicit Env: append gitquiet.Env()... to it.
func Env() []string {
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GIT_CONFIG_COUNT=") || strings.HasPrefix(kv, "GIT_CONFIG_KEY_") || strings.HasPrefix(kv, "GIT_CONFIG_VALUE_") || strings.HasPrefix(kv, "GIT_TEMPLATE_DIR=") {
			out = append(out, kv)
		}
	}
	return out
}

// templateDir returns a shared template folder holding only the config
// above, written once (a temp file renamed into place, so test binaries
// started together never see half of it).
func templateDir() string {
	dir := filepath.Join(os.TempDir(), "hug-gitquiet-template-1")
	cfg := filepath.Join(dir, "config")
	if b, err := os.ReadFile(cfg); err == nil && string(b) == template {
		return dir
	}
	if os.MkdirAll(dir, 0o755) != nil {
		return dir
	}
	tmp, err := os.CreateTemp(dir, "config-*")
	if err != nil {
		return dir
	}
	tmp.WriteString(template)
	tmp.Close()
	if os.Rename(tmp.Name(), cfg) != nil {
		os.Remove(tmp.Name())
	}
	return dir
}
