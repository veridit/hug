package run

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// ajfy9q check 2: hug mem hook pig is what hug's PiG extension runs at
// before_agent_start, once per user message. It reads the Claude Code
// shaped payload ({"session_id","prompt","cwd"}) and prints the bare recall
// block for the extension to hand to the run (no JSON around it, no next:
// line); nothing when no memory matches. Local only: no model call.
func TestPigHookPrintsTheRecallBlock(t *testing.T) {
	memHome(t)
	if out, errOut, code := runCLI(t, "", "remember", "Synthetic fact: the Oslo office kettle boils at ninety degrees."); code != 0 {
		t.Fatalf("remember: %s%s", out, errOut)
	}
	cwd, _ := os.Getwd()
	run := func(sid, prompt string) string {
		t.Helper()
		b, _ := json.Marshal(map[string]string{"session_id": sid, "prompt": prompt, "cwd": cwd})
		r, w, _ := os.Pipe()
		w.Write(b)
		w.Close()
		prev := os.Stdin
		os.Stdin = r
		defer func() { os.Stdin = prev }()
		out, err := captureSurface(t, func() error { return runHook("pig", 10*time.Second) })
		if err != nil {
			t.Fatalf("hook pig: %v\n%s", err, out)
		}
		return out
	}
	out := run("p1", "What do we know about the Oslo office kettle?")
	if !strings.HasPrefix(out, recallMarker) || !strings.Contains(out, "the Oslo office kettle boils at ninety degrees") {
		t.Fatalf("hook pig with a matching message printed:\n%q\nwant the recall block", out)
	}
	if strings.Contains(out, "hookSpecificOutput") || strings.Contains(out, "next:") {
		t.Fatalf("hook pig wraps or footers the block:\n%s", out)
	}
	if out := run("p2", "zebra crossings in Lisbon"); out != "" {
		t.Fatalf("hook pig with no matching memory printed %q, want nothing", out)
	}
}
