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
}

// Seam 1 (jhf's 'no session of the jcode daemon that runs this hug mcp'):
// a hug mcp that the resumed agy started finds the conversation by its
// open call and its server, whose listener is that agy. Another resumed
// conversation with the same call open, under another agy, is not it.
func TestMCPFromResumedAgyConversation(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	c.resume()
	d := w.agy(w.repoA)
	d.resume()
	args := map[string]any{"cwd": w.repoA, "name": "owl"}
	d.calls(map[string]any{"name": "call_mcp_tool", "args": map[string]any{"ServerName": "hug", "ToolName": "msg_name", "Arguments": args}})
	m := w.mcpUnder(c.pid)
	r, isErr, out := c.mcp(m, "msg_name", args)
	if isErr || str(r, "name") != "owl" {
		t.Fatalf("msg_name owl from the resumed conversation's hug mcp: want named owl\n%s", out)
	}
	if a, ok := agents.Of(w.agentsDir, "antigravity", c.id); !ok || a.Name != "owl" {
		t.Errorf("owl is %+v %v, want conversation %s (not %s, under another agy)", a, ok, c.id, d.id)
	}
	if _, ok := agents.Of(w.agentsDir, "antigravity", d.id); ok {
		t.Errorf("conversation %s, under another agy, was named", d.id)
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
