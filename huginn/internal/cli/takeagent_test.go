package cli

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// grw097, crab ruling (a): an Antigravity or PiG agent with no name that
// runs hug task take (task_take) without --as (MCP: agent) is refused with
// a fix: line; with --as NAME it names itself NAME when that name is free.
// The model-name fallback ends for them; jcode and a person at a terminal
// are unchanged.

type fakeAgents struct {
	caller *Agent
	err    error             // Caller's: an agent's variables, no agent verified (j2ks7d)
	held   map[string]string // name -> the fix a refusal names
	named  []string
	ctxs   []context.Context
}

func (f *fakeAgents) Caller(ctx context.Context) (Agent, bool, error) {
	f.ctxs = append(f.ctxs, ctx)
	if f.err != nil {
		return Agent{}, false, f.err
	}
	if f.caller == nil {
		return Agent{}, false, nil
	}
	return *f.caller, true, nil
}

func (f *fakeAgents) Name(_ context.Context, a Agent, nick string) error {
	if fix, ok := f.held[nick]; ok {
		return &OperationError{Problem: nick + " is the name of a live Antigravity conversation; nothing changed", Fix: fix}
	}
	f.named = append(f.named, nick)
	f.caller.Name = nick
	return nil
}

func agentBoard(t *testing.T, ag *fakeAgents) (*App, string) {
	t.Helper()
	a := app(t)
	a.Env["HUG_USER"] = ""
	a.Agents = ag
	execute(t, a, "init")
	id := execute(t, a, "new", "Agent work", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one holds")["task"].(Reply)["id"].(string)
	return a, id
}

func assigneeOf(t *testing.T, a *App, id string) string {
	t.Helper()
	r := execute(t, a, "show", id, "--json")
	if tk, ok := r["task"].(Reply); ok {
		if s, _ := tk["assignee"].(string); s != "" {
			return s
		}
	}
	code, out := runText(a, "show", id)
	if code != 0 {
		t.Fatalf("show %s: %d\n%s", id, code, out)
	}
	for _, l := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(l, "taken by: "); ok {
			return strings.TrimSpace(strings.Split(rest, " · ")[0])
		}
	}
	return ""
}

// je6dqa: hug names every verified agent at first contact, so Caller never
// returns an agent with no name; take without --as takes as that name.
func TestTakeAgyAgentTakesAsItsGivenName(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "antigravity", ID: "2a281348-e49c-428c-95d3-eb47f934860d", Name: "heron"}}
	a, id := agentBoard(t, ag)
	if code, out := runText(a, "take", id, "--model", "gemini-4"); code != 0 {
		t.Fatalf("take: %d\n%s", code, out)
	}
	if s := assigneeOf(t, a, id); s != "heron" {
		t.Errorf("assignee %q, want the given name heron", s)
	}
	// --as owl names the conversation owl and takes as owl.
	a, id = agentBoard(t, &fakeAgents{caller: &Agent{Harness: "antigravity", ID: "x", Name: "heron"}, held: nil})
	if code, out := runText(a, "take", id, "--as", "owl", "--model", "gemini-4"); code != 0 {
		t.Fatalf("take --as owl: %d\n%s", code, out)
	}
	if s := assigneeOf(t, a, id); s != "owl" {
		t.Errorf("assignee %q, want owl", s)
	}
}

// je6dqa T8: a verified agent's ask, note and answer are written under its
// name, ahead of HUG_USER, the jcode session in the environment and the model.
func TestAskNoteAnswerRecordTheAgentNotTheSessionOrModel(t *testing.T) {
	t.Parallel()
	for _, h := range []string{"pig", "claude", "codex"} { // ykxvxk: the same for Claude Code and Codex
		t.Run(h, func(t *testing.T) { askNoteRecordsTheAgent(t, h) })
	}
}

func askNoteRecordsTheAgent(t *testing.T, harness string) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: harness, ID: "019b0000-0000-7000-8000-000000000001", Name: "owl"}}
	a, id := agentBoard(t, ag)
	a.Env["JCODE_SESSION_ID"] = "session_crab_1796677260000_18ef1472e2527800"
	a.Env["HUG_USER"] = "someone"
	if code, out := runText(a, "take", id, "--model", "claude-opus-5-5"); code != 0 {
		t.Fatalf("take: %d\n%s", code, out)
	}
	if code, out := runText(a, "note", id, "a note from the agent", "--model", "claude-opus-5-5"); code != 0 {
		t.Fatalf("note: %d\n%s", code, out)
	}
	if code, out := runText(a, "ask", id, "--to", "jhf", "is this right?", "--model", "claude-opus-5-5"); code != 0 {
		t.Fatalf("ask: %d\n%s", code, out)
	}
	_, out := runText(a, "show", id, "--json")
	if !strings.Contains(out, `"asked":{"by":"owl"`) {
		t.Errorf("the question is not asked by owl:\n%s", out)
	}
	for _, bad := range []string{`"by":"someone"`, `"by":"crab"`, `"by":"claude-opus-5-5"`} {
		if strings.Contains(out, bad) {
			t.Errorf("the task records %s, not the agent's name:\n%s", bad, out)
		}
	}
}

// A named agent takes as its name, never the model; a leaked
// JCODE_SESSION_ID does not name it either (the nearest harness decides).
func TestTakeNamedPigAgentTakesAsItsName(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "pig", ID: "019b0000-0000-7000-8000-000000000001", Name: "fox"}}
	a, id := agentBoard(t, ag)
	a.Env["JCODE_SESSION_ID"] = "session_alice_1796753816856_098c8db14df89e7f"
	if code, out := runText(a, "take", id, "--model", "claude-fable-5-2"); code != 0 {
		t.Fatalf("named pig take: %d\n%s", code, out)
	}
	if s := assigneeOf(t, a, id); s != "fox" {
		t.Errorf("assignee %q, want fox (its name; not the model, not the leaked jcode session)", s)
	}
	if len(ag.named) != 0 {
		t.Errorf("take without --as renamed it: %v", ag.named)
	}
}

// --as a name another live agent holds: refused with the fix that names a
// free one.
func TestTakeAsHeldNameRefused(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{caller: &Agent{Harness: "antigravity", ID: "2a281348-e49c-428c-95d3-eb47f934860d"}, held: map[string]string{"owl": "hug msg name owl2"}}
	a, id := agentBoard(t, ag)
	code, out := runText(a, "take", id, "--as", "owl", "--model", "gemini-4")
	if code == 0 || !strings.Contains(out, "fix: hug msg name owl2") {
		t.Fatalf("take --as owl (held): want refused, fix: hug msg name owl2, exit %d\n%s", code, out)
	}
	if s := assigneeOf(t, a, id); s != "" {
		t.Errorf("refused take assigned %q", s)
	}
}

// jcode and a person at a terminal are unchanged: no agent, the model
// still names the taker.
func TestTakeNoAgentUnchanged(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{}
	a, id := agentBoard(t, ag)
	if code, out := runText(a, "take", id); code != 0 {
		t.Fatalf("terminal take: %d\n%s", code, out)
	}
	if s := assigneeOf(t, a, id); s != "test-model" {
		t.Errorf("assignee %q, want test-model (the model fallback stays outside agy and PiG)", s)
	}
}

// Over MCP, take asks Agents with the call in its context, so hug can
// find the conversation whose open task_take this is.
func TestTakeAgentsSeesTheMCPCall(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{}
	a, id := agentBoard(t, ag)
	ctx := WithMCPCall(context.Background(), "task_take", map[string]any{"id": id, "model": "m", "cwd": a.Cwd})
	if _, err := a.Execute(ctx, []string{"take", id, "--model", "m"}); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, c := range ag.ctxs {
		if tool, args, ok := MCPCallOf(c); ok && tool == "task_take" && args["id"] == id {
			found = true
		}
	}
	if !found {
		t.Errorf("Agents.Caller never saw the task_take call in its context")
	}
}

// j2ks7d, crab ruling F5: a command run with an agent's variables (an
// Antigravity or PiG shell) when hug cannot verify that agent is refused:
// never taken, asked, answered or noted as the person or the model. The
// fix names hug's MCP tool first. Reading is unchanged.
func TestUnverifiedAgentRefusedByTaskCommands(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{err: &OperationError{Problem: "hug cannot verify the Antigravity conversation running this (j2ks7d probe)", Fix: "unused"}}
	a, id := agentBoard(t, ag)
	for _, tc := range []struct {
		args []string
		tool string
	}{
		{[]string{"take", id, "--model", "gemini-4"}, "task_take"},
		{[]string{"note", id, "a note"}, "task_update"},
		{[]string{"ask", id, "--to", "jhf", "which rows?"}, "task_update"},
		{[]string{"answer", id, "these rows"}, "task_update"},
	} {
		code, out := runText(a, tc.args...)
		if code == 0 || !strings.Contains(out, "(j2ks7d probe)") || !strings.Contains(out, "fix: "+tc.tool) {
			t.Errorf("hug task %s with an unverified agent: want refused with hug's problem and fix: %s first, exit %d\n%s", tc.args[0], tc.tool, code, out)
		}
	}
	if s := assigneeOf(t, a, id); s != "" {
		t.Errorf("refused take assigned %s to %q", id, s)
	}
	if code, out := runText(a, "show", id); code != 0 || strings.Contains(out, "a note") {
		t.Errorf("show: exit %d, want it shown without the refused note\n%s", code, out)
	}
}

// The same refusals over hug mcp (j2ks7d, crab 16:19Z): the call already
// is hug's MCP tool, so the fix is that call again in the agent's own
// conversation, not hug's MCP tool "first" nor a shell with BypassSandbox.
func TestUnverifiedAgentRefusedOverMCP(t *testing.T) {
	t.Parallel()
	ag := &fakeAgents{err: &OperationError{Problem: "hug cannot verify the Antigravity conversation running this (j2ks7d probe)", Fix: "unused"}}
	a, id := agentBoard(t, ag)
	for _, tc := range []struct {
		args  []string
		tool  string
		input map[string]any
	}{
		{[]string{"take", id, "--model", "gemini-4"}, "task_take", map[string]any{"id": id, "model": "gemini-4", "cwd": a.Cwd}},
		{[]string{"note", id, "a note"}, "task_update", map[string]any{"id": id, "action": "note", "text": "a note", "cwd": a.Cwd}},
		{[]string{"ask", id, "--to", "jhf", "which rows?"}, "task_update", map[string]any{"id": id, "action": "ask", "to": "jhf", "text": "which rows?", "cwd": a.Cwd}},
		{[]string{"answer", id, "these rows"}, "task_update", map[string]any{"id": id, "action": "answer", "text": "these rows", "cwd": a.Cwd}},
	} {
		tool := tc.tool
		if tc.args[0] != "take" {
			tool += " (action " + tc.args[0] + ")"
		}
		want := tool + " for " + id + " again, as its own call in your conversation (hug finds you by that open call)"
		_, err := a.Execute(WithMCPCall(context.Background(), tc.tool, tc.input), tc.args)
		var oe *OperationError
		if !errors.As(err, &oe) || !strings.Contains(oe.Problem, "(j2ks7d probe)") || oe.Fix != want {
			t.Errorf("%s over hug mcp with an unverified agent: want refused with hug's problem and fix %q, got %#v", tc.args[0], want, err)
		}
	}
	if s := assigneeOf(t, a, id); s != "" {
		t.Errorf("refused take assigned %s to %q", id, s)
	}
	if code, out := runText(a, "show", id); code != 0 || strings.Contains(out, "a note") {
		t.Errorf("show: exit %d, want it shown without the refused note\n%s", code, out)
	}
}
