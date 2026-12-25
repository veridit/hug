package team

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// seidRig puts Seid's real .hug/team (testdata/seid, copied from seid-lang) in
// a project folder; the member's worktree is a folder inside it.
func seidRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	proj := filepath.Join(filepath.Dir(r.c.Cwd), "seid-lang")
	dst := filepath.Join(proj, ".hug", "team")
	os.MkdirAll(dst, 0o755)
	ents, err := os.ReadDir("testdata/seid")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		b, _ := os.ReadFile(filepath.Join("testdata/seid", e.Name()))
		os.WriteFile(filepath.Join(dst, e.Name()), b, 0o644)
	}
	r.c.Cwd = filepath.Join(proj, "wt")
	os.MkdirAll(r.c.Cwd, 0o755)
	r.c.Name = ""
	return r
}

// a4zj2d P1: a project's role text, without its front matter, makes the base;
// the front matter is the role's model and thinking.
func TestProjectRoleTextAndFrontMatter(t *testing.T) {
	r := seidRig(t)
	r.c.Name = "heron"
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	b := r.builds()
	if len(b) != 1 || !strings.Contains(b[0], "Role: OCaml engineer (Seid compiler)") {
		t.Fatalf("the build lacks Seid's engineer text: %q", b)
	}
	if strings.Contains(b[0], "model: anthropic") || strings.Contains(b[0], "---\nthinking") {
		t.Fatalf("front matter reached the base: %q", b[0])
	}
	if strings.Contains(b[0], "Your role: ENGINEER") {
		t.Fatalf("hug's built-in text was used over the project's: %q", b[0])
	}
	for _, s := range []string{b[0], strings.Join(r.lastFork(), " ")} {
		if !strings.Contains(s, "--model anthropic/claude-opus-5-5") || !strings.Contains(s, "--thinking high") {
			t.Fatalf("model/thinking from the front matter missing: %q", s)
		}
	}
}

// A role only the project has is a valid role.
func TestProjectOnlyRole(t *testing.T) {
	r := seidRig(t)
	r.c.Name = "kestrel"
	if err := r.c.Fork("integrator"); err != nil {
		t.Fatal(err)
	}
	if b := r.builds(); len(b) != 1 || !strings.Contains(b[0], "hug-base-integrator-") {
		t.Fatalf("builds: %q", b)
	}
}

// repo .hug/team beats DATA/team beats built-in, per file.
func TestRepoBeatsDataBeatsBuiltIn(t *testing.T) {
	r := newRig(t)
	r.write("engineer.md", "DATA ENGINEER TEXT")
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if b := r.builds(); !strings.Contains(b[0], "DATA ENGINEER TEXT") || !strings.Contains(b[0], "The coordinator is the foreman") {
		t.Fatalf("DATA text and built-in common expected: %q", b[0])
	}
	proj := filepath.Join(r.c.Cwd, ".hug", "team")
	os.MkdirAll(proj, 0o755)
	os.WriteFile(filepath.Join(proj, "engineer.md"), []byte("REPO ENGINEER TEXT"), 0o644)
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if b := r.builds(); len(b) != 2 || !strings.Contains(b[1], "REPO ENGINEER TEXT") || strings.Contains(b[1], "DATA ENGINEER TEXT") {
		t.Fatalf("repo text must win: %q", b)
	}
}

// The folder is found walking up from --cwd.
func TestProjectFolderFoundFromASubfolder(t *testing.T) {
	r := seidRig(t)
	r.c.Cwd = filepath.Join(r.c.Cwd, "deep", "er")
	os.MkdirAll(r.c.Cwd, 0o755)
	r.c.Name = "heron"
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if b := r.builds(); !strings.Contains(b[0], "OCaml engineer") {
		t.Fatalf("%q", b)
	}
}

// a4zj2d P2: hug team fork NAME looks the member up.
func TestMemberLookup(t *testing.T) {
	r := seidRig(t)
	if err := r.c.Fork("marten"); err != nil {
		t.Fatal(err)
	}
	f := strings.Join(r.lastFork(), " ")
	if !strings.Contains(f, "--name marten") || !strings.Contains(r.builds()[0], "hug-base-seid-engineer-") {
		t.Fatalf("marten is a seid-engineer: build %q fork %s", r.builds(), f)
	}
	if e := strings.Join(r.envs[0], "\n"); !strings.Contains(e, "HUG_USER=marten") || !strings.Contains(e, "HUG_TEAM_ROLE=seid-engineer") {
		t.Fatalf("env:\n%s", e)
	}
}

func TestMemberModelAndThinkingOnBaseAndFork(t *testing.T) {
	r := seidRig(t)
	if err := r.c.Fork("kimi"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{r.builds()[0], strings.Join(r.lastFork(), " ")} {
		if !strings.Contains(s, "--model kimi-coding/k3.1-pro") || !strings.Contains(s, "--thinking high") || strings.Contains(s, "claude-opus") {
			t.Fatalf("kimi's model and thinking must reach base and fork: %q", s)
		}
	}
}

func TestMemberModelFlagWins(t *testing.T) {
	r := seidRig(t)
	r.c.Model = "x/y"
	if err := r.c.Fork("kimi"); err != nil {
		t.Fatal(err)
	}
	if s := strings.Join(r.lastFork(), " "); !strings.Contains(s, "--model x/y") || strings.Contains(s, "kimi-coding") {
		t.Fatalf("flag must win: %s", s)
	}
}

func TestMemberThinkingBeatsRoleFrontMatter(t *testing.T) {
	r := seidRig(t) // lynx: role reviewer, member thinking medium
	if err := r.c.Fork("lynx"); err != nil {
		t.Fatal(err)
	}
	if s := strings.Join(r.lastFork(), " "); !strings.Contains(s, "--thinking medium") {
		t.Fatalf("%s", s)
	}
}

func TestUnknownMemberRefusedWithTheMembers(t *testing.T) {
	r := seidRig(t)
	err := r.c.Fork("sparrow")
	if err == nil || !strings.Contains(err.Error(), "sparrow") || !strings.Contains(err.Error(), "members in .hug/team/members.json: ") ||
		!strings.Contains(err.Error(), "heron") || !strings.Contains(err.Error(), "kimi") {
		t.Fatalf("err = %v", err)
	}
	if len(r.exec) != 0 || len(r.builds()) != 0 {
		t.Fatal("a refusal ran pig")
	}
}

func TestOtherHarnessRefused(t *testing.T) {
	r := seidRig(t)
	p := filepath.Join(filepath.Dir(r.c.Cwd), ".hug", "team", "members.json")
	b, _ := os.ReadFile(p)
	b = []byte(strings.Replace(string(b), `"model": "google/gemini-4-carbon",`, `"model": "google/gemini-4-carbon", "harness": "agy",`, 1))
	os.WriteFile(p, b, 0o644)
	err := r.c.Fork("antigravity")
	if err == nil || !strings.Contains(err.Error(), "agy") || !strings.Contains(err.Error(), "\nfix: start it in its own harness") {
		t.Fatalf("err = %v", err)
	}
	if len(r.exec) != 0 || len(r.builds()) != 0 {
		t.Fatal("a refusal ran pig")
	}
}

// a4zj2d P3: a project with a common.md starts its members from the project's
// files, not hug's tasks.
func TestProjectStartMessage(t *testing.T) {
	r := seidRig(t)
	r.c.Task = "T-1"
	if err := r.c.Fork("heron"); err != nil {
		t.Fatal(err)
	}
	f := strings.Join(r.lastFork(), " ")
	if !strings.Contains(f, "You are heron, the engineer.") || !strings.Contains(f, "Start of every session") || !strings.Contains(f, "T-1") {
		t.Fatalf("%s", f)
	}
	if strings.Contains(f, "hug task next") {
		t.Fatalf("a project's start message must not name hug tasks: %s", f)
	}
}

// a4zj2d P4: the fork runs with HUG_TEAM_PROJECT, the project's name.
func TestForkSetsTeamProject(t *testing.T) {
	r := seidRig(t)
	if err := r.c.Fork("heron"); err != nil {
		t.Fatal(err)
	}
	if e := strings.Join(r.envs[0], "\n"); !strings.Contains(e, "HUG_TEAM_PROJECT=seid-lang\n") && !strings.HasSuffix(e, "HUG_TEAM_PROJECT=seid-lang") {
		t.Fatalf("env lacks HUG_TEAM_PROJECT=seid-lang:\n%s", e)
	}
	r2 := newRig(t)
	if err := r2.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if e := strings.Join(r2.envs[0], "\n"); strings.Contains(e, "HUG_TEAM_PROJECT=") {
		t.Fatalf("a folder without .hug/team has no project: %s", e)
	}
}

// A linked worktree carrying .hug/team names the repository, not itself: the
// gitdir's repository folder differs from the worktree folder here.
func TestProjectNameOfAWorktree(t *testing.T) {
	r := seidRig(t)
	proj := filepath.Dir(r.c.Cwd)
	os.WriteFile(filepath.Join(proj, ".git"), []byte("gitdir: /x/realrepo/.git/worktrees/wt-foo\n"), 0o644)
	if got := projectName(ProjectDir(r.c.Cwd)); got != "realrepo" {
		t.Fatalf("projectName = %q, want realrepo (the worktree folder is %s)", got, filepath.Base(proj))
	}
}

func envOf(e []string, k string) []string {
	var v []string
	for _, s := range e {
		if strings.HasPrefix(s, k+"=") {
			v = append(v, s)
		}
	}
	return v
}

func (r *rig) setMembers(json string) {
	r.t.Helper()
	p := filepath.Join(filepath.Dir(r.c.Cwd), ".hug", "team", "members.json")
	if err := os.WriteFile(p, []byte(json), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// finch MUST 1: the caller's HUG_TEAM_PROJECT never reaches a member; Fork
// decides it.
func TestForkDecidesTeamProjectItself(t *testing.T) {
	r := newRig(t)
	r.c.Env = append(r.c.Env, "HUG_TEAM_PROJECT=other")
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if got := envOf(r.envs[0], "HUG_TEAM_PROJECT"); len(got) != 0 {
		t.Fatalf("a folder without .hug/team has no project, the fork carries %v", got)
	}
	r = seidRig(t)
	r.c.Env = append(r.c.Env, "HUG_TEAM_PROJECT=other")
	if err := r.c.Fork("heron"); err != nil {
		t.Fatal(err)
	}
	if got := envOf(r.envs[0], "HUG_TEAM_PROJECT"); len(got) != 1 || got[0] != "HUG_TEAM_PROJECT=seid-lang" {
		t.Fatalf("env %v, want exactly HUG_TEAM_PROJECT=seid-lang", got)
	}
}

// finch MUST 3: hug team run NAME starts the member, with its model.
func TestRunStartsTheMember(t *testing.T) {
	r := seidRig(t)
	if err := r.c.Run("kimi"); err != nil {
		t.Fatal(err)
	}
	f := strings.Join(r.lastFork(), " ")
	if !strings.Contains(f, "--name kimi") || !strings.Contains(f, "--model kimi-coding/k3.1-pro") {
		t.Fatalf("run kimi forked %s", f)
	}
}

// finch M8/M8b: a project's restart sentence only on the restart.
func TestProjectRunRestartMessage(t *testing.T) {
	r := seidRig(t)
	r.c.Task = "T-1"
	calls := 0
	rec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		rec(p, a, d, env)
		if calls++; calls == 1 {
			endsTask(t, env, "T-1")
		}
		return nil
	}
	if err := r.c.Run("heron"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 2 {
		t.Fatalf("%d forks, want 2", len(r.exec))
	}
	first, second := strings.Join(r.exec[0], " "), strings.Join(r.exec[1], " ")
	const s = "The task you finished is over"
	if strings.Contains(first, s) || !strings.Contains(first, "Your task: T-1") {
		t.Fatalf("first fork: %s", first)
	}
	if !strings.Contains(second, s) || strings.Contains(second, "Your task:") {
		t.Fatalf("second fork: %s", second)
	}
}

// finch M1: a role name never leaves .hug/team.
func TestRoleNameCannotLeaveTheTeamFolder(t *testing.T) {
	r := seidRig(t)
	os.WriteFile(filepath.Join(filepath.Dir(r.c.Cwd), ".hug", "outside.md"), []byte("outside"), 0o644)
	if err := r.c.Fork("../outside"); err == nil || len(r.exec) != 0 {
		t.Fatalf("err %v forks %d: a role named ../outside was read", err, len(r.exec))
	}
	r.setMembers(`{"x": {"role": "../outside"}}`)
	if err := r.c.Fork("x"); err == nil || !strings.Contains(err.Error(), "has no text") {
		t.Fatalf("err %v", err)
	}
}

// finch M11, M13, M17.
func TestMembersFileRules(t *testing.T) {
	r := seidRig(t)
	r.setMembers(`{"a": {"role": "ghost"}}`)
	if err := r.c.Fork("a"); err == nil || !strings.Contains(err.Error(), "has no text") {
		t.Fatalf("a role with no text: %v", err)
	}
	r = seidRig(t)
	r.setMembers(`{"p": {"role": "engineer", "harness": "pig"}, "q": {"role": "engineer", "harness": "PIG"}}`)
	for _, n := range []string{"p", "q"} {
		if err := r.c.Fork(n); err != nil {
			t.Fatalf("harness pig, any case, is pig: %s: %v", n, err)
		}
	}
	r = seidRig(t)
	r.setMembers(`{`)
	if err := r.c.Fork("heron"); err == nil || !strings.Contains(err.Error(), "is not valid") || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("invalid members.json: %v", err)
	}
}

// finch M25: a project without its own common.md starts like hug's own team.
func TestProjectWithoutCommonKeepsHugStartMessage(t *testing.T) {
	r := seidRig(t)
	os.Remove(filepath.Join(filepath.Dir(r.c.Cwd), ".hug", "team", "common.md"))
	if err := r.c.Fork("heron"); err != nil {
		t.Fatal(err)
	}
	if f := strings.Join(r.lastFork(), " "); !strings.Contains(f, "hug task next") {
		t.Fatalf("%s", f)
	}
}

// finch M12, M23, M24, S3.
func TestFrontMatter(t *testing.T) {
	for _, c := range []struct{ in, model, thinking, text string }{
		{"---\nmodel: x\n---", "x", "", ""},
		{"---\r\nmodel: \"a/b\"\r\nthinking: 'high'\r\n---\r\ntext", "a/b", "high", "text"},
		{"---\nmodel: m\n---\n\nBody\n", "m", "", "Body\n"},
		{"no front matter", "", "", "no front matter"},
		// a role text that opens with a rule is text, not front matter
		{"---\n# Role: engineer\nNever push main: ask crab.\n\n---\n\nRest.\n", "", "", "---\n# Role: engineer\nNever push main: ask crab.\n\n---\n\nRest.\n"},
	} {
		m, th, txt := frontMatter(c.in)
		if m != c.model || th != c.thinking || txt != c.text {
			t.Errorf("frontMatter(%q) = %q %q %q, want %q %q %q", c.in, m, th, txt, c.model, c.thinking, c.text)
		}
	}
}

// finch S2: the walk up stops at the repository: a nested repo does not take
// its parent's team.
func TestProjectWalkStopsAtTheRepository(t *testing.T) {
	r := seidRig(t)
	other := filepath.Join(filepath.Dir(r.c.Cwd), "vendor", "other-repo")
	os.MkdirAll(filepath.Join(other, ".git"), 0o755)
	if got := ProjectDir(other); got != "" {
		t.Fatalf("ProjectDir = %q, want none: other-repo has its own .git", got)
	}
	if got := ProjectDir(r.c.Cwd); got == "" {
		t.Fatal("the project's own folder lost its team")
	}
}

// finch S4: fix lines name what exists.
func TestUnknownRoleNamesTheRoles(t *testing.T) {
	r := seidRig(t)
	err := r.c.Fork("integrater")
	if err == nil || !strings.Contains(err.Error(), "integrator") || !strings.Contains(err.Error(), "heron") {
		t.Fatalf("the fix names neither the project's roles nor its members: %v", err)
	}
}
