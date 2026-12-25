package msg

import (
	"strconv"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/agents"
)

// ykxvxk: hug msg run by an agent of Claude Code or Codex is never sent as the
// person at the terminal (the OS user). hug recognises such an agent by a
// process above it whose executable name is exactly "claude" or "codex"; a
// name that merely contains the word, or a claude that is not above hug msg,
// is no agent. (Facts: note on ykxvxk; not proven on a live session.)

// above makes pid a process of the given executable name, started by a
// terminal's shell, and returns a hug msg parent below it: shell -> name ->
// (tool shell). The chain has no jcode daemon, agy or pig.
func (w *world) above(name string) int {
	w.t.Helper()
	agent := w.newPID()
	w.procNames[agent] = name
	shell := w.newPID() // the tool's bash
	w.parents[shell] = agent
	return shell
}

func TestClaudeAndCodexAreNeverThePerson(t *testing.T) {
	w := newWorld(t)
	for _, tc := range []struct{ app, proc string }{{"Claude Code", "claude"}, {"Codex", "codex"}} {
		for _, env := range []map[string]string{
			{"USER": "jhf"},
			{"USER": "jhf", "CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "6d501801-e3ad-46ff-bc39-3682480a2833"},
			{"USER": "jhf", "CODEX_THREAD_ID": "019b0000-0000-7000-8000-000000000042"},
		} {
			r, code, out := w.runAs(w.above(tc.proc), w.repoB, env, "send", "alice", "x")
			if code == 0 || str(r, "from", "name") == "jhf" || str(r, "from", "harness") == "terminal" {
				t.Errorf("%s (%s above hug msg, env %v): sent as the person, want refused (exit %d)\n%s", tc.app, tc.proc, env, code, out)
				continue
			}
			// The refusal says why and names a fix that runs (hug msg ... or msg_...).
			refusedFix(t, r, code, out, "does not know")
			if f := str(r, "fix"); !strings.Contains(f, "hug mem install "+tc.proc) {
				t.Errorf("%s: fix %q, want it to name hug mem install %s", tc.app, f, tc.proc)
			}
		}
	}
	noneFiled(t, w)
}

// The opposite: a person at a terminal, hug's own senders and look-alikes are
// not agents. The name is matched exactly, not as a word in a path or a name.
func TestNoClaudeOrCodexAboveIsThePerson(t *testing.T) {
	w := newWorld(t)
	env := map[string]string{"USER": "jhf"}
	for _, tc := range []struct{ what, proc string }{
		{"a terminal's shell", ""},
		{"hug itself (land, hooks, the TUI)", "hug"},
		{"claudette", "claudette"},
		{"a wrapper with the word", "my-claude-wrapper"},
		{"codex-helper", "codex-helper"},
		{"an editor in a folder named claude", "vim"},
		{"upper case", "Claude"},
	} {
		var shell int
		if tc.proc == "" {
			shell = w.newPID()
		} else {
			shell = w.above(tc.proc)
		}
		r, code, out := w.runAs(shell, w.repoB, env, "send", "alice", "x")
		if code != 0 || str(r, "from", "harness") != "terminal" || str(r, "from", "name") != "jhf" {
			t.Errorf("%s: want sent as jhf at a terminal, exit %d\n%s", tc.what, code, out)
		}
	}
	// A claude that runs but is not above hug msg changes nothing.
	other := w.newPID()
	w.procNames[other] = "claude"
	r, code, out := w.runAs(w.newPID(), w.repoB, env, "send", "alice", "x")
	if code != 0 || str(r, "from", "name") != "jhf" {
		t.Errorf("a claude that is not above hug msg: want sent as jhf, exit %d\n%s", code, out)
	}
}

// ---- step 2: the hook records the session, hug msg verifies it ----

// ccSession is a Claude Code or Codex session: its process (a fake pid that
// runs), and the variable its tool shell carries.
type ccSession struct {
	w       *world
	app     string // "claude" or "codex"
	id      string
	pid     int
	folder  string
	envName string
}

func (w *world) ccSession(app, folder string) *ccSession {
	w.t.Helper()
	s := &ccSession{w: w, app: app, folder: folder, pid: w.newPID(), id: "019b0000-0000-7000-8000-" + strings.Repeat("c", 12)}
	s.envName = map[string]string{"claude": "CLAUDE_CODE_SESSION_ID", "codex": "CODEX_THREAD_ID"}[app]
	w.procNames[s.pid] = app
	w.running[s.pid] = true
	return s
}

func (s *ccSession) env() map[string]string {
	m := map[string]string{"USER": "jhf", s.envName: s.id}
	if s.app == "claude" {
		m["CLAUDECODE"] = "1"
		m["CLAUDE_PID"] = strconv.Itoa(s.pid)
	}
	return m
}

// hook is the session's hook: it runs below the session's process.
func (s *ccSession) hook() (name, told string, err error) {
	s.w.t.Helper()
	return s.w.hookEnv(s.pid).EnsureAgentSession(s.app, s.id, s.pid, s.folder)
}

// shellBelow is a tool shell started by the session.
func (s *ccSession) shellBelow() int {
	sh := s.w.newPID()
	s.w.parents[sh] = s.pid
	return sh
}

func (s *ccSession) send() (map[string]any, int, string) {
	s.w.t.Helper()
	return s.w.runAs(s.shellBelow(), s.folder, s.env(), "send", "alice", "x")
}

// hookEnv is hug as the session's hook runs it: a child of the session.
func (w *world) hookEnv(parent int) Env {
	hug := w.newPID()
	w.parents[hug] = parent
	e := w.env(w.repoB)
	e.PID = hug
	return e
}

// Check 2: after its hook, a send from the session's shell has the session's own
// name, never the OS user; the hook said it once, with the rename fix.
func TestClaudeAndCodexSendUnderTheirOwnName(t *testing.T) {
	w := newWorld(t)
	seen := map[string]bool{}
	for _, app := range []string{"claude", "codex"} {
		s := w.ccSession(app, w.repoB)
		s.id = s.id[:len(s.id)-1] + map[string]string{"claude": "1", "codex": "2"}[app]
		name, told, err := s.hook()
		if err != nil || name == "" || !strings.Contains(told, "hug named you "+name) || !strings.Contains(told, "hug msg name") {
			t.Fatalf("%s hook: name %q told %q err %v, want a name and the line with the rename fix", app, name, told, err)
		}
		if again, told2, err := s.hook(); err != nil || again != name || told2 != "" {
			t.Errorf("%s second hook: %q %q %v, want the same name, told once", app, again, told2, err)
		}
		if a, ok := agents.Of(w.agentsDir, app, s.id); !ok || a.PID != s.pid || a.Name != name {
			t.Errorf("%s: agents file %+v %v, want name %s pid %d", app, a, ok, name, s.pid)
		}
		r, code, out := s.send()
		if code != 0 || str(r, "from", "name") != name || str(r, "from", "harness") != app || str(r, "from", "session") != s.id {
			t.Errorf("%s: want sent as %s (%s), exit %d\n%s", app, name, app, code, out)
		}
		if seen[name] {
			t.Errorf("two sessions got the name %s", name)
		}
		seen[name] = true
	}
}

// Check 3 of the order: the variable alone is not enough. A shell started
// from the session and left running keeps the variable but has no recorded
// pid above it; a wrong id above the right pid; a pid that no longer runs;
// and a hook that finds no agent process records nothing.
func TestClaudeAndCodexVariableAloneIsNotEnough(t *testing.T) {
	w := newWorld(t)
	for _, app := range []string{"claude", "codex"} {
		s := w.ccSession(app, w.repoB)
		if _, _, err := s.hook(); err != nil {
			t.Fatal(err)
		}
		fix := "hug mem install " + app
		// left running: a shell whose parent is gone
		r, code, out := w.runAs(w.newPID(), s.folder, s.env(), "send", "alice", "x")
		refusedFix(t, r, code, out, "does not know")
		if !strings.Contains(str(r, "fix"), fix) {
			t.Errorf("%s: fix %q, want it to name %q", app, str(r, "fix"), fix)
		}
		// the right pid above, another session's id in the variable
		bad := s.env()
		bad[s.envName] = "019b0000-0000-7000-8000-ffffffffffff"
		r, code, out = w.runAs(s.shellBelow(), s.folder, bad, "send", "alice", "x")
		refusedFix(t, r, code, out, "")
		// the recorded process is gone (its pid may be reused)
		w.running[s.pid] = false
		r, code, out = s.send()
		refusedFix(t, r, code, out, "")
		w.running[s.pid] = true
	}
	// Codex has no pid variable: a hook with no codex process above it records nothing.
	c := w.ccSession("codex", w.repoB)
	c.id = "019b0000-0000-7000-8000-dddddddddddd"
	if name, _, err := w.hookEnv(w.newPID()).EnsureAgentSession("codex", c.id, 0, c.folder); err == nil || name != "" {
		t.Errorf("a codex hook with no pid: name %q err %v, want refused and no record", name, err)
	}
	if _, ok := agents.Of(w.agentsDir, "codex", c.id); ok {
		t.Error("a codex session of unknown pid was recorded")
	}
	// A process above that is not named codex is not it, given or guessed.
	node := w.newPID()
	w.procNames[node] = "node"
	w.running[node] = true
	for _, pid := range []int{node, 0} {
		h := w.hookEnv(node)
		if name, _, err := h.EnsureAgentSession("codex", c.id, pid, c.folder); err == nil || name != "" {
			t.Errorf("a codex hook below a process named node (pid arg %d): name %q err %v, want refused", pid, name, err)
		}
	}
	if _, ok := agents.Of(w.agentsDir, "codex", c.id); ok {
		t.Error("a codex session below a process that is not codex was recorded")
	}
	noneFiled(t, w)
}

// 5: a session that resumes under a new pid: the hook updates the record, the
// name stays, and the old pid counts for nothing.
func TestClaudeResumeTakesTheNewPid(t *testing.T) {
	w := newWorld(t)
	s := w.ccSession("claude", w.repoB)
	name, _, err := s.hook()
	if err != nil {
		t.Fatal(err)
	}
	old := s.pid
	s.pid = w.newPID()
	w.running[s.pid] = true
	if again, told, err := s.hook(); err != nil || again != name || told != "" {
		t.Fatalf("resume hook: %q %q %v, want the same name, nothing told", again, told, err)
	}
	if a, _ := agents.Of(w.agentsDir, "claude", s.id); a.PID != s.pid {
		t.Errorf("record pid %d, want the new %d (old %d)", a.PID, s.pid, old)
	}
	if r, code, out := s.send(); code != 0 || str(r, "from", "name") != name {
		t.Errorf("under the new pid: want %s, exit %d\n%s", name, code, out)
	}
	sh := w.newPID()
	w.parents[sh] = old
	w.running[old] = true
	r, code, out := w.runAs(sh, s.folder, s.env(), "send", "alice", "x")
	refusedFix(t, r, code, out, "")
}

// 4: the nearest agent wins: claude started inside a PiG session is claude,
// pig started inside claude is the pig session.
func TestNearestAgentWinsClaudeAndPig(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoB)
	pname, _, err := w.hookEnv(p.pid).EnsureAgentName("pig", p.id, w.repoB)
	if err != nil {
		t.Fatal(err)
	}
	// claude below pig
	c := w.ccSession("claude", w.repoB)
	w.parents[c.pid] = p.pid
	cname, _, err := c.hook()
	if err != nil || cname == pname {
		t.Fatalf("claude's name %q (pig's %q) err %v", cname, pname, err)
	}
	defer p.call("bash", map[string]any{"command": "hug msg send alice x"})()
	r, code, out := c.send()
	if code != 0 || str(r, "from", "name") != cname || str(r, "from", "harness") != "claude" {
		t.Errorf("claude inside pig: want %s (claude), exit %d\n%s", cname, code, out)
	}
	// pig below claude
	c2 := w.ccSession("claude", w.repoB)
	c2.id = "019b0000-0000-7000-8000-eeeeeeeeeeee"
	c2name, _, _ := c2.hook()
	w.parents[p.pid] = c2.pid
	env := p.env(map[string]string{"USER": "jhf", c2.envName: c2.id, "CLAUDECODE": "1"})
	r, code, out = w.runAs(p.pid, p.folder, env, "send", "alice", "x")
	if code != 0 || str(r, "from", "name") != pname || str(r, "from", "harness") != "pig" {
		t.Errorf("pig inside claude %s: want %s (pig), exit %d\n%s", c2name, pname, code, out)
	}
}

// refusedFix: exit not 0, the error says want, and a fix is given (it need not
// start with hug msg: the fix here is hug mem install).
func refusedFix(t *testing.T, r map[string]any, code int, out, want string) {
	t.Helper()
	if code == 0 || !strings.Contains(str(r, "error"), want) || str(r, "fix") == "" {
		t.Errorf("want a refusal saying %q with a fix, got exit %d:\n%s", want, code, out)
	}
}

// Check 3: hug task commands from a Claude Code or Codex shell find the
// session the same way: AgentCaller gives its recorded name, and refuses a
// session hug does not know, with the fix that registers it. A name a person
// gave with HUG_USER is the name (not refused, not picked).
func TestAgentCallerKnowsClaudeAndCodexSessions(t *testing.T) {
	w := newWorld(t)
	call := func(parent int, folder string, env map[string]string) (string, string, string, bool, error) {
		hug := w.newPID()
		w.parents[hug] = parent
		saved := w.getenv
		w.getenv = env
		defer func() { w.getenv = saved }()
		e := w.env(folder)
		e.PID = hug
		return e.AgentCaller("", nil)
	}
	for _, app := range []string{"claude", "codex"} {
		s := w.ccSession(app, w.repoB)
		s.id = s.id[:len(s.id)-1] + map[string]string{"claude": "3", "codex": "4"}[app]
		// not registered yet: refused, never the person or the model
		if _, _, _, ok, err := call(s.shellBelow(), s.folder, s.env()); ok || err == nil || !strings.Contains(err.Error(), "does not know") {
			t.Errorf("%s: unknown session: ok %v err %v, want refused", app, ok, err)
		} else if me, isMsg := err.(*Error); !isMsg || !strings.Contains(me.Fix, "hug mem install "+app) {
			t.Errorf("%s: refusal %#v, want a fix naming hug mem install %s", app, err, app)
		}
		name, _, err := s.hook()
		if err != nil {
			t.Fatal(err)
		}
		h, id, got, ok, err := call(s.shellBelow(), s.folder, s.env())
		if err != nil || !ok || h != app || id != s.id || got != name {
			t.Errorf("%s: AgentCaller = %q %q %q %v %v, want %s %s %s", app, h, id, got, ok, err, app, s.id, name)
		}
	}
	// no agent: a terminal
	if _, _, _, ok, err := call(w.newPID(), w.repoB, map[string]string{"USER": "jhf"}); ok || err != nil {
		t.Errorf("terminal: ok %v err %v, want no agent", ok, err)
	}
}

// HUG_USER on a session's hook is the name when free; hug picks when it is
// refused, and says why.
func TestClaudeHugUserIsTheNameWhenFree(t *testing.T) {
	w := newWorld(t)
	s := w.ccSession("claude", w.repoB)
	saved := w.getenv
	w.getenv = map[string]string{"HUG_USER": "lark"}
	name, told, err := s.hook()
	if err != nil || name != "lark" || told != "" {
		t.Errorf("HUG_USER=lark: %q %q %v, want lark, nothing told", name, told, err)
	}
	if a, _ := agents.Of(w.agentsDir, "claude", s.id); a.Given {
		t.Error("a name a person gave is marked as given by hug")
	}
	t2 := w.ccSession("claude", w.repoB)
	t2.id = "019b0000-0000-7000-8000-aaaaaaaaaaaa"
	w.getenv = map[string]string{"HUG_USER": "claude"}
	name, told, err = t2.hook()
	if err != nil || name == "claude" || name == "" || !strings.Contains(told, "HUG_USER=claude is not used") {
		t.Errorf("HUG_USER=claude: %q %q %v, want a pick and the why", name, told, err)
	}
	w.getenv = saved
}

// The first process above hug that is any agent decides, known or not
// (crab, p11ydp): an app hug does not know, nearer than an agent it does,
// is refused as unknown, never sent as the farther agent. Claude Code is
// recognised by its exact name or by CLAUDE_PID naming that ancestor, whatever
// the process is called ("2.1.323"); Codex by its exact name.
func TestUnknownAppNearerThanAKnownAgentIsRefused(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoB)
	a := w.agy(w.repoB)
	type row struct {
		what   string
		parent int
		env    map[string]string
	}
	rows := []row{
		{"pig", p.pid, p.env(map[string]string{"USER": "jhf"})},
		{"agy", a.pid, a.env(map[string]string{"USER": "jhf"})},
		{"jcode", w.daemon, map[string]string{"USER": "jhf", "JCODE_SESSION_ID": "session_crab_1796677260000_18ef1472e2527800"}},
	}
	for _, rw := range rows {
		for _, ap := range []struct{ app, proc, pidVar string }{
			{"claude", "claude", ""},
			{"claude", "2.1.323", "CLAUDE_PID"}, // named by version: only CLAUDE_PID tells
			{"codex", "codex", ""},
		} {
			x := w.newPID()
			w.procNames[x] = ap.proc
			w.parents[x] = rw.parent
			sh := w.newPID()
			w.parents[sh] = x
			env := map[string]string{}
			for k, v := range rw.env {
				env[k] = v
			}
			if ap.pidVar != "" {
				env[ap.pidVar] = strconv.Itoa(x)
			}
			r, code, out := w.runAs(sh, w.repoB, env, "send", "alice", "x")
			refusedFix(t, r, code, out, "does not know")
			if f := str(r, "fix"); !strings.Contains(f, "hug mem install "+ap.app) {
				t.Errorf("%s (%s) below %s: fix %q, want hug mem install %s", ap.app, ap.proc, rw.what, f, ap.app)
			}
		}
	}
	noneFiled(t, w)
}

// CLAUDE_PID left over from a claude that is not above hug changes nothing: a
// pig session below no claude sends as itself.
func TestStaleClaudePidChangesNothing(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoB)
	gone := w.newPID() // a claude that is not above hug
	sh := w.newPID() // the tool's shell, between hug and pig
	w.parents[sh] = p.pid
	defer p.call("bash", map[string]any{"command": "hug msg send alice x"})()
	r, code, out := w.runAs(sh, p.folder, p.env(map[string]string{"USER": "jhf", "CLAUDE_PID": strconv.Itoa(gone)}), "send", "alice", "x")
	if code != 0 || str(r, "from", "harness") != "pig" {
		t.Errorf("pig with a leftover CLAUDE_PID: want sent as the pig session, exit %d\n%s", code, out)
	}
}
