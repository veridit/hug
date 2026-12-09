package msg

import (
	"context"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/huginn/agylive/agytest"
)

// j2ks7d: hug msg from Antigravity, as jhf's agy runs it (agy 1.5.27,
// probes in /Users/jhf/.jcode/scratch/j2ks7d). A conversation resumed with
// agy --conversation=C runs in a new agy process; agy fires no SessionStart
// then, so hug's record still names the agy that started C, which has quit.
// In agy's sandbox hug can reach neither agy's server nor its own data. An
// agent's variables with no agent hug can verify above hug msg never make
// it the person at the terminal.

// resume is agy --conversation=C from a terminal: the agy that started C
// has quit; a new agy (its parent a shell, no jcode daemon above it) runs
// C's server and its shells. hug's record of C keeps the old agy.
func (c *agyConv) resume() {
	c.w.running[c.pid] = false
	shell := c.w.newPID()
	c.pid = c.w.newPID()
	c.w.parents[c.pid] = shell
	c.w.listener[c.ls.Addr()] = c.pid
}

// dialRefused is a dial the OS refuses with errno, as agy's sandbox
// refuses hug's dial to localhost (EPERM) or a server that has quit does
// (ECONNREFUSED).
func dialRefused(errno syscall.Errno) func(context.Context, string, string) (net.Conn, error) {
	return func(_ context.Context, network, addr string) (net.Conn, error) {
		return nil, &net.OpError{Op: "dial", Net: network, Err: os.NewSyscallError("connect", errno)}
	}
}

// Seam 3 (jhf's 'you are jhf at a terminal'): from the resumed
// conversation's own shell, hug msg is that conversation, and hug records
// the agy that runs it now.
func TestAgyResumedConversationIsItself(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	old := c.pid
	c.resume()
	r, code, out := c.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	if a, ok := agents.Of(w.agentsDir, "antigravity", c.id); !ok || a.Name != "owl" {
		t.Errorf("agents: conversation %s is %+v %v, want owl", c.id, a, ok)
	}
	if b, _ := agylive.Load(w.agyBase, c.id); b.AgyPID != c.pid {
		t.Errorf("hug's record of %s names agy %d, want the agy that runs it now, %d (not %d, which quit)", c.id, b.AgyPID, c.pid, old)
	}
	// Resumed once more after it took its name: once it has run hug in its
	// new agy, owl is live and reachable again.
	c.resume()
	if _, code, out := c.cli("inbox"); code != 0 {
		t.Fatalf("owl's inbox after a second resume: exit %d\n%s", code, out)
	}
	r, _, out = w.cli(w.sessions["alice"], "who")
	if s := whoHas(r, "owl"); s == nil || str(s, "harness") != "antigravity" {
		t.Errorf("alice's who after owl's second resume: want owl (antigravity) listed\n%s", out)
	}
}

// Seam 1 (jhf's 'no session of the jcode daemon that runs this hug mcp'):
// a hug mcp that the resumed agy started finds the conversation by its
// open call, once hug's hook has recorded that agy. Another resumed
// conversation with the same call open, under another agy, is not it, nor
// is one in a running agy that is not above this hug mcp.
func TestMCPFromResumedAgyConversation(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	c.resume()
	// agy's PreInvocation, which precedes every call, runs hug's hook in
	// the new agy: it records the agy that runs c now
	// (TestAgyHookRecordsResumedAgy). hug mcp has no ANTIGRAVITY_* and so
	// no server to ask; that record is how it knows c's agy.
	must(t, agylive.Seen(w.agyBase, c.id, c.pid, c.transcript, w.repoA))
	d := w.agy(w.repoA)
	d.resume()
	args := map[string]any{"cwd": w.repoA, "name": "owl"}
	d.calls(map[string]any{"name": "call_mcp_tool", "args": map[string]any{"ServerName": "hug", "ToolName": "msg_name", "Arguments": args}})
	// And one in a running agy hug has a record of, not above this hug mcp.
	f := w.agy(w.repoA)
	f.calls(map[string]any{"name": "call_mcp_tool", "args": map[string]any{"ServerName": "hug", "ToolName": "msg_name", "Arguments": args}})
	m := w.mcpUnder(c.pid)
	r, isErr, out := c.mcp(m, "msg_name", args)
	if isErr || str(r, "name") != "owl" {
		t.Fatalf("msg_name owl from the resumed conversation's hug mcp: want named owl\n%s", out)
	}
	if a, ok := agents.Of(w.agentsDir, "antigravity", c.id); !ok || a.Name != "owl" {
		t.Errorf("owl is %+v %v, want conversation %s (not %s, under another agy)", a, ok, c.id, d.id)
	}
	for _, o := range []*agyConv{d, f} {
		if _, ok := agents.Of(w.agentsDir, "antigravity", o.id); ok {
			t.Errorf("conversation %s, under another agy, was named", o.id)
		}
	}
}

// hug task's view (AgentCaller, crab ruling F5): an agy shell whose claim
// fails, and a hug mcp under agy with no conversation that has the call
// open, are errors, never "no agent" (which takes as the model).
func TestAgentCallerRefusesUnverifiedAgy(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	c.resume()
	saved := w.getenv
	w.getenv = c.env(map[string]string{"ANTIGRAVITY_CSRF_TOKEN": "forged"})
	e := w.env(w.repoA)
	e.PID = w.newPID()
	w.parents[e.PID] = c.pid
	_, _, _, ok, err := e.AgentCaller("", nil)
	w.getenv = saved
	if ok || err == nil {
		t.Errorf("agy shell with a forged token: AgentCaller ok %v err %v, want an error", ok, err)
	}
	w.getenv = c.env(nil)
	_, id, _, ok, err := e.AgentCaller("", nil)
	w.getenv = saved
	if !ok || err != nil || id != c.id {
		t.Errorf("agy shell of the resumed conversation: AgentCaller %q ok %v err %v, want %s", id, ok, err, c.id)
	}
	b, _ := agylive.Load(w.agyBase, c.id)
	if b.AgyPID != c.pid {
		t.Fatalf("record not refreshed: %+v", b)
	}
	m := e
	m.PID = w.newPID()
	w.parents[m.PID] = c.pid
	m.Getenv = func(string) string { return "" }
	if _, _, _, ok, err := m.AgentCaller("task_take", map[string]any{"id": "x"}); ok || err == nil {
		t.Errorf("hug mcp under agy, no conversation with task_take open: AgentCaller ok %v err %v, want an error", ok, err)
	}
	c.calls(map[string]any{"name": "call_mcp_tool", "args": map[string]any{"ServerName": "hug", "ToolName": "task_take", "Arguments": map[string]any{"id": "x"}}})
	if _, id, _, ok, err := m.AgentCaller("task_take", map[string]any{"id": "x"}); !ok || err != nil || id != c.id {
		t.Errorf("hug mcp under agy, its conversation's task_take open: AgentCaller %q ok %v err %v, want %s", id, ok, err, c.id)
	}
}

// Seam 2 (jhf's 'dial tcp [::1]:60740: connect: operation not permitted'):
// in agy's sandbox hug msg is refused, saying so, with the two ways that
// work: hug's MCP tool first (hug mcp runs outside the sandbox), then the
// same command with BypassSandbox: true. Nothing is named. A server that
// has quit is not the sandbox.
func TestAgySandboxRefusedWithBypassFix(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	w.dialAgy = dialRefused(syscall.EPERM)
	r, code, out := c.cli("name", "owl")
	if code == 0 || !strings.Contains(str(r, "error"), "sandbox") {
		t.Fatalf("hug msg name owl in agy's sandbox: want refused saying sandbox, exit %d\n%s", code, out)
	}
	fix := str(r, "fix")
	if !strings.HasPrefix(fix, "msg_name") || !strings.Contains(fix, "hug msg name owl") || !strings.Contains(fix, "BypassSandbox: true") {
		t.Errorf("sandbox fix %q: want msg_name first, then hug msg name owl with BypassSandbox: true", fix)
	}
	if a, ok := agents.Of(w.agentsDir, "antigravity", c.id); ok {
		t.Errorf("refused in the sandbox, yet named %+v", a)
	}
	w.dialAgy = dialRefused(syscall.ECONNREFUSED)
	r, code, out = c.cli("name", "owl")
	if code == 0 || strings.Contains(str(r, "error"), "sandbox") || strings.Contains(str(r, "fix"), "BypassSandbox") {
		t.Errorf("server quit (connection refused): want refused, not as the sandbox, exit %d\n%s", code, out)
	}
	w.dialAgy = nil
	r, code, out = c.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
}

// The principle: hug msg with an agent's variables and no agent hug can
// verify above it is refused, never the person at the terminal. Without
// them it is the person, as before.
func TestAgentMarkersNeverThePerson(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	for _, tc := range []struct {
		what string
		env  map[string]string
	}{
		{"a conversation's full claim, its agy not above hug msg", c.env(nil)},
		{"ANTIGRAVITY_AGENT alone", map[string]string{"ANTIGRAVITY_AGENT": "1", "USER": "jhf"}},
		{"ANTIGRAVITY_CONVERSATION_ID alone", map[string]string{"ANTIGRAVITY_CONVERSATION_ID": c.id, "USER": "jhf"}},
		{"PI_SESSION_ID alone", map[string]string{"PI_SESSION_ID": "019b0000-0000-7000-8000-000000000042", "USER": "jhf"}},
		{"PI_SESSION_FILE alone", map[string]string{"PI_SESSION_FILE": "/tmp/s.jsonl", "USER": "jhf"}},
	} {
		shell := w.newPID() // a terminal's shell: no agy, pig or jcode above it
		r, code, out := w.runAs(shell, w.repoB, tc.env, "send", "alice", "x")
		if code == 0 || str(r, "from", "harness") == "terminal" {
			t.Errorf("%s: sent as the person, want refused (exit %d)\n%s", tc.what, code, out)
			continue
		}
		refused(t, w, r, code, out, "")
	}
	noneFiled(t, w)
	r, code, out := w.runAs(w.newPID(), w.repoB, map[string]string{"USER": "jhf"}, "send", "alice", "x")
	if code != 0 || str(r, "from", "harness") != "terminal" || str(r, "from", "name") != "jhf" {
		t.Errorf("no agent variables: want sent as jhf at a terminal, exit %d\n%s", code, out)
	}
}

// resumeOnNewServer is agy --conversation=C as agy 1.5.27 does it: the
// quit agy's server is gone and the new agy serves C on a new port
// (bird's probes: localhost:55470, then 62748, then 63419).
func (c *agyConv) resumeOnNewServer() {
	c.w.t.Helper()
	delete(c.w.listener, c.ls.Addr())
	c.ls.Close()
	c.ls = agytest.NewLS(c.w.t, c.token)
	c.ls.Set(c.id, "RUN_STATE_IDLE", false)
	c.resume()
}

// crab 16:19Z: a named conversation resumed in a new agy, which hug's
// hook has seen (PreInvocation, agylive.Seen) but in which no hug command
// has run yet, is live: hug does not probe the quit agy's server. A send
// by name reaches it (filed for its next turn), who lists it, and another
// agent cannot take its name. Its next hug command binds the new server,
// and sends are pushed there.
func TestAgyResumedBeforeAnyHugCommandIsLive(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	c := w.agy(w.repoA)
	r, code, out := c.cli("name", "lynx")
	isNamed(t, r, code, out, "lynx")
	if b, _ := agylive.Load(w.agyBase, c.id); b.LSAddress != c.ls.Addr() {
		t.Fatalf("lynx's record: server %q, want %s (bound by hug msg name)", b.LSAddress, c.ls.Addr())
	}
	oldServer := c.ls.Addr()
	c.resumeOnNewServer()
	// agy's PreInvocation runs hug's hook in the new agy: it records it.
	must(t, agylive.Seen(w.agyBase, c.id, c.pid, c.transcript, w.repoA))

	r, code, out = w.cli(alice, "send", "lynx", "are you back")
	if code != 0 || str(r, "to", "harness") != "antigravity" || str(r, "to", "session") != c.id {
		t.Fatalf("alice -> lynx, resumed, no hug command since: want filed to antigravity %s, exit %d\n%s", c.id, code, out)
	}
	if msg := str(r, "message"); strings.Contains(msg, oldServer) || !strings.Contains(msg, "no hug command has run in its shell") {
		t.Errorf("alice -> lynx: want filed for its next turn (hug knows no server of the new agy yet), not a probe of the quit agy's server %s\n%s", oldServer, out)
	}
	r, _, out = w.cli(alice, "who")
	if s := whoHas(r, "lynx"); s == nil || str(s, "session") != c.id {
		t.Errorf("alice's who: want lynx (antigravity %s), its agy runs\n%s", c.id, out)
	}
	d := w.agy(w.repoA)
	r, code, out = d.cli("name", "lynx")
	if code == 0 || !strings.Contains(str(r, "error"), "lynx is the name of a live Antigravity conversation "+c.id) {
		t.Errorf("another conversation's hug msg name lynx: want refused, held by live %s; exit %d\n%s", c.id, code, out)
	}
	if a, ok := agents.Load(w.agentsDir, "lynx"); !ok || a.ID != c.id {
		t.Errorf("lynx is %+v %v, want conversation %s still", a, ok, c.id)
	}

	// Its next hug command, in the new agy's shell, binds the new server.
	if _, code, out := c.cli("inbox"); code != 0 {
		t.Fatalf("lynx's inbox in the new agy: exit %d\n%s", code, out)
	}
	if b, _ := agylive.Load(w.agyBase, c.id); b.LSAddress != c.ls.Addr() || b.AgyPID != c.pid {
		t.Errorf("lynx's record after a hug command in agy %d: %+v, want server %s", c.pid, b, c.ls.Addr())
	}
	r, code, out = w.cli(alice, "send", "lynx", "ping after resume")
	if code != 0 || str(r, "pushed") != "true" {
		t.Errorf("alice -> lynx after its hug command: want pushed to its new server, exit %d\n%s", code, out)
	}
	if got := w.agySentTo(c.id); len(got) != 1 || !strings.Contains(got[0], "ping after resume") {
		t.Errorf("agentapi calls to lynx: %v, want the one push after its hug command", got)
	}

	// Resumed again, and its hug command runs before hug's hook has seen
	// the new agy: hug msg records that agy and keeps the server it just
	// verified, so sends are pushed there.
	c.resumeOnNewServer()
	if _, code, out := c.cli("inbox"); code != 0 {
		t.Fatalf("lynx's inbox in a third agy, unseen by the hook: exit %d\n%s", code, out)
	}
	if b, _ := agylive.Load(w.agyBase, c.id); b.LSAddress != c.ls.Addr() || b.AgyPID != c.pid {
		t.Errorf("lynx's record after hug msg in agy %d, unseen by the hook: %+v, want agy %d and server %s", c.pid, b, c.pid, c.ls.Addr())
	}
	r, code, out = w.cli(alice, "send", "lynx", "ping after second resume")
	if code != 0 || str(r, "pushed") != "true" {
		t.Errorf("alice -> lynx after its second resume and hug command: want pushed, exit %d\n%s", code, out)
	}
}
