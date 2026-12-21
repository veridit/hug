package msg

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/huginn/piginbox"
)

// grw097: every agent has a name hug msg can reach, in jcode, Antigravity
// and PiG. An Antigravity conversation or PiG session names itself (hug
// msg name NICK); until it does, it cannot send. Who sends is verified as
// for jcode: the nearest harness process above hug, and its open call.

// isNamed is conv or run, verified, named nick.
func isNamed(t *testing.T, r map[string]any, code int, out, nick string) {
	t.Helper()
	if code != 0 || str(r, "name") != nick {
		t.Fatalf("hug msg name %s: exit %d, want named %s\n%s", nick, code, nick, out)
	}
}

func whoHas(r map[string]any, name string) map[string]any {
	for _, s := range list(r, "sessions") {
		if str(s, "name") == name {
			return s
		}
	}
	return nil
}

// Check 1: in an agy shell with no name, hug msg send is refused with
// fix: hug msg name NICK, and nothing is filed; inbox and who work
// unnamed. After hug msg name owl, hug msg who lists owl with its harness.
func TestAgyUnnamedRefusedUntilNamed(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)

	r, code, out := c.cli("send", "alice", "hi")
	if code == 0 || !strings.Contains(str(r, "error"), "no name") || !strings.HasPrefix(str(r, "fix"), "hug msg name ") {
		t.Fatalf("unnamed agy send: want refused with fix: hug msg name NICK, got exit %d\n%s", code, out)
	}
	noneFiled(t, w)
	if _, code, out := c.cli("inbox"); code != 0 {
		t.Errorf("unnamed agy inbox: exit %d, want it to work\n%s", code, out)
	}
	r, code, out = c.cli("who")
	if code != 0 || str(r, "me", "harness") != "antigravity" || str(r, "me", "session") != c.id {
		t.Errorf("unnamed agy who: want me = antigravity conversation %s, got exit %d\n%s", c.id, code, out)
	}

	r, code, out = c.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	if a, ok := agents.Load(w.agentsDir, "owl"); !ok || a.Harness != "antigravity" || a.ID != c.id {
		t.Errorf("agents/owl.json: %+v %v, want antigravity %s", a, ok, c.id)
	}
	if b, _ := agylive.Load(w.agyBase, c.id); !strings.Contains(strings.Join(b.Names, ","), "owl") {
		t.Errorf("conversation %s bound to %v, want owl (hug task deliveries to owl reach it)", c.id, b.Names)
	}

	r, code, out = w.cli(w.sessions["alice"], "who")
	s := whoHas(r, "owl")
	if code != 0 || s == nil || str(s, "harness") != "antigravity" || str(s, "session") != c.id {
		t.Errorf("alice's who: want owl, antigravity, %s\n%s", c.id, out)
	}
	if a := whoHas(r, "bob"); a == nil || str(a, "harness") != "jcode" {
		t.Errorf("alice's who: want bob with harness jcode\n%s", out)
	}
	if !strings.Contains(out, "antigravity") {
		t.Errorf("who text lacks the harness")
	}
}

// The name rules: a-z and 0-9, 2 to 24; not a person in hug.toml
// [people]; not board or coordinator. A jcode session is named by jcode.
func TestNameRules(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	for _, bad := range []string{"Owl", "o", "owl!", "board", "coordinator", strings.Repeat("a", 25)} {
		r, code, out := c.cli("name", bad)
		if code == 0 || !strings.HasPrefix(str(r, "fix"), "hug msg name ") {
			t.Errorf("hug msg name %q: want refused with a fix: hug msg name line, got exit %d\n%s", bad, code, out)
		}
	}
	// A person on the board.
	git(t, w.repoA, "checkout", "-q", "-b", "hug/tasks")
	must(t, os.WriteFile(filepath.Join(w.repoA, "hug.toml"), []byte("[people.jhf]\nname = \"J\"\n"), 0o644))
	git(t, w.repoA, "add", "hug.toml")
	git(t, w.repoA, "commit", "-q", "-m", "people")
	git(t, w.repoA, "checkout", "-q", "main")
	if r, code, out := c.cli("name", "jhf"); code == 0 || !strings.Contains(str(r, "error"), "person") {
		t.Errorf("hug msg name jhf (a person in [people]): want refused, got exit %d\n%s", code, out)
	}
	// A jcode session's name is jcode's.
	r, code, out := w.cli(w.sessions["alice"], "name", "alice")
	if code != 0 || str(r, "name") != "alice" {
		t.Errorf("alice: hug msg name alice: want it to say she is alice, got exit %d\n%s", code, out)
	}
	if r, code, out = w.cli(w.sessions["alice"], "name", "zoe"); code == 0 || !strings.Contains(str(r, "error"), "jcode") {
		t.Errorf("alice: hug msg name zoe: want refused (jcode names its sessions), got exit %d\n%s", code, out)
	}
}

// Live 22:07Z: fox's jcode holder had no folder and the refusal said
// "(in )". An unknown folder is left out.
func TestInFolderLeavesOutAnUnknownFolder(t *testing.T) {
	if got := inFolder(""); got != "" {
		t.Errorf("inFolder(\"\") = %q, want nothing", got)
	}
	if got := inFolder("/w"); got != " (in /w)" {
		t.Errorf("inFolder(/w) = %q", got)
	}
}

// Check 2: hug msg send owl from a jcode session lands in owl's
// Antigravity conversation through agentapi, once, and owl's reply comes
// back to the jcode session, pushed through its own daemon. Each push
// files one delivered receipt.
func TestJcodeToAgyAndBack(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	alice := w.sessions["alice"]
	c := w.agy(w.repoA)
	r, code, out := c.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	// An older conversation bound to owl by hug task (no hug msg name):
	// newer, so the newest-of-the-name rule would pick it.
	old := w.agy(w.repoA)
	must(t, agylive.Bind(w.agyBase, agylive.Binding{Conversation: old.id, LSAddress: old.ls.Addr(), CSRFToken: old.token}, "owl"))

	r, code, out = w.cli(alice, "send", "owl", "ping from alice")
	if code != 0 {
		t.Fatalf("alice -> owl: %s", out)
	}
	ident := str(r, "id")
	if str(r, "to", "harness") != "antigravity" || str(r, "to", "session") != c.id || str(r, "pushed") != "true" {
		t.Errorf("alice -> owl: want to antigravity %s, pushed\n%s", c.id, out)
	}
	if got := w.agySentTo(c.id); len(got) != 1 || !strings.Contains(got[0], "ping from alice") || !strings.Contains(got[0], "token=yes") {
		t.Errorf("agentapi calls to owl's conversation: %v, want 1 with the text and the token", got)
	}
	if got := w.agySentTo(old.id); len(got) != 0 {
		t.Errorf("agentapi sent to the other conversation bound to owl: %v", got)
	}
	office := w.repoOffice(w.repoA)
	if n := countPrefix(w.files(office), "receipt/"+ident+"/delivered-"); n != 1 {
		t.Errorf("delivered receipts for %s: %d, want 1\n%v", ident, n, w.files(office))
	}

	// owl reads and replies; the reply is pushed to alice's session.
	r, code, out = c.cli("inbox")
	if code != 0 || len(list(r, "messages")) != 1 {
		t.Fatalf("owl's inbox: want alice's message\n%s", out)
	}
	r, code, out = c.cli("reply", ident, "pong from owl")
	if code != 0 || str(r, "to", "session") != alice || str(r, "from", "name") != "owl" || str(r, "from", "harness") != "antigravity" {
		t.Fatalf("owl replies: want to alice from owl (antigravity), exit %d\n%s", code, out)
	}
	if got := d.to(alice); len(got) != 1 || !strings.Contains(got[0], "pong from owl") || !strings.Contains(got[0], "hug msg reply") {
		t.Errorf("pushed to alice: %q, want once with the text and how to reply", got)
	}
	if n := countPrefix(w.files(office), "receipt/"+str(r, "id")+"/delivered-"); n != 1 {
		t.Errorf("delivered receipts for the reply: %d, want 1", n)
	}
	r, _, out = w.cli(alice, "inbox")
	if ms := list(r, "messages"); len(ms) != 1 || str(ms[0], "from", "name") != "owl" {
		t.Errorf("alice's inbox: want owl's reply\n%s", out)
	}
}

// A push that fails leaves the message filed and unread, and says so.
func TestAgyPushFailsStaysFiled(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	r, code, out := c.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	c.ls.Set(c.id, "RUN_STATE_IDLE", true) // archived
	r, code, out = w.cli(w.sessions["alice"], "send", "owl", "are you there")
	if code != 0 || str(r, "pushed") != "false" || !strings.Contains(str(r, "message"), "not pushed") {
		t.Fatalf("send to an archived conversation: want filed, not pushed, said so; exit %d\n%s", code, out)
	}
	if got := w.agySentTo(c.id); len(got) != 0 {
		t.Errorf("agentapi called for an archived conversation: %v", got)
	}
	if n := countPrefix(w.files(w.repoOffice(w.repoA)), "receipt/"+str(r, "id")+"/"); n != 0 {
		t.Errorf("receipts for an unpushed message: %d, want 0", n)
	}
}

// Check 3: the same for a PiG session through hug's PiG extension.
func TestJcodeToPigAndBack(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	alice := w.sessions["alice"]
	p := w.pig(w.repoA)
	r, code, out := p.cli("send", "alice", "hi")
	if code == 0 || !strings.HasPrefix(str(r, "fix"), "hug msg name ") {
		t.Fatalf("unnamed pig send: want refused with fix: hug msg name NICK, exit %d\n%s", code, out)
	}
	r, code, out = p.cli("name", "fox")
	isNamed(t, r, code, out, "fox")
	// Another pig run called fox by HUG_USER, newer.
	other := w.pig(w.repoA)
	_, err := piginbox.Register(w.pigDir, piginbox.Presence{PID: other.ext, Session: other.id, Name: "fox", Started: time.Now().Add(time.Hour)})
	must(t, err)

	r, code, out = w.cli(alice, "send", "fox", "ping from alice")
	if code != 0 || str(r, "to", "harness") != "pig" || str(r, "to", "session") != p.id || str(r, "pushed") != "true" {
		t.Fatalf("alice -> fox: want pushed to pig %s, exit %d\n%s", p.id, code, out)
	}
	ident := str(r, "id")
	if got := p.received(); len(got) != 1 || !strings.Contains(got[0], "ping from alice") {
		t.Errorf("fox's pig run got %q, want the message once", got)
	}
	if got := other.received(); len(got) != 0 {
		t.Errorf("the other pig run called fox got %q", got)
	}
	r, code, out = p.cli("reply", ident, "pong from fox")
	if code != 0 || str(r, "from", "harness") != "pig" || str(r, "from", "name") != "fox" {
		t.Fatalf("fox replies: exit %d\n%s", code, out)
	}
	if got := d.to(alice); len(got) != 1 || !strings.Contains(got[0], "pong from fox") {
		t.Errorf("pushed to alice: %q, want fox's reply once", got)
	}
	r, code, out = w.cli(alice, "who")
	if s := whoHas(r, "fox"); s == nil || str(s, "harness") != "pig" {
		t.Errorf("alice's who: want fox (pig)\n%s", out)
	}
}

// Check 4: a name held by another live agent is refused, naming a free
// one; a holder that is not live gives it up.
func TestNameHeldRefusedNamingAFreeOne(t *testing.T) {
	w := newWorld(t)
	a, b := w.agy(w.repoA), w.agy(w.repoA)
	r, code, out := a.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	b2 := w.agy(w.repoA)
	r, code, out = b2.cli("name", "owl2")
	isNamed(t, r, code, out, "owl2")

	r, code, out = b.cli("name", "owl")
	if code == 0 || !strings.Contains(str(r, "error"), "owl is the name of a live Antigravity conversation") || str(r, "fix") != "hug msg name owl3" {
		t.Errorf("b names itself owl, held by a: want refused with fix: hug msg name owl3 (owl2 is taken too), exit %d\n%s", code, out)
	}
	p := w.pig(w.repoB)
	if r, code, out = p.cli("name", "owl"); code == 0 || str(r, "fix") != "hug msg name owl3" {
		t.Errorf("a pig run names itself owl: want refused, fix owl3, exit %d\n%s", code, out)
	}
	if r, code, out = p.cli("name", "alice"); code == 0 || !strings.Contains(str(r, "error"), "jcode session") || str(r, "fix") != "hug msg name alice2" {
		t.Errorf("a pig run names itself alice (a live jcode session): want refused, fix alice2, exit %d\n%s", code, out)
	}

	// a's agy quits: the name is free again, and b is told whose it was.
	a.ls.Close()
	w.running[a.pid] = false
	r, code, out = b.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	if !strings.Contains(str(r, "message"), a.id) {
		t.Errorf("b took owl from a, which ended: want the reply to name a's conversation %s\n%s", a.id, out)
	}
	// Renaming: one name per conversation.
	r, code, out = b.cli("name", "heron")
	isNamed(t, r, code, out, "heron")
	if _, ok := agents.Load(w.agentsDir, "owl"); ok {
		t.Errorf("b renamed itself heron; owl is still held")
	}
	if str(r, "was") != "owl" {
		t.Errorf("rename: want was owl\n%s", out)
	}
}

// crab (e): a name held by both a live jcode session (jcode named it
// later) and an Antigravity conversation, neither in the sender's repository
// (sqmry3: one in it would win): send refuses, naming both.
func TestNameHeldByJcodeAndAgentRefused(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoB)
	r, code, out := c.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	jowl := w.addSession("owl", w.repoB, w.daemon)
	r, code, out = w.cli(w.sessions["alice"], "send", "owl", "which one")
	refused(t, w, r, code, out, "owl")
	if e := str(r, "error"); !strings.Contains(e, c.id) || !strings.Contains(e, jowl) {
		t.Errorf("want both holders named (%s, %s): %s", c.id, jowl, e)
	}
	if got := w.agySentTo(c.id); len(got) != 0 {
		t.Errorf("sent to an ambiguous name: %v", got)
	}
}

// crab (c): an agy shell started from a jcode bash inherits that
// session's JCODE_SESSION_ID. The nearest harness above hug decides: it
// is the Antigravity conversation, never the jcode session.
func TestLeakedJcodeSessionIDInAgyShell(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	c := w.agy(w.repoA)
	// alice's open bash started agy and mentions hug msg in its prompt.
	w.call(alice, "bash", map[string]any{"command": `agy -p "run hug msg send bob hi"`})
	defer w.answerAll(alice)
	r, code, out := c.cliEnv(map[string]string{"JCODE_SESSION_ID": alice}, "send", "bob", "hi")
	if code == 0 || str(r, "from", "session") == alice {
		t.Fatalf("agy shell with alice's JCODE_SESSION_ID sent as alice: exit %d\n%s", code, out)
	}
	if !strings.HasPrefix(str(r, "fix"), "hug msg name ") {
		t.Errorf("want the unnamed conversation's refusal, got\n%s", out)
	}
	noneFiled(t, w)
	r, code, out = c.cliEnv(map[string]string{"JCODE_SESSION_ID": alice}, "name", "owl")
	isNamed(t, r, code, out, "owl")
	r, code, out = c.cliEnv(map[string]string{"JCODE_SESSION_ID": alice}, "send", "bob", "hi")
	if code != 0 || str(r, "from", "name") != "owl" || str(r, "from", "harness") != "antigravity" {
		t.Errorf("named agy shell with a leaked JCODE_SESSION_ID: want from owl (antigravity), exit %d\n%s", code, out)
	}
	// The same in a pig shell.
	p := w.pig(w.repoA)
	r, code, out = w.runAsPig(p, map[string]string{"JCODE_SESSION_ID": alice}, "send", "bob", "hi")
	if code == 0 || str(r, "from", "session") == alice || !strings.HasPrefix(str(r, "fix"), "hug msg name ") {
		t.Errorf("pig shell with alice's JCODE_SESSION_ID: want the unnamed pig refusal, exit %d\n%s", code, out)
	}
}

func (w *world) runAsPig(p *pigRun, extra map[string]string, args ...string) (map[string]any, int, string) {
	defer p.call("bash", map[string]any{"command": "hug msg " + strings.Join(args, " ")})()
	return w.runAs(p.pid, p.folder, p.env(extra), args...)
}

// An Antigravity claim is verified: the conversation's agy runs hug, its
// server answers for it with the token, and it is running hug msg now.
func TestAgyClaimVerified(t *testing.T) {
	w := newWorld(t)
	c := w.agy(w.repoA)
	r, code, out := c.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	other := w.agy(w.repoA)

	// owl's environment, but hug runs under another agy.
	other.calls(map[string]any{"name": "run_command", "args": map[string]any{"CommandLine": "hug msg send alice x"}})
	r, code, out = w.runAs(other.pid, w.repoA, c.env(nil), "send", "alice", "x")
	other.done(1)
	refused(t, w, r, code, out, "")
	// A wrong token.
	c.calls(map[string]any{"name": "run_command", "args": map[string]any{"CommandLine": "hug msg send alice x"}})
	r, code, out = w.runAs(c.pid, w.repoA, c.env(map[string]string{"ANTIGRAVITY_CSRF_TOKEN": "forged"}), "send", "alice", "x")
	c.done(1)
	refused(t, w, r, code, out, "")
	// No open call running hug msg.
	r, code, out = w.runAs(c.pid, w.repoA, c.env(nil), "send", "alice", "x")
	refused(t, w, r, code, out, "not running hug msg")
	noneFiled(t, w)
}

// msg_name and msg_send over hug's MCP, from Antigravity (call_mcp_tool)
// and PiG (codemode): one hug mcp per app, the caller found by its open
// call.
func TestMCPNameAndSendFromAgyAndPig(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	c := w.agy(w.repoA)
	m := w.mcpUnder(c.pid)
	r, isErr, out := c.mcp(m, "msg_send", map[string]any{"cwd": w.repoA, "to": "alice", "text": "x"})
	if !isErr || !strings.HasPrefix(str(r, "fix"), "msg_name") {
		t.Errorf("unnamed agy msg_send: want refused with fix msg_name\n%s", out)
	}
	r, isErr, out = c.mcp(m, "msg_name", map[string]any{"cwd": w.repoA, "name": "owl"})
	if isErr || str(r, "name") != "owl" {
		t.Fatalf("agy msg_name owl: %s", out)
	}
	r, isErr, out = c.mcp(m, "msg_send", map[string]any{"cwd": w.repoA, "to": "alice", "text": "hello over mcp"})
	if isErr || str(r, "from", "name") != "owl" || str(r, "from", "harness") != "antigravity" {
		t.Errorf("agy msg_send: want from owl (antigravity)\n%s", out)
	}

	p := w.pig(w.repoA)
	pm := w.mcpUnder(p.pid)
	r, isErr, out = p.mcp(pm, "msg_name", map[string]any{"cwd": w.repoA, "name": "fox"})
	if isErr || str(r, "name") != "fox" {
		t.Fatalf("pig msg_name fox: %s", out)
	}
	r, isErr, out = p.mcp(pm, "msg_who", map[string]any{"cwd": w.repoA})
	if isErr || whoHas(r, "owl") == nil || str(r, "me", "name") != "fox" {
		t.Errorf("pig msg_who: want me fox and owl listed\n%s", out)
	}
}

// crab (d): who stays fast. Five conversations whose servers accept and
// never answer: who asks them at once, not one after another (5 x 2 s).
// Judged by order (5tnm5e), not by how long who took: each server counts
// the connections open on it, and all five are open at the same moment.
// One after another, who closes each (its 2 s timeout) before it opens the
// next, so at most one is. A hang is go test's timeout.
func TestWhoAsksStaleAgyServersAtOnce(t *testing.T) {
	w := newWorld(t)
	var mu sync.Mutex
	var conns []net.Conn
	open := make([]int, 5) // connections open on each server
	most := 0              // the most servers with an open connection at one moment
	t.Cleanup(func() {
		mu.Lock()
		for _, c := range conns {
			c.Close()
		}
		mu.Unlock()
	})
	for i := 0; i < 5; i++ {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		must(t, err)
		t.Cleanup(func() { l.Close() })
		go func() {
			for {
				c, err := l.Accept()
				if err != nil {
					return
				}
				mu.Lock()
				conns = append(conns, c) // accepted, never answered
				open[i]++
				n := 0
				for _, o := range open {
					if o > 0 {
						n++
					}
				}
				most = max(most, n)
				mu.Unlock()
				go func() {
					io.Copy(io.Discard, c) // returns when who hangs up
					mu.Lock()
					open[i]--
					mu.Unlock()
				}()
			}
		}()
		c := w.agy(w.repoA)
		must(t, agylive.Bind(w.agyBase, agylive.Binding{Conversation: c.id, LSAddress: l.Addr().String(), CSRFToken: c.token}))
		must(t, agents.Save(w.agentsDir, agents.Agent{Name: "stale" + string(rune('a'+i)), Harness: agents.Antigravity, ID: c.id, PID: c.pid, Folder: w.repoA}))
	}
	r, code, out := w.cli(w.sessions["alice"], "who")
	if code != 0 {
		t.Fatalf("who: %s", out)
	}
	mu.Lock()
	n := most
	mu.Unlock()
	if n != 5 {
		t.Errorf("who had %d of 5 silent Antigravity servers open at once, want 5: it must ask them at once, not one after another", n)
	}
	if whoHas(r, "bob") == nil {
		t.Errorf("who lost the jcode sessions\n%s", out)
	}
}

func countPrefix(files []string, prefix string) int {
	n := 0
	for _, f := range files {
		if strings.HasPrefix(f, prefix) {
			n++
		}
	}
	return n
}

// wmvp49: pig records a codemode script, not the tool calls it makes, so a
// call whose arguments the script computes cannot be verified. It is
// refused saying which argument is not literal, with a fix that works and
// a message that nothing was done; the same call written out passes; a
// session whose script is not the caller's stays refused as before.
func TestMCPFromPigCodemodeComputedArgument(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	pm := w.mcpUnder(p.pid)

	end := p.call("codemode", map[string]any{"code": "const n = 'f' + 'ox'; return await tools.mcp__hug__msg_name({cwd: " + strconv.Quote(w.repoA) + ", name: n});"})
	r, isErr, out := pm.raw("msg_name", map[string]any{"cwd": w.repoA, "name": "fox"})
	end()
	mcpRefused(t, r, isErr, out, `argument "fox" does not appear literally in the script`, "msg_name")
	if !strings.Contains(str(r, "message"), "NOT done") {
		t.Errorf("refusal has no message saying it was not done:\n%s", out)
	}
	if f := str(r, "fix"); !strings.Contains(f, "directly") || !strings.Contains(f, "literal") {
		t.Errorf("fix %q names neither a direct call nor literal arguments", f)
	}

	r, isErr, out = p.mcp(pm, "msg_name", map[string]any{"cwd": w.repoA, "name": "fox"})
	if isErr || str(r, "name") != "fox" {
		t.Errorf("the same call with literal arguments: want name fox, got\n%s", out)
	}

	q := w.pig(w.repoA)
	qm := w.mcpUnder(q.pid)
	end = p.call("codemode", map[string]any{"code": "const n = 'o' + 'wl'; return await tools.mcp__hug__msg_name({cwd: " + strconv.Quote(w.repoA) + ", name: n});"})
	r, isErr, out = qm.raw("msg_name", map[string]any{"cwd": w.repoA, "name": "owl"})
	end()
	mcpRefused(t, r, isErr, out, "has this msg_name call open", "msg_name")
	if strings.Contains(out, "literally") {
		t.Errorf("another session's script is not the caller's, yet the refusal blames literals:\n%s", out)
	}
}
