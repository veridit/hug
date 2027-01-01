//go:build !windows

package team

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/gitbranch"
)

// 8ppt3y: hug team ls and hug team stop, entered through Main from a folder,
// see the members of that folder's repository only. Two real repositories, a
// live member (a real process, as hug team run is) in each.
type twoProjects struct {
	t         *testing.T
	a, b      string // the two repositories' folders
	fox, wren *member
	data      string
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=T", "GIT_COMMITTER_NAME=T", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_EMAIL=t@example.invalid")
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %s %v", args, o, err)
	}
}

func newTwoProjects(t *testing.T) *twoProjects {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &twoProjects{t: t, data: filepath.Join(root, "home", "data")}
	t.Setenv("HUG_HOME", filepath.Join(root, "home"))
	for _, d := range []*string{&p.a, &p.b} {
		*d = filepath.Join(root, map[*string]string{&p.a: "alpha", &p.b: "beta"}[d])
		os.MkdirAll(*d, 0o755)
		gitIn(t, *d, "init", "-q")
		gitIn(t, *d, "commit", "-q", "--allow-empty", "-m", "init")
	}
	p.wren = p.run("wren", p.a)
	p.fox = p.run("fox", p.b)
	return p
}

// run starts member name's run and leaves its live file for the repository at dir.
func (p *twoProjects) run(name, dir string) *member {
	m := startMember(p.t, p.t.TempDir(), name)
	loc, err := gitbranch.Locate(dir)
	if err != nil {
		p.t.Fatal(err)
	}
	c := Config{DataDir: p.data, Board: loc.Common}
	os.MkdirAll(c.liveDir(), 0o755)
	raw, _ := json.Marshal(Live{Name: name, Pid: m.run, Role: "engineer", Board: loc.Common})
	if err := os.WriteFile(c.livePath(name), raw, 0o644); err != nil {
		p.t.Fatal(err)
	}
	return m
}

// main runs hug team ARGS from dir.
func (p *twoProjects) main(dir string, args ...string) (code int, out, errOut string) {
	p.t.Helper()
	p.t.Chdir(dir)
	var o, e bytes.Buffer
	code = Main(args, "v1", &o, &e)
	return code, o.String(), e.String()
}

func TestLsInOneProjectNamesOnlyItsOwnMembers(t *testing.T) {
	p := newTwoProjects(t)
	code, out, _ := p.main(p.a, "ls")
	if code != 0 || !strings.Contains(out, "engineer  1 live: wren\n") || strings.Contains(out, "fox") {
		t.Fatalf("hug team ls in alpha (exit %d):\n%s\nwant 'engineer  1 live: wren' and no fox (fox runs in beta)", code, out)
	}
	_, out, _ = p.main(p.b, "ls")
	if !strings.Contains(out, "engineer  1 live: fox\n") || strings.Contains(out, "wren") {
		t.Fatalf("hug team ls in beta:\n%s\nwant 'engineer  1 live: fox' and no wren", out)
	}
}

func TestStopOfAMemberOfAnotherProjectRefusesSaysWhereAndEndsNothing(t *testing.T) {
	p := newTwoProjects(t)
	code, _, errOut := p.main(p.a, "stop", "fox")
	if code == 0 || !strings.Contains(errOut, p.b) || !strings.Contains(errOut, "fix:") {
		t.Fatalf("hug team stop fox in alpha: exit %d, stderr %q; want a refusal naming %s with a fix", code, errOut, p.b)
	}
	if !p.fox.alive(p.fox.run) {
		t.Fatal("a refused stop ended beta's fox")
	}
}

func TestLsAndStopInAWorktreeSeeTheRepositorysMembers(t *testing.T) {
	p := newTwoProjects(t)
	wt := filepath.Join(filepath.Dir(p.b), "beta-wt")
	gitIn(t, p.b, "worktree", "add", "-q", "--detach", wt)
	_, out, _ := p.main(wt, "ls")
	if !strings.Contains(out, "engineer  1 live: fox\n") {
		t.Fatalf("hug team ls in a worktree of beta:\n%s\nwant fox", out)
	}
	code, out, errOut := p.main(wt, "stop", "fox")
	if code != 0 || !strings.Contains(out, "ended fox") {
		t.Fatalf("hug team stop fox in a worktree of beta: exit %d, %q, %q; want fox ended", code, out, errOut)
	}
	if !p.wren.alive(p.wren.run) {
		t.Fatal("stopping fox ended alpha's wren")
	}
}

func TestOutsideEveryProjectStopRefusesAndLsListsAllWithTheirProject(t *testing.T) {
	p := newTwoProjects(t)
	nowhere, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	code, _, errOut := p.main(nowhere, "stop", "fox")
	if code == 0 || !strings.Contains(errOut, p.b) || !strings.Contains(errOut, "fix:") {
		t.Fatalf("hug team stop fox outside a repository: exit %d, stderr %q; want a refusal naming %s with a fix", code, errOut, p.b)
	}
	if !p.fox.alive(p.fox.run) {
		t.Fatal("a stop outside every project ended fox")
	}
	_, out, _ := p.main(nowhere, "ls")
	for _, want := range []string{"engineer  2 live: fox, wren\n", "fox  " + p.b, "wren  " + p.a} {
		if !strings.Contains(out, want) {
			t.Errorf("hug team ls outside every project lacks %q:\n%s", want, out)
		}
	}
}
