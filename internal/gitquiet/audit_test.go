package gitquiet_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// hnax43: a test package that starts git must turn off git's detached auto
// maintenance in its TestMain (gitquiet.Setenv), or a repository in a
// t.TempDir can still be written by `git maintenance run --auto --detach`
// when the test ends ("unlinkat .../.git: directory not empty").
var callsSetenv = regexp.MustCompile(`(?m)^\s*gitquiet\.Setenv\(\)`)
var runsGit = regexp.MustCompile(`\(\s*"git"\s*,`)

func TestEveryTestPackageThatRunsGitCallsGitquietSetenv(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	type pkg struct{ git, quiet bool }
	pkgs := map[string]*pkg{}
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == ".hug" || d.Name() == "testdata" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		dir := filepath.Dir(p)
		if pkgs[dir] == nil {
			pkgs[dir] = &pkg{}
		}
		s := string(b)
		if runsGit.MatchString(s) && !strings.HasPrefix(p, filepath.Join(root, "internal", "gitquiet")) {
			pkgs[dir].git = true
		}
		if strings.Contains(s, "func TestMain(") && callsSetenv.MatchString(s) {
			pkgs[dir].quiet = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for dir, p := range pkgs {
		if p.git && !p.quiet {
			rel, _ := filepath.Rel(root, dir)
			missing = append(missing, rel)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d test packages run git without gitquiet.Setenv() in a TestMain:\n%s\nfix: add `gitquiet.Setenv()` before m.Run in each package's TestMain (internal/gitquiet)", len(missing), strings.Join(missing, "\n"))
	}
}
