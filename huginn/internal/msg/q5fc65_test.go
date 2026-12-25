package msg

import (
	"strings"
	"testing"
)

// q5fc65 check 1: a PiG member and a jcode member each get their own name and
// role from hug whoami, in the shell and over MCP; the role is the one the hug
// team run holds, not the other member's.
func TestWhoamiGivesEachMemberItsOwnNameAndRole(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	r, code, out := p.cli("name", "kite")
	isNamed(t, r, code, out, "kite")
	w.teamLiveRole("kite", w.repoA, "architect")
	w.teamLiveRole("alice", w.repoA, "engineer")

	r, code, out = p.cli("whoami")
	if code != 0 || str(r, "name") != "kite" || str(r, "role") != "architect" {
		t.Fatalf("PiG member: exit %d, name %q, role %q, want kite, architect\n%s", code, str(r, "name"), str(r, "role"), out)
	}
	if h := str(r, "harness"); h == "" {
		t.Errorf("PiG member: no harness in the reply\n%s", out)
	}
	pm := w.mcpUnder(p.pid)
	if r, isErr, out := p.mcp(pm, "msg_whoami", map[string]any{"cwd": w.repoA}); isErr || str(r, "name") != "kite" || str(r, "role") != "architect" {
		t.Errorf("PiG member over MCP: name %q, role %q, want kite, architect\n%s", str(r, "name"), str(r, "role"), out)
	}

	r, code, out = w.cli(w.sessions["alice"], "whoami")
	if code != 0 || str(r, "name") != "alice" || str(r, "role") != "engineer" {
		t.Fatalf("jcode member: exit %d, name %q, role %q, want alice, engineer\n%s", code, str(r, "name"), str(r, "role"), out)
	}
}

// q5fc65 check 2: a new PiG member starts from whoami alone: the reply holds
// its role's brief (what the role does, in the role's own text) and the first
// steps, with the commands.
func TestWhoamiHoldsTheBriefAndTheFirstSteps(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	r, code, out := p.cli("name", "kite")
	isNamed(t, r, code, out, "kite")
	w.teamLiveRole("kite", w.repoA, "engineer")
	r, code, out = p.cli("whoami")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if b := str(r, "brief"); !strings.Contains(b, "Your role: ENGINEER") || !strings.Contains(b, "Tests first") {
		t.Errorf("the brief is not the engineer's text: %q", b)
	}
	if n := str(r, "next"); !strings.Contains(n, "hug task next --mine") || !strings.Contains(n, "hug msg inbox") {
		t.Errorf("next does not start the member (hug task next --mine, hug msg inbox): %q", n)
	}
}

// Not a member of a team run: says so, with the command that makes it one.
func TestWhoamiOfASessionThatIsNoMemberSaysSo(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	r, code, out := w.cli(w.sessions["alice"], "whoami")
	if code != 0 || str(r, "name") != "alice" || str(r, "role") != "" {
		t.Fatalf("exit %d, name %q, role %q, want alice with no role\n%s", code, str(r, "name"), str(r, "role"), out)
	}
	if m := str(r, "message"); !strings.Contains(m, "not a member") || !strings.Contains(m, "hug team run") {
		t.Errorf("does not say it is no member, with the fix: %q", m)
	}
}

// The PiG shell calls hug whoami, not hug msg whoami: hug verifies that call as
// the session's own.
func TestWhoamiTypedAsHugWhoamiIsVerifiedInPig(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	r, code, out := p.cli("name", "kite")
	isNamed(t, r, code, out, "kite")
	w.teamLiveRole("kite", w.repoA, "mechanic")
	defer p.call("bash", map[string]any{"command": "hug whoami"})()
	r, code, out = w.runAs(p.pid, p.folder, p.env(nil), "whoami")
	if code != 0 || str(r, "name") != "kite" || str(r, "role") != "mechanic" {
		t.Fatalf("exit %d, name %q, role %q, want kite, mechanic\n%s", code, str(r, "name"), str(r, "role"), out)
	}
}
