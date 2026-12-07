package run

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// agyHook runs hug mem hook antigravity with payload on stdin, as agy's
// PreInvocation hook does, and returns what it printed.
func agyHook(t *testing.T, payload any) string {
	t.Helper()
	var b []byte
	if s, ok := payload.(string); ok {
		b = []byte(s)
	} else {
		b, _ = json.Marshal(payload)
	}
	r, w, _ := os.Pipe()
	w.Write(b)
	w.Close()
	prev := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = prev }()
	// The command agy runs: errors go to hook.log, stdout is all agy reads.
	c := hookCmd()
	c.SetArgs([]string{"antigravity", "--budget", (10 * time.Second).String()})
	out, err := captureSurface(t, c.Execute)
	if err != nil {
		t.Fatalf("hug mem hook antigravity returned %v; a hook never fails", err)
	}
	return out
}

// agyPayload is agy's PreInvocation stdin (camelCase, protojson), as its
// hooks.md documents it.
func agyPayload(conv, input, cwd string, n int) map[string]any {
	return map[string]any{
		"conversationId":  conv,
		"workspacePaths":  []string{cwd},
		"transcriptPath":  cwd + "/.gemini/antigravity-cli/transcript.jsonl",
		"modelName":       "auto",
		"lastUserInput":   input,
		"hookEventName":   "PreInvocation",
		"cwd":             cwd,
		"invocationNum":   n,
		"initialNumSteps": 4,
	}
}

// agyBlock decodes the hook's stdout: the systemMessage text it injects,
// "" for {}. Anything else fails the test.
func agyBlock(t *testing.T, out string) string {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("hook antigravity printed no JSON object: %v\n%q", err, out)
	}
	if len(doc) == 0 {
		return ""
	}
	var shape struct {
		InjectSteps []struct {
			SystemMessage struct {
				SystemMessage string `json:"systemMessage"`
			} `json:"systemMessage"`
		} `json:"injectSteps"`
	}
	json.Unmarshal([]byte(out), &shape)
	if len(doc) != 1 || len(shape.InjectSteps) != 1 || shape.InjectSteps[0].SystemMessage.SystemMessage == "" {
		t.Fatalf("hook antigravity printed %s, want {} or {injectSteps:[{systemMessage:{systemMessage:BLOCK}}]}", out)
	}
	return shape.InjectSteps[0].SystemMessage.SystemMessage
}

// 6g9cec check 2: hug mem hook antigravity reads agy's camelCase payload
// and prints {"injectSteps":[{"systemMessage":{"systemMessage":BLOCK}}]},
// or {} when nothing is recalled. Local only: no model call.
func TestAntigravityHookInjectsTheRecallBlock(t *testing.T) {
	memHome(t)
	if out, errOut, code := runCLI(t, "", "remember", "Synthetic fact: the Oslo office kettle boils at ninety degrees."); code != 0 {
		t.Fatalf("remember: %s%s", out, errOut)
	}
	cwd, _ := os.Getwd()
	out := agyHook(t, agyPayload("c-1", "What do we know about the Oslo office kettle?", cwd, 1))
	block := agyBlock(t, out)
	if !strings.HasPrefix(block, recallMarker) || !strings.Contains(block, "the Oslo office kettle boils at ninety degrees") {
		t.Fatalf("hook antigravity with a matching message injected:\n%q\nwant the recall block", block)
	}
	if strings.Contains(out, "hookSpecificOutput") || strings.Contains(out, "next:") {
		t.Fatalf("hook antigravity prints another harness's shape or a footer:\n%s", out)
	}
	if got := strings.TrimSpace(agyHook(t, agyPayload("c-2", "zebra crossings in Lisbon", cwd, 1))); got != "{}" {
		t.Fatalf("hook antigravity with no matching memory printed %q, want {}", got)
	}
	// Fails open: a payload it cannot read still gives agy an object.
	if got := strings.TrimSpace(agyHook(t, "not json")); got != "{}" {
		t.Fatalf("hook antigravity on a bad payload printed %q, want {}", got)
	}
}

// 6g9cec check 3: agy runs PreInvocation before every model call, so one
// user message (lastUserInput) brings several calls in one conversation;
// the recall block is injected once. A new message, or another
// conversation, recalls again.
func TestAntigravityHookOncePerUserMessage(t *testing.T) {
	memHome(t)
	for _, m := range []string{
		"Synthetic fact: the Oslo office kettle boils at ninety degrees.",
		"Synthetic fact: the Bergen office printer jams on A3 paper.",
	} {
		if out, errOut, code := runCLI(t, "", "remember", m); code != 0 {
			t.Fatalf("remember: %s%s", out, errOut)
		}
	}
	cwd, _ := os.Getwd()
	// "From now on" also adds a save cue to the block, which recall's own
	// per-memory dedupe would not stop: only a per-message one does.
	msg := "From now on, check the Oslo office kettle temperature first."
	first := agyBlock(t, agyHook(t, agyPayload("conv-a", msg, cwd, 1)))
	if !strings.Contains(first, "kettle boils at ninety") {
		t.Fatalf("first PreInvocation of the message injected %q, want the kettle memory", first)
	}
	for n := 2; n <= 4; n++ {
		if got := agyBlock(t, agyHook(t, agyPayload("conv-a", msg, cwd, n))); got != "" {
			t.Fatalf("PreInvocation %d for the same lastUserInput injected again:\n%s", n, got)
		}
	}
	// The next message in the conversation recalls.
	if got := agyBlock(t, agyHook(t, agyPayload("conv-a", "What about the Bergen office printer and A3 paper?", cwd, 5))); !strings.Contains(got, "printer jams on A3") {
		t.Fatalf("a new lastUserInput injected %q, want the printer memory", got)
	}
	// Another conversation with the first message recalls on its own.
	if got := agyBlock(t, agyHook(t, agyPayload("conv-b", msg, cwd, 1))); !strings.Contains(got, "kettle boils at ninety") {
		t.Fatalf("another conversation injected %q, want the kettle memory", got)
	}
}
