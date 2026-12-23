package land

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// gckywj: a clean replay can fail a local check only because generated files
// (the TUI's expected screens) are out of date: another task changed what
// they are made of. Then [land] regenerate runs once in the replay; if it
// changed listed files only, they are committed on top of the land commit,
// pushed, and the land goes one more round. Any other result stops the land
// with the message of the red check, as before.

// goPkgFail is a package line of go test's output: "FAIL<tab>pkg<tab>0.1s".
// A job's log puts a step name and a time before it.
var goPkgFail = regexp.MustCompile(`(?:^|\s)FAIL\s+(\S+)\s+(?:\(?[0-9.]+s|\[)`)

// regenAfterRed says whether the red local check of f is one regenerate may
// fix and, when it is, does it: it returns the land commits of the new round
// (the last one is the regenerate commit). ok false: the land stops with f,
// which then says what regenerate did.
func (e Env) regenAfterRed(ctx context.Context, wt string, rs []Request, shas []string, ref string, f *Failure) (more []string, ok bool) {
	if e.Regenerate == "" || len(e.Generated) == 0 || (f.Red == nil && f.RedRun == "") {
		return nil, false
	}
	if _, err := os.Stat(filepath.Join(wt, ".git")); err != nil {
		return nil, false
	}
	ctl := filepath.Dir(filepath.Dir(wt))
	var pkgs []string
	switch {
	case f.Red != nil:
		pkgs = failedPackages(f.Red.Log)
	case f.RedRun != "":
		// A job red on GitHub: its failing packages are in the job's log, which
		// is there as soon as that job is over (the run's own log is not, while
		// jobs still wait); a log that cannot be had names no package.
		for _, id := range f.RedJobs {
			n := strconv.FormatInt(id, 10)
			out, _ := e.gh(ctx, ctl, "gh api log of job "+n, "api", "--allow-escape-sequences", "repos/{owner}/{repo}/actions/jobs/"+n+"/logs")
			pkgs = append(pkgs, packagesIn(string(out))...)
		}
	}
	if len(pkgs) == 0 {
		return nil, false
	}
	owners := e.generatedOwners(ctx, wt)
	for _, p := range pkgs {
		if !e.ownsPackage(ctx, wt, owners, p) {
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
	what := "a CI job"
	if f.Red != nil {
		what = f.Red.Step
	} else if run := e.cancelRun(ctx, ctl, old, f.RedRun); run != "" {
		// The outdated run may still hold queued jobs; a local red cancelled it already.
		e.recordAll(rs, "step: cancelled CI run %s on %s (red on stale generated files)", run, old)
	}
	e.say("%s: %s was red on %s; %s", last.ID, what, short(old), regen)
	e.record(last.ID, "regenerate: %s (after %s red on %s)", regen, what, old)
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
	for _, r := range rs {
		e.cancelSuperseded(ctx, ctl, r)
	}
	more = append([]string{}, shas...)
	more[len(more)-1] = sha
	return more, true
}

// failedPackages are the packages named on the FAIL lines of a check's log.
func failedPackages(log string) []string {
	b, err := os.ReadFile(log)
	if err != nil {
		return nil
	}
	return packagesIn(string(b))
}

// packagesIn are the packages on the go test FAIL lines of text.
func packagesIn(text string) []string {
	var out []string
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if m := goPkgFail.FindStringSubmatch(sc.Text()); m != nil && !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// ownerOf is the folder that owns a generated file: the one before its
// testdata/ folder, else the file's own folder; "." is the repository root.
func ownerOf(file string) string {
	s := "/" + file
	if i := strings.Index(s, "/testdata/"); i >= 0 {
		if i == 0 {
			return "."
		}
		return s[1:i]
	}
	return path.Dir(file)
}

// ownedBy: package folder dir is the owner or lies below it (the root owns
// only its own package).
func ownedBy(owners []string, dir string) bool {
	for _, o := range owners {
		if o == dir || (o != "." && strings.HasPrefix(dir, o+"/")) {
			return true
		}
	}
	return false
}

// generatedOwners are the owners of the replay's tracked generated files.
func (e Env) generatedOwners(ctx context.Context, wt string) []string {
	out, err := e.git(ctx, wt, "ls-files")
	if err != nil {
		return nil
	}
	var owners []string
	seen := map[string]bool{}
	for _, f := range strings.Split(out, "\n") {
		if f != "" && matchesAny(e.Generated, f) {
			if o := ownerOf(f); !seen[o] {
				seen[o] = true
				owners = append(owners, o)
			}
		}
	}
	return owners
}

// ownsPackage: the package (an import path or a folder; leading parts that
// are not folders of the replay, a module path, are dropped) is, or lies below,
// the owner of a generated file.
func (e Env) ownsPackage(ctx context.Context, wt string, owners []string, pkg string) bool {
	parts := strings.Split(path.Clean(pkg), "/")
	for i := range parts {
		dir := strings.Join(parts[i:], "/")
		if out, err := e.git(ctx, wt, "ls-files", "--", dir); err == nil && strings.TrimSpace(out) != "" {
			return ownedBy(owners, dir)
		}
	}
	return false
}
