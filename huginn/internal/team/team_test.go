package team

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// rig is a fake pig: a script that appends its folder and arguments to a log
// (the build call, which runs it), and a recording Exec (the fork, which would
// replace the process).
type rig struct {
	t    *testing.T
	c    Config
	log  string
	out  *bytes.Buffer
	exec [][]string // each fork: pig, dir, then its args
	envs [][]string
}

func newRig(t *testing.T) *rig {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake pig is a shell script")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir()) // $PWD in the fake pig is the resolved path
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "pig.log")
	pig := filepath.Join(dir, "pig")
	// A build leaves the session file pig leaves: TS_ID.jsonl in a folder of the session root (s2fzxz).
	// The tests that set their own Env (PATH only) have no session dir variable and no mkdir on the PATH: the script falls back to its own folder and /bin/mkdir.
	mk := "S=\"${PIG_CODING_AGENT_SESSION_DIR:-" + filepath.Join(dir, "sessions") + "}\"; prev=; for a in \"$@\"; do [ \"$prev\" = --session-id ] && { d=\"$S/--build--\"; [ -n \"$FAKE_PIG_FLAT\" ] && d=\"$S\"; /bin/mkdir -p \"$d\"; : > \"$d/2030-01-02T03-04-00-000Z_$a.jsonl\"; }; prev=$a; done\n"
	script := "#!/bin/sh\n" + mk + "echo \"$PWD|$*\" | tr '\\n' ' ' >> '" + log + "'\necho >> '" + log + "'\n[ -n \"$FAKE_PIG_FAIL\" ] && { echo 'no such model' >&2; exit 1; }\nexit 0\n"
	if err := os.WriteFile(pig, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(dir, "work")
	os.MkdirAll(work, 0o755)
	r := &rig{t: t, log: log, out: &bytes.Buffer{}}
	r.c = Config{DataDir: filepath.Join(dir, "data"), Cwd: work, Board: filepath.Join(dir, "repo", ".git"), Pig: pig, Version: "v1.0.0", Name: "wren", Env: append(cleanEnv(), "PIG_CODING_AGENT_SESSION_DIR="+filepath.Join(dir, "sessions")), Out: r.out,
		Now: func() time.Time { return time.Date(2030, 1, 2, 3, 4, 0, 0, time.UTC) },
		// This test process plays a member's hug team run (k2kvm6): the live
		// files these tests write name it, or a pid that ran and ended.
		Procs: func() ([]Proc, error) {
			return []Proc{{Pid: os.Getpid(), Ppid: 1, Args: []string{"hug", "team", "run", "mechanic"}}}, nil
		},
		Exec: func(p string, args []string, d string, env []string) error {
			r.exec = append(r.exec, append([]string{p, d}, args...))
			r.envs = append(r.envs, env)
			return nil
		}}
	return r
}

// builds is each pig -p call the fake logged: its folder and arguments.
func (r *rig) builds() []string {
	b, _ := os.ReadFile(r.log)
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (r *rig) lastFork() []string { return r.exec[len(r.exec)-1] }

func (r *rig) write(name, text string) {
	r.t.Helper()
	p := filepath.Join(r.c.DataDir, "team", name)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func forkSession(r *rig) string {
	for i, a := range r.lastFork() {
		if a == "--fork" {
			return r.lastFork()[i+1]
		}
	}
	return ""
}

// check 1(a): no base: pig builds it (in the member's folder, from the texts),
// then the fork starts from it.
func TestForkBuildsMissingBaseThenForks(t *testing.T) {
	r := newRig(t)
	r.c.Task = "abc123"
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	b := r.builds()
	if len(b) != 1 || !strings.HasPrefix(b[0], r.c.BuildDir()+"|-p --no-extensions --no-mcp --session-id hug-base-engineer-") {
		t.Fatalf("builds: %q", b)
	}
	if !strings.Contains(b[0], "Your role: ENGINEER") || !strings.Contains(b[0], "The coordinator is the foreman") {
		t.Fatalf("the build did not carry the common and role texts: %q", b[0])
	}
	if len(r.exec) != 1 || forkSession(r) == "" || !strings.HasPrefix(forkSession(r), "hug-base-engineer-") {
		t.Fatalf("fork: %q", r.exec)
	}
	if !strings.Contains(b[0], "--session-id "+forkSession(r)+" ") {
		t.Fatalf("the fork is of %s, the base built was %q", forkSession(r), b[0])
	}
	f := strings.Join(r.lastFork(), " ")
	if !strings.Contains(f, "--name wren") || !strings.Contains(f, "Your task is abc123") || r.lastFork()[1] != r.c.Cwd {
		t.Fatalf("fork: %s", f)
	}
	if e := strings.Join(r.envs[0], "\n"); !strings.Contains(e, "HUG_USER=wren") || !strings.Contains(e, "HUG_TEAM_ROLE=engineer") {
		t.Fatalf("the fork does not run as HUG_USER=wren with HUG_TEAM_ROLE=engineer:\n%s", e)
	}
	fp, _ := r.c.Fingerprint("engineer")
	rec, ok := r.c.loadBase("engineer", fp)
	if !ok || rec.Session != forkSession(r) || rec.HugVersion != "v1.0.0" {
		t.Fatalf("record: %+v %v", rec, ok)
	}
	if !strings.Contains(r.out.String(), "no base yet") {
		t.Fatalf("said: %q", r.out.String())
	}
}

// 33320s check 1: the member's env carries the model it really runs on
// (the id without the provider) and its effort, whatever it believes.
func TestForkSetsHarnessModelAndEffort(t *testing.T) {
	r := newRig(t)
	r.c.Model, r.c.Thinking = "anthropic/claude-sonnet-5-5", "high"
	r.c.Env = append(r.c.Env, "HUG_MODEL=claude-opus-4-5", "HUG_EFFORT=low") // a stale parent's
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	var m, e []string
	for _, v := range r.envs[0] {
		if strings.HasPrefix(v, "HUG_MODEL=") {
			m = append(m, v)
		}
		if strings.HasPrefix(v, "HUG_EFFORT=") {
			e = append(e, v)
		}
	}
	if strings.Join(m, ",") != "HUG_MODEL=claude-sonnet-5-5" || strings.Join(e, ",") != "HUG_EFFORT=high" {
		t.Fatalf("env models %q efforts %q", m, e)
	}
}

// check 1(b): a current base is forked as it is: no build, the same session.
func TestForkUsesCurrentBase(t *testing.T) {
	r := newRig(t)
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	first := forkSession(r)
	r.out.Reset()
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.builds()) != 1 {
		t.Fatalf("the base was built again: %q", r.builds())
	}
	if forkSession(r) != first || len(r.exec) != 2 {
		t.Fatalf("second fork of %s, want %s", forkSession(r), first)
	}
	if !strings.Contains(r.out.String(), "base current: "+first) {
		t.Fatalf("said: %q", r.out.String())
	}
}

// check 1(c) and (d): each input of the base rebuilds it first, and the fork is
// of the new base: the role text, the common text (files in the data folder),
// the hug version, the model, the thinking level. AGENTS.md is not an input:
// forks read it live.
func TestEachInputRebuildsTheBase(t *testing.T) {
	changes := map[string]func(r *rig){
		"role text":   func(r *rig) { r.write("engineer.md", "Your role: ENGINEER, changed.") },
		"common text": func(r *rig) { r.write("common.md", "common, changed") },
		"hug version": func(r *rig) { r.c.Version = "v1.0.1" },
		"model":       func(r *rig) { r.c.Model = "other-model" },
		"thinking":    func(r *rig) { r.c.Thinking = "high" },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			if err := r.c.Fork("engineer"); err != nil {
				t.Fatal(err)
			}
			old := forkSession(r)
			change(r)
			r.out.Reset()
			if err := r.c.Fork("engineer"); err != nil {
				t.Fatal(err)
			}
			if len(r.builds()) != 2 {
				t.Fatalf("builds after changing the %s: %q", name, r.builds())
			}
			if forkSession(r) == old {
				t.Fatalf("the fork is still of the old base %s", old)
			}
			if !strings.Contains(r.out.String(), "no base yet for these inputs") {
				t.Fatalf("said: %q", r.out.String())
			}
		})
	}
}

func TestAgentsFileIsNotAnInput(t *testing.T) {
	r := newRig(t)
	os.WriteFile(filepath.Join(r.c.Cwd, "AGENTS.md"), []byte("one"), 0o644)
	r.c.Fork("architect")
	os.WriteFile(filepath.Join(r.c.Cwd, "AGENTS.md"), []byte("two"), 0o644)
	r.c.Fork("architect")
	if len(r.builds()) != 1 {
		t.Fatalf("a changed AGENTS.md rebuilt the base: %q", r.builds())
	}
}

// Base and fork get the same model and thinking level from the flags.
func TestModelAndThinkingReachBaseAndFork(t *testing.T) {
	r := newRig(t)
	r.c.Model, r.c.Thinking = "claude-sonnet-5-5", "medium"
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	want := "--model claude-sonnet-5-5 --thinking medium"
	if !strings.Contains(r.builds()[0], want) || !strings.Contains(strings.Join(r.lastFork(), " "), want) {
		t.Fatalf("build %q, fork %q, want %q in both", r.builds()[0], r.lastFork(), want)
	}
}

// The base holds nothing of the day: no instruction to read AGENTS.md or run
// the board's commands (their output would be frozen into the base); the
// fork's first message gives them.
func TestBaseCarriesNoStartOfDayCommands(t *testing.T) {
	r := newRig(t)
	r.c.Fork("engineer")
	for _, bad := range []string{"AGENTS.md", "hug task next", "hug msg inbox"} {
		if strings.Contains(r.builds()[0], bad) {
			t.Errorf("the base prompt contains %q", bad)
		}
	}
	f := strings.Join(r.lastFork(), " ")
	for _, want := range []string{"AGENTS.md", "hug task next --mine", "hug msg inbox"} {
		if !strings.Contains(f, want) {
			t.Errorf("the fork's first message lacks %q: %s", want, f)
		}
	}
}

// check 1(e): a failing build forks nothing, records nothing, and says how to see why.
func TestFailedBuildForksNothing(t *testing.T) {
	r := newRig(t)
	t.Setenv("FAKE_PIG_FAIL", "1")
	r.c.Env = os.Environ()
	err := r.c.Fork("engineer")
	if err == nil || !strings.Contains(err.Error(), "no such model") || !strings.Contains(err.Error(), "\nfix: run it yourself") {
		t.Fatalf("err = %v", err)
	}
	if len(r.exec) != 0 {
		t.Fatalf("forked after a failed build: %q", r.exec)
	}
	if fp, _ := r.c.Fingerprint("engineer"); fp == "" {
		t.Fatal("no fingerprint")
	}
	if fp, _ := r.c.Fingerprint("engineer"); func() bool { _, ok := r.c.loadBase("engineer", fp); return ok }() {
		t.Fatal("a base was recorded for a failed build")
	}
}

// check 1(f): refusals each end with a fix: line.
func TestForkRefusals(t *testing.T) {
	r := newRig(t)
	for name, tc := range map[string]struct {
		role string
		cfg  func(*Config)
		want string
	}{
		"unknown role": {"janitor", func(*Config) {}, "unknown role janitor"},
		"no name":      {"engineer", func(c *Config) { c.Name = "" }, "no member name"},
		"no pig":       {"engineer", func(c *Config) { c.Pig = "" }, "pig is not on PATH"},
	} {
		c := r.c
		tc.cfg(&c)
		err := c.Fork(tc.role)
		if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "\nfix: ") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if len(r.exec) != 0 || len(r.builds()) != 0 {
		t.Fatal("a refusal ran pig")
	}
}

// Main parses the flags and refuses a missing role, with a fix: line.
func TestMainFlags(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Main([]string{"fork"}, "v", &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "fork needs a ROLE") || !strings.Contains(errOut.String(), "fix: ") {
		t.Fatalf("exit %d: %q", code, errOut.String())
	}
	errOut.Reset()
	if code := Main([]string{"fork", "engineer", "--bogus"}, "v", &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "fix: hug team help") {
		t.Fatalf("exit %d: %q", code, errOut.String())
	}
	errOut.Reset()
	if code := Main([]string{"fork", "engineer", "--model"}, "v", &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "--model needs a value") {
		t.Fatalf("exit %d: %q", code, errOut.String())
	}
	out.Reset()
	if code := Main([]string{"help"}, "v", &out, &errOut); code != 0 || !strings.Contains(out.String(), "hug team fork ROLE") {
		t.Fatalf("help: %d %q", code, out.String())
	}
}

// M1 (finch): a base is found by its fingerprint. Model A, model B, model A
// again: two builds, and the third fork is of A's session.
func TestBaseIsFoundByItsFingerprint(t *testing.T) {
	r := newRig(t)
	var sessions []string
	for _, m := range []string{"opus", "sonnet", "opus"} {
		r.c.Model = m
		if err := r.c.Fork("engineer"); err != nil {
			t.Fatal(err)
		}
		sessions = append(sessions, forkSession(r))
	}
	if n := len(r.builds()); n != 2 {
		t.Fatalf("%d builds, want 2 (opus, sonnet; the second opus finds its base):\n%q", n, r.builds())
	}
	if sessions[0] != sessions[2] || sessions[0] == sessions[1] {
		t.Fatalf("sessions %q", sessions)
	}
}

// M1: two members in different worktrees share one base, built in one folder
// hug owns.
func TestBaseIsBuiltInOneFolderForAllMembers(t *testing.T) {
	r := newRig(t)
	other := filepath.Join(filepath.Dir(r.c.Cwd), "other")
	os.MkdirAll(other, 0o755)
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	r.c.Cwd, r.c.Name = other, "lark"
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	b := r.builds()
	if len(b) != 1 || !strings.HasPrefix(b[0], r.c.BuildDir()+"|") {
		t.Fatalf("builds %q, want one, in %s", b, r.c.BuildDir())
	}
	if r.lastFork()[1] != other {
		t.Fatalf("the fork ran in %s, want %s", r.lastFork()[1], other)
	}
}

// M2: a --cwd that is not a folder is refused before anything is built, with a
// fix that can work.
func TestForkRefusesAMissingCwd(t *testing.T) {
	r := newRig(t)
	r.c.Cwd = filepath.Join(r.c.Cwd, "nowhere")
	err := r.c.Fork("mechanic")
	if err == nil || !strings.Contains(err.Error(), "is not a folder") || !strings.Contains(err.Error(), "\nfix: hug team fork mechanic --cwd an-existing-worktree") {
		t.Fatalf("err = %v", err)
	}
	if len(r.builds()) != 0 || len(r.exec) != 0 {
		t.Fatal("pig ran")
	}
}

// G9 (finch): an override file that cannot be read is refused, never replaced
// silently by the built-in text.
func TestUnreadableOverrideIsRefused(t *testing.T) {
	r := newRig(t)
	os.MkdirAll(filepath.Join(r.c.DataDir, "team", "common.md"), 0o755) // a folder: not readable as a file
	err := r.c.Fork("engineer")
	if err == nil || !strings.Contains(err.Error(), "cannot read") || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("err = %v", err)
	}
	if len(r.builds()) != 0 || len(r.exec) != 0 {
		t.Fatal("pig ran")
	}
}

// finch's 2sc95z survivors (N3, N6, N8) and snn616's R11.

// N3: a file as --cwd is refused like a missing path.
func TestForkRefusesAFileAsCwd(t *testing.T) {
	r := newRig(t)
	f := filepath.Join(r.c.Cwd, "afile")
	os.WriteFile(f, []byte("x"), 0o644)
	r.c.Cwd = f
	err := r.c.Fork("mechanic")
	if err == nil || !strings.Contains(err.Error(), "is not a folder") || !strings.Contains(err.Error(), "\nfix: hug team fork mechanic --cwd an-existing-worktree") {
		t.Fatalf("err = %v", err)
	}
	if len(r.builds()) != 0 || len(r.exec) != 0 {
		t.Fatal("pig ran")
	}
}

// N6: the failed build's fix line runs the build in the build folder, not the member's.
func TestFailedBuildFixNamesTheBuildFolder(t *testing.T) {
	r := newRig(t)
	t.Setenv("FAKE_PIG_FAIL", "1")
	r.c.Env = os.Environ()
	err := r.c.Fork("engineer")
	if err == nil || !strings.Contains(err.Error(), "\nfix: run it yourself to see why: cd "+r.c.BuildDir()+" && "+r.c.Pig+" -p --no-extensions --no-mcp --session-id hug-base-engineer-") {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(err.Error(), "cd "+r.c.Cwd+" ") {
		t.Fatalf("the fix names the member's folder: %v", err)
	}
}

// N8: an unreadable ROLE.md is refused, not replaced by the built-in text.
func TestUnreadableRoleTextIsRefused(t *testing.T) {
	r := newRig(t)
	os.MkdirAll(filepath.Join(r.c.DataDir, "team", "engineer.md"), 0o755) // a folder: not readable as a file
	err := r.c.Fork("engineer")
	if err == nil || !strings.Contains(err.Error(), "cannot read") || !strings.Contains(err.Error(), "engineer.md") || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("err = %v", err)
	}
	if len(r.builds()) != 0 || len(r.exec) != 0 {
		t.Fatal("pig ran")
	}
}

// R11: a plain hug team fork never gets HUG_TEAM_RESTART (a session without it
// is never shut down by hug); only hug team run sets it.
func TestPlainForkHasNoRestartMarker(t *testing.T) {
	r := newRig(t)
	r.c.Env = []string{"PATH=/usr/bin"}
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if e := strings.Join(r.envs[0], "\n"); strings.Contains(e, "HUG_TEAM_RESTART") || strings.Contains(e, "HUG_TEAM_BOARD") {
		t.Fatalf("a plain fork got HUG_TEAM_RESTART or HUG_TEAM_BOARD:\n%s", e)
	}
}

// S2 (finch): a member that ran done and went on in the same run is ended inside its
// next task; the fresh session must take that doing task up, not only a queued one.
func TestRestartMessageContinuesADoingTask(t *testing.T) {
	m := startMessage("wren", "engineer", "", "", "", "", "", true, false)
	if !strings.Contains(m, "If you already hold a doing task") || !strings.Contains(m, "go on with it") {
		t.Fatalf("restart message: %s", m)
	}
}

// cleanEnv is the environment without HUG_TEAM_* and HUG_USER: a test run from
// inside a hug team run must not see that run's marker or board.
func cleanEnv() []string {
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "HUG_TEAM_") || strings.HasPrefix(e, "HUG_USER=") {
			continue
		}
		env = append(env, e)
	}
	return env
}

// z5v6fs: a fork installs the PiG extension of this hug when the installed
// one is stale, before pig starts, and says so in one line; a current one
// says nothing; a failed install is said with a fix and the member still starts.
func TestForkInstallsAStalePigExtensionBeforeExec(t *testing.T) {
	r := newRig(t)
	var order []string
	r.c.InstallPigExt = func() (bool, error) { order = append(order, "install"); return true, nil }
	exec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		order = append(order, "exec")
		return exec(p, a, d, env)
	}
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(order, ",") != "install,exec" {
		t.Fatalf("order %v, want install then exec", order)
	}
	if n := strings.Count(r.out.String(), "hug team: installed the PiG extension of v1.0.0\n"); n != 1 {
		t.Fatalf("output has the install line %d times, want 1:\n%s", n, r.out)
	}
}

func TestForkWithACurrentPigExtensionSaysNothing(t *testing.T) {
	r := newRig(t)
	r.c.InstallPigExt = func() (bool, error) { return false, nil }
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.out.String(), "PiG extension") {
		t.Fatalf("a current extension was mentioned:\n%s", r.out)
	}
}

func TestForkWithAFailedPigExtensionInstallStillStartsWithAFix(t *testing.T) {
	r := newRig(t)
	r.c.InstallPigExt = func() (bool, error) { return false, os.ErrPermission }
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 || !strings.Contains(r.out.String(), "fix: hug apps install\n") {
		t.Fatalf("forks %d, output:\n%s", len(r.exec), r.out)
	}
}

// s2fzxz: a record that matches but whose pig session file is gone is a base
// that is not there: the fork builds it again and says so.
func sessionFile(t *testing.T, r *rig, session string) string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(r.sessions(), "*", "*_"+session+".jsonl"))
	flat, _ := filepath.Glob(filepath.Join(r.sessions(), "*_"+session+".jsonl"))
	m = append(m, flat...)
	if len(m) != 1 {
		t.Fatalf("session files of %s: %q", session, m)
	}
	return m[0]
}

func (r *rig) sessions() string {
	for _, e := range r.c.Env {
		if v, ok := strings.CutPrefix(e, "PIG_CODING_AGENT_SESSION_DIR="); ok {
			return v
		}
	}
	return ""
}

func TestGoneBaseSessionIsBuiltAgain(t *testing.T) {
	r := newRig(t)
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	session := forkSession(r)
	if err := os.Remove(sessionFile(t, r, session)); err != nil { // the step that changes something: pig's file is gone
		t.Fatal(err)
	}
	r.out.Reset()
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.builds()) != 2 {
		t.Fatalf("builds after the session file was deleted: %q, want 2", r.builds())
	}
	if forkSession(r) != session || len(r.exec) != 2 {
		t.Fatalf("second fork of %s, want %s of the rebuilt base", forkSession(r), session)
	}
	sessionFile(t, r, session) // the build made it again
	if !strings.Contains(r.out.String(), "base session "+session+" is gone") {
		t.Fatalf("said: %q", r.out.String())
	}
	r.out.Reset()
	if err := r.c.Fork("mechanic"); err != nil { // now present again: no third build
		t.Fatal(err)
	}
	if len(r.builds()) != 2 {
		t.Fatalf("a present session was built again: %q", r.builds())
	}
}

// When hug cannot tell where pig keeps sessions, the base is not gone: the
// fork goes ahead and the output says what hug looked at.
func TestBaseIsNotGoneWhenHugCannotTell(t *testing.T) {
	for name, prep := range map[string]func(r *rig, agent string){
		"session root missing": func(r *rig, agent string) { os.RemoveAll(r.sessions()) },
		"sessionDir in settings": func(r *rig, agent string) {
			r.c.Env = append(cleanEnv(), "PIG_CODING_AGENT_DIR="+agent)
			os.MkdirAll(filepath.Join(agent, "sessions"), 0o755) // a folder is there: only the setting says pig keeps them elsewhere
			os.WriteFile(filepath.Join(agent, "settings.json"), []byte(`{"sessionDir": "/elsewhere"}`), 0o644)
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			if err := r.c.Fork("mechanic"); err != nil {
				t.Fatal(err)
			}
			session := forkSession(r)
			os.Remove(sessionFile(t, r, session))
			prep(r, filepath.Join(t.TempDir(), "agent"))
			r.out.Reset()
			if err := r.c.Fork("mechanic"); err != nil {
				t.Fatal(err)
			}
			if len(r.builds()) != 1 || forkSession(r) != session {
				t.Fatalf("built again though hug cannot tell: %q", r.builds())
			}
			if strings.Contains(r.out.String(), "is gone") {
				t.Fatalf("said gone: %q", r.out.String())
			}
		})
	}
}

// Where pig keeps sessions, in pig's own order: the session dir variable, then
// the agent dir's sessions folder.
func TestSessionRootFollowsPigsEnvironment(t *testing.T) {
	agent := filepath.Join(t.TempDir(), "agent")
	if got, ok := sessionRoot([]string{"PIG_CODING_AGENT_DIR=" + agent}); !ok || got != filepath.Join(agent, "sessions") {
		t.Fatalf("agent dir: %q %v", got, ok)
	}
	if got, ok := sessionRoot([]string{"PIG_CODING_AGENT_DIR=" + agent, "PIG_CODING_AGENT_SESSION_DIR=/s"}); !ok || got != "/s" {
		t.Fatalf("session dir: %q %v", got, ok)
	}
}

// With a session dir set (variable or --session-dir) pig puts the files
// straight in it, not in a folder per project; measured with pig: a fork of
// a base in that folder is found, one in a folder below it is not. A glob
// that looks one level down only would call every base gone.
func TestBaseSessionStraightInTheSessionDirIsNotGone(t *testing.T) {
	r := newRig(t)
	r.c.Env = append(r.c.Env, "FAKE_PIG_FLAT=1")
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	session := forkSession(r)
	flat, _ := filepath.Glob(filepath.Join(r.sessions(), "*_"+session+".jsonl"))
	if len(flat) != 1 {
		t.Fatalf("the fake pig did not put the file straight in the session dir: %q", flat)
	}
	r.out.Reset()
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.builds()) != 1 || strings.Contains(r.out.String(), "is gone") {
		t.Fatalf("a present base was built again: %q, said %q", r.builds(), r.out.String())
	}
	if err := os.Remove(flat[0]); err != nil { // the step that changes something
		t.Fatal(err)
	}
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.builds()) != 2 {
		t.Fatalf("a gone base was not built again: %q", r.builds())
	}
}

// qdxpch: a forked member is only itself. The caller's HUG_USER and HUG_TEAM_*
// (here a foreman's) never reach the member; its own are the only ones.
func TestForkEnvHoldsOneHugUserAndNoCallerTeamVariables(t *testing.T) {
	r := newRig(t)
	r.c.Env = append(r.c.Env, "HUG_USER=crab", "HUG_TEAM_ROLE=foreman", "HUG_TEAM_RESTART=/caller/marker", "HUG_TEAM_BOARD=/caller/board")
	if err := r.c.Fork("engineer"); err != nil {
		t.Fatal(err)
	}
	var users, roles, leaked []string
	for _, e := range r.envs[len(r.envs)-1] {
		switch {
		case strings.HasPrefix(e, "HUG_USER="):
			users = append(users, e)
		case strings.HasPrefix(e, "HUG_TEAM_ROLE="):
			roles = append(roles, e)
		case strings.HasPrefix(e, "HUG_TEAM_RESTART=") || strings.HasPrefix(e, "HUG_TEAM_BOARD="):
			leaked = append(leaked, e)
		}
	}
	if len(users) != 1 || users[0] != "HUG_USER=wren" {
		t.Fatalf("HUG_USER entries %q, want exactly HUG_USER=wren", users)
	}
	if len(roles) != 1 || roles[0] != "HUG_TEAM_ROLE=engineer" {
		t.Fatalf("HUG_TEAM_ROLE entries %q, want exactly HUG_TEAM_ROLE=engineer", roles)
	}
	if len(leaked) != 0 {
		t.Fatalf("the caller's team variables reached the member: %q", leaked)
	}
}
