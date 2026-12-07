package msg

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Acceptance check 2 (4j18k7): msg_send, msg_inbox, msg_read, msg_reply
// and msg_who do over hug mcp what hug msg does. One hug mcp serves every
// session of its jcode daemon; the caller is the session of that daemon
// whose open tool call is this one (jcode journals a tool call before it
// runs it), never a name or folder the call passes.

type mcpClient struct {
	t  *testing.T
	w  *world
	cs *sdk.ClientSession
}

func (w *world) mcp() *mcpClient {
	w.t.Helper()
	ctx := context.Background()
	s := sdk.NewServer(&sdk.Implementation{Name: "hug", Version: "test"}, nil)
	e := w.env(w.root) // hug mcp's own folder says nothing about its callers
	e.PID = w.mcpPID
	Register(s, e)
	st, ct := sdk.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	must(w.t, err)
	w.t.Cleanup(func() { ss.Close() })
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "jcode", Version: "test"}, nil).Connect(ctx, ct, nil)
	must(w.t, err)
	w.t.Cleanup(func() { cs.Close() })
	return &mcpClient{t: w.t, w: w, cs: cs}
}

// call is session sid calling tool with args, journalled first as jcode
// does (mcp__hug__TOOL), answered after.
func (c *mcpClient) call(sid, tool string, args map[string]any) (map[string]any, bool, string) {
	c.t.Helper()
	if sid != "" {
		c.w.call(sid, "mcp__hug__"+tool, args)
		defer c.w.answerAll(sid)
	}
	return c.raw(tool, args)
}

func (c *mcpClient) raw(tool string, args map[string]any) (map[string]any, bool, string) {
	c.t.Helper()
	res, err := c.cs.CallTool(context.Background(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		c.t.Fatalf("%s: %v", tool, err)
	}
	text := ""
	for _, ct := range res.Content {
		if tc, ok := ct.(*sdk.TextContent); ok {
			text += tc.Text
		}
	}
	r := map[string]any{}
	if err := json.Unmarshal([]byte(text), &r); err != nil {
		c.t.Fatalf("%s: result is not JSON: %v\n%s", tool, err, text)
	}
	return r, res.IsError, text
}

func mcpRefused(t *testing.T, r map[string]any, isErr bool, out, want, tool string) {
	t.Helper()
	if !isErr || !strings.Contains(str(r, "error"), want) {
		t.Errorf("want %s refused saying %q, got error=%v:\n%s", tool, want, isErr, out)
	}
	if fix := str(r, "fix"); !strings.HasPrefix(fix, tool) && !strings.HasPrefix(fix, "msg_") {
		t.Errorf("%s refusal: fix %q does not name a msg_ tool\n%s", tool, fix, out)
	}
}

// TestMCPTools: the five tools exist, take cwd, and take no name or
// sender of any kind.
func TestMCPTools(t *testing.T) {
	w := newWorld(t)
	c := w.mcp()
	tools, err := c.cs.ListTools(context.Background(), nil)
	must(t, err)
	var names []string
	for _, tl := range tools.Tools {
		names = append(names, tl.Name)
		b, _ := json.Marshal(tl.InputSchema)
		for _, bad := range []string{`"from"`, `"agent"`, `"as"`, `"sender"`, `"session"`} {
			if strings.Contains(string(b), bad+":") {
				t.Errorf("%s takes %s: a caller could name its sender\n%s", tl.Name, bad, b)
			}
		}
		if !strings.Contains(string(b), `"cwd"`) {
			t.Errorf("%s does not take cwd\n%s", tl.Name, b)
		}
	}
	for _, want := range []string{"msg_send", "msg_inbox", "msg_read", "msg_reply", "msg_who"} {
		if !slices.Contains(names, want) {
			t.Errorf("missing %s in %v", want, names)
		}
	}
}

// TestMCPSendInboxReadReplyWho: alice and bob, two sessions of one jcode
// daemon in two repos of one client, talk through one hug mcp.
func TestMCPSendInboxReadReplyWho(t *testing.T) {
	w := newWorld(t)
	c := w.mcp()
	alice, bob := w.sessions["alice"], w.sessions["bob"]

	r, isErr, out := c.call(alice, "msg_send", map[string]any{"cwd": w.repoA, "to": "bob", "text": "parser review?", "task": "4j18k7"})
	if isErr || str(r, "office") != "client" || str(r, "from", "session") != alice || str(r, "to", "session") != bob {
		t.Fatalf("msg_send: %s", out)
	}
	id := str(r, "id")
	if w.commits(w.clientOffice()) != 1 {
		t.Errorf("client office has %d commits, want 1", w.commits(w.clientOffice()))
	}

	r, isErr, out = c.call(bob, "msg_inbox", map[string]any{"cwd": w.repoB})
	ms := list(r, "messages")
	if isErr || len(ms) != 1 || str(ms[0], "id") != id || str(ms[0], "from", "session") != alice || str(ms[0], "from", "folder") != w.repoA {
		t.Fatalf("msg_inbox: %s", out)
	}

	r, isErr, out = c.call(bob, "msg_read", map[string]any{"cwd": w.repoB, "id": id})
	if isErr || str(r, "message", "text") != "parser review?" {
		t.Fatalf("msg_read: %s", out)
	}
	if !slices.Contains(w.files(w.clientOffice()), "receipt/"+id+"/read-"+bob+".json") {
		t.Errorf("no read receipt for bob: %v", w.files(w.clientOffice()))
	}
	if r, _, out := c.call(bob, "msg_inbox", map[string]any{"cwd": w.repoB}); len(list(r, "messages")) != 0 {
		t.Errorf("bob's inbox after msg_read: %s", out)
	}

	r, isErr, out = c.call(bob, "msg_reply", map[string]any{"cwd": w.repoB, "id": id, "text": "after lunch"})
	if isErr || str(r, "to", "session") != alice || str(r, "from", "session") != bob {
		t.Fatalf("msg_reply: %s", out)
	}
	r, _, out = c.call(alice, "msg_inbox", map[string]any{"cwd": w.repoA})
	if ms := list(r, "messages"); len(ms) != 1 || str(ms[0], "text") != "after lunch" || str(ms[0], "thread") != id {
		t.Errorf("alice's inbox: %s", out)
	}

	r, isErr, out = c.call(alice, "msg_who", map[string]any{"cwd": w.repoA})
	got := map[string]string{}
	for _, s := range list(r, "sessions") {
		got[str(s, "name")] = str(s, "office")
	}
	if isErr || got["bob"] != "client" || got["alfred"] != "repo" || got["carol"] != "" {
		t.Errorf("msg_who: %s", out)
	}
}

// TestMCPSenderIsTheCallingSession: the sender is the session whose open
// call this is, in its own folder, even when cwd names another repo of
// the client; a call no session of hug mcp's daemon has open is refused;
// cwd is required, absolute, and in the caller's client.
func TestMCPSenderIsTheCallingSession(t *testing.T) {
	w := newWorld(t)
	c := w.mcp()
	alice := w.sessions["alice"]

	r, isErr, out := c.call(alice, "msg_send", map[string]any{"cwd": w.repoB, "to": "alfred", "text": "from alice in bob's folder"})
	if isErr || str(r, "from", "session") != alice || str(r, "from", "folder") != w.repoA || str(r, "office") != "repo" {
		t.Errorf("sender: want alice in %s via the repo office (her session's folder, not cwd):\n%s", w.repoA, out)
	}

	// Nobody has this call open: it did not come from a session hug can see.
	r, isErr, out = c.call("", "msg_send", map[string]any{"cwd": w.repoA, "to": "bob", "text": "who am I"})
	mcpRefused(t, r, isErr, out, "no session", "msg_send")

	// bob is busy in another tool (a long bash): he is not the sender of
	// a call nobody journalled, nor of alice's, which is hers alone.
	bob := w.sessions["bob"]
	w.call(bob, "bash", map[string]any{"command": "sleep 600", "intent": "long build"})
	r, isErr, out = c.call("", "msg_send", map[string]any{"cwd": w.repoA, "to": "alfred", "text": "nobody's call"})
	mcpRefused(t, r, isErr, out, "no session", "msg_send")
	r, isErr, out = c.call(alice, "msg_send", map[string]any{"cwd": w.repoA, "to": "alfred", "text": "alice while bob builds"})
	if isErr || str(r, "from", "session") != alice {
		t.Errorf("with bob in another tool, the sender must be alice %s:\n%s", alice, out)
	}
	w.answerAll(bob)

	// A session of another daemon has it open: not hug mcp's caller.
	stranger := w.addSession("stranger", w.repoB, deadPID)
	r, isErr, out = c.call(stranger, "msg_send", map[string]any{"cwd": w.repoB, "to": "bob", "text": "hi"})
	mcpRefused(t, r, isErr, out, "no session", "msg_send")

	// Two sessions with the same call open: refused, not guessed.
	same := map[string]any{"cwd": w.repoB, "to": "alfred", "text": "twin"}
	w.call(alice, "mcp__hug__msg_send", same)
	r, isErr, out = c.call(bob, "msg_send", same)
	w.answerAll(alice)
	mcpRefused(t, r, isErr, out, "2 sessions", "msg_send")

	r, isErr, out = c.call(alice, "msg_send", map[string]any{"to": "bob", "text": "no cwd"})
	mcpRefused(t, r, isErr, out, "no cwd", "msg_send")
	r, isErr, out = c.call(alice, "msg_inbox", map[string]any{"cwd": "relative"})
	mcpRefused(t, r, isErr, out, "absolute", "msg_inbox")
	r, isErr, out = c.call(alice, "msg_send", map[string]any{"cwd": w.repoC, "to": "bob", "text": "cwd elsewhere"})
	mcpRefused(t, r, isErr, out, "another client", "msg_send")
	r, isErr, out = c.raw("msg_send", map[string]any{"cwd": w.repoA, "to": "bob", "text": "x", "from": "mallory"})
	if !isErr {
		t.Errorf("msg_send took a from argument:\n%s", out)
	}
	r, isErr, out = c.call(alice, "msg_send", map[string]any{"cwd": w.repoA, "to": "carol", "text": "across"})
	mcpRefused(t, r, isErr, out, "another client", "msg_send")

	// The calling session found through jcode's mcp tool and batch too.
	w.call(alice, "mcp", map[string]any{"action": "call", "server": "hug", "tool": "msg_inbox", "arguments": map[string]any{"cwd": w.repoA}})
	r, isErr, out = c.raw("msg_inbox", map[string]any{"cwd": w.repoA})
	w.answerAll(alice)
	if isErr {
		t.Errorf("msg_inbox through jcode's mcp tool: %s", out)
	}
	w.call(alice, "batch", map[string]any{"tool_calls": []any{map[string]any{"tool": "mcp__hug__msg_who", "cwd": w.repoA}}})
	r, isErr, out = c.raw("msg_who", map[string]any{"cwd": w.repoA})
	w.answerAll(alice)
	if isErr {
		t.Errorf("msg_who inside batch: %s", out)
	}
}

// TestMCPCallerMatchesTheArguments: the caller is the session whose open
// call is this tool WITH these arguments. bob has his own msg_send open;
// a msg_send with other text that nobody journalled is not his, and
// alice's msg_send with her text is hers alone (crab's mutant on 4j18k7:
// subset ignoring the values survived every other test).
func TestMCPCallerMatchesTheArguments(t *testing.T) {
	w := newWorld(t)
	c := w.mcp()
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	w.call(bob, "mcp__hug__msg_send", map[string]any{"cwd": w.repoB, "to": "alfred", "text": "bob's own words"})
	r, isErr, out := c.raw("msg_send", map[string]any{"cwd": w.repoB, "to": "alfred", "text": "forged in bob's name"})
	mcpRefused(t, r, isErr, out, "no session", "msg_send")
	r, isErr, out = c.call(alice, "msg_send", map[string]any{"cwd": w.repoA, "to": "alfred", "text": "alice's own words"})
	if isErr || str(r, "from", "session") != alice {
		t.Errorf("with bob's other msg_send open, the sender must be alice %s:\n%s", alice, out)
	}
	w.answerAll(bob)
}
