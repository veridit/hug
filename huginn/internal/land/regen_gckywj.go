package land

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// gckywj: a clean replay can fail a local check only because generated files
// (the TUI's expected screens) are out of date: another task changed what
// they are made of. Then [land] regenerate runs once in the replay; if it
// changed listed files only, they are committed on top of the land commit,
// pushed, and the land goes one more round. Any other result stops the land
// with the message of the red check, as before.

// goPkgFail is a package line of go test's output: "FAIL<tab>pkg<tab>0.1s".
var goPkgFail = regexp.MustCompile(`^FAIL\s+(\S+)`)

// regenAfterRed says whether the red local check of f is one regenerate may
// fix and, when it is, does it: it returns the land commits of the new round
// (the last one is the regenerate commit). ok false: the land stops with f,
// which then says what regenerate did.
func (e Env) regenAfterRed(ctx context.Context, wt string, rs []Request, shas []string, ref string, f *Failure) (more []string, ok bool) {
	if e.Regenerate == "" || len(e.Generated) == 0 || f.Red == nil {
		return nil, false
	}
	if _, err := os.Stat(filepath.Join(wt, ".git")); err != nil {
		return nil, false
	}
	pkgs := failedPackages(f.Red.Log)
	if len(pkgs) == 0 {
		return nil, false
	}
	for _, p := range pkgs {
		if !e.holdsGenerated(ctx, wt, p) {
			return nil, false
		}
	}
	last := rs[len(rs)-1]
	old := shas[len(shas)-1]
	// What the failed checks left in the folder is not regenerate's.
	_, _ = e.git(ctx, wt, "reset", "--hard", "-q", old)
	_, _ = e.git(ctx, wt, "clean", "-fdq")
	sha, regen, err := e.regenerate(ctx, wt, last, nil)
	if err != nil {
		if rf, isF := err.(*Failure); isF {
			f.Problem += "; [land] regenerate was tried once: " + strings.TrimSuffix(rf.Problem, "; nothing pushed")
		}
		return nil, false
	}
	if sha == old {
		f.Problem += "; [land] regenerate was tried once and changed nothing"
		return nil, false
	}
	e.say("%s: a local check was red on %s; %s", last.ID, short(old), regen)
	e.record(last.ID, "regenerate: %s (after %s red on %s)", regen, f.Red.Step, old)
	err = e.retry("push of "+short(sha)+" to "+ref, func() error {
		_, err := e.git(ctx, wt, "push", "--quiet", "--force", Remote, sha+":refs/heads/"+ref)
		return err
	})
	if err != nil {
		f.Problem += fmt.Sprintf("; the regenerated commit %s could not be pushed: %v", short(sha), err)
		return nil, false
	}
	e.say("pushed %s to %s", short(sha), ref)
	e.recordAll(rs, "step: pushed %s to %s", sha, ref)
	ctl := filepath.Dir(filepath.Dir(wt))
	for _, r := range rs {
		e.cancelSuperseded(ctx, ctl, r)
	}
	more = append([]string{}, shas...)
	more[len(more)-1] = sha
	return more, true
}

// failedPackages are the packages named on the FAIL lines of a check's log.
func failedPackages(log string) []string {
	fh, err := os.Open(log)
	if err != nil {
		return nil
	}
	defer fh.Close()
	var out []string
	seen := map[string]bool{}
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if m := goPkgFail.FindStringSubmatch(sc.Text()); m != nil && !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// holdsGenerated: the package (an import path or folder; leading parts that
// are not folders of the replay, a module path, are dropped) is a folder of
// wt with a tracked file that hug.toml [land] generated lists.
func (e Env) holdsGenerated(ctx context.Context, wt, pkg string) bool {
	parts := strings.Split(path.Clean(pkg), "/")
	for i := range parts {
		dir := strings.Join(parts[i:], "/")
		if dir == "." || dir == "" {
			continue
		}
		out, err := e.git(ctx, wt, "ls-files", "--", dir)
		if err != nil || strings.TrimSpace(out) == "" {
			continue
		}
		for _, f := range strings.Fields(out) {
			if matchesAny(e.Generated, f) {
				return true
			}
		}
		return false
	}
	return false
}
