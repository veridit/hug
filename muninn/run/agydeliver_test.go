package run

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/huginn/agylive/agytest"
	huginn "github.com/veridit/hug/huginn/run"
	"github.com/veridit/hug/muninn/internal/config"
)

// sqrsna, hug mem hook antigravity's delivery half, end to end: agy's
// hooks (SessionStart, PreInvocation, PostToolUse, Stop) with the payloads
// agy 1.5.25 sends, a fake Language Server and agentapi, and hug task run
// as the agent's shell runs it.

const (
	hookConv  = "1422023b-6d1e-4635-a3c5-35a8fff64eff"
	hookConv2 = "d096f3d2-be9b-45ef-bdca-8865b53d257b"
	hookToken = "csrf-hook-9b8c7d6e-secret"
)

// agySteps decodes the hook's stdout: the systemMessage texts it injects,
// none for {}. Anything else fails the test.
func agySteps(t *testing.T, out string) []string {
	t.Helper()
	var doc struct {
		InjectSteps []struct {
			SystemMessage struct {
				SystemMessage string `json:"systemMessage"`
			} `json:"systemMessage"`
		} `json:"injectSteps"`
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("hook antigravity printed no JSON object: %v\n%q", err, out)
	}
	json.Unmarshal([]byte(out), &doc)
	var steps []string
	for _, s := range doc.InjectSteps {
		if s.SystemMessage.SystemMessage == "" {
			t.Fatalf("an empty injected step: %s", out)
		}
		steps = append(steps, s.SystemMessage.SystemMessage)
	}
	if len(raw) > 0 && len(steps) == 0 {
		t.Fatalf("hook antigravity printed %s, want {} or injectSteps", out)
	}
	return steps
}

type agyHookRig struct {
	t          *testing.T
	repo       string
	ls         *agytest.LS
	exe, sent  string
	transcript string
}

func (r *agyHookRig) payload(event, conv, input string) map[string]any {
	return map[string]any{
		"conversationId":     conv,
		"rootConversationId": conv,
		"workspacePaths":     []string{r.repo},
		"transcriptPath":     r.transcriptOf(conv),
		"modelName":          "gemini-4-neon-low",
		"lastUserInput":      input,
		"hookEventName":      event,
		"cwd":                r.repo,
		"invocationNum":      1,
		"initialNumSteps":    1,
	}
}

func (r *agyHookRig) transcriptOf(conv string) string {
	return filepath.Join(filepath.Dir(r.transcript), conv, ".system_generated", "logs", "transcript_full.jsonl")
}

// hug runs hug task ARGS; shell: as in conv's agy shell.
func (r *agyHookRig) hug(conv string, args ...string) string {
	r.t.Helper()
	out, code := r.hugCode(conv, args...)
	if code != 0 {
		r.t.Fatalf("hug task %v: exit %d\n%s", args, code, out)
	}
	return out
}

// hugCode is hug with its exit code.
func (r *agyHookRig) hugCode(conv string, args ...string) (string, int) {
	t := r.t
	t.Helper()
	vals := map[string]string{"ANTIGRAVITY_CONVERSATION_ID": "", "ANTIGRAVITY_LS_ADDRESS": "", "ANTIGRAVITY_CSRF_TOKEN": "", "ANTIGRAVITY_AGENTAPI_EXE": ""}
	if conv != "" {
		vals = map[string]string{"ANTIGRAVITY_CONVERSATION_ID": conv, "ANTIGRAVITY_LS_ADDRESS": r.ls.Addr(), "ANTIGRAVITY_CSRF_TOKEN": hookToken, "ANTIGRAVITY_AGENTAPI_EXE": r.exe}
	}
	for k, v := range vals {
		t.Setenv(k, v)
	}
	defer func() {
		for k := range vals {
			t.Setenv(k, "")
		}
	}()
	var code int
	out, _ := captureSurface(t, func() error {
		code = huginn.Main(args)
		return nil
	})
	return out, code
}

func newAgyHookRig(t *testing.T) *agyHookRig {
	t.Helper()
	memHome(t)
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@e", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@e", "HUG_USER": "jhf", "HUG_MODEL": "human", "JCODE_SESSION_ID": ""} {
		t.Setenv(k, v)
	}
	r := &agyHookRig{t: t, repo: t.TempDir(), ls: agytest.NewLS(t, hookToken)}
	r.exe, _, r.sent = agytest.AgentAPI(t, hookToken)
	r.transcript = filepath.Join(t.TempDir(), "brain", "x")
	if out, err := exec.Command("git", "-C", r.repo, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	exec.Command("git", "-C", r.repo, "commit", "-q", "--allow-empty", "-m", "init").Run()
	t.Chdir(r.repo)
	r.hug("", "init")
	r.hug("", "coordinator", "crab")
	return r
}

func (r *agyHookRig) hook(user, event, conv, input string) []string {
	r.t.Helper()
	r.t.Setenv("HUG_USER", user)
	defer r.t.Setenv("HUG_USER", "jhf")
	return agySteps(r.t, agyHook(r.t, r.payload(event, conv, input)))
}

func agyBase() string { return filepath.Join(config.DataDir(), "antigravity") }

// The bind hint (crab ruling, 05:31Z): at SessionStart, a conversation
// with a name (HUG_USER) and no bound server gets one line, once, that
// guides itself and ends "fix: run hug task next in your shell once"; a
// bound conversation gets nothing. One with no name gets no bind hint:
// since grw097 (superseding "no name, nothing") it is told once to take a
// name instead (TestAgyHookTellsUnnamedConversation).
func TestAgyHookBindHint(t *testing.T) {
	r := newAgyHookRig(t)
	if got := r.hook("", "SessionStart", hookConv2, ""); len(got) != 2 || !strings.Contains(got[0], "hug named you") || !strings.Contains(got[1], "hug task next") {
		t.Fatalf("SessionStart with no name injected %q, want hug's naming it (je6dqa), then the bind hint", got)
	}
	got := r.hook("wolf", "SessionStart", hookConv, "")
	if len(got) != 2 || !strings.Contains(got[0], "You are wolf") || !strings.Contains(got[1], "wolf") || !strings.Contains(got[1], "fix: run hug task next in your shell once, with BypassSandbox: true") {
		t.Fatalf("SessionStart for wolf, not bound: %q, want who it is, then one line ending with the fix", got)
	}
	if again := r.hook("wolf", "SessionStart", hookConv, ""); len(again) != 0 {
		t.Fatalf("second SessionStart: %q, want nothing (once per conversation)", again)
	}
	if again := r.hook("wolf", "PreInvocation", hookConv, "zebra crossings in Lisbon"); len(again) != 0 {
		t.Fatalf("PreInvocation after the hint: %q, want nothing", again)
	}
	// A bound conversation: nothing.
	r.ls.Set(hookConv2, "RUN_STATE_IDLE", false)
	// hug task next with nothing to do exits 4; it binds all the same.
	r.hugCode(hookConv2, "next")
	if got := r.hook("fox", "SessionStart", hookConv2, ""); len(got) != 0 {
		t.Fatalf("SessionStart in a bound conversation: %q, want nothing", got)
	}
	if b, _ := agylive.Load(agyBase(), hookConv2); !b.Bound() {
		t.Fatalf("hug task next in the agy shell did not bind it: %+v", b)
	}
}

// sqrsna checks 2 and 4, end to end. wolf takes the task in its agy
// conversation; a request reaches it live (agentapi) and is acknowledged
// at the hook after it lands in the transcript, with lastUserInput the
// old one (a reactive wakeup). The server gone, an answer waits; the
// conversation's next PreInvocation injects it once. The CSRF token is
// never on stdout or in hook.log (mutant b).
func TestAgyHookDeliversAcknowledgesAndCatchesUp(t *testing.T) {
	r := newAgyHookRig(t)
	r.ls.Set(hookConv, "RUN_STATE_IDLE", false)
	out := r.hug("", "new", "Agy work", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--json")
	id := regexp.MustCompile(`"id":\s*"([a-z0-9]{6})"`).FindStringSubmatch(out)
	if id == nil {
		t.Fatalf("new gave no id: %s", out)
	}
	// agy fires SessionStart before the agent's first command: hug's hook
	// records the agy (this hook's parent), which hug task take then
	// verifies above it (j2ks7d: an agent hug cannot verify is refused).
	r.hook("", "SessionStart", hookConv, "")
	r.t.Setenv("HUG_USER", "")
	r.hug(hookConv, "take", id[1], "--as", "wolf", "--model", "gemini-4")
	r.t.Setenv("HUG_USER", "jhf")
	first := "Take the task and wait for requests."
	if got := r.hook("", "PreInvocation", hookConv, first); strings.Contains(strings.Join(got, "\n"), "hug task next in your shell") {
		t.Fatalf("a bound conversation got the bind hint: %q", got)
	}

	if o := r.hug("", "request", id[1], "rename the flag", "--json"); !strings.Contains(o, "delivered to wolf (agy:"+hookConv+")") {
		t.Fatalf("request: %s", o)
	}
	sent := agytest.Sent(r.sent)
	if len(sent) != 1 {
		t.Fatalf("agentapi sent %d", len(sent))
	}
	// agy's reactive wakeup: the message is a SYSTEM_MESSAGE step, and
	// PreInvocation still carries the old lastUserInput.
	agytest.Received(t, r.transcriptOf(hookConv), sent[0])
	if got := r.hook("", "PreInvocation", hookConv, first); len(got) != 0 {
		t.Fatalf("the wakeup's PreInvocation injected %q, want nothing (it was delivered live)", got)
	}
	if o := r.hug("", "requests", id[1], "--json"); !strings.Contains(o, "acknowledged") {
		t.Fatalf("hug task requests after the wakeup: %s", o)
	}

	// Offline: wolf asks from its shell; then its agy quits with its
	// server, and an answer from jhf's terminal waits.
	r.hug(hookConv, "ask", id[1], "--to", "jhf", "alias the old name?", "--as", "wolf")
	r.ls.Close()
	if err := agylive.Seen(agyBase(), hookConv, 1<<30, r.transcriptOf(hookConv), r.repo); err != nil {
		t.Fatal(err)
	}
	if o := r.hug("", "answer", id[1], "no, drop it", "--json"); !strings.Contains(o, "pending, not delivered") {
		t.Fatalf("answer with wolf's conversation gone: %s", o)
	}
	// The agy it ran in quit: its next turn also says, once, to bind the
	// new run's server (8bmevh).
	// (hug named the conversation at its SessionStart and hinted that run
	// then; the new agy is another process: simulate it.)
	oldParent := agyParent
	agyParent = func() int { return oldParent() + 1 }
	defer func() { agyParent = oldParent }()
	steps := r.hook("", "PreInvocation", hookConv, first)
	if len(steps) != 2 || !strings.Contains(steps[0], "  no, drop it") || !strings.Contains(steps[1], "BypassSandbox: true") {
		t.Fatalf("next PreInvocation injected %q, want the answer once, then the bind hint", steps)
	}
	if again := r.hook("", "PreInvocation", hookConv, first); len(again) != 0 {
		t.Fatalf("PreInvocation after the catch-up: %q, want nothing", again)
	}
	if again := r.hook("crab", "SessionStart", "c-crab-1", ""); len(strings.Join(again, "")) > 0 && strings.Contains(strings.Join(again, ""), "no, drop it") {
		t.Fatalf("crab's conversation got the answer too: %q", again)
	}
	if o := r.hug("", "show", id[1], "--json"); strings.Count(o, `"session":"agy:`+hookConv+`"`) != 2 || strings.Count(o, `"to":"wolf"`) != 2 {
		t.Fatalf("show: the request and the answer should both be received in wolf's conversation: %s", o)
	}
	log, _ := os.ReadFile(filepath.Join(config.DataDir(), "hook.log"))
	if strings.Contains(string(log), hookToken) {
		t.Fatalf("hook.log holds the CSRF token:\n%s", log)
	}
}

// PostToolUse on hug's MCP task_take (call_mcp_tool) binds the taker's
// name to the conversation: an agent that takes through MCP is found too.
func TestAgyHookBindsMCPTake(t *testing.T) {
	r := newAgyHookRig(t)
	p := r.payload("PostToolUse", hookConv, "take it")
	p["toolCall"] = map[string]any{"id": "c1", "name": "call_mcp_tool", "args": map[string]any{"ServerName": "hug", "ToolName": "task_take", "Arguments": map[string]any{"id": "abc123", "model": "gemini-4", "agent": "Fox", "cwd": r.repo}}}
	if got := agySteps(t, agyHook(t, p)); len(got) != 0 {
		t.Fatalf("PostToolUse printed %q, want {}", got)
	}
	b, ok := agylive.Load(agyBase(), hookConv)
	if !ok || len(b.Names) != 1 || b.Names[0] != "fox" {
		t.Fatalf("after MCP task_take: %+v %v, want fox bound", b, ok)
	}
	// Another server's tool, or another hug tool, binds nothing.
	p["conversationId"] = hookConv2
	p["toolCall"] = map[string]any{"id": "c2", "name": "call_mcp_tool", "args": map[string]any{"ServerName": "other", "ToolName": "task_take", "Arguments": map[string]any{"agent": "eel"}}}
	agyHook(t, p)
	if _, ok := agylive.Load(agyBase(), hookConv2); ok {
		t.Fatal("another server's task_take bound a name")
	}
	_ = time.Second
}
